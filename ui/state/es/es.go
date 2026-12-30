// Package es holds the Elasticsearch workbench state and actions.
package es

import (
	"fmt"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"

	"nextopsx/domain/dbexec"
	"nextopsx/i18n"
	"nextopsx/service/backend"
	hoststore "nextopsx/store/hosts"
)

// Env is the host State surface the Elasticsearch panel needs.
type Env interface {
	Backend() *backend.Backend
	Post(fn func())
	Selected() *hoststore.TreeNode
}

// Bind sets the host environment for subsequent actions.
func (s *State) Bind(env Env) { s.env = env }

// ESIndicesPageSize is how many indices one page of the index list shows.
const ESIndicesPageSize = 20

// ESDefaultDSL is the initial query body in the ES query tab.
const ESDefaultDSL = `{
  "query": {
    "match_all": {}
  }
}`

// esInfoKeys lists cluster health fields shown in the server tab.
var esInfoKeys = []string{
	"cluster_name", "status", "timed_out", "number_of_nodes",
	"number_of_data_nodes", "active_primary_shards", "active_shards",
	"relocating_shards", "initializing_shards", "unassigned_shards",
	"number_of_pending_tasks",
}

// ESMetric is one cluster health metric.
type ESMetric struct {
	Name  string
	Value string
}

// State is the Elasticsearch workbench state.
type State struct {
	HostID string
	Label  string

	Indices        []string
	IndicesLoaded  bool
	IndicesLoading bool
	IndicesErr     string
	SelectedIndex  string
	DefaultIndex   string
	IndexRow       int
	// Page is the zero-based page of indices shown; IndexPageRow is the
	// selected row within that page, or -1.
	Page         int
	IndexPageRow int
	IndexGrid    ui.ListState

	MainTab int

	QueryDSL     string
	QueryResult  *dbexec.Result
	QueryErr     string
	QueryRunning bool
	QueryGrid    ui.ListState

	Info        []ESMetric
	InfoLoading bool
	InfoErr     string

	Command        string
	CommandResult  *dbexec.Result
	CommandErr     string
	CommandRunning bool
	CommandHistory []string
	HistoryOpen    bool
	CommandGrid    ui.ListState

	indexSeq uint64
	querySeq uint64
	infoSeq  uint64
	cmdSeq   uint64
	env      Env
}

// RefreshIndices reloads the index list from _cat/indices.
func (s *State) RefreshIndices() {
	hostID := s.HostID
	if hostID == "" {
		return
	}
	s.indexSeq++
	seq := s.indexSeq
	s.IndicesLoading = true
	s.IndicesErr = ""
	if s.env.Backend() == nil {
		s.IndicesLoading = false
		s.IndicesErr = i18n.T("es.error.backendUninitialized")
		return
	}
	b := s.env.Backend()
	go func() {
		res, err := b.DB.ExecuteSQL(hostID, "_cat/indices?format=json")
		s.env.Post(func() {
			if hostID != s.HostID || seq != s.indexSeq {
				return
			}
			s.IndicesLoading = false
			if err != nil {
				s.IndicesErr = i18n.Tf("es.error.indicesFailed", err.Error())
				return
			}
			indices := IndexNames(res)
			sort.Strings(indices)
			s.Indices = indices
			s.IndicesLoaded = true
			if s.SelectedIndex != "" && !ContainsString(indices, s.SelectedIndex) {
				s.SelectedIndexChanged("")
			}
			s.SyncIndexRow()
		})
	}()
}

func IndexNames(res *dbexec.Result) []string {
	if res == nil {
		return nil
	}
	col := -1
	for i, name := range res.Columns {
		if strings.EqualFold(name, "index") {
			col = i
			break
		}
	}
	if col < 0 {
		return nil
	}
	out := make([]string, 0, len(res.Rows))
	for _, row := range res.Rows {
		if col < len(row) && row[col] != nil {
			out = append(out, fmt.Sprint(row[col]))
		}
	}
	return out
}

// SelectIndex selects the index used by the DSL query tab.
func (s *State) SelectIndex(index string) {
	if index == s.SelectedIndex {
		return
	}
	s.SelectedIndexChanged(index)
}

// SelectedIndexChanged changes the target index and drops any result or
// in-flight response from the previous index.
func (s *State) SelectedIndexChanged(index string) {
	s.SelectedIndex = index
	s.querySeq++
	s.QueryRunning = false
	s.QueryResult = nil
	s.QueryErr = ""
	s.SyncIndexRow()
}

func (s *State) SyncIndexRow() {
	row := -1
	for i, idx := range s.Indices {
		if idx == s.SelectedIndex {
			row = i
			break
		}
	}
	s.IndexRow = row
	if row >= 0 {
		s.Page = row / ESIndicesPageSize
	}
	pages := s.IndicesPageCount()
	if s.Page >= pages {
		s.Page = pages - 1
	}
	if s.Page < 0 {
		s.Page = 0
	}
	s.SyncIndexPageRow()
}

// SyncIndexPageRow maps the selected index to its row on the shown page.
func (s *State) SyncIndexPageRow() {
	row := s.IndexRow - s.Page*ESIndicesPageSize
	if row < 0 || s.Page*ESIndicesPageSize+row >= len(s.Indices) {
		row = -1
	}
	s.IndexPageRow = row
}

