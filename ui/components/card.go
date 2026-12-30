package components

import (
	"github.com/egoist/mygo/ui"

	"nextopsx/ui/theme"
)

// Card is a rounded, bordered group of content on the surface color.
func Card(c *ui.Context, t *ui.Theme, fn func()) {
	ui.Column(c).Background(t.Surface).Border(1, t.Border).
		Radius(theme.RadiusLarge()).Children(fn)
}

// SectionTitle is the muted bold label above a card or page section.
func SectionTitle(c *ui.Context, t *ui.Theme, title string) {
	ui.Text(c, title).FontSize(theme.TextBody()).Bold().TextColor(t.TextMuted)
}

// LabeledRow places a label on the left and its control on the right inside
// a settings card.
func LabeledRow(c *ui.Context, t *ui.Theme, label string, control func()) {
	ui.Row(c).Padding(12, 16).Gap(12).AlignItems(ui.Center).Children(func() {
		ui.Text(c, label).FontSize(theme.TextBody())
		ui.Spacer(c)
		control()
	})
}

// FormRow is a horizontal form label and control row with a fixed label
// column.
func FormRow(c *ui.Context, t *ui.Theme, label string, build func()) {
	formRow(c, t, label, false, build)
}

// FormField is one half of a two-column form row; two fields grow equally so
// controls line up between rows.
func FormField(c *ui.Context, t *ui.Theme, label string, build func()) {
	formRow(c, t, label, true, build)
}

func formRow(c *ui.Context, t *ui.Theme, label string, grow bool, build func()) {
	width := theme.Scaled(100)
	var row ui.Element
	if grow {
		row = ui.Row(c).Grow(1).Gap(8).AlignItems(ui.Center)
	} else {
		row = ui.Row(c).Gap(8).AlignItems(ui.Center)
	}
	row.Children(func() {
		ui.Text(c, label).Width(width).FontSize(theme.TextBody()).
			TextColor(t.TextMuted).SingleLine()
		build()
	})
}

// Field is a vertically stacked label and control for drawers and editors.
func Field(c *ui.Context, t *ui.Theme, label string, build func()) {
	ui.Column(c).Gap(3).Children(func() {
		ui.Text(c, label).FontSize(theme.TextBodySmall()).TextColor(t.TextMuted)
		build()
	})
}

// ListRow renders a selectable list row with the shared padding, radius and
// selected background.
func ListRow(c *ui.Context, t *ui.Theme, selected bool, onClick func(), fn func()) ui.Element {
	row := ui.Row(c).Padding(6, 10).Radius(theme.RadiusMedium()).Gap(8).
		AlignItems(ui.Center)
	if selected {
		row = row.Background(t.SurfaceHover)
	}
	if onClick != nil {
		row = row.OnClick(onClick)
	}
	row.Children(fn)
	return row
}
