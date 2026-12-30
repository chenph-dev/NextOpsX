package settings

import (
	"github.com/egoist/mygo/ui"

	"nextopsx/i18n"
	"nextopsx/ui/components"
	"nextopsx/ui/state"
	"nextopsx/ui/theme"
)

// policySettings is the approval-policy section of the settings page.
func policySettings(c *ui.Context, a *state.State, t *ui.Theme) {
	ui.Column(c).Fill().MinWidth(0).Children(func() {
		ui.Row(c).Padding(8, 14).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, i18n.T("settings.policy.title")).FontSize(theme.TextBody()).Bold()
			ui.Spacer(c)
			components.Button(c, t, i18n.T("settings.policy.reload"), a.LoadApprovalPolicy)
		})
		ui.Divider(c)
		if a.Policy.Loading {
			components.LoadingBlock(c, t, i18n.T("settings.policy.loading")).Grow(1)
			return
		}
		if !a.Policy.Loaded {
			ui.Column(c).Padding(16).Gap(6).Children(func() {
				msg := a.Policy.Err
				if msg == "" {
					msg = i18n.T("settings.policy.notLoaded")
				}
				components.ErrorText(c, msg, t)
				components.Button(c, t, i18n.T("settings.policy.retry"), a.LoadApprovalPolicy)
			})
			return
		}
		ui.Scroll(c).Grow(1).Children(func() {
			ui.Row(c).Justify(ui.Center).Children(func() {
				ui.Column(c).Width(settingsContentWidth(c)).Padding(20, 28).Gap(16).
					Children(func() {
						settingsSectionTitle(c, t, i18n.T("settings.policy.commandApproval"))
						settingsCard(c, t, func() {
							settingsRow(c, i18n.T("settings.policy.autoAllow"), func() {
								ui.Switch(c, &a.Policy.EnableAuto)
							})
						})
						ui.Text(c, i18n.T("settings.policy.autoHint")).
							FontSize(theme.TextBodySmall()).TextColor(t.TextMuted).Wrap()

						settingsSectionTitle(c, t, i18n.T("settings.policy.whitelist"))
						settingsCard(c, t, func() {
							ui.Column(c).Padding(12, 16).Gap(8).Children(func() {
								c.Key("policy-whitelist")
								ui.TextArea(c, &a.Policy.ReadOnly).Height(220).
									Font("monospace").FontSize(theme.TextBodySmall())
								ui.Text(c, i18n.T("settings.policy.whitelistHint")).
									FontSize(theme.TextBodySmall()).TextColor(t.TextMuted).Wrap()
							})
						})

						if a.Policy.Err != "" {
							components.ErrorText(c, a.Policy.Err, t)
						} else if a.Policy.Notice != "" {
							ui.Text(c, a.Policy.Notice).FontSize(theme.TextBody()).TextColor(t.Success).Wrap()
						}
						ui.Row(c).Justify(ui.End).Gap(6).AlignItems(ui.Center).Children(func() {
							components.Button(c, t, i18n.T("settings.policy.clear"), func() {
								a.Policy.ReadOnly = ""
							})
							components.PrimaryButton(c, t, i18n.T("settings.policy.save"),
								a.SaveApprovalPolicy, components.WithDisabled(a.Policy.Saving))
						})
					})
			})
		})
	})
}
