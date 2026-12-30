package state

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/egoist/mygo"

	"nextopsx/domain/connector"
	"nextopsx/i18n"
	hoststore "nextopsx/store/hosts"
)

// HostParamField is one driver-specific parameter rendered in the host form.
// Values live in a slice so the input can bind to the element's address.
type HostParamField struct {
	Key         string
	Label       string
	Placeholder string
	Required    bool
	File        bool
	Value       string
}

// TunnelOption is one SSH jump-host choice for an asset.
type TunnelOption struct {
	ID    string
	Label string
}

// ProtocolOption is a choice in the host form's protocol picker.
type ProtocolOption struct {
	Value     string
	Label     string
	Summary   string
	NeedsHost bool
}

// HostForm is the state of the new/edit asset dialog.
type HostForm struct {
	Open             bool
	EditingID        string
	IsFolder         bool
	ParentID         string
	Name             string
	Protocol         string
	Addr             string
	Port             string
	User             string
	AuthType         string
	AuthLabel        string
	Secret           string
	SecretVisible    bool
	AutoApprove      string
	AutoApproveLabel string
	RdpPort          string
	TunnelHostID     string
	TunnelLabel      string
	TunnelOptions    []TunnelOption
	Params           []HostParamField

	OriginalProtocol string
	OriginalAuthType string

	Err     string
	TestMsg string
	TestOK  bool
	Busy    bool

	seq uint64
}

// HostsState holds asset dialogs and the connector catalog.
type HostsState struct {
	Connectors []*connector.Connector
	// Search filters the asset tree by name, address, user or protocol.
	Search string
	// RecentOpen shows the recent-assets popover in the sidebar header.
	RecentOpen bool

	Form HostForm
	Err  string

	RenameOpen bool
	RenameID   string
	RenameName string

	formSeq uint64

	MoveOpen bool
	MoveID   string

	DeleteOpen     bool
	DeleteID       string
	DeleteName     string
	DeleteIsFolder bool
}

// ensureHostConnectors loads the registry once. The registry is static, so
// this also works in tests with no backend.
func (a *State) ensureHostConnectors() {
	if len(a.Hosts.Connectors) == 0 {
		a.Hosts.Connectors = connector.List()
	}
}

// HostProtocolOptions returns ssh/winrm first, then database connectors.
func (a *State) HostProtocolOptions() []ProtocolOption {
	a.ensureHostConnectors()
	var out []ProtocolOption
	add := func(protocol string) {
		for _, c := range a.Hosts.Connectors {
			if strings.EqualFold(c.Protocol, protocol) {
				out = append(out, ProtocolOption{Value: c.Protocol, Label: a.HostProtocolLabel(c.Protocol), Summary: a.HostProtocolSummary(c.Protocol), NeedsHost: c.NeedsHost})
				return
			}
		}
	}
	add("ssh")
	add("winrm")
	for _, c := range a.Hosts.Connectors {
		if strings.EqualFold(c.Protocol, "ssh") || strings.EqualFold(c.Protocol, "winrm") {
			continue
		}
		out = append(out, ProtocolOption{Value: c.Protocol, Label: a.HostProtocolLabel(c.Protocol), Summary: a.HostProtocolSummary(c.Protocol), NeedsHost: c.NeedsHost})
	}
	return out
}

// HostProtocolName returns a protocol's display name.
func (a *State) HostProtocolName(protocol string) string {
	if protocol == "" {
		return "SSH"
	}
	a.ensureHostConnectors()
	for _, c := range a.Hosts.Connectors {
		if strings.EqualFold(c.Protocol, protocol) {
			return c.Name
		}
	}
	return protocol
}

func (a *State) hostConnector(protocol string) *connector.Connector {
	if protocol == "" {
		protocol = "ssh"
	}
	a.ensureHostConnectors()
	for _, c := range a.Hosts.Connectors {
		if strings.EqualFold(c.Protocol, protocol) {
			return c
		}
	}
	return nil
}

// HostProtocolLabel returns the picker label: Linux/Windows for the command
// drivers, or the connector's display name.
func (a *State) HostProtocolLabel(protocol string) string {
	switch strings.ToLower(protocol) {
	case "", "ssh":
		return i18n.T("hosts.protocol.ssh.name")
	case "winrm":
		return i18n.T("hosts.protocol.winrm.name")
	}
	return a.HostProtocolName(protocol)
}

