// Package hosts holds the asset tree, host form and host management state.
package hosts

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/egoist/mygo"

	"nextopsx/domain/connector"
	"nextopsx/i18n"
	"nextopsx/service/backend"
	hoststore "nextopsx/store/hosts"
)

// Env is the host State surface the hosts feature needs.
type Env interface {
	Backend() *backend.Backend
	Post(fn func())
	Selected() *hoststore.TreeNode
	Select(n *hoststore.TreeNode)
	Roots() []hoststore.TreeNode
	SetRoots(nodes []hoststore.TreeNode)
	OpenMap() map[string]*bool
	SetOpenMap(m map[string]*bool)
	EnterAssetsView()
	IsSQLProtocol(protocol string) bool
	CloseSessionsUnder(id string)
	OnHostEdited(id, name, protocol string)
	ClearLastAsset()
}

// Bind sets the host environment for subsequent actions.
func (s *HostsState) Bind(env Env) { s.env = env }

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

	env Env
}

// ensureHostConnectors loads the registry once. The registry is static, so
// this also works in tests with no backend.
func (s *HostsState) ensureConnectors() {
	if len(s.Connectors) == 0 {
		s.Connectors = connector.List()
	}
}

// HostProtocolOptions returns ssh/winrm first, then database connectors.
func (s *HostsState) HostProtocolOptions() []ProtocolOption {
	s.ensureConnectors()
	var out []ProtocolOption
	add := func(protocol string) {
		for _, c := range s.Connectors {
			if strings.EqualFold(c.Protocol, protocol) {
				out = append(out, ProtocolOption{Value: c.Protocol, Label: s.HostProtocolLabel(c.Protocol), Summary: s.HostProtocolSummary(c.Protocol), NeedsHost: c.NeedsHost})
				return
			}
		}
	}
	add("ssh")
	add("winrm")
	for _, c := range s.Connectors {
		if strings.EqualFold(c.Protocol, "ssh") || strings.EqualFold(c.Protocol, "winrm") {
			continue
		}
		out = append(out, ProtocolOption{Value: c.Protocol, Label: s.HostProtocolLabel(c.Protocol), Summary: s.HostProtocolSummary(c.Protocol), NeedsHost: c.NeedsHost})
	}
	return out
}

// HostProtocolName returns a protocol's display name.
func (s *HostsState) HostProtocolName(protocol string) string {
	if protocol == "" {
		return "SSH"
	}
	s.ensureConnectors()
	for _, c := range s.Connectors {
		if strings.EqualFold(c.Protocol, protocol) {
			return c.Name
		}
	}
	return protocol
}

func (s *HostsState) connector(protocol string) *connector.Connector {
	if protocol == "" {
		protocol = "ssh"
	}
	s.ensureConnectors()
	for _, c := range s.Connectors {
		if strings.EqualFold(c.Protocol, protocol) {
			return c
		}
	}
	return nil
}