// IndicesPageCount returns the number of index pages, at least one so
// the pager keeps its place when the list is empty.
func (s *State) IndicesPageCount() int {
	if len(s.Indices) == 0 {
		return 1
	}
	return (len(s.Indices) + ESIndicesPageSize - 1) / ESIndicesPageSize
}

// IndicesPageBounds returns the slice of indices on the shown page.
func (s *State) IndicesPageBounds() (int, int) {
	start := s.Page * ESIndicesPageSize
	if start < 0 {
		start = 0
	}
	if start > len(s.Indices) {
		start = len(s.Indices)
	}
	end := start + ESIndicesPageSize
	if end > len(s.Indices) {
		end = len(s.Indices)
	}
	return start, end
}

// HasPrev reports whether a page before the current one exists.
func (s *State) HasPrev() bool { return s.Page > 0 }

// HasNext reports whether a page after the current one exists.
func (s *State) HasNext() bool { return s.Page+1 < s.IndicesPageCount() }

// PrevPage shows the page before the current one.
func (s *State) PrevPage() {
	if s.IndicesLoading || s.Page <= 0 {
		return
	}
	s.Page--
	s.SyncIndexPageRow()
}

// NextPage shows the page after the current one.
func (s *State) NextPage() {
	if s.IndicesLoading || !s.HasNext() {
		return
	}
	s.Page++
	s.SyncIndexPageRow()
}

func ContainsString(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// RunQuery runs the DSL against the selected index.
func (s *State) RunQuery() {
	index := strings.TrimSpace(s.SelectedIndex)
	body := strings.TrimSpace(s.QueryDSL)
	if index == "" {
		s.QueryErr = i18n.T("es.error.selectIndex")
		return
	}
	if body == "" {
		s.QueryErr = i18n.T("es.error.enterDSL")
		return
	}
	hostID := s.HostID
	s.querySeq++
	seq := s.querySeq
	s.QueryRunning = true
	s.QueryErr = ""
	s.QueryResult = nil
	if s.env.Backend() == nil {
		s.QueryRunning = false
		s.QueryErr = i18n.T("es.error.backendUninitialized")
		return
	}
	b := s.env.Backend()
	go func() {
		res, err := b.DB.ExecuteSQL(hostID, index+"/_search\n"+body)
		s.env.Post(func() {
			if hostID != s.HostID || seq != s.querySeq {
				return
			}
			s.QueryRunning = false
			if err != nil {
				s.QueryErr = err.Error()
				return
			}
			s.QueryResult = res
		})
	}()
}

// LoadInfo reloads cluster health.
func (s *State) LoadInfo() {
	hostID := s.HostID
	if hostID == "" {
		return
	}
	s.infoSeq++
	seq := s.infoSeq
	s.InfoLoading = true
	s.InfoErr = ""
	if s.env.Backend() == nil {
		s.InfoLoading = false
		s.InfoErr = i18n.T("es.error.backendUninitialized")
		return
	}
	b := s.env.Backend()
	go func() {
		res, err := b.DB.ExecuteSQL(hostID, "_cluster/health")
		s.env.Post(func() {
			if hostID != s.HostID || seq != s.infoSeq {
				return
			}
			s.InfoLoading = false
			if err != nil {
				s.InfoErr = i18n.Tf("es.error.infoFailed", err.Error())
				return
			}
			s.Info = HealthMetrics(res)
		})
	}()
}

func HealthMetrics(res *dbexec.Result) []ESMetric {
	if res == nil || len(res.Rows) == 0 {
		return nil
	}
	values := map[string]string{}
	for i, name := range res.Columns {
		if i < len(res.Rows[0]) && res.Rows[0][i] != nil {
			values[name] = fmt.Sprint(res.Rows[0][i])
		}
	}
	out := make([]ESMetric, 0, len(esInfoKeys))
	for _, k := range esInfoKeys {
		if v, ok := values[k]; ok {
			out = append(out, ESMetric{Name: k, Value: v})
		}
	}
	return out
}

// RunCommand executes a raw REST command from the terminal.
func (s *State) RunCommand() {
	cmd := strings.TrimSpace(s.Command)
	hostID := s.HostID
	if cmd == "" || hostID == "" || s.CommandRunning {
		return
	}
	s.Command = ""
	s.cmdSeq++
	seq := s.cmdSeq
	s.CommandRunning = true
	s.CommandErr = ""
	s.CommandResult = nil
	if s.env.Backend() == nil {
		s.CommandRunning = false
		s.CommandErr = i18n.T("es.error.backendUninitialized")
		return
	}
	b := s.env.Backend()
	go func() {
		res, err := b.DB.ExecuteSQL(hostID, cmd)
		s.env.Post(func() {
			if hostID != s.HostID || seq != s.cmdSeq {
				return
			}
			s.CommandRunning = false
			if err != nil {
				s.CommandErr = err.Error()
			} else {
				s.CommandResult = res
			}
			s.CommandHistory = append([]string{cmd},
				firstNStrings(s.CommandHistory, 49)...)
		})
	}()
}

// PickHistory puts a past command back in the terminal input.
func (s *State) PickHistory(cmd string) {
	s.Command = cmd
	s.HistoryOpen = false
}

func firstNStrings(s []string, n int) []string {
	if len(s) > n {
		return s[:n]
	}
	return s
}
