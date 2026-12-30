package hosts_test

import (
	"strings"
	"testing"

	"nextopsx/i18n"
	hoststore "nextopsx/store/hosts"
	. "nextopsx/ui/state"
)

func tunnelFormTestState() *State {
	a := &State{Roots: []hoststore.TreeNode{
		{ID: "jump1", Name: "jump-alpha", NodeType: "host", Protocol: "ssh", Addr: "10.0.0.2", Port: 22},
		{ID: "f1", Name: "prod", NodeType: "folder", Children: []hoststore.TreeNode{
			{ID: "jump2", Name: "jump-beta", NodeType: "host", Protocol: "ssh", Addr: "10.0.0.3", Port: 22},
		}},
		{ID: "win", Name: "win", NodeType: "host", Protocol: "winrm", Addr: "10.0.0.4", Port: 5985},
	}}
	return a
}

func TestHostFormTunnelOptionsAndSave(t *testing.T) {
	a := tunnelFormTestState()
	a.OpenNewHostForm()
	a.SelectHostProtocol("mysql")
	if !a.HostFormCanTunnel() {
		t.Fatal("mysql should support a tunnel")
	}
	opts := a.Hosts.Form.TunnelOptions
	if len(opts) != 2 {
		t.Fatalf("tunnel options = %+v, want only the two SSH assets", opts)
	}
	if opts[0].ID != "jump1" || opts[0].Label != "jump-alpha (10.0.0.2)" ||
		opts[1].ID != "jump2" {
		t.Fatalf("tunnel options = %+v", opts)
	}
	f := &a.Hosts.Form
	f.Name = "db"
	f.Addr = "10.0.0.8"
	f.Port = "3306"
	f.User = "root"
	f.Secret = "pw"
	for i := range f.Params {
		if f.Params[i].Key == "database" {
			f.Params[i].Value = "app"
		}
	}
	f.TunnelLabel = opts[1].Label
	a.SyncHostTunnel()
	if f.TunnelHostID != "jump2" {
		t.Fatalf("sync tunnel ID = %q", f.TunnelHostID)
	}
	in, err := a.HostInputFromForm()
	if err != nil {
		t.Fatalf("hostInputFromForm: %v", err)
	}
	if in.Params["tunnelHostID"] != "jump2" || in.Params["database"] != "app" {
		t.Fatalf("params = %+v", in.Params)
	}

	// SQLite and SSH/WinRM assets cannot tunnel.
	for _, proto := range []string{"sqlite", "ssh", "winrm"} {
		a.SelectHostProtocol(proto)
		if a.HostFormCanTunnel() {
			t.Fatalf("%s should not offer a tunnel", proto)
		}
		if a.Hosts.Form.TunnelHostID != "" || len(a.Hosts.Form.TunnelOptions) != 0 {
			t.Fatalf("%s left tunnel state: %+v", proto, a.Hosts.Form)
		}
	}
}

func TestHostFormEditTunnelRemoveAndFingerprint(t *testing.T) {
	a := &State{Roots: []hoststore.TreeNode{
		{ID: "jump1", Name: "jump-alpha", NodeType: "host", Protocol: "ssh", Addr: "10.0.0.2", Port: 22},
		{ID: "db", Name: "db", NodeType: "host", Protocol: "mysql", Addr: "10.0.0.8", Port: 3306,
			User: "root", AuthType: "password", AutoApprove: "inherit",
			Params: map[string]any{"database": "app", "tunnelHostID": "jump1"}},
	}}
	a.Selected = &a.Roots[1]
	a.OpenEditHostForm()
	if a.Hosts.Form.TunnelHostID != "jump1" ||
		a.Hosts.Form.TunnelLabel != "jump-alpha (10.0.0.2)" {
		t.Fatalf("edit tunnel = %q / %q", a.Hosts.Form.TunnelHostID, a.Hosts.Form.TunnelLabel)
	}
	if len(a.Hosts.Form.TunnelOptions) != 1 || a.Hosts.Form.TunnelOptions[0].ID != "jump1" {
		t.Fatalf("options = %+v", a.Hosts.Form.TunnelOptions)
	}
	// Removing the tunnel drops the parameter while keeping schema params.
	a.Hosts.Form.TunnelLabel = i18n.T("hosts.tunnel.none")
	a.SyncHostTunnel()
	in, err := a.HostInputFromForm()
	if err != nil {
		t.Fatalf("hostInputFromForm: %v", err)
	}
	if _, ok := in.Params["tunnelHostID"]; ok {
		t.Fatalf("tunnel not removed: %+v", in.Params)
	}
	if in.Params["database"] != "app" {
		t.Fatalf("database param lost: %+v", in.Params)
	}

	// A deleted jump host is reported instead of silently saved.
	a.Hosts.Form.TunnelHostID = "gone"
	if _, err := a.HostInputFromForm(); err == nil || !strings.Contains(err.Error(), "SSH") {
		t.Fatalf("missing jump host error = %v", err)
	}

	// Editing an SSH asset keeps its TOFU fingerprint.
	a2 := &State{Roots: []hoststore.TreeNode{{
		ID: "h1", Name: "web", NodeType: "host", Protocol: "ssh", Addr: "10.0.0.5", Port: 22,
		User: "root", AuthType: "password", AutoApprove: "inherit",
		Params: map[string]any{"hostKeyFingerprint": "SHA256:abc"},
	}}}
	a2.Selected = &a2.Roots[0]
	a2.OpenEditHostForm()
	in2, err := a2.HostInputFromForm()
	if err != nil {
		t.Fatalf("ssh edit: %v", err)
	}
	if in2.Params["hostKeyFingerprint"] != "SHA256:abc" {
		t.Fatalf("fingerprint lost: %+v", in2.Params)
	}
}