// hostProtocolSummaryKeys maps a protocol to its picker description.
var hostProtocolSummaryKeys = map[string]string{
	"ssh":           "hosts.protocol.ssh.summary",
	"winrm":         "hosts.protocol.winrm.summary",
	"mysql":         "hosts.protocol.mysql.summary",
	"postgres":      "hosts.protocol.postgres.summary",
	"sqlite":        "hosts.protocol.sqlite.summary",
	"redis":         "hosts.protocol.redis.summary",
	"elasticsearch": "hosts.protocol.elasticsearch.summary",
	"clickhouse":    "hosts.protocol.clickhouse.summary",
	"sqlserver":     "hosts.protocol.sqlserver.summary",
}

// HostProtocolSummary returns the picker description for a protocol.
func (a *State) HostProtocolSummary(protocol string) string {
	if key, ok := hostProtocolSummaryKeys[strings.ToLower(protocol)]; ok {
		return i18n.T(key)
	}
	return ""
}

// defaultUser is the initial account for a protocol.
func defaultUser(protocol string) string {
	switch strings.ToLower(protocol) {
	case "winrm":
		return "Administrator"
	case "postgres":
		return "postgres"
	case "clickhouse":
		return "default"
	case "sqlserver":
		return "sa"
	case "redis", "elasticsearch", "sqlite":
		return ""
	default:
		return "root"
	}
}

// HostFormNeedsHost reports whether the selected protocol uses host/port/user.
func (a *State) HostFormNeedsHost() bool {
	c := a.hostConnector(a.Hosts.Form.Protocol)
	if c == nil {
		return true
	}
	return c.NeedsHost
}

// HostFormIsSSH reports whether the form edits an SSH asset.
func (a *State) HostFormIsSSH() bool {
	p := a.Hosts.Form.Protocol
	return p == "" || strings.EqualFold(p, "ssh")
}

// HostFormIsWinRM reports whether the form edits a WinRM asset.
func (a *State) HostFormIsWinRM() bool {
	return strings.EqualFold(a.Hosts.Form.Protocol, "winrm")
}

// IsSSHProtocol reports whether an asset protocol supports the interactive
// SSH terminal (an empty protocol means SSH, for legacy assets).
func (a *State) IsSSHProtocol(protocol string) bool {
	return protocol == "" || strings.EqualFold(protocol, "ssh")
}

// HostFormParentLabel names the folder a new asset goes into.
func (a *State) HostFormParentLabel() string {
	if a.Hosts.Form.ParentID == "" {
		return i18n.T("hosts.root")
	}
	if a.Selected != nil && a.Selected.ID == a.Hosts.Form.ParentID {
		return a.Selected.Name
	}
	if n := findTreeNode(a.Roots, a.Hosts.Form.ParentID); n != nil {
		return n.Name
	}
	return i18n.T("hosts.root")
}

// nextHostFormSeq returns a monotonically increasing id for one opening of
// the host form. It lives on HostsState so replacing HostForm cannot reset
// it and let a stale callback match a newly opened form.
func (a *State) nextHostFormSeq() uint64 {
	a.Hosts.formSeq++
	return a.Hosts.formSeq
}

// OpenNewHostForm opens the form for a new asset in the selected folder.
func (a *State) OpenNewHostForm() {
	// 菜单等入口可能在设置页触发；表单由资产视图渲染，先切回去。
	a.View = ViewAssets
	a.Hosts.RenameOpen = false
	a.Hosts.MoveOpen = false
	a.Hosts.DeleteOpen = false
	a.Hosts.Err = ""
	a.Hosts.Form = HostForm{
		Open:     true,
		AuthType: "password", AuthLabel: i18n.T("hosts.auth.password"),
		AutoApprove: "inherit", AutoApproveLabel: i18n.T("hosts.auto.inherit"), RdpPort: "3389",
		ParentID: a.selectedParentID(),
	}
	a.refreshHostFormTunnelOptions()
	a.Hosts.Form.seq = a.nextHostFormSeq()
}

