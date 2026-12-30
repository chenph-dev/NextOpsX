package components

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"nextopsx/i18n"
	"nextopsx/ui/primitives/ansi"
	"nextopsx/ui/theme"
)

// TerminalOutput renders command output in a scrollable monospace area with
// ANSI colors preserved.
func TerminalOutput(c *ui.Context, output string, maxHeight float32) {
	t := c.Theme()
	pal := theme.TerminalColors(t)
	if strings.TrimSpace(output) == "" {
		ui.Text(c, i18n.T("ai.tool.noOutput")).Font("monospace").
			FontSize(theme.TextBodySmall()).TextColor(pal.Muted)
		return
	}
	ui.Scroll(c).MaxHeight(maxHeight).Children(func() {
		ui.RichText(c, ansi.Spans(output, t)...).Font("monospace").
			FontSize(theme.TextBodySmall()).TextColor(pal.Text).Wrap()
	})
}
