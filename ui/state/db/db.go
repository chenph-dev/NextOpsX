// Package db holds the database workbench state and actions.
package db

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"nextopsx/domain/dbexec"
	"nextopsx/i18n"
	"nextopsx/service/backend"
)

// DB tab kinds.
const (
	DBTabQuery = "query"
	DBTabTable = "table"
)

// dbPageSize is how many rows a table tab loads at a time.
const dbPageSize = 100

// DBTab is one query editor or table browser tab.
type DBTab struct {
	Key       string
	Kind      string
	Title     string
	TableName string

	Editor *editor.State
	Grid   ui.ListState

	Result     *dbexec.Result
	Err        string
	Running    bool
	DurationMS int64

	Page       int
	PageSize   int
	Total      int64
	HasTotal   bool
	OrderBy    string
	ResultPage int

	// exportAfterLoad asks the next successful load to export the page
	// once it arrives, so an export from the object tree works in one step.
	exportAfterLoad bool

	seq uint64
}

// State is the database workbench state.
type State struct {
	HostID   string
	HostName string
	Protocol string

	Schema        *dbexec.Schema
	SchemaLoading bool
	SchemaErr     string

	Tabs   []*DBTab
	Active int
	// Split is the height of the SQL editor above the results.
	Split float32
	// Open holds the tree's group/table expansion state.
	Open map[string]*bool
	// Filter narrows the object tree to tables/views whose name contains it.
	Filter string

	Err    string
	Notice string

	schemaSeq uint64
	tabSeq    int
	env       Env
}

// Env is the host State surface the database workbench needs.
type Env interface {
	Backend() *backend.Backend
	Post(fn func())
}

// Bind sets the host environment for subsequent actions.
func (s *State) Bind(env Env) { s.env = env }

func (s *State) LoadSchema(hostID string) {
	s.schemaSeq++
	seq := s.schemaSeq
	if s.env.Backend() == nil {
		s.SchemaLoading = false
		s.SchemaErr = i18n.T("db.backendNotReady")
		return
	}
	b := s.env.Backend()
	go func() {
		schema, err := b.DB.ListSchema(hostID)
		s.env.Post(func() {
			if seq != s.schemaSeq || hostID != s.HostID {
				return
			}
			s.SchemaLoading = false
			if err != nil {
				s.SchemaErr = i18n.Tf("db.schema.loadFailed", err.Error())
				return
			}
			s.SchemaErr = ""
			s.Schema = schema
			s.InitOpen(schema)
		})
	}()
}

// RefreshSchema reloads tables and columns.
func (s *State) RefreshSchema() {
	if s.HostID == "" {
		return
	}
	s.Err = ""
	s.Notice = ""
	s.SchemaLoading = true
	s.SchemaErr = ""
	s.LoadSchema(s.HostID)
}

func (s *State) InitOpen(schema *dbexec.Schema) {
	if s.Open == nil {
		s.Open = map[string]*bool{}
	}
	ensure := func(key string, open bool) {
		if _, ok := s.Open[key]; !ok {
			v := open
			s.Open[key] = &v
		}
	}
	ensure("table", true)
	ensure("view", true)
	if schema == nil {
		return
	}
	for _, t := range schema.Tables {
		ensure(DBTableKey(t), false)
	}
}

// DBTableKey is the tree key of a table or view.
func DBTableKey(t dbexec.Table) string {
	group := "table"
	if t.Type == "view" {
		group = "view"
	}
	return group + ":" + t.Name
}

// TreeOpen returns the expansion state pointer for a key, creating it
// closed when needed (views build only known groups/tables).
func (s *State) TreeOpen(key string) *bool {
	if s.Open == nil {
		s.Open = map[string]*bool{}
	}
	if p, ok := s.Open[key]; ok {
		return p
	}
	v := false
	s.Open[key] = &v
	return &v
}

// SetTreeAll expands or collapses every group and table.
func (s *State) SetTreeAll(open bool) {
	if s.Open == nil {
		s.Open = map[string]*bool{}
	}
	for k, p := range s.Open {
		*p = open
		_ = k
	}
}

func newDBQueryTab(key, title string) *DBTab {
	buf := editor.NewBuffer("")
	buf.SetLanguage(editor.LanguageNamed("SQL"))
	return &DBTab{
		Key: key, Kind: DBTabQuery, Title: title,
		Editor: &editor.State{
			Buffer:      buf,
			Label:       i18n.T("db.editor.label"),
			Placeholder: i18n.T("db.editor.placeholder"),
		},
	}
}

