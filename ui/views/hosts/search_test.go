package hosts_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	hoststore "nextopsx/store/hosts"
	"nextopsx/ui/shell"
	"nextopsx/ui/state"
)

func searchableState() *state.State {
	open := true
	a := &state.State{Open: map[string]*bool{"f1": &open}}
	a.Roots = []hoststore.TreeNode{
		{
			ID: "f1", Name: "prod", NodeType: "folder",
			Children: []hoststore.TreeNode{
				{ID: "h1", Name: "web-01", NodeType: "host", Protocol: "ssh", Addr: "10.0.0.5", User: "ops"},
				{ID: "h2", Name: "db-01", NodeType: "host", Protocol: "mysql", Addr: "10.0.0.6", User: "root"},
			},
		},
		{ID: "h3", Name: "cache", NodeType: "host", Protocol: "redis", Addr: "10.0.0.7"},
	}
	return a
}

func TestHostFilterRendersMatchesAndEmptyHint(t *testing.T) {
	a := searchableState()
	tt := ui.NewTester(shell.Shell(a), 1000, 700)
	if err := tt.Click("搜索资产"); err != nil {
		t.Fatalf("search input missing: %v", err)
	}
	tt.Type("web")
	tt.Frame()
	if !tt.HasText("web-01") || !tt.HasText("prod") {
		t.Fatalf("match missing: %q", tt.Texts())
	}
	if tt.HasText("db-01") || tt.HasText("cache") {
		t.Fatalf("non-matching assets still shown: %q", tt.Texts())
	}
	if err := tt.Click("清除搜索"); err != nil {
		t.Fatalf("clear button missing: %v", err)
	}
	tt.Frame()
	if !tt.HasText("db-01") || !tt.HasText("cache") {
		t.Fatalf("tree not restored after clear: %q", tt.Texts())
	}
	a.SetAssetSearch("zzz")
	tt.Frame()
	if !tt.HasText("没有匹配的资产") {
		t.Fatalf("empty search hint missing: %q", tt.Texts())
	}
}

func TestHostRecentPopoverOpensAsset(t *testing.T) {
	closed := false
	a := &state.State{Open: map[string]*bool{"f1": &closed}}
	a.Roots = []hoststore.TreeNode{
		{
			ID: "f1", Name: "prod", NodeType: "folder",
			Children: []hoststore.TreeNode{
				{ID: "h1", Name: "web-01", NodeType: "host", Protocol: "ssh", Addr: "10.0.0.5", User: "ops"},
				{ID: "h2", Name: "db-01", NodeType: "host", Protocol: "mysql", Addr: "10.0.0.6", User: "root"},
			},
		},
	}
	a.Select(&a.Roots[0].Children[0])
	a.Select(&a.Roots[0].Children[1])
	tt := ui.NewTester(shell.Shell(a), 1000, 700)
	if err := tt.Click("最近使用"); err != nil {
		t.Fatalf("recent button missing: %v", err)
	}
	tt.Frame()
	if !a.Hosts.RecentOpen {
		t.Fatalf("recent popover did not open: %q", tt.Texts())
	}
	if err := tt.Click("web-01"); err != nil {
		t.Fatalf("recent asset missing from popover: %v", err)
	}
	tt.Frame()
	if a.Selected == nil || a.Selected.ID != "h1" {
		t.Fatalf("recent asset not opened: %+v", a.Selected)
	}
	if a.Hosts.RecentOpen {
		t.Fatal("recent popover should close after choosing an asset")
	}
}