// OpenNewFolderForm opens the form for a folder in the selected folder.
func (a *State) OpenNewFolderForm() {
	a.View = ViewAssets
	a.Hosts.RenameOpen = false
	a.Hosts.MoveOpen = false
	a.Hosts.DeleteOpen = false
	a.Hosts.Err = ""
	a.Hosts.Form = HostForm{
		Open: true, IsFolder: true,
		AutoApprove: "inherit", AutoApproveLabel: i18n.T("hosts.auto.inherit"),
		ParentID: a.selectedParentID(),
	}
	a.refreshHostFormTunnelOptions()
	a.Hosts.Form.seq = a.nextHostFormSeq()
}

// OpenEditHostForm opens the form for the selected host.
func (a *State) OpenEditHostForm() {
	n := a.Selected
	if n == nil || n.NodeType != "host" {
		return
	}
	proto := n.Protocol
	if proto == "" {
		proto = "ssh"
	}
	auth := n.AuthType
	if auth == "" {
		auth = "password"
	}
	port := n.Port
	if port == 0 {
		port = defaultPort(proto)
	}
	a.Hosts.RenameOpen = false
	a.Hosts.MoveOpen = false
	a.Hosts.DeleteOpen = false
	a.Hosts.Err = ""
	a.Hosts.Form = HostForm{
		Open: true, EditingID: n.ID, ParentID: n.ParentID,
		Name: n.Name, Protocol: proto, Addr: n.Addr,
		Port: strconv.Itoa(port), User: n.User, AuthType: auth,
		AuthLabel:        authDisplay(auth),
		AutoApprove:      canonicalAutoApprove(n.AutoApprove),
		AutoApproveLabel: autoApproveDisplay(n.AutoApprove),
		RdpPort:          strconv.Itoa(rdpPortOrDefault(n.RdpPort)),
		Params:           hostParamFields(a.hostConnector(proto), n.Params),
		OriginalProtocol: proto, OriginalAuthType: auth,
	}
	if id, ok := n.Params["tunnelHostID"].(string); ok {
		a.Hosts.Form.TunnelHostID = strings.TrimSpace(id)
	}
	a.refreshHostFormTunnelOptions()
	a.Hosts.Form.seq = a.nextHostFormSeq()
}

// CloseHostForm discards the form.
func (a *State) CloseHostForm() {
	a.Hosts.Form.Open = false
	a.Hosts.Form.Err = ""
	a.Hosts.Form.TestMsg = ""
	a.Hosts.Form.Busy = false
	a.Hosts.Form.seq = a.nextHostFormSeq()
}

// SelectHostProtocol applies a protocol chosen in the picker: it rebuilds
// driver parameters, default port and user, and clears stale test state.
func (a *State) SelectHostProtocol(protocol string) {
	f := &a.Hosts.Form
	if f.IsFolder {
		return
	}
	oldProtocol := f.Protocol
	oldDefaultUser := defaultUser(oldProtocol)
	old := map[string]string{}
	for _, p := range f.Params {
		old[p.Key] = p.Value
	}
	f.Protocol = protocol
	f.Params = hostParamFields(a.hostConnector(protocol), nil)
	for i := range f.Params {
		if v, ok := old[f.Params[i].Key]; ok {
			f.Params[i].Value = v
		}
	}
	if !a.HostFormIsSSH() {
		f.AuthType = "password"
		f.AuthLabel = i18n.T("hosts.auth.password")
	}
	if a.HostFormNeedsHost() {
		f.Port = strconv.Itoa(defaultPort(protocol))
	} else {
		f.Port = ""
	}
	if oldProtocol == "" || f.User == "" || f.User == oldDefaultUser {
		f.User = defaultUser(protocol)
	}
	if a.HostFormIsWinRM() && f.RdpPort == "" {
		f.RdpPort = "3389"
	}
	a.refreshHostFormTunnelOptions()
	f.Err = ""
	f.TestMsg = ""
	f.TestOK = false
	f.SecretVisible = false
	// A connection test may be in flight; its result belongs to the old
	// protocol, so invalidate it.
	f.seq = a.nextHostFormSeq()
	f.Busy = false
}

