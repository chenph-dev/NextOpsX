package shell_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"nextopsx/i18n"
	"nextopsx/ui/shell"
	"nextopsx/ui/state"
	"nextopsx/ui/theme"
)

func TestCustomTitleBarControls(t *testing.T) {
	a := &state.State{}
	minimized, maximized, closed := 0, 0, 0
	fullScreen := false
	a.SetWindowControls(
		func() { minimized++ },
		func() { maximized++ },
		func() { closed++ },
		func() bool { return fullScreen },
	)
	tt := ui.NewTester(shell.Shell(a), 800, 600)
	for _, label := range []string{
		i18n.T("window.minimize"), i18n.T("window.maximize"), i18n.T("window.close"),
	} {
		if err := tt.Click(label); err != nil {
			t.Fatalf("title bar button %q missing: %v", label, err)
		}
	}
	if minimized != 1 || maximized != 1 || closed != 1 {
		t.Fatalf("controls = min %d, max %d, close %d", minimized, maximized, closed)
	}

	fullScreen = true
	tt.Frame()
	if err := tt.Click(i18n.T("window.minimize")); err == nil {
		t.Fatal("title bar should hide in full screen")
	}
}

func TestTitleBarThemeToggle(t *testing.T) {
	a := &state.State{}
	a.SetWindowControls(func() {}, func() {}, func() {}, func() bool { return false })
	a.Settings.Theme = theme.ModeLight
	tt := ui.NewTester(shell.Shell(a), 800, 600)
	if err := tt.Click(i18n.T("window.theme")); err != nil {
		t.Fatal(err)
	}
	if a.Settings.Theme != theme.ModeDark {
		t.Fatalf("theme = %q, want dark", a.Settings.Theme)
	}
	tt.Frame()
	if err := tt.Click(i18n.T("window.theme")); err != nil {
		t.Fatal(err)
	}
	if a.Settings.Theme != theme.ModeLight {
		t.Fatalf("theme = %q, want light", a.Settings.Theme)
	}
}
