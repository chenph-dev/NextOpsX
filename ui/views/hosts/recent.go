package hosts

import (
	"github.com/egoist/mygo/ui"

	"nextopsx/i18n"
	hoststore "nextopsx/store/hosts"
	"nextopsx/ui/assets"
	"nextopsx/ui/state"
	"nextopsx/ui/theme"
)

// RecentPopover builds the panel of the sidebar header's recent-assets
// button: choosing an asset opens it directly.
func RecentPopover(c *ui.Context, a *state.State) {
	t := c.Theme()
	items := a.RecentAssets()
	ui.Column(c).Width(240).Gap(2).Children(func() {
		ui.Row(c).Padding(2, 4, 4, 4).Gap(5).AlignItems(ui.Center).Children(func() {
			if s := assets.SVG("clock"); s != nil {
				ui.Icon(c, s).Size(theme.TinyIconSizeValue(), theme.TinyIconSizeValue()).
					TextColor(t.TextMuted)
			}
			ui.Text(c, i18n.T("hosts.recent.title")).FontSize(theme.TextSmall()).
				TextColor(t.TextMuted)
		})
		if len(items) == 0 {
			ui.Text(c, i18n.T("hosts.recent.empty")).FontSize(theme.TextBodySmall()).
				TextColor(t.TextMuted).Padding(6, 4)
			return
		}
		for _, n := range items {
			recentAssetRow(c, a, n, t)
		}
	})
}

func recentAssetRow(c *ui.Context, a *state.State, n *hoststore.TreeNode, t *ui.Theme) {
	selected := a.Selected != nil && a.Selected.ID == n.ID
	row := ui.Row(c).Padding(5, 7).Gap(8).Radius(theme.RadiusMedium()).
		AlignItems(ui.Center).Cursor(ui.CursorPointer).
		Tooltip(i18n.Tf("hosts.tooltip.protocol", a.HostProtocolName(n.Protocol)))
	if selected {
		row = row.Background(t.Accent.Alpha(0.16))
	} else if row.Hovered() {
		row = row.Background(t.SurfaceHover)
	}
	row.OnClick(func() {
		a.Hosts.RecentOpen = false
		a.OpenAsset(n)
	})
	row.Children(func() {
		hostTreeIcon(c, n)
		text := ui.Text(c, n.Name).FontSize(theme.TextBodySmall()).SingleLine().
			Grow(1).MinWidth(0)
		if selected {
			text.Bold().TextColor(t.Accent)
		}
		ui.Text(c, a.HostProtocolName(n.Protocol)).FontSize(theme.TextCaption()).
			TextColor(t.TextMuted).SingleLine()
	})
}
