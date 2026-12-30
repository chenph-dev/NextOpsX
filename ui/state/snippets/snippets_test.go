package snippets_test

import (
	"strings"
	"testing"

	"nextopsx/i18n"
	historystore "nextopsx/store/history"
	hoststore "nextopsx/store/hosts"
	snippetsstore "nextopsx/store/snippets"
	. "nextopsx/ui/state"
	snip "nextopsx/ui/state/snippets"
)

func TestResolveSnippetCommand(t *testing.T) {
	a := &State{Selected: &hoststore.TreeNode{
		Name: "web-01", Addr: "10.0.0.5", User: "ops", Port: 22, Protocol: "ssh",
	}}
	got := a.ResolveSnippetCommand("ssh {{user}}@{{host}} -p {{port}} # {{name}} {{protocol}} {{addr}}")
	want := "ssh ops@10.0.0.5 -p 22 # web-01 ssh 10.0.0.5"
	if got != want {
		t.Fatalf("resolved = %q, want %q", got, want)
	}
}

func TestSnippetActionsWithoutBackendOrTerminal(t *testing.T) {
	i18n.SetLanguage(i18n.ZhCN)
	t.Cleanup(func() { i18n.SetLanguage(i18n.ZhCN) })

	a := &State{}
	a.Snippets.Items = []snippetsstore.Snippet{{ID: "s1", Name: "ls", Command: "ls"}}
	a.InsertSnippet("s1")
	if a.Snippets.Err != i18n.T("snippets.err.notConnected") {
		t.Fatalf("insert error = %q", a.Snippets.Err)
	}
	a.Snippets.Err = ""
	a.RunSnippet("s1")
	if a.Snippets.Err != i18n.T("snippets.err.notConnected") {
		t.Fatalf("run error = %q", a.Snippets.Err)
	}

	a.LoadSnippets()
	if !strings.Contains(a.Snippets.Err, i18n.T("settings.err.backendNotInitialized")) {
		t.Fatalf("load error = %q", a.Snippets.Err)
	}

	a.Snippets.Draft = snippetsstore.Snippet{Name: " ", Command: ""}
	a.SaveSnippet()
	if a.Snippets.DraftErr != i18n.T("snippets.err.required") {
		t.Fatalf("save error = %q", a.Snippets.DraftErr)
	}
}

func TestToggleSnippetPicker(t *testing.T) {
	a := &State{}
	a.ToggleSnippetPicker()
	if !a.Snippets.PickerOpen {
		t.Fatal("picker should open")
	}
	if a.Snippets.Err == "" {
		t.Fatal("opening the picker without a backend should surface the load error")
	}
	a.ToggleSnippetPicker()
	if a.Snippets.PickerOpen {
		t.Fatal("picker should close")
	}
}

func TestLoadCommandHistory(t *testing.T) {
	i18n.SetLanguage(i18n.ZhCN)
	t.Cleanup(func() { i18n.SetLanguage(i18n.ZhCN) })

	a := &State{}
	a.Snippets.History = []historystore.Entry{{ID: "old", Command: "ls"}}
	a.LoadCommandHistory()
	if len(a.Snippets.History) != 0 || a.Snippets.HistoryErr != "" {
		t.Fatalf("history without a host = %+v", a.Snippets)
	}

	a.Selected = &hoststore.TreeNode{ID: "h1", NodeType: "host"}
	a.LoadCommandHistory()
	if !strings.Contains(a.Snippets.HistoryErr, i18n.T("settings.err.backendNotInitialized")) {
		t.Fatalf("history error = %q", a.Snippets.HistoryErr)
	}
}

func TestFavoriteHistoryWithoutBackend(t *testing.T) {
	i18n.SetLanguage(i18n.ZhCN)
	t.Cleanup(func() { i18n.SetLanguage(i18n.ZhCN) })

	a := &State{}
	a.Snippets.History = []historystore.Entry{{ID: "h1", Command: "df -h"}}
	a.FavoriteHistory("h1")
	if a.Snippets.Err != i18n.T("settings.err.backendNotInitialized") {
		t.Fatalf("favorite error = %q", a.Snippets.Err)
	}
}

