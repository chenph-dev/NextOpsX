package hosts

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"nextopsx/i18n"
	"nextopsx/ui/components"
	"nextopsx/ui/state"
	"nextopsx/ui/theme"
)

// Welcome shows the empty state, a selected folder, or a selected host with
// its actions.
func Welcome(c *ui.Context, a *state.State) {
	t := c.Theme()
	ui.Column(c).Fill().Padding(32).Gap(12).AlignItems(ui.Start).Children(func() {
		if a.Hosts.Err != "" {
			components.ErrorText(c, a.Hosts.Err, t)
		}
		n := a.Selected
		if n == nil {
			ui.Text(c, i18n.T("welcome.empty.select")).FontSize(theme.TextLarge()).TextColor(t.TextMuted)
			ui.Text(c, i18n.T("welcome.empty.hint")).
				FontSize(theme.TextBody()).TextColor(t.TextMuted)
			ui.Row(c).Gap(8).Children(func() {
				components.PrimaryButton(c, t, i18n.T("welcome.newAsset"), a.OpenNewHostForm)
				components.Button(c, t, i18n.T("welcome.newFolder"), a.OpenNewFolderForm)
			})
			return
		}

		if n.NodeType == "folder" {
			ui.Text(c, n.Name).FontSize(theme.TextDisplay()).Bold()
			ui.Text(c, i18n.Tf("welcome.folder.subtitle", len(n.Children))).
				TextColor(t.TextMuted)
			ui.Text(c, i18n.T("welcome.folder.hint")).
				FontSize(theme.TextBody()).TextColor(t.TextMuted)
			return
		}

		if a.IsRedisProtocol(n.Protocol) || a.IsESProtocol(n.Protocol) {
			ui.Row(c).Grow(1).FillWidth().Center().Children(func() {
				ui.Column(c).Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Text(c, i18n.T("welcome.workbench.openHint")).
						FontSize(theme.TextSubtitle()).TextColor(t.TextMuted)
					ui.Text(c, a.HostProtocolName(n.Protocol)).
						FontSize(theme.TextBodySmall()).TextColor(t.TextMuted)
				})
			})
			return
		}

		if a.IsSQLProtocol(n.Protocol) {
			meta := a.HostProtocolName(n.Protocol)
			if db := a.DBDatabaseLabel(); db != "" {
				meta += " · " + db
			}
			ui.Row(c).Grow(1).FillWidth().Center().Children(func() {
				ui.Column(c).Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Text(c, i18n.T("welcome.db.openHint")).
						FontSize(theme.TextSubtitle()).TextColor(t.TextMuted)
					ui.Text(c, meta).FontSize(theme.TextBodySmall()).TextColor(t.TextMuted)
				})
			})
			return
		}

		if a.IsSSHProtocol(n.Protocol) {
			session := a.SessionFor(n.ID)
			ui.Row(c).Grow(1).FillWidth().Center().Children(func() {
				ui.Column(c).Gap(6).AlignItems(ui.Center).Children(func() {
					if session != nil && session.Status == state.TerminalConnecting {
						ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
							ui.Spinner(c)
							ui.Text(c, i18n.T("welcome.connecting")).TextColor(t.TextMuted)
						})
						return
					}
					if session != nil && session.Status == state.TerminalClosed {
						if session.Err != "" {
							ui.Text(c, session.Err).FontSize(theme.TextBody()).TextColor(t.Danger).Wrap()
						} else {
							ui.Text(c, i18n.T("terminal.disconnected")).
								FontSize(theme.TextBody()).TextColor(t.TextMuted)
						}
						ui.Button(c, i18n.T("terminal.tabs.reconnect")).OnClick(func() { a.Connect(n) })
						return
					}
					ui.Text(c, i18n.T("welcome.host.openHint")).
						FontSize(theme.TextSubtitle()).TextColor(t.TextMuted)
					ui.Text(c, i18n.Tf("welcome.host.meta",
						a.HostProtocolName(n.Protocol), a.AuthDisplay(n.AuthType), a.AutoApproveDisplay(n.AutoApprove))).
						FontSize(theme.TextBodySmall()).TextColor(t.TextMuted)
				})
			})
			return
		}

		if a.IsWinRMProtocol(n.Protocol) {
			ui.Row(c).Grow(1).FillWidth().Center().Children(func() {
				ui.Column(c).Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Text(c, i18n.T("welcome.winrm.openHint")).
						FontSize(theme.TextSubtitle()).TextColor(t.TextMuted)
					ui.Text(c, a.HostProtocolName(n.Protocol)).
						FontSize(theme.TextBodySmall()).TextColor(t.TextMuted)
				})
			})
			return
		}

		ui.Text(c, n.Name).FontSize(theme.TextDisplay()).Bold()
		ui.Text(c, fmt.Sprintf("%s@%s:%d", n.User, n.Addr, n.Port)).
			TextColor(t.TextMuted)
		ui.Text(c, i18n.Tf("welcome.host.meta",
			a.HostProtocolName(n.Protocol), a.AuthDisplay(n.AuthType), a.AutoApproveDisplay(n.AutoApprove))).
			FontSize(theme.TextBody()).TextColor(t.TextMuted)
		// connection/RDP errors are shown once in Shell's header strip.
	})
}
