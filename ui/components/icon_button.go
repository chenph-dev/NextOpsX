package components

import (
	"github.com/egoist/mygo/ui"

	"nextopsx/ui/assets"
	"nextopsx/ui/theme"
)

// IconButtonStyle selects the shared size of an icon-only button.
type IconButtonStyle int

const (
	// IconButtonDefault is the regular 26×26 action button.
	IconButtonDefault IconButtonStyle = iota
	// IconButtonCompact is the 22×22 toolbar button.
	IconButtonCompact
	// IconButtonSmall is a 20×20 quiet button for headers and popovers.
	IconButtonSmall
	// IconButtonTiny is an 18×18 dense action for list rows.
	IconButtonTiny
)

// IconButtonOptions configures an icon-only button.
type IconButtonOptions struct {
	Style     IconButtonStyle
	Accent    bool
	Active    bool
	Disabled  bool
	KeepFocus bool
	Color     ui.Color
}

// IconButton draws one compact icon-only action with a tooltip and an
// accessibility label. accent colors the icon, disabled dims it and stops
// it taking clicks.
func IconButton(c *ui.Context, t *ui.Theme, icon, label string, accent, disabled bool, onClick func()) {
	IconButtonWith(c, t, icon, label, IconButtonOptions{Accent: accent, Disabled: disabled}, onClick)
}

// IconButtonWith draws an icon-only action using one of the shared sizes and
// states.
func IconButtonWith(c *ui.Context, t *ui.Theme, icon, label string,
	opts IconButtonOptions, onClick func()) ui.Element {
	box, radius, iconSize := theme.IconControlSizeValue(), theme.RadiusMedium(), theme.SmallIconSizeValue()
	switch opts.Style {
	case IconButtonCompact:
		box, radius, iconSize = theme.CompactControlSizeValue(), theme.RadiusSmall()+1, theme.CompactIconSizeValue()
	case IconButtonSmall:
		box, radius, iconSize = theme.Scaled(20), theme.RadiusSmall()+1, theme.Scaled(13)
	case IconButtonTiny:
		box, radius, iconSize = theme.Scaled(18), theme.RadiusSmall()+1, theme.TinyIconSizeValue()
	}
	color := t.TextMuted
	switch {
	case opts.Color.A > 0:
		color = opts.Color
	case opts.Accent || opts.Active:
		color = t.Accent
	}
	btn := ui.ButtonBase(c).Size(box, box).Radius(radius).
		Tooltip(label).Label(label).Cursor(ui.CursorPointer).OnClick(onClick)
	if opts.KeepFocus {
		btn = btn.KeepFocus()
	}
	if opts.Disabled {
		btn = btn.Disabled(true).Cursor(ui.CursorDefault)
		color = color.Alpha(0.35)
	} else if opts.Active {
		btn = btn.Background(t.SurfaceHover)
	} else if btn.Hovered() {
		btn = btn.Background(t.SurfaceHover)
	}
	btn.Children(func() {
		if s := assets.SVG(icon); s != nil {
			ui.Icon(c, s).Size(iconSize, iconSize).TextColor(color)
		}
	})
	return btn
}

// GlyphButton is IconButtonWith for a short text glyph such as "+" or "×"
// when no SVG asset exists.
func GlyphButton(c *ui.Context, t *ui.Theme, glyph, label string,
	opts IconButtonOptions, onClick func()) ui.Element {
	box, radius, size := theme.IconControlSizeValue(), theme.RadiusMedium(), theme.TextTitle()
	switch opts.Style {
	case IconButtonCompact:
		box, radius, size = theme.CompactControlSizeValue(), theme.RadiusSmall()+1, theme.TextLabel()
	case IconButtonSmall:
		box, radius, size = theme.Scaled(20), theme.RadiusSmall()+1, theme.TextBody()
	case IconButtonTiny:
		box, radius, size = theme.Scaled(18), theme.RadiusSmall()+1, theme.TextBody()
	}
	color := t.TextMuted
	if opts.Color.A > 0 {
		color = opts.Color
	} else if opts.Accent || opts.Active {
		color = t.Accent
	}
	btn := ui.ButtonBase(c).Size(box, box).Radius(radius).
		Tooltip(label).Label(label).Cursor(ui.CursorPointer).OnClick(onClick)
	if opts.Disabled {
		btn = btn.Disabled(true).Cursor(ui.CursorDefault)
		color = color.Alpha(0.35)
	} else if opts.Active {
		btn = btn.Background(t.SurfaceHover)
	} else if btn.Hovered() {
		btn = btn.Background(t.SurfaceHover)
	}
	btn.Children(func() {
		ui.Text(c, glyph).FontSize(size).TextColor(color)
	})
	return btn
}
