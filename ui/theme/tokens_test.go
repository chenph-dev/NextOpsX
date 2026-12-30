package theme

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestTerminalColorsFollowTheme(t *testing.T) {
	light := TerminalColors(ui.LightTheme())
	dark := TerminalColors(ui.DarkTheme())
	if light.Background != ui.LightTheme().Background {
		t.Fatalf("light terminal background = %+v, want theme background", light.Background)
	}
	if light.Text != ui.LightTheme().Text {
		t.Fatalf("light terminal text = %+v, want theme text", light.Text)
	}
	if dark.Background == light.Background || dark.Text == light.Text {
		t.Fatalf("dark terminal palette should differ from light: dark=%+v light=%+v", dark, light)
	}
	if dark.Background != ui.RGB(24, 24, 27) || dark.Text != ui.RGB(228, 228, 231) {
		t.Fatalf("dark terminal palette changed: %+v", dark)
	}
}