// ClearHostProtocol closes the form drawer and returns to the protocol picker.
func (a *State) ClearHostProtocol() {
	f := &a.Hosts.Form
	if f.IsFolder {
		return
	}
	f.Protocol = ""
	f.Err = ""
	f.TestMsg = ""
	f.TestOK = false
	f.SecretVisible = false
	f.seq = a.nextHostFormSeq()
	f.Busy = false
}

func (a *State) selectedParentID() string {
	n := a.Selected
	if n == nil {
		return ""
	}
	if n.NodeType == "folder" {
		return n.ID
	}
	return n.ParentID
}

func defaultPort(protocol string) int {
	switch strings.ToLower(protocol) {
	case "winrm":
		return 5985
	case "mysql":
		return 3306
	case "postgres":
		return 5432
	case "redis":
		return 6379
	case "elasticsearch":
		return 9200
	case "clickhouse":
		return 9000
	case "sqlserver":
		return 1433
	default:
		return 22
	}
}

func rdpPortOrDefault(v int) int {
	if v == 0 {
		return 3389
	}
	return v
}

// SyncHostAuth maps the Chinese auth picker label to its canonical value.
func (a *State) SyncHostAuth() {
	a.Hosts.Form.AuthType = canonicalAuth(a.Hosts.Form.AuthLabel)
	// A private key is shown in a text area, which has no eye toggle, so
	// the credential starts hidden again when switching back.
	if a.Hosts.Form.AuthType == "privatekey" {
		a.Hosts.Form.SecretVisible = false
	}
}

// SyncHostAutoApprove maps the auto-approve picker label to its canonical
// inherit/on/off value.
func (a *State) SyncHostAutoApprove() {
	a.Hosts.Form.AutoApprove = canonicalAutoApprove(a.Hosts.Form.AutoApproveLabel)
}

func authDisplay(auth string) string {
	if strings.EqualFold(auth, "privatekey") {
		return i18n.T("hosts.auth.privateKey")
	}
	return i18n.T("hosts.auth.password")
}

// canonicalAuth maps picker labels from either language, plus stored values,
// to the canonical auth type.
func canonicalAuth(v string) string {
	switch v {
	case "privatekey", "私钥", "Private key":
		return "privatekey"
	default:
		return "password"
	}
}

func canonicalAutoApprove(v string) string {
	switch v {
	case "on", "自动放行", "Auto-approve":
		return "on"
	case "off", "人工审批", "Manual approval":
		return "off"
	default:
		return "inherit"
	}
}

// AuthDisplay returns the display label for an auth type.
func (a *State) AuthDisplay(auth string) string { return authDisplay(auth) }

// AutoApproveDisplay returns the display label for an auto-approve value.
func (a *State) AutoApproveDisplay(v string) string { return autoApproveDisplay(v) }

func autoApproveDisplay(v string) string {
	switch canonicalAutoApprove(v) {
	case "on":
		return i18n.T("hosts.auto.allow")
	case "off":
		return i18n.T("hosts.auto.manual")
	default:
		return i18n.T("hosts.auto.inherit")
	}
}

// HostFormCanTunnel reports whether the form's protocol can connect through
// an SSH jump host (network DB-like assets, not SSH/WinRM or local SQLite).
func (a *State) HostFormCanTunnel() bool {
	f := &a.Hosts.Form
	if f.IsFolder || !a.HostFormNeedsHost() {
		return false
	}
	return !a.HostFormIsSSH() && !a.HostFormIsWinRM()
}

// TunnelHostOptions lists SSH assets usable as the form's jump host, excluding
// the asset being edited.
func (a *State) TunnelHostOptions() []TunnelOption {
	var out []TunnelOption
	var walk func(nodes []hoststore.TreeNode)
	walk = func(nodes []hoststore.TreeNode) {
		for i := range nodes {
			n := &nodes[i]
			if n.NodeType == "folder" {
				walk(n.Children)
				continue
			}
			if n.ID == a.Hosts.Form.EditingID || !a.IsSSHProtocol(n.Protocol) {
				continue
			}
			label := n.Name
			if n.Addr != "" {
				label += " (" + n.Addr + ")"
			}
			out = append(out, TunnelOption{ID: n.ID, Label: label})
		}
	}
	walk(a.Roots)
	sort.Slice(out, func(i, j int) bool { return out[i].Label < out[j].Label })
	return out
}

