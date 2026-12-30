package core

import (
	"nextopsx/domain/dbexec"
	"nextopsx/service/backend"
	hoststore "nextopsx/store/hosts"
	dbpkg "nextopsx/ui/state/db"
)

// DB tab kinds.
const (
	DBTabQuery = dbpkg.DBTabQuery
	DBTabTable = dbpkg.DBTabTable
)

// DBTab is one query editor or table browser tab.
type DBTab = dbpkg.DBTab

// DBState is the database workbench state.
type DBState = dbpkg.State

type dbEnv struct{ a *State }

func (e dbEnv) Backend() *backend.Backend { return e.a.Backend }
func (e dbEnv) Post(fn func())            { e.a.Post(fn) }

func (a *State) bindDB() { a.DB.Bind(dbEnv{a}) }

// DBDatabaseLabel returns the selected asset's database name or file path.
func (a *State) DBDatabaseLabel() string {
	if a.Selected == nil {
		return ""
	}
	if v, ok := a.Selected.Params["database"].(string); ok && v != "" {
		return v
	}
	if v, ok := a.Selected.Params["filePath"].(string); ok && v != "" {
		return v
	}
	return ""
}

// IsDBProtocol reports whether a protocol is a database connector.
func (a *State) IsDBProtocol(protocol string) bool {
	c := a.hostConnector(protocol)
	return c != nil && c.IsDB()
}

// attachDB initializes the workbench for a database asset.
func (a *State) attachDB(n *hoststore.TreeNode) {
	if n == nil || n.NodeType != "host" || !a.IsSQLProtocol(n.Protocol) {
		return
	}
	if a.DB.HostID == n.ID && a.DB.Protocol == n.Protocol {
		// Keep tabs and editor buffers; retry a load that failed without
		// rebuilding the whole workbench.
		a.DB.HostName = n.Name
		if !a.DB.SchemaLoading && (a.DB.Schema == nil || a.DB.SchemaErr != "") {
			a.loadDBSchema(n.ID)
		}
		return
	}
	a.saveDBActive()
	if st, ok := a.dbStates[n.ID]; ok && st.Protocol == n.Protocol {
		a.DB = st
		a.DB.HostName = n.Name
		a.resumeDBState()
		return
	}
	a.DB = DBState{
		HostID: n.ID, HostName: n.Name, Protocol: n.Protocol,
		Split: 190, Open: map[string]*bool{}, SchemaLoading: true,
	}
	a.NewDBQueryTab()
	a.loadDBSchema(n.ID)
}

func (a *State) loadDBSchema(hostID string) {
	a.bindDB()
	a.DB.LoadSchema(hostID)
}

func (a *State) loadDBTablePage(tab *DBTab, page int, recount bool) {
	a.bindDB()
	a.DB.LoadTablePage(tab, page, recount)
}

func (a *State) initDBOpen(schema *dbexec.Schema) {
	a.DB.InitOpen(schema)
}

func (a *State) RefreshDBSchema() {
	a.bindDB()
	a.DB.RefreshSchema()
}

func (a *State) DBTreeOpen(key string) *bool { return a.DB.TreeOpen(key) }

func (a *State) SetDBTreeAll(open bool) { a.DB.SetTreeAll(open) }

func (a *State) NewDBQueryTab() {
	a.bindDB()
	a.DB.NewQueryTab()
}

func (a *State) ActivateDBTab(i int) { a.DB.ActivateTab(i) }

func (a *State) CloseDBTab(key string) {
	a.bindDB()
	a.DB.CloseTab(key)
}

func (a *State) ActiveDBTab() *DBTab { return a.DB.ActiveTab() }

func (a *State) dbTabByKey(key string) *DBTab { return a.DB.TabByKey(key) }

func (a *State) RunActiveDBTab() {
	a.bindDB()
	a.DB.RunActiveTab()
}

func (a *State) ExecuteDBQuery(key string) {
	a.bindDB()
	a.DB.ExecuteQuery(key)
}

func (a *State) OpenDBTable(name string) {
	a.bindDB()
	a.DB.OpenTable(name)
}

func (a *State) DBTablePage(delta int) {
	a.bindDB()
	a.DB.TablePage(delta)
}

func (a *State) RefreshActiveDBTable() {
	a.bindDB()
	a.DB.RefreshActiveTable()
}

// DBTableKey returns the tree key of a table or view node.
func DBTableKey(t dbexec.Table) string { return dbpkg.DBTableKey(t) }

// DBTablePageSQL builds a paged table query for a protocol.
func DBTablePageSQL(protocol, table, orderBy string, limit, offset int) string {
	return dbpkg.DBTablePageSQL(protocol, table, orderBy, limit, offset)
}

// DBQuoteIdent quotes an identifier for a protocol.
func DBQuoteIdent(protocol, name string) string {
	return dbpkg.DBQuoteIdent(protocol, name)
}

func (a *State) DBPreviewQuery(table string) string {
	a.bindDB()
	return a.DB.PreviewQuery(table)
}

func (a *State) ExportDBTable(name string) {
	a.bindDB()
	a.DB.ExportTable(name)
}

func (a *State) ExportDBResult(tab *DBTab) {
	a.bindDB()
	a.DB.ExportResult(tab)
}

func newDBQueryTab(key, title string) *DBTab { return dbpkg.NewQueryTabState(key, title) }
func dbResultCSV(columns []string, rows [][]any) (string, error) {
	return dbpkg.ResultCSV(columns, rows)
}
