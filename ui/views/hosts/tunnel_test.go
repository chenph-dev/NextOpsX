package hosts_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	hoststore "nextopsx/store/hosts"
	"nextopsx/ui/shell"
	"nextopsx/ui/state"
)

func TestHostFormShowsTunnelPickerForNetworkAssets(t *testing.T) {
	a := &state.State{Roots: []hoststore.TreeNode{
		{ID: "jump", Name: "jump-host", NodeType: "host", Protocol: "ssh", Addr: "10.0.0.2", Port: 22},
		{ID: "db", Name: "db", NodeType: "host", Protocol: "mysql", Addr: "10.0.0.8", Port: 3306},
	}}
	a.OpenNewHostForm()
	a.SelectHostProtocol("mysql")
	tt := ui.NewTester(shell.Shell(a), 1000, 800)
	if !tt.HasText("SSH 隧道") || !tt.HasText("不使用") {
		t.Fatalf("tunnel picker missing: %q", tt.Texts())
	}
	a.SelectHostProtocol("sqlite")
	tt.Frame()
	if tt.HasText("SSH 隧道") {
		t.Fatalf("sqlite form should hide the tunnel picker: %q", tt.Texts())
	}
}