// NewQueryTab adds and activates a query tab.
func (s *State) NewQueryTab() {
	s.tabSeq++
	title := i18n.T("db.tab.query")
	if n := s.tabSeq; n > 1 {
		title = i18n.Tf("db.tab.queryNumbered", n)
	}
	tab := newDBQueryTab(fmt.Sprintf("db-q-%d", s.tabSeq), title)
	s.Tabs = append(s.Tabs, tab)
	s.Active = len(s.Tabs) - 1
}

// ActivateTab selects a tab.
func (s *State) ActivateTab(i int) {
	if i >= 0 && i < len(s.Tabs) {
		s.Active = i
		s.Err = ""
		s.Notice = ""
	}
}

// CloseTab closes a tab and adjusts the active one.
func (s *State) CloseTab(key string) {
	for i, tab := range s.Tabs {
		if tab.Key != key {
			continue
		}
		s.Tabs = append(s.Tabs[:i], s.Tabs[i+1:]...)
		if i < s.Active {
			s.Active--
		}
		if s.Active >= len(s.Tabs) {
			s.Active = len(s.Tabs) - 1
		}
		if s.Active < 0 {
			s.Active = 0
		}
		return
	}
}

// ActiveTab returns the visible tab, or nil.
func (s *State) ActiveTab() *DBTab {
	if s.Active < 0 || s.Active >= len(s.Tabs) {
		return nil
	}
	return s.Tabs[s.Active]
}

func (s *State) TabByKey(key string) *DBTab {
	for _, t := range s.Tabs {
		if t.Key == key {
			return t
		}
	}
	return nil
}

// RunActiveTab runs the active query tab.
func (s *State) RunActiveTab() {
	tab := s.ActiveTab()
	if tab == nil || tab.Kind != DBTabQuery {
		return
	}
	s.ExecuteQuery(tab.Key)
}

// ExecuteQuery runs the SQL in a query tab.
func (s *State) ExecuteQuery(key string) {
	tab := s.TabByKey(key)
	if tab == nil || tab.Running || tab.Kind != DBTabQuery {
		return
	}
	sqlText := strings.TrimSpace(tab.Editor.Buffer.String())
	if sqlText == "" {
		return
	}
	s.runCommand(tab, sqlText)
}

func (s *State) runCommand(tab *DBTab, sqlText string) {
	hostID := s.HostID
	s.Err = ""
	s.Notice = ""
	tab.Running = true
	tab.Err = ""
	tab.Result = nil
	tab.seq++
	seq := tab.seq
	if s.env.Backend() == nil {
		tab.Running = false
		tab.Err = i18n.T("db.backendNotReady")
		return
	}
	b := s.env.Backend()
	go func() {
		start := time.Now()
		res, err := b.DB.ExecuteSQL(hostID, sqlText)
		elapsed := time.Since(start).Milliseconds()
		s.env.Post(func() {
			if hostID != s.HostID || s.TabByKey(tab.Key) != tab || seq != tab.seq {
				return
			}
			tab.Running = false
			tab.DurationMS = elapsed
			if err != nil {
				tab.Err = err.Error()
				return
			}
			tab.Result = res
		})
	}()
}

// OpenTable opens (or activates) a table browsing tab.
func (s *State) OpenTable(name string) {
	s.Err = ""
	s.Notice = ""
	for i, tab := range s.Tabs {
		if tab.Kind == DBTabTable && tab.TableName == name {
			s.Active = i
			return
		}
	}
	s.tabSeq++
	tab := &DBTab{
		Key: fmt.Sprintf("db-t-%d", s.tabSeq), Kind: DBTabTable,
		Title: name, TableName: name, PageSize: dbPageSize,
		OrderBy: s.orderColumn(name),
	}
	s.Tabs = append(s.Tabs, tab)
	s.Active = len(s.Tabs) - 1
	s.LoadTablePage(tab, 0, true)
}

// TablePage moves the active table tab by delta pages.
func (s *State) TablePage(delta int) {
	tab := s.ActiveTab()
	if tab == nil || tab.Kind != DBTabTable || tab.Running {
		return
	}
	page := tab.Page + delta
	if page < 0 {
		return
	}
	if delta > 0 && tab.HasTotal && int64(page*tab.PageSize) >= tab.Total {
		return
	}
	s.LoadTablePage(tab, page, false)
}

// RefreshActiveTable reloads the active table tab's page.
func (s *State) RefreshActiveTable() {
	tab := s.ActiveTab()
	if tab != nil && tab.Kind == DBTabTable && !tab.Running {
		s.LoadTablePage(tab, tab.Page, true)
	}
}

