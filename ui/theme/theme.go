// Package theme holds the app's visual tokens: theme construction, interface
// scale and the terminal palette. It is the single place views take colors
// and font sizes from.
package theme

import "github.com/egoist/mygo/ui"

// Theme modes, matching the values stored in user preferences.
const (
	ModeSystem = "system"
	ModeLight  = "light"
	ModeDark   = "dark"
)

// TerminalPalette holds the colors of command output cards.
type TerminalPalette struct {
	Background ui.Color
	Border     ui.Color
	Text       ui.Color
	Muted      ui.Color
}

// TerminalColors returns the terminal palette for the current window theme:
// dark command cards in dark mode, light cards matching the window in light
// mode.
func TerminalColors(t *ui.Theme) TerminalPalette {
	if t != nil && !t.Dark {
		bg, border, text, muted := t.Background, t.Border, t.Text, t.TextMuted
		if bg.A == 0 {
			bg = ui.RGB(255, 255, 255)
		}
		if border.A == 0 {
			border = ui.RGB(217, 217, 222)
		}
		if text.A == 0 {
			text = ui.RGB(24, 24, 27)
		}
		if muted.A == 0 {
			muted = ui.RGB(113, 113, 122)
		}
		return TerminalPalette{Background: bg, Border: border, Text: text, Muted: muted}
	}
	return TerminalPalette{
		Background: ui.RGB(24, 24, 27),
		Border:     ui.RGB(63, 63, 70),
		Text:       ui.RGB(228, 228, 231),
		Muted:      ui.RGB(161, 161, 170),
	}
}

// Base themes are created once; each frame copies one and applies the
// desktop's preferences, so an explicit theme keeps accent, contrast and text
// scale like the system-following default does.
var (
	lightThemeBase = ui.LightTheme()
	darkThemeBase  = ui.DarkTheme()
	passTheme      ui.Theme
)

// Apply applies the user's theme mode and interface scale (percent, 100 =
// normal). The root view rebuilds every frame, which is where SetTheme takes
// effect for the whole tree.
func Apply(c *ui.Context, mode string, percent int) {
	scale := float32(percent) / 100
	if scale <= 0 {
		scale = 1
	}
	SetScale(scale)

	prefs := c.Preferences()
	var t ui.Theme
	switch mode {
	case ModeLight:
		t = *lightThemeBase
		t.FontSize = 13
		followPreferences(&t, prefs)
	case ModeDark:
		t = *darkThemeBase
		t.FontSize = 13
		followPreferences(&t, prefs)
	default:
		// 跟随系统：默认主题已应用外观与系统文字缩放，这里统一基准字号。
		t = *c.Theme()
		textScale := prefs.TextScale
		if textScale <= 0 {
			textScale = 1
		}
		t.FontSize = 13 * textScale
	}
	if scale != 1 {
		t.FontSize *= scale
		t.Spacing *= scale
		t.Radius *= scale
	}
	passTheme = t
	c.SetTheme(&passTheme)
}

// followPreferences mirrors MyGo's unexported Theme.follow (v0.4.8), which the
// default theme applies but an overriding theme does not.
func followPreferences(t *ui.Theme, p ui.Preferences) {
	if a := p.Accent; a.A > 0 {
		a.A = 255
		black := ui.Color{A: 255}
		white := ui.Color{R: 255, G: 255, B: 255, A: 255}
		t.Accent = a
		if t.Dark {
			t.AccentHover = a.Mix(white, 0.2)
			t.AccentPressed = a.Mix(black, 0.15)
			t.Selection = a.Alpha(0.4)
			t.Focus = a.Mix(white, 0.2).Alpha(0.6)
		} else {
			t.AccentHover = a.Mix(black, 0.12)
			t.AccentPressed = a.Mix(black, 0.25)
			t.Selection = a.Alpha(0.25)
			t.Focus = a.Alpha(0.55)
		}
		l := uint8(0.2126*float32(a.R) + 0.7152*float32(a.G) + 0.0722*float32(a.B) + 0.5)
		t.AccentText = white
		if l > 165 {
			t.AccentText = ui.Color{R: 24, G: 24, B: 27, A: 255}
		}
	}
	if p.HighContrast {
		t.Border = t.Border.Mix(t.Text, 0.45)
		t.TextMuted = t.TextMuted.Mix(t.Text, 0.4)
		t.Focus.A = 255
		t.Scrollbar = t.Scrollbar.Alpha(1.6)
	}
	if s := p.TextScale; s > 0 && s != 1 {
		t.FontSize *= s
	}
}
