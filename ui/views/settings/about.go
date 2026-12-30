package settings

import (
	"github.com/egoist/mygo/ui"

	"nextopsx/i18n"
	"nextopsx/ui/components"
	"nextopsx/ui/primitives/markdown"
	"nextopsx/ui/state"
	"nextopsx/ui/theme"
)

// aboutSettings is the settings page's About section: version and automatic
// updates.
func aboutSettings(c *ui.Context, a *state.State, t *ui.Theme) {
	about := a.Settings.About
	ui.Scroll(c).Grow(1).Children(func() {
		ui.Row(c).Justify(ui.Center).Children(func() {
			ui.Column(c).Width(settingsContentWidth(c)).Padding(20, 28).Gap(16).Children(func() {
				settingsSectionTitle(c, t, i18n.T("settings.about.title"))
				settingsCard(c, t, func() {
					settingsRow(c, i18n.T("settings.about.version"), func() {
						ui.Text(c, about.Version).FontSize(theme.TextBody()).TextColor(t.TextMuted)
					})
					ui.Divider(c)
					settingsRow(c, i18n.T("settings.about.updates"), func() {
						ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
							if !about.Enabled {
								ui.Text(c, i18n.T("settings.about.disabled")).
									FontSize(theme.TextBodySmall()).TextColor(t.Warning)
							} else {
								aboutStatusText(c, about, t)
							}
							if about.Enabled && !about.Installed {
								components.Button(c, t, i18n.T("settings.about.check"),
									a.CheckForUpdates, components.WithDisabled(about.Checking || about.Installing))
							}
							if about.Available {
								components.PrimaryButton(c, t, i18n.T("settings.about.install"),
									a.InstallUpdate, components.WithDisabled(about.Installing))
							}
							if about.Installed {
								components.PrimaryButton(c, t, i18n.T("settings.about.relaunch"),
									a.RelaunchApp)
							}
						})
					})
				})

				if !about.Enabled {
					ui.Text(c, i18n.T("settings.about.disabledHint")).
						FontSize(theme.TextBodySmall()).TextColor(t.TextMuted).Wrap()
				}
				if about.Err != "" {
					components.ErrorText(c, about.Err, t)
				}
				if about.Installing {
					ui.Column(c).Gap(6).Children(func() {
						ui.Text(c, i18n.T("settings.about.installing")).
							FontSize(theme.TextBodySmall()).TextColor(t.TextMuted)
						if pct := a.UpdatePercent(); pct >= 0 {
							ui.Progress(c, float64(pct)/100)
							ui.Text(c, i18n.Tf("settings.about.progress", pct)).
								FontSize(theme.TextBodySmall()).TextColor(t.TextMuted)
						}
					})
				}

				if about.Available && about.Notes != "" {
					settingsSectionTitle(c, t, i18n.T("settings.about.notes"))
					settingsCard(c, t, func() {
						ui.Column(c).Padding(12, 16).Children(func() {
							markdown.View(c, about.Notes)
						})
					})
				}
			})
		})
	})
}

// aboutStatusText shows the update state next to the action buttons.
func aboutStatusText(c *ui.Context, about state.AboutState, t *ui.Theme) {
	switch {
	case about.Checking:
		ui.Spinner(c)
		ui.Text(c, i18n.T("settings.about.checking")).
			FontSize(theme.TextBodySmall()).TextColor(t.TextMuted)
	case about.Available:
		ui.Text(c, i18n.Tf("settings.about.available", about.Latest)).
			FontSize(theme.TextBodySmall()).TextColor(t.Accent)
	case about.Installed:
		ui.Text(c, i18n.T("settings.about.installed")).
			FontSize(theme.TextBodySmall()).TextColor(t.Success)
	case about.Checked && about.Err == "":
		ui.Text(c, i18n.T("settings.about.upToDate")).
			FontSize(theme.TextBodySmall()).TextColor(t.TextMuted)
	}
}