// HostProtocolLabel returns the picker label: Linux/Windows for the command
// drivers, or the connector's display name.
func (s *HostsState) HostProtocolLabel(protocol string) string {
	switch strings.ToLower(protocol) {
	case "", "ssh":
		return i18n.T("hosts.protocol.ssh.name")
	case "winrm":
		return i18n.T("hosts.protocol.winrm.name")
	}
	return s.HostProtocolName(protocol)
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
func (s *HostsState) HostProtocolSummary(protocol string) string {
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
func (s *HostsState) NeedsHost() bool {
	c := s.connector(s.Form.Protocol)
	if c == nil {
		return true
	}
	return c.NeedsHost
}

// HostFormIsSSH reports whether the form edits an SSH asset.
func (s *HostsState) IsSSH() bool {
	p := s.Form.Protocol
	return p == "" || strings.EqualFold(p, "ssh")
}

// HostFormIsWinRM reports whether the form edits a WinRM asset.
func (s *HostsState) IsWinRM() bool {
	return strings.EqualFold(s.Form.Protocol, "winrm")
}

// IsSSHProtocol reports whether an asset protocol supports the interactive
// SSH terminal (an empty protocol means SSH, for legacy assets).
func (s *HostsState) IsSSHProtocol(protocol string) bool {
	return protocol == "" || strings.EqualFold(protocol, "ssh")
}

// HostFormParentLabel names the folder a new asset goes into.
func (s *HostsState) HostFormParentLabel() string {
	if s.Form.ParentID == "" {
		return i18n.T("hosts.root")
	}
	if s.env.Selected() != nil && s.env.Selected().ID == s.Form.ParentID {
		return s.env.Selected().Name
	}
	if n := FindNode(s.env.Roots(), s.Form.ParentID); n != nil {
		return n.Name
	}
	return i18n.T("hosts.root")
}

// nextHostFormSeq returns a monotonically increasing id for one opening of
// the host form. It lives on HostsState so replacing HostForm cannot reset
// it and let a stale callback match a newly opened form.
func (s *HostsState) nextSeq() uint64 {
	s.formSeq++
	return s.formSeq
}

// OpenNewHostForm opens the form for a new asset in the selected folder.
func (s *HostsState) OpenNewHostForm() {
	// 菜单等入口可能在设置页触发；表单由资产视图渲染，先切回去。
	s.env.EnterAssetsView()
	s.RenameOpen = false
	s.MoveOpen = false
	s.DeleteOpen = false
	s.Err = ""
	s.Form = HostForm{
		Open:     true,
		AuthType: "password", AuthLabel: i18n.T("hosts.auth.password"),
		AutoApprove: "inherit", AutoApproveLabel: i18n.T("hosts.auto.inherit"), RdpPort: "3389",
		ParentID: s.selectedParentID(),
	}
	s.refreshTunnelOptions()
	s.Form.seq = s.nextSeq()
}

// OpenNewFolderForm opens the form for a folder in the selected folder.
func (s *HostsState) OpenNewFolderForm() {
	s.env.EnterAssetsView()
	s.RenameOpen = false
	s.MoveOpen = false
	s.DeleteOpen = false
	s.Err = ""
	s.Form = HostForm{
		Open: true, IsFolder: true,
		AutoApprove: "inherit", AutoApproveLabel: i18n.T("hosts.auto.inherit"),
		ParentID: s.selectedParentID(),
	}
	s.refreshTunnelOptions()
	s.Form.seq = s.nextSeq()
}

// OpenEditHostForm opens the form for the selected host.
func (s *HostsState) OpenEditHostForm() {
	n := s.env.Selected()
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
	s.RenameOpen = false
	s.MoveOpen = false
	s.DeleteOpen = false
	s.Err = ""
	s.Form = HostForm{
		Open: true, EditingID: n.ID, ParentID: n.ParentID,
		Name: n.Name, Protocol: proto, Addr: n.Addr,
		Port: strconv.Itoa(port), User: n.User, AuthType: auth,
		AuthLabel:        authDisplay(auth),
		AutoApprove:      canonicalAutoApprove(n.AutoApprove),
		AutoApproveLabel: autoApproveDisplay(n.AutoApprove),
		RdpPort:          strconv.Itoa(rdpPortOrDefault(n.RdpPort)),
		Params:           hostParamFields(s.connector(proto), n.Params),
		OriginalProtocol: proto, OriginalAuthType: auth,
	}
	if id, ok := n.Params["tunnelHostID"].(string); ok {
		s.Form.TunnelHostID = strings.TrimSpace(id)
	}
	s.refreshTunnelOptions()
	s.Form.seq = s.nextSeq()
}

// CloseHostForm discards the form.
func (s *HostsState) CloseHostForm() {
	s.Form.Open = false
	s.Form.Err = ""
	s.Form.TestMsg = ""
	s.Form.Busy = false
	s.Form.seq = s.nextSeq()
}

// SelectHostProtocol applies a protocol chosen in the picker: it rebuilds
// driver parameters, default port and user, and clears stale test state.
func (s *HostsState) SelectHostProtocol(protocol string) {
	f := &s.Form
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
	f.Params = hostParamFields(s.connector(protocol), nil)
	for i := range f.Params {
		if v, ok := old[f.Params[i].Key]; ok {
			f.Params[i].Value = v
		}
	}
	if !s.IsSSH() {
		f.AuthType = "password"
		f.AuthLabel = i18n.T("hosts.auth.password")
	}
	if s.NeedsHost() {
		f.Port = strconv.Itoa(defaultPort(protocol))
	} else {
		f.Port = ""
	}
	if oldProtocol == "" || f.User == "" || f.User == oldDefaultUser {
		f.User = defaultUser(protocol)
	}
	if s.IsWinRM() && f.RdpPort == "" {
		f.RdpPort = "3389"
	}
	s.refreshTunnelOptions()
	f.Err = ""
	f.TestMsg = ""
	f.TestOK = false
	f.SecretVisible = false
	// A connection test may be in flight; its result belongs to the old
	// protocol, so invalidate it.
	f.seq = s.nextSeq()
	f.Busy = false
}

// ClearHostProtocol closes the form drawer and returns to the protocol picker.
func (s *HostsState) ClearHostProtocol() {
	f := &s.Form
	if f.IsFolder {
		return
	}
	f.Protocol = ""
	f.Err = ""
	f.TestMsg = ""
	f.TestOK = false
	f.SecretVisible = false
	f.seq = s.nextSeq()
	f.Busy = false
}

func (s *HostsState) selectedParentID() string {
	n := s.env.Selected()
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
func (s *HostsState) SyncHostAuth() {
	s.Form.AuthType = canonicalAuth(s.Form.AuthLabel)
	// A private key is shown in a text area, which has no eye toggle, so
	// the credential starts hidden again when switching back.
	if s.Form.AuthType == "privatekey" {
		s.Form.SecretVisible = false
	}
}

// SyncHostAutoApprove maps the auto-approve picker label to its canonical
// inherit/on/off value.
func (s *HostsState) SyncHostAutoApprove() {
	s.Form.AutoApprove = canonicalAutoApprove(s.Form.AutoApproveLabel)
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
func (s *HostsState) AuthDisplay(auth string) string { return authDisplay(auth) }

// AutoApproveDisplay returns the display label for an auto-approve value.
func (s *HostsState) AutoApproveDisplay(v string) string { return autoApproveDisplay(v) }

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
func (s *HostsState) CanTunnel() bool {
	f := &s.Form
	if f.IsFolder || !s.NeedsHost() {
		return false
	}
	return !s.IsSSH() && !s.IsWinRM()
}

// TunnelHostOptions lists SSH assets usable as the form's jump host, excluding
// the asset being edited.
func (s *HostsState) HostFormTunnelOptions() []TunnelOption {
	var out []TunnelOption
	var walk func(nodes []hoststore.TreeNode)
	walk = func(nodes []hoststore.TreeNode) {
		for i := range nodes {
			n := &nodes[i]
			if n.NodeType == "folder" {
				walk(n.Children)
				continue
			}
			if n.ID == s.Form.EditingID || !s.IsSSHProtocol(n.Protocol) {
				continue
			}
			label := n.Name
			if n.Addr != "" {
				label += " (" + n.Addr + ")"
			}
			out = append(out, TunnelOption{ID: n.ID, Label: label})
		}
	}
	walk(s.env.Roots())
	sort.Slice(out, func(i, j int) bool { return out[i].Label < out[j].Label })
	return out
}

// HostFormTunnelLabels returns the picker choices: "not used" plus SSH assets.
func (s *HostsState) HostFormTunnelLabels() []string {
	f := &s.Form
	out := make([]string, 0, len(f.TunnelOptions)+1)
	out = append(out, i18n.T("hosts.tunnel.none"))
	for _, o := range f.TunnelOptions {
		out = append(out, o.Label)
	}
	return out
}

// refreshHostFormTunnelOptions rebuilds the jump-host choices and maps the
// selected ID to its display label.
func (s *HostsState) refreshTunnelOptions() {
	f := &s.Form
	if !s.CanTunnel() {
		f.TunnelHostID = ""
		f.TunnelLabel = i18n.T("hosts.tunnel.none")
		f.TunnelOptions = nil
		return
	}
	f.TunnelOptions = s.HostFormTunnelOptions()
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
func (s *HostsState) SyncHostTunnel() {
	f := &s.Form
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
func (s *HostsState) syncLabels() {
	if !s.Form.Open {
		return
	}
	s.Form.AuthLabel = authDisplay(s.Form.AuthType)
	s.Form.AutoApproveLabel = autoApproveDisplay(s.Form.AutoApprove)
	s.refreshTunnelOptions()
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

// Seq reports the form's monotonic sequence number, used to drop stale async
// responses.
func (f *HostForm) Seq() uint64 { return f.seq }

// HostInputFromForm validates the form and builds the store input.
func (s *HostsState) HostInputFromForm() (hoststore.HostInput, error) {
	f := &s.Form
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
	needsHost := s.NeedsHost()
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
		if !s.IsSSH() {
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
		if n := FindNode(s.env.Roots(), f.EditingID); n != nil {
			if fp, ok := n.Params["hostKeyFingerprint"]; ok && fp != nil {
				params["hostKeyFingerprint"] = fp
			}
		}
	}
	if s.CanTunnel() {
		if id := strings.TrimSpace(f.TunnelHostID); id != "" {
			n := FindNode(s.env.Roots(), id)
			if n == nil || n.NodeType != "host" || !s.IsSSHProtocol(n.Protocol) {
				return in, errors.New(i18n.T("hosts.err.tunnelInvalid"))
			}
			params["tunnelHostID"] = id
		}
	}
	in.Params = params
	return in, nil
}

// SaveHostForm validates and persists the form (asset or folder).
func (s *HostsState) SaveHostForm() {
	f := &s.Form
	if f.Busy {
		return
	}
	in, err := s.HostInputFromForm()
	if err != nil {
		f.Err = err.Error()
		return
	}
	f.Err = ""
	f.Busy = true
	f.TestMsg = ""
	seq := f.seq
	if s.env.Backend() == nil {
		f.Busy = false
		f.Open = false
		return
	}
	b := s.env.Backend()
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
		s.env.Post(func() {
			f := &s.Form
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
			if editingID != "" {
				s.env.OnHostEdited(editingID, in.Name, in.Protocol)
			}
			target := createdID
			if target == "" {
				target = editingID
			}
			s.Refresh(target)
		})
	}()
}

// TestHostConnection runs the backend's connection check for the form.
func (s *HostsState) TestHostConnection() {
	f := &s.Form
	if f.Busy || f.IsFolder {
		return
	}
	in, err := s.HostInputFromForm()
	if err != nil {
		f.Err = err.Error()
		return
	}
	if s.NeedsHost() && strings.TrimSpace(in.Secret) == "" && f.EditingID != "" {
		f.TestMsg = i18n.T("hosts.test.needSecret")
		f.TestOK = false
		return
	}
	if s.env.Backend() == nil {
		f.TestMsg = i18n.T("hosts.test.noBackend")
		f.TestOK = false
		return
	}
	seq := f.seq
	f.Err = ""
	f.Busy = true
	f.TestMsg = i18n.T("hosts.test.testing")
	b := s.env.Backend()
	go func() {
		ok, err := b.Hosts.TestConnection(in)
		s.env.Post(func() {
			f := &s.Form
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
func (s *HostsState) PickHostParamFile(index int) {
	if index < 0 || index >= len(s.Form.Params) {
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
		s.env.Post(func() {
			if index < len(s.Form.Params) {
				s.Form.Params[index].Value = paths[0]
			}
		})
	}()
}

// RefreshHosts reloads the tree, keeping the current selection when it
// still exists.
func (s *HostsState) RefreshAll() {
	s.Refresh("")
}

// refreshHosts reloads the tree and re-points the selection at selectID.
func (s *HostsState) Refresh(selectID string) {
	if s.env.Backend() == nil {
		return
	}
	b := s.env.Backend()
	go func() {
		roots, err := b.Hosts.ListHosts()
		s.env.Post(func() {
			if err != nil {
				s.Err = i18n.Tf("hosts.err.refreshFailed", err.Error())
				return
			}
			s.env.SetRoots(roots)
			s.Err = ""
			s.mergeOpen(roots)
			if selectID != "" {
				if n := FindNode(roots, selectID); n != nil {
					s.env.Select(n)
				}
				return
			}
			if s.env.Selected() == nil {
				return
			}
			if n := FindNode(roots, s.env.Selected().ID); n != nil {
				s.env.Select(n)
			} else {
				s.env.ClearLastAsset()
				s.env.Select(nil)
			}
		})
	}()
}

// mergeOpen keeps existing open/closed folder state and opens new folders.
func (s *HostsState) mergeOpen(nodes []hoststore.TreeNode) {
	open := s.env.OpenMap()
	if open == nil {
		open = map[string]*bool{}
		s.env.SetOpenMap(open)
	}
	for i := range nodes {
		n := &nodes[i]
		if n.NodeType == "folder" {
			if _, ok := open[n.ID]; !ok {
				expanded := true
				open[n.ID] = &expanded
			}
		}
		s.mergeOpen(n.Children)
	}
}

// treeContains reports whether target is id or below it in the tree.
func treeContains(nodes []hoststore.TreeNode, id, target string) bool {
	n := FindNode(nodes, id)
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

// FindNode returns the tree node with id, or nil.
func FindNode(nodes []hoststore.TreeNode, id string) *hoststore.TreeNode {
	for i := range nodes {
		if nodes[i].ID == id {
			return &nodes[i]
		}
		if n := FindNode(nodes[i].Children, id); n != nil {
			return n
		}
	}
	return nil
}

// OpenDeleteDialog asks for confirmation before deleting the selection.
func (s *HostsState) OpenDeleteDialog() {
	n := s.env.Selected()
	if n == nil {
		return
	}
	s.DeleteOpen = true
	s.DeleteID = n.ID
	s.DeleteName = n.Name
	s.DeleteIsFolder = n.NodeType == "folder"
}

// ConfirmDeleteNode deletes the node chosen in the confirmation dialog.
func (s *HostsState) ConfirmDeleteNode() {
	id := s.DeleteID
	if id == "" || s.env.Backend() == nil {
		return
	}
	b := s.env.Backend()
	go func() {
		err := b.Hosts.DeleteNode(id)
		s.env.Post(func() {
			if err != nil {
				s.Err = i18n.Tf("hosts.err.deleteFailed", err.Error())
				return
			}
			s.env.CloseSessionsUnder(id)
			s.Err = ""
			s.DeleteID = ""
			s.DeleteName = ""
			if s.env.Selected() != nil && s.env.Selected().ID == id {
				s.env.Select(nil)
			}
			s.Refresh("")
		})
	}()
}

// OpenRenameDialog asks for a new name for the selection.
func (s *HostsState) OpenRenameDialog() {
	n := s.env.Selected()
	if n == nil {
		return
	}
	s.Err = ""
	s.RenameOpen = true
	s.RenameID = n.ID
	s.RenameName = n.Name
}

// SaveRename applies the rename dialog.
func (s *HostsState) SaveRename() {
	id := s.RenameID
	name := strings.TrimSpace(s.RenameName)
	if id == "" {
		return
	}
	if name == "" {
		s.Err = i18n.T("hosts.err.nameRequired")
		return
	}
	if s.env.Backend() == nil {
		return
	}
	b := s.env.Backend()
	s.RenameOpen = false
	go func() {
		err := b.Hosts.RenameNode(id, name)
		s.env.Post(func() {
			if err != nil {
				s.Err = i18n.Tf("hosts.err.renameFailed", err.Error())
				return
			}
			s.Err = ""
			s.Refresh(id)
		})
	}()
}

// OpenMoveDialog lists folders the selection can move into.
func (s *HostsState) OpenMoveDialog() {
	n := s.env.Selected()
	if n == nil {
		return
	}
	s.Err = ""
	s.MoveOpen = true
	s.MoveID = n.ID
}

// MoveTargets returns candidate folders, excluding the moved node and its
// descendants (which would create a cycle).
func (s *HostsState) MoveTargets() []hoststore.TreeNode {
	id := s.MoveID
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
	walk(s.env.Roots(), false)
	return out
}

// MoveNodeTo moves the selection under parentID ("" for the root).
func (s *HostsState) MoveNodeTo(parentID string) {
	id := s.MoveID
	if id == "" || s.env.Backend() == nil {
		return
	}
	b := s.env.Backend()
	s.MoveOpen = false
	go func() {
		err := b.Hosts.MoveNode(id, parentID)
		s.env.Post(func() {
			if err != nil {
				s.Err = i18n.Tf("hosts.err.moveFailed", err.Error())
				return
			}
			s.Err = ""
			s.Refresh(id)
		})
	}()
}

// EnsureConnectors loads the connector registry once.
func (s *HostsState) EnsureConnectors() { s.ensureConnectors() }

// Connector returns the connector for protocol, if registered.
func (s *HostsState) Connector(protocol string) *connector.Connector { return s.connector(protocol) }

// SyncLabels refreshes display labels after a language change.
func (s *HostsState) SyncLabels() { s.syncLabels() }

// TreeContains reports whether target is id or below it in the tree.
func TreeContains(nodes []hoststore.TreeNode, id, target string) bool {
	return treeContains(nodes, id, target)
}
