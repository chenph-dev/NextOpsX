// Package components holds view pieces shared by feature panels: status text,
// buttons, form rows, cards, dialogs, terminal output and the query result grid.
package components

import (
	"github.com/egoist/mygo/ui"

	"nextopsx/ui/theme"
)

// ErrorText renders a wrapped error line.
func ErrorText(c *ui.Context, msg string, t *ui.Theme) {
	ui.Text(c, msg).FontSize(theme.TextBody()).TextColor(t.Danger).Wrap()
}

// Hint renders a muted one-line hint.
func Hint(c *ui.Context, text string, t *ui.Theme) {
	ui.Text(c, text).FontSize(theme.TextBody()).TextColor(t.TextMuted)
}

// MutedText renders secondary text at the small body size.
func MutedText(c *ui.Context, t *ui.Theme, text string) {
	ui.Text(c, text).FontSize(theme.TextBodySmall()).TextColor(t.TextMuted)
}

// Badge renders a colored status label.
func Badge(c *ui.Context, label string, color ui.Color) {
	ui.Text(c, label).FontSize(theme.TextBodySmall()).TextColor(color)
}

// NoticeBar renders a single-line status/error strip and takes no room when
// there is nothing to say.
func NoticeBar(c *ui.Context, t *ui.Theme, text string, tone ui.Color) {
	if text == "" {
		return
	}
	ui.Divider(c)
	ui.Row(c).Padding(3, 10).AlignItems(ui.Center).Children(func() {
		ui.Text(c, text).FontSize(theme.TextBodySmall()).TextColor(tone).SingleLine()
	})
}

// EmptyBlock renders an empty-state title and optional hint inside a padded
// column.
func EmptyBlock(c *ui.Context, t *ui.Theme, title, hint string) ui.Element {
	col := ui.Column(c).Padding(16).Gap(6)
	col.Children(func() {
		ui.Text(c, title).FontSize(theme.TextBody()).TextColor(t.TextMuted)
		if hint != "" {
			ui.Text(c, hint).FontSize(theme.TextBodySmall()).TextColor(t.TextMuted)
		}
	})
	return col
}

// LoadingBlock renders a spinner and label inside a centered padded row.
func LoadingBlock(c *ui.Context, t *ui.Theme, label string) ui.Element {
	row := ui.Row(c).Padding(16).Center()
	row.Children(func() {
		ui.Spinner(c)
		ui.Text(c, label).FontSize(theme.TextBodySmall()).TextColor(t.TextMuted)
	})
	return row
}
