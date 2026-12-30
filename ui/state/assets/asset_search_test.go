package assets_test

import (
	"slices"
	"testing"
	"time"

	"nextopsx/service/backend"
	hoststore "nextopsx/store/hosts"
	. "nextopsx/ui/state"
)

type chanUpdater struct{ ch chan func() }

func (u *chanUpdater) Update(fn func()) { u.ch <- fn }

func pumpUntil(t *testing.T, u *chanUpdater, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if cond() {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("condition not reached")
		}
		select {
		case fn := <-u.ch:
			fn()
		case <-time.After(5 * time.Millisecond):
		}
	}
}

func findTestNode(nodes []hoststore.TreeNode, id string) *hoststore.TreeNode {
	for i := range nodes {
		if nodes[i].ID == id {
			return &nodes[i]
		}
		if n := findTestNode(nodes[i].Children, id); n != nil {
			return n
		}
	}
	return nil
}

const maxRecentAssets = 5

func searchTestState() *State {
	a := &State{Roots: []hoststore.TreeNode{
		{
			ID: "f1", Name: "prod", NodeType: "folder",
			Children: []hoststore.TreeNode{
				{ID: "h1", Name: "web-01", NodeType: "host", Protocol: "ssh", Addr: "10.0.0.5", User: "ops"},
				{ID: "h2", Name: "db-01", NodeType: "host", Protocol: "mysql", Addr: "10.0.0.6", User: "root"},
			},
		},
		{ID: "f2", Name: "dev", NodeType: "folder"},
		{ID: "h3", Name: "cache", NodeType: "host", Protocol: "redis", Addr: "10.0.0.7"},
	}}
	return a
}

func TestFilteredAssetIDs(t *testing.T) {
	a := searchTestState()
	if a.AssetSearchActive() || a.FilteredAssetIDs() != nil {
		t.Fatal("empty search should not filter")
	}
	cases := []struct {
		query string
		want  []string
	}{
		{"WEB", []string{"f1", "h1"}},
		{"mysql", []string{"f1", "h2"}},
		{"10.0.0.5", []string{"f1", "h1"}},
		{"ops", []string{"f1", "h1"}},
		{"prod", []string{"f1", "h1", "h2"}}, // a matching folder keeps its subtree
		{"cache", []string{"h3"}},
		{"nothing", nil},
	}
	for _, tc := range cases {
		a.SetAssetSearch(tc.query)
		if !a.AssetSearchActive() {
			t.Fatalf("%q: search not active", tc.query)
		}
		got := a.FilteredAssetIDs()
		if len(got) != len(tc.want) {
			t.Fatalf("%q: ids = %v, want %v", tc.query, got, tc.want)
		}
		for _, id := range tc.want {
			if !got[id] {
				t.Fatalf("%q: missing %q in %v", tc.query, id, got)
			}
		}
	}
	a.ClearAssetSearch()
	if a.AssetSearchActive() || a.FilteredAssetIDs() != nil {
		t.Fatal("cleared search should not filter")
	}
}

func TestRecentAssetsOrderAndLimit(t *testing.T) {
	a := searchTestState()
	// Folders are not assets.
	a.Select(&a.Roots[0])
	if len(a.RecentAssets()) != 0 {
		t.Fatalf("folder recorded as recent: %+v", a.RecentAssets())
	}
	for _, id := range []string{"h1", "h2", "h3"} {
		a.Select(findTestNode(a.Roots, id))
	}
	got := a.RecentAssets()
	if len(got) != 3 || got[0].ID != "h3" || got[1].ID != "h2" || got[2].ID != "h1" {
		t.Fatalf("recent = %+v", got)
	}
	// Selecting an existing recent asset keeps its place.
	a.Select(findTestNode(a.Roots, "h1"))
	if got := a.RecentAssets(); got[0].ID != "h3" || got[2].ID != "h1" {
		t.Fatalf("recent reordered on select: %+v", got)
	}
	// Opening moves it to the front.
	a.OpenAsset(findTestNode(a.Roots, "h1"))
	if got := a.RecentAssets(); got[0].ID != "h1" {
		t.Fatalf("recent not touched on open: %+v", got)
	}
	for i := 0; i < maxRecentAssets+2; i++ {
		id := "extra-" + string(rune('a'+i))
		a.Roots = append(a.Roots, hoststore.TreeNode{ID: id, Name: id, NodeType: "host", Protocol: "ssh"})
		a.Select(&a.Roots[len(a.Roots)-1])
	}
	if got := a.RecentAssets(); len(got) != maxRecentAssets {
		t.Fatalf("recent length = %d, want %d: %+v", len(got), maxRecentAssets, got)
	}
}

func TestRecentAssetsPersist(t *testing.T) {
	t.Setenv("NEXTOPSX_DATA_DIR", t.TempDir())
	t.Setenv("NEXTOPSX_TEST_NO_KEYRING", "1")
	b, err := backend.New()
	if err != nil {
		t.Fatalf("backend.New: %v", err)
	}
	t.Cleanup(b.Close)
	h1, err := b.Hosts.CreateHost(hoststore.HostInput{
		Name: "web-01", Addr: "10.0.0.5", Port: 22, User: "ops",
		AuthType: "password", Secret: "x", Protocol: "ssh",
	})
	if err != nil {
		t.Fatalf("CreateHost: %v", err)
	}
	h2, err := b.Hosts.CreateHost(hoststore.HostInput{
		Name: "db-01", Addr: "10.0.0.6", Port: 3306, User: "root",
		AuthType: "password", Secret: "x", Protocol: "mysql",
	})
	if err != nil {
		t.Fatalf("CreateHost: %v", err)
	}
	a, err := New(b)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	u := &chanUpdater{ch: make(chan func(), 16)}
	a.Attach(u)
	a.Select(findTestNode(a.Roots, h1))
	a.Select(findTestNode(a.Roots, h2))
	pumpUntil(t, u, func() bool { return !a.Settings.UISaving })
	a.WaitForWrites()
	got, _ := b.Settings.GetUISettings()
	if !slices.Equal(got.RecentAssetIDs, []string{h2, h1}) {
		t.Fatalf("saved recent = %v, want [%s %s]", got.RecentAssetIDs, h2, h1)
	}
	restored, err := New(b)
	if err != nil {
		t.Fatalf("New restore: %v", err)
	}
	recent := restored.RecentAssets()
	if len(recent) != 2 || recent[0].ID != h2 || recent[1].ID != h1 {
		t.Fatalf("restored recent = %+v", recent)
	}
}
