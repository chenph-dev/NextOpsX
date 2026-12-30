package winrm

import (
	"github.com/egoist/mygo/ui"

	"nextopsx/i18n"
	"nextopsx/ui/components"
	"nextopsx/ui/state"
	"nextopsx/ui/theme"
)

// Panel is the WinRM PowerShell console for one Windows asset. Commands run
// one at a time through WinRM; the remote process does not persist between
// them, so this is a command console rather than a PTY terminal.
func Panel(c *ui.Context, a *state.State, t *ui.Theme) {
	ui.Column(c).Fill().MinWidth(0).Children(func() {
		if a.WinRM.Status == state.WinRMStatusFailed {
			ui.Row(c).Padding(6, 12).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, i18n.T("winrm.status.failed")).
					FontSize(theme.TextBodySmall()).TextColor(t.Danger)
				if a.WinRM.Info != "" {
					ui.Text(c, a.WinRM.Info).FontSize(theme.TextBodySmall()).
						TextColor(t.Danger).SingleLine()
				}
				components.Button(c, t, i18n.T("winrm.retry"), a.WinRMProbe,
					components.WithSmall())
			})
			ui.Divider(c)
		}
		ui.Scroll(c).TrackScroll(&a.WinRM.Scroll).Grow(1).Children(func() {
			ui.Column(c).Padding(8, 12).Gap(2).Children(func() {
				if len(a.WinRM.Lines) == 0 {
					components.MutedText(c, t, i18n.T("winrm.empty"))
					return
				}
				for _, line := range a.WinRM.Lines {
					color := t.Text
					prefix := ""
					switch line.Stream {
					case "cmd":
						color = t.Accent
						prefix = "PS> "
					case "stderr", "error":
						color = t.Danger
					case "exit":
						color = t.TextMuted
					}
					ui.Text(c, prefix+line.Text).Font("monospace").
						FontSize(theme.TextBodySmall()).TextColor(color).Wrap()
				}
			})
		})
		ui.Divider(c)
		ui.Row(c).Padding(6, 8).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "PS>").Font("monospace").FontSize(theme.TextBodySmall()).
				TextColor(t.Accent)
			c.Key("winrm-command")
			ui.TextInput(c, &a.WinRM.Input).Grow(1).Font("monospace").
				FontSize(theme.TextBodySmall()).
				Placeholder(i18n.T("winrm.placeholder")).
				AutoFocus().
				OnSubmit(a.WinRMRunCommand)
			switch {
			case a.WinRM.Status == state.WinRMStatusConnecting:
				ui.Spinner(c)
				ui.Text(c, i18n.T("winrm.status.connecting")).
					FontSize(theme.TextSmall()).TextColor(t.TextMuted)
			case a.WinRM.Running:
				ui.Spinner(c)
				ui.Text(c, i18n.T("winrm.running")).
					FontSize(theme.TextSmall()).TextColor(t.TextMuted)
			}
		})
	})
}
