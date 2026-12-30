package core

import (
	"strings"

	"nextopsx/domain/connector"
	"nextopsx/service/backend"
	hoststore "nextopsx/store/hosts"
	"nextopsx/ui/state/hosts"
)

// HostParamField is one driver-specific parameter rendered in the host form.
type HostParamField = hosts.HostParamField

// TunnelOption is one SSH jump-host choice for an asset.
type TunnelOption = hosts.TunnelOption

// ProtocolOption is a choice in the host form's protocol picker.
type ProtocolOption = hosts.ProtocolOption

// HostForm is the state of the new/edit asset dialog.
type HostForm = hosts.HostForm

// HostsState holds asset dialogs and the connector catalog.
type HostsState = hosts.HostsState

type hostsEnv struct{ a *State }

func (e hostsEnv) Backend() *backend.Backend           { return e.a.Backend }
func (e hostsEnv) Post(fn func())                      { e.a.Post(fn) }
func (e hostsEnv) Selected() *hoststore.TreeNode       { return e.a.Selected }
func (e hostsEnv) Select(n *hoststore.TreeNode)        { e.a.Select(n) }
func (e hostsEnv) Roots() []hoststore.TreeNode         { return e.a.Roots }
func (e hostsEnv) SetRoots(nodes []hoststore.TreeNode) { e.a.Roots = nodes }
func (e hostsEnv) OpenMap() map[string]*bool           { return e.a.Open }
func (e hostsEnv) SetOpenMap(m map[string]*bool)       { e.a.Open = m }
func (e hostsEnv) EnterAssetsView()                    { e.a.View = ViewAssets }
func (e hostsEnv) IsSQLProtocol(protocol string) bool  { return e.a.IsSQLProtocol(protocol) }
func (e hostsEnv) CloseSessionsUnder(id string)        { e.a.CloseSessionsUnder(id) }
func (e hostsEnv) ClearLastAsset()                     { e.a.lastAssetID = "" }
func (e hostsEnv) OnHostEdited(id, name, protocol string) {
	if e.a.DB.HostID != id || !e.a.IsSQLProtocol(protocol) {
		return
	}
	e.a.DB.HostName = name
	e.a.DB.Protocol = protocol
	e.a.RefreshDBSchema()
}

func (a *State) bindHosts() { a.Hosts.Bind(hostsEnv{a}) }

func (a *State) ensureHostConnectors() { a.bindHosts(); a.Hosts.EnsureConnectors() }

func (a *State) hostConnector(protocol string) *connector.Connector {
	a.bindHosts()
	return a.Hosts.Connector(protocol)
}

// HostProtocolOptions returns ssh/winrm first, then database connectors.
func (a *State) HostProtocolOptions() []ProtocolOption {
	a.bindHosts()
	return a.Hosts.HostProtocolOptions()
}

// HostProtocolName returns a protocol's display name.
func (a *State) HostProtocolName(protocol string) string {
	a.bindHosts()
	return a.Hosts.HostProtocolName(protocol)
}

// HostProtocolLabel returns the picker label.
func (a *State) HostProtocolLabel(protocol string) string {
	a.bindHosts()
	return a.Hosts.HostProtocolLabel(protocol)
}

// HostProtocolSummary returns the picker description.
func (a *State) HostProtocolSummary(protocol string) string {
	a.bindHosts()
	return a.Hosts.HostProtocolSummary(protocol)
}

// HostFormNeedsHost reports whether the selected protocol uses host/port/user.
func (a *State) HostFormNeedsHost() bool {
	a.bindHosts()
	return a.Hosts.NeedsHost()
}

// HostFormIsSSH reports whether the form edits an SSH asset.
func (a *State) HostFormIsSSH() bool {
	a.bindHosts()
	return a.Hosts.IsSSH()
}

// HostFormIsWinRM reports whether the form edits a WinRM asset.
func (a *State) HostFormIsWinRM() bool {
	a.bindHosts()
	return a.Hosts.IsWinRM()
}