func (s *State) LoadTablePage(tab *DBTab, page int, recount bool) {
	hostID := s.HostID
	sqlText := DBTablePageSQL(s.Protocol, tab.TableName, tab.OrderBy,
		tab.PageSize, page*tab.PageSize)
	countSQL := "SELECT COUNT(*) FROM " + DBQuoteIdent(s.Protocol, tab.TableName)

	s.Err = ""
	s.Notice = ""
	tab.Running = true
	tab.Err = ""
	tab.Page = page
	tab.seq++
	seq := tab.seq
	if s.env.Backend() == nil {
		tab.Running = false
		tab.Err = i18n.T("db.backendNotReady")
		return
	}
	needCount := recount || !tab.HasTotal
	b := s.env.Backend()
	go func() {
		start := time.Now()
		res, err := b.DB.ExecuteSQL(hostID, sqlText)
		elapsed := time.Since(start).Milliseconds()
		s.env.Post(func() {
			if hostID != s.HostID || s.TabByKey(tab.Key) != tab || seq != tab.seq {
				return
			}
			tab.Running = false
			tab.DurationMS = elapsed
			if err != nil {
				tab.Err = err.Error()
				tab.exportAfterLoad = false
				return
			}
			tab.Result = res
			tab.ResultPage = page
			if tab.exportAfterLoad {
				tab.exportAfterLoad = false
				s.ExportResult(tab)
			}
		})
		if err != nil || !needCount {
			return
		}
		// Count separately so the page shows immediately instead of
		// waiting on a potentially slow full-table COUNT.
		cnt, cerr := b.DB.ExecuteSQL(hostID, countSQL)
		if cerr != nil || cnt == nil || len(cnt.Rows) == 0 || len(cnt.Rows[0]) == 0 {
			return
		}
		total := dbCountValue(cnt.Rows[0][0])
		s.env.Post(func() {
			if hostID != s.HostID || s.TabByKey(tab.Key) != tab || seq != tab.seq {
				return
			}
			tab.HasTotal = true
			tab.Total = total
		})
	}()
}

// TablePageSQL builds a deterministic, protocol-appropriate page query.
func DBTablePageSQL(protocol, table, orderBy string, limit, offset int) string {
	quoted := DBQuoteIdent(protocol, table)
	order := "1"
	if orderBy != "" && orderBy != "1" {
		order = DBQuoteIdent(protocol, orderBy)
	}
	if strings.EqualFold(protocol, "sqlserver") {
		return fmt.Sprintf("SELECT * FROM %s ORDER BY %s OFFSET %d ROWS FETCH NEXT %d ROWS ONLY",
			quoted, order, offset, limit)
	}
	return fmt.Sprintf("SELECT * FROM %s ORDER BY %s LIMIT %d OFFSET %d",
		quoted, order, limit, offset)
}

// PreviewQuery is the SQL the tree's "生成查询" action inserts: the
// first page, ordered and capped, valid for every supported protocol.
func (s *State) PreviewQuery(table string) string {
	return DBTablePageSQL(s.Protocol, table, s.orderColumn(table), dbPageSize, 0)
}

// orderColumn picks a stable ordering column: a primary key, else id,
// else the first column. Without ORDER BY, LIMIT/OFFSET pages are not
// deterministic.
func (s *State) orderColumn(table string) string {
	if s.Schema == nil {
		return "1"
	}
	for _, tb := range s.Schema.Tables {
		if tb.Name != table {
			continue
		}
		for _, c := range tb.Columns {
			if strings.EqualFold(c.Key, "PRI") {
				return c.Name
			}
		}
		for _, c := range tb.Columns {
			if strings.EqualFold(c.Name, "id") {
				return c.Name
			}
		}
		if len(tb.Columns) > 0 {
			return tb.Columns[0].Name
		}
	}
	return "1"
}

// DBQuoteIdent quotes a table or view identifier for the asset's protocol.
// SQL Server schema-qualified names are quoted part by part.
func DBQuoteIdent(protocol, name string) string {
	switch strings.ToLower(protocol) {
	case "mysql":
		return "`" + strings.ReplaceAll(name, "`", "``") + "`"
	case "sqlserver":
		parts := strings.Split(name, ".")
		for i, part := range parts {
			parts[i] = "[" + strings.ReplaceAll(part, "]", "]]") + "]"
		}
		return strings.Join(parts, ".")
	default:
		return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
	}
}