// HostFormTunnelLabels returns the picker choices: "not used" plus SSH assets.
func (a *State) HostFormTunnelLabels() []string {
	f := &a.Hosts.Form
	out := make([]string, 0, len(f.TunnelOptions)+1)
	out = append(out, i18n.T("hosts.tunnel.none"))
	for _, o := range f.TunnelOptions {
		out = append(out, o.Label)
	}
	return out
}

// refreshHostFormTunnelOptions rebuilds the jump-host choices and maps the
// selected ID to its display label.
func (a *State) refreshHostFormTunnelOptions() {
	f := &a.Hosts.Form
	if !a.HostFormCanTunnel() {
		f.TunnelHostID = ""
		f.TunnelLabel = i18n.T("hosts.tunnel.none")
		f.TunnelOptions = nil
		return
	}
	f.TunnelOptions = a.TunnelHostOptions()
	if f.TunnelHostID == "" {
		f.TunnelLabel = i18n.T("hosts.tunnel.none")
		return
	}
	for _, o := range f.TunnelOptions {
		if o.ID == f.TunnelHostID {
			f.TunnelLabel = o.Label
			return
		}
	}
	f.TunnelLabel = i18n.T("hosts.tunnel.missing")
}

// SyncHostTunnel maps the picker's display label back to the asset ID.
func (a *State) SyncHostTunnel() {
	f := &a.Hosts.Form
	if f.TunnelLabel == i18n.T("hosts.tunnel.none") {
		f.TunnelHostID = ""
		return
	}
	for _, o := range f.TunnelOptions {
		if o.Label == f.TunnelLabel {
			f.TunnelHostID = o.ID
			return
		}
	}
	f.TunnelHostID = ""
}

// syncHostFormLabels refreshes the picker labels after a language change.
// The canonical AuthType/AutoApprove values are authoritative, so a label
// selected in the previous language is replaced without losing the choice.
func (a *State) syncHostFormLabels() {
	if !a.Hosts.Form.Open {
		return
	}
	a.Hosts.Form.AuthLabel = authDisplay(a.Hosts.Form.AuthType)
	a.Hosts.Form.AutoApproveLabel = autoApproveDisplay(a.Hosts.Form.AutoApprove)
	a.refreshHostFormTunnelOptions()
}

func hostParamFields(c *connector.Connector, existing map[string]any) []HostParamField {
	if c == nil {
		return nil
	}
	out := make([]HostParamField, 0, len(c.Params))
	for _, p := range c.Params {
		f := HostParamField{
			Key: p.Key, Label: p.Label, Placeholder: p.Placeholder,
			Required: p.Required, File: p.Type == connector.ParamFile,
		}
		if v, ok := existing[p.Key]; ok && v != nil {
			f.Value = fmt.Sprint(v)
		} else if p.Default != nil {
			f.Value = fmt.Sprint(p.Default)
		}
		if f.Label == "" {
			f.Label = p.Key
		}
		out = append(out, f)
	}
	return out
}

