package core

import (
	"fmt"
	"strings"

	"nextopsx/domain/dbexec"
	"nextopsx/service/backend"
	hoststore "nextopsx/store/hosts"
	"nextopsx/ui/state/es"
)

// ESIndicesPageSize is how many indices one page of the index list shows.
const ESIndicesPageSize = es.ESIndicesPageSize

// ESDefaultDSL is the initial query body in the ES query tab.
const ESDefaultDSL = es.ESDefaultDSL

// ESMetric is one cluster health metric.
type ESMetric = es.ESMetric

// ESState is the Elasticsearch workbench state.
type ESState = es.State

type esEnv struct{ a *State }

func (e esEnv) Backend() *backend.Backend     { return e.a.Backend }
func (e esEnv) Post(fn func())                { e.a.Post(fn) }
func (e esEnv) Selected() *hoststore.TreeNode { return e.a.Selected }

func (a *State) bindES() { a.ES.Bind(esEnv{a}) }

// IsESProtocol reports whether a protocol is Elasticsearch.
func (a *State) IsESProtocol(protocol string) bool {
	return strings.EqualFold(protocol, "elasticsearch")
}

func esLabel(n *hoststore.TreeNode) string {
	return fmt.Sprintf("%s · %s:%d", n.Name, n.Addr, n.Port)
}

// AttachES initializes the Elasticsearch workbench.
func (a *State) AttachES(n *hoststore.TreeNode) {
	if n == nil || n.NodeType != "host" || !a.IsESProtocol(n.Protocol) {
		return
	}
	def := ""
	if v, ok := n.Params["index"]; ok {
		def = strings.TrimSpace(fmt.Sprint(v))
	}
	if a.ES.HostID == n.ID {
		a.syncESAsset(n, def)
		return
	}
	a.saveESActive()
	if st, ok := a.esStates[n.ID]; ok {
		a.ES = st
		a.syncESAsset(n, def)
		a.resumeESState()
		return
	}
	a.ES = ESState{
		HostID: n.ID, Label: esLabel(n),
		QueryDSL: ESDefaultDSL, SelectedIndex: def, DefaultIndex: def,
		IndexRow: -1, IndexPageRow: -1,
	}
	a.ESRefreshIndices()
}

// syncESAsset follows the tree's current name and default index.
func (a *State) syncESAsset(n *hoststore.TreeNode, def string) {
	a.ES.Label = esLabel(n)
	if def == a.ES.DefaultIndex {
		return
	}
	old := a.ES.DefaultIndex
	a.ES.DefaultIndex = def
	if a.ES.SelectedIndex == "" || a.ES.SelectedIndex == old {
		a.ESSelectedIndexChanged(def)
	}
}

// EnsureES refreshes the panel when it is re-entered.
func (a *State) EnsureES() {
	n := a.Selected
	if n == nil || !a.IsESProtocol(n.Protocol) {
		return
	}
	if a.ES.HostID != n.ID {
		a.AttachES(n)
		return
	}
	if !a.ES.IndicesLoading {
		a.ESRefreshIndices()
	}
	if a.ES.MainTab == 1 {
		a.ESLoadInfo()
	}
}

func (a *State) ESRefreshIndices() { a.bindES(); a.ES.RefreshIndices() }
func (a *State) ESSelectIndex(index string) {
	a.bindES()
	a.ES.SelectIndex(index)
}
func (a *State) ESSelectedIndexChanged(index string) {
	a.bindES()
	a.ES.SelectedIndexChanged(index)
}
func (a *State) syncESIndexRow() {
	a.bindES()
	a.ES.SyncIndexRow()
}
func (a *State) ESIndicesPageCount() int         { return a.ES.IndicesPageCount() }
func (a *State) ESIndicesPageBounds() (int, int) { return a.ES.IndicesPageBounds() }
func (a *State) ESHasPrev() bool                 { return a.ES.HasPrev() }
func (a *State) ESHasNext() bool                 { return a.ES.HasNext() }
func (a *State) ESPrevPage()                     { a.ES.PrevPage() }
func (a *State) ESNextPage()                     { a.ES.NextPage() }
func (a *State) ESRunQuery()                     { a.bindES(); a.ES.RunQuery() }
func (a *State) ESLoadInfo()                     { a.bindES(); a.ES.LoadInfo() }
func (a *State) ESRunCommand()                   { a.bindES(); a.ES.RunCommand() }
func (a *State) ESPickHistory(cmd string)        { a.ES.PickHistory(cmd) }

// esIndexNames and esHealthMetrics keep package-local test access.
func esIndexNames(res *dbexec.Result) []string      { return es.IndexNames(res) }
func esHealthMetrics(res *dbexec.Result) []ESMetric { return es.HealthMetrics(res) }
