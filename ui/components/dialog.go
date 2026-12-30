package components

import (
	"github.com/egoist/mygo/ui"

	"nextopsx/ui/theme"
)

// Modal wraps the toolkit modal with the shared dialog spacing and width.
func Modal(c *ui.Context, open *bool, width float32, fn func(t *ui.Theme)) {
	ui.Modal(c, open, func() {
		t := c.Theme()
		ui.Column(c).Width(width).Padding(18).Gap(10).Children(func() {
			fn(t)
		})
	})
}

// DialogTitle renders the title at the top of a dialog.
func DialogTitle(c *ui.Context, t *ui.Theme, title string) {
	ui.Text(c, title).FontSize(theme.TextTitle()).Bold().TextColor(t.Text)
}

// DialogActions renders the cancel and confirm buttons aligned to the bottom
// right of a dialog.
func DialogActions(c *ui.Context, t *ui.Theme,
	cancelLabel string, onCancel func(),
	confirmLabel string, onConfirm func(), confirmDisabled bool) {
	ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
		Button(c, t, cancelLabel, onCancel)
		PrimaryButton(c, t, confirmLabel, onConfirm, WithDisabled(confirmDisabled))
	})
}

// FloatingPanel renders a bordered, elevated surface for pickers and
// popovers.
func FloatingPanel(c *ui.Context, t *ui.Theme, width, maxHeight float32, fn func()) ui.Element {
	panel := ui.Column(c).Width(width).MaxHeight(maxHeight).Background(t.Surface).
		Border(1, t.Border).Radius(theme.RadiusDialog()).
		Shadow(0, 12, 32, 0, theme.ShadowStrong)
	panel.Children(fn)
	return panel
}