func TestSnippetName(t *testing.T) {
	if got := snip.SnippetName("  df -h\nsecond line"); got != "df -h" {
		t.Fatalf("name = %q", got)
	}
	if got := snip.SnippetName(""); got != i18n.T("history.favoriteFallback") {
		t.Fatalf("empty name = %q", got)
	}
	long := strings.Repeat("x", 60)
	got := snip.SnippetName(long)
	if n := len([]rune(got)); n != 40 || !strings.HasSuffix(got, "…") {
		t.Fatalf("long name = %q (%d runes)", got, n)
	}
}

func TestCommandItemsDedupAndMerge(t *testing.T) {
	a := &State{}
	code := 0
	a.Snippets.Items = []snippetsstore.Snippet{
		{ID: "s1", Name: "磁盘", Command: "df -h"},
		{ID: "s2", Name: "当前用户", Command: "whoami -- {{user}}"},
	}
	a.Snippets.History = []historystore.Entry{
		{ID: "h1", Command: "df -h", ExitCode: &code, Output: "old", Ts: 100},
		{ID: "h2", Command: "free -h", Ts: 200},
		{ID: "h3", Command: "df -h", Output: "newer", Ts: 300},
	}
	items := a.CommandItems()
	if len(items) != 3 {
		t.Fatalf("items = %+v", items)
	}
	var df, free, who *CommandItem
	for i := range items {
		switch items[i].Command {
		case "df -h":
			df = &items[i]
		case "free -h":
			free = &items[i]
		case "whoami -- {{user}}":
			who = &items[i]
		}
	}
	if df == nil || df.Source != "both" || df.Title != "磁盘" ||
		df.FavoriteID != "s1" || df.HistoryID != "h3" || df.Output != "newer" {
		t.Fatalf("merged df = %+v", df)
	}
	if free == nil || free.Source != "history" || free.HistoryID != "h2" {
		t.Fatalf("free = %+v", free)
	}
	if who == nil || who.Source != "favorite" || who.FavoriteID != "s2" {
		t.Fatalf("who = %+v", who)
	}
	if items[0].Command != "df -h" {
		t.Fatalf("favorites/both should sort first: %+v", items)
	}
}

func TestCommandItemsMergesResolvedFavoriteWithHistory(t *testing.T) {
	a := &State{Selected: &hoststore.TreeNode{
		ID: "h1", NodeType: "host", User: "ops",
	}}
	a.Snippets.Items = []snippetsstore.Snippet{
		{ID: "s1", Name: "当前用户", Command: "whoami -- {{user}}"},
		{ID: "s2", Name: "同名副本", Command: "whoami -- {{user}}"},
	}
	a.Snippets.History = []historystore.Entry{
		{ID: "h1", Command: "whoami -- ops", Ts: 10},
	}
	items := a.CommandItems()
	if len(items) != 2 {
		t.Fatalf("items = %+v", items)
	}
	var both, favorite *CommandItem
	for i := range items {
		switch items[i].Source {
		case "both":
			both = &items[i]
		case "favorite":
			favorite = &items[i]
		}
	}
	if both == nil || both.FavoriteID != "s1" || both.HistoryID != "h1" {
		t.Fatalf("merged item = %+v", both)
	}
	if got := a.CommandItemText(*both); got != "whoami -- ops" {
		t.Fatalf("merged text = %q", got)
	}
	if favorite == nil || favorite.FavoriteID != "s2" {
		t.Fatalf("second favorite = %+v", favorite)
	}
}

func TestCommandItemText(t *testing.T) {
	a := &State{Selected: &hoststore.TreeNode{
		ID: "h1", NodeType: "host", User: "ops",
	}}
	if got := a.CommandItemText(CommandItem{Command: "whoami -- {{user}}", FavoriteID: "s1"}); got != "whoami -- ops" {
		t.Fatalf("favorite command = %q", got)
	}
	if got := a.CommandItemText(CommandItem{Command: "df -h", HistoryID: "h1"}); got != "df -h" {
		t.Fatalf("history command = %q", got)
	}
}
