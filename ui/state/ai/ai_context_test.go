package ai

import (
	"fmt"
	"strings"
	"testing"

	uieditor "github.com/egoist/mygo/ui/editor"

	"nextopsx/domain/dbexec"
	hoststore "nextopsx/store/hosts"
	dbpkg "nextopsx/ui/state/db"
	"nextopsx/ui/state/winrm"
)

func aiContextTestState() (*State, *testEnv) {
	a, env := newAIState()
	env.roots = []hoststore.TreeNode{{
		ID: "h1", Name: "db-01", NodeType: "host", Protocol: "mysql",
		Params: map[string]any{"database": "app"},
	}}
	env.db = &dbpkg.State{HostID: "h1", Protocol: "mysql"}
	return a, env
}

func TestAIPanelContextIncludesSQLAndResult(t *testing.T) {
	a, env := aiContextTestState()
	env.db.NewQueryTab()
	tab := env.db.ActiveTab()
	tab.Editor.Buffer.Reset("SELECT id, name FROM users")
	tab.DurationMS = 12
	tab.Result = &dbexec.Result{
		Columns: []string{"id", "name"},
		Rows:    [][]any{{int64(1), "alice"}, {int64(2), "bob"}},
	}
	ctx := a.aiPanelContext("h1")
	for _, want := range []string{
		"协议：mysql", "目标：app", "SELECT id, name FROM users",
		"2 行，2 列（12ms）", "列：id | name", "1 | alice", "2 | bob",
	} {
		if !strings.Contains(ctx, want) {
			t.Errorf("panel context missing %q:\n%s", want, ctx)
		}
	}
	if got := a.aiPanelContext("other"); got != "" {
		t.Fatalf("context leaked to another asset: %q", got)
	}

	tab.Result = nil
	tab.Err = "syntax error\nnear SELECT"
	ctx = a.aiPanelContext("h1")
	if !strings.Contains(ctx, "最近一次错误：syntax error near SELECT") {
		t.Fatalf("error not summarized:\n%s", ctx)
	}
}

func TestAIPanelContextTruncatesResultRows(t *testing.T) {
	a, env := aiContextTestState()
	env.db.NewQueryTab()
	tab := env.db.ActiveTab()
	rows := make([][]any, 25)
	for i := range rows {
		rows[i] = []any{int64(i)}
	}
	tab.Result = &dbexec.Result{Columns: []string{"n"}, Rows: rows}
	ctx := a.aiPanelContext("h1")
	if !strings.Contains(ctx, "结果样例行（前 20 行）") || !strings.Contains(ctx, "其余 5 行省略") {
		t.Fatalf("result not truncated:\n%s", ctx)
	}
	if strings.Contains(ctx, "20 |") {
		t.Fatalf("unexpected row beyond sample:\n%s", ctx)
	}
}

func TestAITerminalContextWinRM(t *testing.T) {
	a, env := aiContextTestState()
	env.winrm = &winrm.State{
		HostID: "w1",
		Lines: []winrm.Line{
			{Stream: "cmd", Text: "Get-Process"},
			{Stream: "stdout", Text: "explorer"},
			{Stream: "error", Text: "boom"},
		},
	}
	ctx := a.aiTerminalContext("w1")
	for _, want := range []string{"PS> Get-Process", "explorer", "! boom"} {
		if !strings.Contains(ctx, want) {
			t.Errorf("terminal context missing %q:\n%s", want, ctx)
		}
	}
	if got := a.aiTerminalContext("other"); got != "" {
		t.Fatalf("context leaked: %q", got)
	}
}

func TestAITerminalContextTail(t *testing.T) {
	var lines []string
	for i := 0; i < 100; i++ {
		lines = append(lines, fmt.Sprintf("line-%02d", i))
	}
	text := tailLines(strings.Join(lines, "\n"), 40)
	if strings.Contains(text, "line-59") || !strings.Contains(text, "line-60") ||
		!strings.Contains(text, "line-99") {
		t.Fatalf("tailLines kept wrong lines:\n%s", text)
	}
	if got := tailRunes("abcdefghij", 4); !strings.Contains(got, "ghij") ||
		strings.Contains(got, "abcd") {
		t.Fatalf("tailRunes = %q", got)
	}
}

func TestAIeditableDummy(t *testing.T) {
	// keep editor import used if future; currently none
	_ = uieditor.NewBuffer
}
