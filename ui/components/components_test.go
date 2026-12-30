package components_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"nextopsx/ui/components"
	"nextopsx/ui/theme"
)

func testTheme(c *ui.Context) *ui.Theme {
	theme.Apply(c, theme.ModeLight, 100)
	return c.Theme()
}

func TestButtonsRenderAndInvoke(t *testing.T) {
	clicks := 0
	tt := ui.NewTester(func(c *ui.Context) {
		t := testTheme(c)
		ui.Row(c).Children(func() {
			components.Button(c, t, "Cancel", func() { clicks++ })
			components.PrimaryButton(c, t, "Save", func() { clicks++ })
			components.DangerButton(c, t, "Delete", func() { clicks++ })
			components.Button(c, t, "Disabled", func() { clicks++ }, components.WithDisabled(true))
		})
	}, 500, 100)
	for _, want := range []string{"Cancel", "Save", "Delete", "Disabled"} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q in %q", want, tt.Texts())
		}
	}
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 {
		t.Fatalf("clicks = %d, want 1", clicks)
	}
	if err := tt.Click("Disabled"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 {
		t.Fatalf("disabled button invoked: clicks = %d, want 1", clicks)
	}
}

func TestIconButtonDisabledAndLabel(t *testing.T) {
	clicks := 0
	tt := ui.NewTester(func(c *ui.Context) {
		t := testTheme(c)
		components.IconButtonWith(c, t, "refresh", "Refresh", components.IconButtonOptions{Style: components.IconButtonCompact},
			func() { clicks++ })
		components.GlyphButton(c, t, "+", "Add", components.IconButtonOptions{}, func() { clicks++ })
	}, 200, 80)
	if err := tt.Click("Refresh"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("+"); err != nil {
		t.Fatal(err)
	}
	if clicks != 2 {
		t.Fatalf("clicks = %d, want 2", clicks)
	}
}

func TestModalRendersTitleAndActions(t *testing.T) {
	open := true
	saved := false
	tt := ui.NewTester(func(c *ui.Context) {
		testTheme(c)
		components.Modal(c, &open, 400, func(t *ui.Theme) {
			components.DialogTitle(c, t, "Rename")
			components.DialogActions(c, t, "Cancel", func() {}, "Save", func() { saved = true }, false)
		})
	}, 600, 400)
	for _, want := range []string{"Rename", "Cancel", "Save"} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q in %q", want, tt.Texts())
		}
	}
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if !saved {
		t.Fatal("dialog confirm did not run")
	}
}

func TestThemeTokensScale(t *testing.T) {
	theme.SetScale(1)
	if got := theme.TextBody(); got != 13 {
		t.Fatalf("TextBody at 100%% = %v, want 13", got)
	}
	if got := theme.ControlHeightValue(); got != 30 {
		t.Fatalf("ControlHeight at 100%% = %v, want 30", got)
	}
	theme.SetScale(1.25)
	defer theme.SetScale(1)
	if got := theme.TextBody(); got != 16.25 {
		t.Fatalf("TextBody at 125%% = %v, want 16.25", got)
	}
	if got := theme.ControlHeightValue(); got != 37.5 {
		t.Fatalf("ControlHeight at 125%% = %v, want 37.5", got)
	}
}