// hostInputFromForm validates the form and builds the store input.
func (a *State) hostInputFromForm() (hoststore.HostInput, error) {
	f := &a.Hosts.Form
	name := strings.TrimSpace(f.Name)
	if name == "" {
		return hoststore.HostInput{}, errors.New(i18n.T("hosts.err.nameRequired"))
	}
	autoApprove := canonicalAutoApprove(f.AutoApprove)
	if f.AutoApproveLabel != "" {
		autoApprove = canonicalAutoApprove(f.AutoApproveLabel)
	}
	in := hoststore.HostInput{
		Name: name, ParentID: f.ParentID, Protocol: f.Protocol,
		AutoApprove: autoApprove,
	}
	if f.IsFolder {
		return in, nil
	}
	if strings.TrimSpace(in.Protocol) == "" {
		return in, errors.New(i18n.T("hosts.err.protocolRequired"))
	}
	needsHost := a.HostFormNeedsHost()
	if needsHost {
		in.Addr = strings.TrimSpace(f.Addr)
		if in.Addr == "" {
			return in, errors.New(i18n.T("hosts.err.addrRequired"))
		}
		port, err := strconv.Atoi(strings.TrimSpace(f.Port))
		if err != nil || port < 1 || port > 65535 {
			return in, errors.New(i18n.T("hosts.err.portRange"))
		}
		in.Port = port
		in.User = strings.TrimSpace(f.User)
		if in.User == "" {
			return in, errors.New(i18n.T("hosts.err.userRequired"))
		}
		auth := canonicalAuth(f.AuthType)
		if f.AuthLabel != "" {
			auth = canonicalAuth(f.AuthLabel)
		}
		if !a.HostFormIsSSH() {
			auth = "password"
		}
		if auth != "password" && auth != "privatekey" {
			return in, errors.New(i18n.T("hosts.err.authRequired"))
		}
		if f.EditingID == "" && strings.TrimSpace(f.Secret) == "" {
			return in, errors.New(i18n.T("hosts.err.secretRequired"))
		}
		if f.EditingID != "" && strings.TrimSpace(f.Secret) == "" {
			if f.OriginalProtocol != "" && in.Protocol != f.OriginalProtocol {
				return in, errors.New(i18n.T("hosts.err.secretAfterProtocol"))
			}
			if f.OriginalAuthType != "" && auth != f.OriginalAuthType {
				return in, errors.New(i18n.T("hosts.err.secretAfterAuth"))
			}
		}
		in.AuthType = auth
		in.Secret = f.Secret
		rdp, _ := strconv.Atoi(strings.TrimSpace(f.RdpPort))
		in.RdpPort = rdpPortOrDefault(rdp)
	}
	params := map[string]any{}
	for _, p := range f.Params {
		v := strings.TrimSpace(p.Value)
		if p.Required && v == "" {
			return in, errors.New(i18n.Tf("hosts.err.paramRequired", p.Label))
		}
		if v != "" {
			params[p.Key] = v
		}
	}
	if f.EditingID != "" {
		if n := findTreeNode(a.Roots, f.EditingID); n != nil {
			if fp, ok := n.Params["hostKeyFingerprint"]; ok && fp != nil {
				params["hostKeyFingerprint"] = fp
			}
		}
	}
	if a.HostFormCanTunnel() {
		if id := strings.TrimSpace(f.TunnelHostID); id != "" {
			n := findTreeNode(a.Roots, id)
			if n == nil || n.NodeType != "host" || !a.IsSSHProtocol(n.Protocol) {
				return in, errors.New(i18n.T("hosts.err.tunnelInvalid"))
			}
			params["tunnelHostID"] = id
		}
	}
	in.Params = params
	return in, nil
}

// SaveHostForm validates and persists the form (asset or folder).
func (a *State) SaveHostForm() {
	f := &a.Hosts.Form
	if f.Busy {
		return
	}
	in, err := a.hostInputFromForm()
	if err != nil {
		f.Err = err.Error()
		return
	}
	f.Err = ""
	f.Busy = true
	f.TestMsg = ""
	seq := f.seq
	if a.Backend == nil {
		f.Busy = false
		f.Open = false
		return
	}
	b := a.Backend
	editingID, isFolder := f.EditingID, f.IsFolder
	go func() {
		var createdID string
		var err error
		switch {
		case isFolder:
			createdID, err = b.Hosts.CreateFolder(in.Name, in.ParentID)
		case editingID == "":
			createdID, err = b.Hosts.CreateHost(in)
		default:
			err = b.Hosts.UpdateHost(editingID, in)
		}
		a.Post(func() {
			f := &a.Hosts.Form
			current := seq == f.seq
			if current {
				f.Busy = false
				f.Err = ""
				if err != nil {
					f.Err = i18n.Tf("hosts.err.saveFailed", err.Error())
				}
			}
			if err != nil {
				return
			}
			if current {
				f.Open = false
			}
			if editingID != "" && a.DB.HostID == editingID {
				if a.IsSQLProtocol(in.Protocol) {
					a.DB.HostName = in.Name
					a.DB.Protocol = in.Protocol
					a.RefreshDBSchema()
				}
			}
			target := createdID
			if target == "" {
				target = editingID
			}
			a.refreshHosts(target)
		})
	}()
}

