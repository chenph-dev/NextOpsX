package components

import (
	"github.com/egoist/mygo/ui"

	"nextopsx/ui/assets"
	"nextopsx/ui/theme"
)

// ButtonOption customizes a shared push button.
type ButtonOption func(*buttonConfig)

type buttonConfig struct {
	primary  bool
	danger   bool
	small    bool
	disabled bool
	width    float32
	tooltip  string
}

// WithDisabled disables the button.
func WithDisabled(disabled bool) ButtonOption {
	return func(c *buttonConfig) { c.disabled = disabled }
}

// WithSmall uses the compact body text size.
func WithSmall() ButtonOption {
	return func(c *buttonConfig) { c.small = true }
}

// WithWidth fixes the button width.
func WithWidth(width float32) ButtonOption {
	return func(c *buttonConfig) { c.width = width }
}

// WithTooltip attaches a tooltip.
func WithTooltip(label string) ButtonOption {
	return func(c *buttonConfig) { c.tooltip = label }
}

// Button renders the standard secondary action button.
func Button(c *ui.Context, t *ui.Theme, label string, onClick func(), opts ...ButtonOption) ui.Element {
	return actionButton(c, t, label, onClick, false, opts...)
}

// PrimaryButton renders the accent-colored main action.
func PrimaryButton(c *ui.Context, t *ui.Theme, label string, onClick func(), opts ...ButtonOption) ui.Element {
	return actionButton(c, t, label, onClick, true, opts...)
}

// DangerButton renders a destructive action with danger-colored text.
func DangerButton(c *ui.Context, t *ui.Theme, label string, onClick func(), opts ...ButtonOption) ui.Element {
	btn := actionButton(c, t, label, onClick, false, opts...)
	return btn.TextColor(t.Danger)
}

func actionButton(c *ui.Context, t *ui.Theme, label string, onClick func(), primary bool, opts ...ButtonOption) ui.Element {
	cfg := buttonConfig{}
	for _, opt := range opts {
		opt(&cfg)
	}
	var btn ui.Element
	if primary {
		btn = ui.PrimaryButton(c, label)
	} else {
		btn = ui.Button(c, label)
	}
	size := theme.TextBody()
	if cfg.small {
		size = theme.TextBodySmall()
	}
	btn = btn.FontSize(size)
	if cfg.width > 0 {
		btn = btn.Width(cfg.width)
	}
	if cfg.tooltip != "" {
		btn = btn.Tooltip(cfg.tooltip)
	}
	if cfg.disabled {
		btn = btn.Disabled(true)
	}
	if onClick != nil {
		btn = btn.OnClick(onClick)
	}
	return btn
}

// TextAction renders a quiet inline text action (for example inside lists or
// popovers) that highlights its background on hover.
func TextAction(c *ui.Context, t *ui.Theme, label string, color ui.Color, onClick func()) ui.Element {
	action := ui.ButtonBase(c).Padding(2, 7).Radius(theme.RadiusSmall()).
		OnClick(onClick).Cursor(ui.CursorPointer)
	if action.Hovered() {
		action = action.Background(t.SurfacePressed)
	}
	action.Children(func() {
		ui.Text(c, label).FontSize(theme.TextSmall()).TextColor(color)
	})
	return action
}

// Chip renders a small selectable filter chip.
func Chip(c *ui.Context, t *ui.Theme, label string, active bool, onClick func()) ui.Element {
	chip := ui.ButtonBase(c).Padding(3, 9).Radius(theme.RadiusMedium()).
		OnClick(onClick).Cursor(ui.CursorPointer)
	if active {
		chip = chip.Background(t.SurfaceHover)
	} else if chip.Hovered() {
		chip = chip.Background(t.Surface)
	}
	chip.Children(func() {
		color := t.TextMuted
		if active {
			color = t.Text
		}
		ui.Text(c, label).FontSize(theme.TextSmall()).TextColor(color)
	})
	return chip
}

// IconTextButton is a quiet icon-and-label toggle used for toolbars and pane
// switches. While active it uses the accent color and stays highlighted.
func IconTextButton(c *ui.Context, t *ui.Theme, active bool, label, icon string, onClick func()) ui.Element {
	color := t.TextMuted
	if active {
		color = t.Accent
	}
	btn := ui.ButtonBase(c).Padding(4, 8).Radius(theme.RadiusMedium()).Gap(6).
		AlignItems(ui.Center).Cursor(ui.CursorPointer).OnClick(onClick)
	if active {
		btn = btn.Background(t.SurfaceHover)
	} else if btn.Hovered() {
		btn = btn.Background(t.Surface)
	}
	btn.Children(func() {
		if s := assets.SVG(icon); s != nil {
			size := theme.CompactIconSizeValue()
			ui.Icon(c, s).Size(size, size).TextColor(color)
		}
		ui.Text(c, label).FontSize(theme.TextBodySmall()).TextColor(color)
	})
	return btn
}

// NavButton renders a left navigation row with an icon and label.
func NavButton(c *ui.Context, t *ui.Theme, label, icon string, selected bool, onClick func()) ui.Element {
	row := ui.Row(c).Padding(8, 10).Radius(theme.RadiusMedium()).Gap(8).
		AlignItems(ui.Center).OnClick(onClick)
	if selected {
		row = row.Background(t.SurfaceHover)
	}
	row.Children(func() {
		color := t.TextMuted
		if selected {
			color = t.Accent
		}
		if s := assets.ObjectSVG(icon); s != nil {
			size := theme.CompactIconSizeValue()
			ui.Icon(c, s).Size(size, size).TextColor(color)
		}
		ui.Text(c, label).FontSize(theme.TextBody()).TextColor(color)
	})
	return row
}