// IsSSHProtocol reports whether an asset protocol supports the interactive
// SSH terminal (an empty protocol means SSH, for legacy assets).
func (a *State) IsSSHProtocol(protocol string) bool {
	return protocol == "" || strings.EqualFold(protocol, "ssh")
}

// HostFormParentLabel names the folder a new asset goes into.
func (a *State) HostFormParentLabel() string {
	a.bindHosts()
	return a.Hosts.HostFormParentLabel()
}

func (a *State) OpenNewHostForm()   { a.bindHosts(); a.Hosts.OpenNewHostForm() }
func (a *State) OpenNewFolderForm() { a.bindHosts(); a.Hosts.OpenNewFolderForm() }
func (a *State) OpenEditHostForm()  { a.bindHosts(); a.Hosts.OpenEditHostForm() }
func (a *State) CloseHostForm()     { a.bindHosts(); a.Hosts.CloseHostForm() }
func (a *State) SelectHostProtocol(protocol string) {
	a.bindHosts()
	a.Hosts.SelectHostProtocol(protocol)
}
func (a *State) ClearHostProtocol()                 { a.bindHosts(); a.Hosts.ClearHostProtocol() }
func (a *State) SyncHostAuth()                      { a.bindHosts(); a.Hosts.SyncHostAuth() }
func (a *State) SyncHostAutoApprove()               { a.bindHosts(); a.Hosts.SyncHostAutoApprove() }
func (a *State) AuthDisplay(auth string) string     { return a.Hosts.AuthDisplay(auth) }
func (a *State) AutoApproveDisplay(v string) string { return a.Hosts.AutoApproveDisplay(v) }
func (a *State) HostFormCanTunnel() bool            { a.bindHosts(); return a.Hosts.CanTunnel() }
func (a *State) TunnelHostOptions() []TunnelOption {
	a.bindHosts()
	return a.Hosts.HostFormTunnelOptions()
}
func (a *State) HostFormTunnelLabels() []string {
	a.bindHosts()
	return a.Hosts.HostFormTunnelLabels()
}
func (a *State) SyncHostTunnel() { a.bindHosts(); a.Hosts.SyncHostTunnel() }
func (a *State) HostInputFromForm() (hoststore.HostInput, error) {
	a.bindHosts()
	return a.Hosts.HostInputFromForm()
}
func (a *State) SaveHostForm()       { a.bindHosts(); a.Hosts.SaveHostForm() }
func (a *State) TestHostConnection() { a.bindHosts(); a.Hosts.TestHostConnection() }
func (a *State) PickHostParamFile(index int) {
	a.bindHosts()
	a.Hosts.PickHostParamFile(index)
}
func (a *State) RefreshHosts() { a.bindHosts(); a.Hosts.RefreshAll() }
func (a *State) refreshHosts(selectID string) {
	a.bindHosts()
	a.Hosts.Refresh(selectID)
}
func (a *State) OpenDeleteDialog()  { a.bindHosts(); a.Hosts.OpenDeleteDialog() }
func (a *State) ConfirmDeleteNode() { a.bindHosts(); a.Hosts.ConfirmDeleteNode() }
func (a *State) OpenRenameDialog()  { a.bindHosts(); a.Hosts.OpenRenameDialog() }
func (a *State) SaveRename()        { a.bindHosts(); a.Hosts.SaveRename() }
func (a *State) OpenMoveDialog()    { a.bindHosts(); a.Hosts.OpenMoveDialog() }
func (a *State) MoveTargets() []hoststore.TreeNode {
	a.bindHosts()
	return a.Hosts.MoveTargets()
}
func (a *State) MoveNodeTo(parentID string) {
	a.bindHosts()
	a.Hosts.MoveNodeTo(parentID)
}
func (a *State) syncHostFormLabels() { a.bindHosts(); a.Hosts.SyncLabels() }

func findTreeNode(nodes []hoststore.TreeNode, id string) *hoststore.TreeNode {
	return hosts.FindNode(nodes, id)
}

func treeContains(nodes []hoststore.TreeNode, id, target string) bool {
	return hosts.TreeContains(nodes, id, target)
}