// TestHostConnection runs the backend's connection check for the form.
func (a *State) TestHostConnection() {
	f := &a.Hosts.Form
	if f.Busy || f.IsFolder {
		return
	}
	in, err := a.hostInputFromForm()
	if err != nil {
		f.Err = err.Error()
		return
	}
	if a.HostFormNeedsHost() && strings.TrimSpace(in.Secret) == "" && f.EditingID != "" {
		f.TestMsg = i18n.T("hosts.test.needSecret")
		f.TestOK = false
		return
	}
	if a.Backend == nil {
		f.TestMsg = i18n.T("hosts.test.noBackend")
		f.TestOK = false
		return
	}
	seq := f.seq
	f.Err = ""
	f.Busy = true
	f.TestMsg = i18n.T("hosts.test.testing")
	b := a.Backend
	go func() {
		ok, err := b.Hosts.TestConnection(in)
		a.Post(func() {
			f := &a.Hosts.Form
			if seq != f.seq {
				return
			}
			f.Busy = false
			if err != nil {
				f.TestMsg = i18n.Tf("hosts.test.failedWith", err.Error())
				f.TestOK = false
				return
			}
			if ok {
				f.TestMsg = i18n.T("hosts.test.ok")
				f.TestOK = true
			} else {
				f.TestMsg = i18n.T("hosts.test.failed")
				f.TestOK = false
			}
		})
	}()
}

// PickHostParamFile opens the native file dialog for a file parameter.
func (a *State) PickHostParamFile(index int) {
	if index < 0 || index >= len(a.Hosts.Form.Params) {
		return
	}
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:       i18n.T("hosts.fileDialog.title"),
			ButtonLabel: i18n.T("hosts.fileDialog.button"),
			Filters: []mygo.FileFilter{
				{Name: i18n.T("hosts.fileDialog.sqlite"), Extensions: []string{"db", "sqlite", "sqlite3"}},
			},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		a.Post(func() {
			if index < len(a.Hosts.Form.Params) {
				a.Hosts.Form.Params[index].Value = paths[0]
			}
		})
	}()
}

// RefreshHosts reloads the tree, keeping the current selection when it
// still exists.
func (a *State) RefreshHosts() {
	a.refreshHosts("")
}

// refreshHosts reloads the tree and re-points the selection at selectID.
func (a *State) refreshHosts(selectID string) {
	if a.Backend == nil {
		return
	}
	b := a.Backend
	go func() {
		roots, err := b.Hosts.ListHosts()
		a.Post(func() {
			if err != nil {
				a.Hosts.Err = i18n.Tf("hosts.err.refreshFailed", err.Error())
				return
			}
			a.Roots = roots
			a.Hosts.Err = ""
			a.mergeOpen(roots)
			if selectID != "" {
				if n := findTreeNode(roots, selectID); n != nil {
					a.Select(n)
				}
				return
			}
			if a.Selected == nil {
				return
			}
			if n := findTreeNode(roots, a.Selected.ID); n != nil {
				a.Select(n)
			} else {
				a.lastAssetID = ""
				a.Select(nil)
			}
		})
	}()
}

// mergeOpen keeps existing open/closed folder state and opens new folders.
func (a *State) mergeOpen(nodes []hoststore.TreeNode) {
	if a.Open == nil {
		a.Open = map[string]*bool{}
	}
	for i := range nodes {
		n := &nodes[i]
		if n.NodeType == "folder" {
			if _, ok := a.Open[n.ID]; !ok {
				open := true
				a.Open[n.ID] = &open
			}
		}
		a.mergeOpen(n.Children)
	}
}

// treeContains reports whether target is id or below it in the tree.
func treeContains(nodes []hoststore.TreeNode, id, target string) bool {
	n := findTreeNode(nodes, id)
	return n != nil && subtreeContains(*n, target)
}

func subtreeContains(n hoststore.TreeNode, target string) bool {
	if n.ID == target {
		return true
	}
	for _, c := range n.Children {
		if subtreeContains(c, target) {
			return true
		}
	}
	return false
}