func dbCountValue(v any) int64 {
	switch n := v.(type) {
	case int64:
		return n
	case int:
		return int64(n)
	case float64:
		return int64(n)
	case []byte:
		x, _ := strconv.ParseInt(string(n), 10, 64)
		return x
	default:
		x, _ := strconv.ParseInt(fmt.Sprint(v), 10, 64)
		return x
	}
}

// dbResultCSV serializes a result as CSV (header + rows), using standard
// quoting for commas, quotes and newlines.
func dbResultCSV(columns []string, rows [][]any) (string, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write(columns); err != nil {
		return "", err
	}
	for _, row := range rows {
		rec := make([]string, len(columns))
		for i := range columns {
			if i < len(row) {
				rec[i] = dbexec.CellText(row[i])
			}
		}
		if err := w.Write(rec); err != nil {
			return "", err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// ExportTable opens or reuses a table or view tab, then exports its
// current page once the data has loaded.
func (s *State) ExportTable(name string) {
	s.OpenTable(name)
	tab := s.ActiveTab()
	if tab == nil || tab.Kind != DBTabTable {
		return
	}
	if tab.Running || tab.Result == nil || tab.Err != "" ||
		tab.ResultPage != tab.Page {
		tab.exportAfterLoad = true
		if !tab.Running {
			s.LoadTablePage(tab, tab.Page, false)
		}
		return
	}
	s.ExportResult(tab)
}

// ExportResult writes tab's result to a CSV file chosen by the user.
// Table tabs export the current page only; the notice names the page and
// total so a partial export cannot be mistaken for the whole table. It
// blocks in a dialog and file write, so it runs off the UI thread.
func (s *State) ExportResult(tab *DBTab) {
	if tab == nil || tab.Result == nil || len(tab.Result.Columns) == 0 {
		s.Err = i18n.T("db.export.empty")
		return
	}
	if tab.Running || (tab.Kind == DBTabTable && tab.ResultPage != tab.Page) {
		s.Err = i18n.T("db.export.loading")
		return
	}
	columns := tab.Result.Columns
	rows := tab.Result.Rows
	kind := tab.Kind
	page, total, hasTotal := tab.Page, tab.Total, tab.HasTotal
	truncated := tab.Result.Truncated

	name := sanitizeFileName(tab.Title)
	if kind == DBTabTable {
		name = fmt.Sprintf("%s-page-%d", name, page+1)
	}
	s.Err = ""
	s.Notice = ""
	go func() {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Title:       i18n.T("db.export.dialog.title"),
			DefaultPath: name + ".csv",
			ButtonLabel: i18n.T("db.export.dialog.button"),
			Filters:     []mygo.FileFilter{{Name: "CSV", Extensions: []string{"csv"}}},
		})
		if err != nil {
			s.env.Post(func() { s.Err = i18n.Tf("db.export.failed", err.Error()) })
			return
		}
		if strings.TrimSpace(path) == "" {
			return
		}
		if !strings.HasSuffix(strings.ToLower(path), ".csv") {
			path += ".csv"
		}
		content, err := dbResultCSV(columns, rows)
		if err != nil {
			s.env.Post(func() { s.Err = i18n.Tf("db.export.csvFailed", err.Error()) })
			return
		}
		if err := os.WriteFile(path, append([]byte("\uFEFF"), []byte(content)...), 0o644); err != nil {
			s.env.Post(func() { s.Err = i18n.Tf("db.export.writeFailed", err.Error()) })
			return
		}
		s.env.Post(func() {
			s.Err = ""
			note := i18n.Tf("db.export.notice.rows", len(rows))
			if kind == DBTabTable {
				note = i18n.Tf("db.export.notice.page", page+1, len(rows))
				if hasTotal {
					note += i18n.Tf("db.export.notice.total", total)
				}
			}
			if truncated {
				note += i18n.T("db.export.notice.truncated")
			}
			s.Notice = note + i18n.T("db.notice.separator") + path
		})
	}()
}

func sanitizeFileName(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "db-result"
	}
	replacer := strings.NewReplacer("/", "-", "\\", "-", ":", "-", "*", "-", "?", "-", `"`, "-", "<", "-", ">", "-", "|", "-")
	return replacer.Replace(s)
}

// NewQueryTabState builds a query tab for tests and wrappers.
func NewQueryTabState(key, title string) *DBTab { return newDBQueryTab(key, title) }

// ResultCSV renders query results as CSV.
func ResultCSV(columns []string, rows [][]any) (string, error) { return dbResultCSV(columns, rows) }
