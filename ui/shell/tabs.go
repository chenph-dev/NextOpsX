package shell

import (
	"github.com/egoist/mygo/ui"

	"nextopsx/i18n"
	"nextopsx/ui/assets"
	"nextopsx/ui/components"
	"nextopsx/ui/state"
	"nextopsx/ui/theme"
)

// Tabs renders the open asset tabs above the workbench. Each tab keeps its
// connection and workbench state independently of the selected asset.
func Tabs(c *ui.Context, a *state.State) {
	if len(a.Tabs) == 0 {
		return
	}
	t := c.Theme()
	ui.Row(c).Height(34).Shrink(0).FillWidth().Padding(0, 8).Gap(6).
		AlignItems(ui.Center).Background(t.Surface).
		BorderWidth(0, 0, 1, 0).BorderColor(t.Border).Children(func() {
		ui.ScrollHorizontal(c).TrackScroll(&a.TabScroll).Grow(1).Children(func() {
			ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
				for _, id := range a.Tabs {
					assetTab(c, a, t, id)
				}
			})
		})
		ui.Box(c).Width(1).Height(16).Background(t.Border)
		tabArrow(c, t, "chevron-left", i18n.T("terminal.tabs.scrollLeft"),
			a.TabScroll.X <= 0, a.ScrollTabsLeft)
		tabArrow(c, t, "chevron-right", i18n.T("terminal.tabs.scrollRight"),
			a.TabScroll.MaxX <= 0 || a.TabScroll.X >= a.TabScroll.MaxX, a.ScrollTabsRight)
	})
}

func tabArrow(c *ui.Context, t *ui.Theme, icon, label string, disabled bool, onClick func()) {
	components.IconButtonWith(c, t, icon, label,
		components.IconButtonOptions{Style: components.IconButtonCompact, Disabled: disabled}, onClick)
}

func assetTab(c *ui.Context, a *state.State, t *ui.Theme, id string) {
	active := a.Selected != nil && a.Selected.ID == id
	protocol := a.HostProtocol(id)
	session := a.SessionFor(id)

	row := ui.Row(c).Height(26).Radius(6).AlignItems(ui.Center)
	if active {
		row = row.Background(t.SurfaceHover).Border(1, t.Border)
	}
	row.Children(func() {
		open := ui.ButtonBase(c).Padding(3, 6).Radius(5).Gap(6).
			OnClick(func() { a.ActivateAssetTab(id) })
		nameColor := t.Text
		switch {
		case session != nil && session.Status == state.TerminalConnecting:
			open = open.Tooltip(i18n.T("terminal.tabs.connecting"))
		case session != nil && !a.SessionLive(session):
			nameColor = t.TextMuted
			open = open.Tooltip(i18n.T("terminal.tabs.closed"))
		}
		open.Children(func() {
			if b := assets.ProtocolBitmap(protocol); b != nil {
				ui.Image(c, b).Size(14, 14)
			}
			ui.Text(c, a.HostLabel(id)).FontSize(theme.TextBodySmall()).
				TextColor(nameColor).SingleLine().MaxWidth(180)
			if session != nil {
				dot := t.Success
				switch {
				case session.Status == state.TerminalConnecting:
					dot = t.Accent
				case !a.SessionLive(session):
					dot = t.TextMuted
				}
				ui.Box(c).Size(6, 6).Radius(3).Background(dot)
			}
		})

		components.IconButtonWith(c, t, "close", i18n.T("terminal.tabs.close"),
			components.IconButtonOptions{Style: components.IconButtonSmall},
			func() { a.CloseAssetTab(id) })
	})
	if active && a.TakeTabScroll(id) {
		row.ScrollIntoView()
	}
}