func findTreeNode(nodes []hoststore.TreeNode, id string) *hoststore.TreeNode {
	for i := range nodes {
		if nodes[i].ID == id {
			return &nodes[i]
		}
		if n := findTreeNode(nodes[i].Children, id); n != nil {
			return n
		}
	}
	return nil
}

// OpenDeleteDialog asks for confirmation before deleting the selection.
func (a *State) OpenDeleteDialog() {
	n := a.Selected
	if n == nil {
		return
	}
	a.Hosts.DeleteOpen = true
	a.Hosts.DeleteID = n.ID
	a.Hosts.DeleteName = n.Name
	a.Hosts.DeleteIsFolder = n.NodeType == "folder"
}

// ConfirmDeleteNode deletes the node chosen in the confirmation dialog.
func (a *State) ConfirmDeleteNode() {
	id := a.Hosts.DeleteID
	if id == "" || a.Backend == nil {
		return
	}
	b := a.Backend
	go func() {
		err := b.Hosts.DeleteNode(id)
		a.Post(func() {
			if err != nil {
				a.Hosts.Err = i18n.Tf("hosts.err.deleteFailed", err.Error())
				return
			}
			a.CloseSessionsUnder(id)
			a.Hosts.Err = ""
			a.Hosts.DeleteID = ""
			a.Hosts.DeleteName = ""
			if a.Selected != nil && a.Selected.ID == id {
				a.Select(nil)
			}
			a.refreshHosts("")
		})
	}()
}

// OpenRenameDialog asks for a new name for the selection.
func (a *State) OpenRenameDialog() {
	n := a.Selected
	if n == nil {
		return
	}
	a.Hosts.Err = ""
	a.Hosts.RenameOpen = true
	a.Hosts.RenameID = n.ID
	a.Hosts.RenameName = n.Name
}

// SaveRename applies the rename dialog.
func (a *State) SaveRename() {
	id := a.Hosts.RenameID
	name := strings.TrimSpace(a.Hosts.RenameName)
	if id == "" {
		return
	}
	if name == "" {
		a.Hosts.Err = i18n.T("hosts.err.nameRequired")
		return
	}
	if a.Backend == nil {
		return
	}
	b := a.Backend
	a.Hosts.RenameOpen = false
	go func() {
		err := b.Hosts.RenameNode(id, name)
		a.Post(func() {
			if err != nil {
				a.Hosts.Err = i18n.Tf("hosts.err.renameFailed", err.Error())
				return
			}
			a.Hosts.Err = ""
			a.refreshHosts(id)
		})
	}()
}

// OpenMoveDialog lists folders the selection can move into.
func (a *State) OpenMoveDialog() {
	n := a.Selected
	if n == nil {
		return
	}
	a.Hosts.Err = ""
	a.Hosts.MoveOpen = true
	a.Hosts.MoveID = n.ID
}

// MoveTargets returns candidate folders, excluding the moved node and its
// descendants (which would create a cycle).
func (a *State) MoveTargets() []hoststore.TreeNode {
	id := a.Hosts.MoveID
	var out []hoststore.TreeNode
	var walk func(nodes []hoststore.TreeNode, underMoved bool)
	walk = func(nodes []hoststore.TreeNode, underMoved bool) {
		for i := range nodes {
			n := nodes[i]
			if underMoved || n.ID == id {
				walk(n.Children, true)
				continue
			}
			if n.NodeType == "folder" {
				out = append(out, n)
			}
			walk(n.Children, false)
		}
	}
	walk(a.Roots, false)
	return out
}

// MoveNodeTo moves the selection under parentID ("" for the root).
func (a *State) MoveNodeTo(parentID string) {
	id := a.Hosts.MoveID
	if id == "" || a.Backend == nil {
		return
	}
	b := a.Backend
	a.Hosts.MoveOpen = false
	go func() {
		err := b.Hosts.MoveNode(id, parentID)
		a.Post(func() {
			if err != nil {
				a.Hosts.Err = i18n.Tf("hosts.err.moveFailed", err.Error())
				return
			}
			a.Hosts.Err = ""
			a.refreshHosts(id)
		})
	}()
}
