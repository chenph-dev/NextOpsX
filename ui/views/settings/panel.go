package settings

import (
	"github.com/egoist/mygo/ui"

	"nextopsx/i18n"
	"nextopsx/ui/assets"
	"nextopsx/ui/components"
	"nextopsx/ui/state"
	"nextopsx/ui/theme"
)

// View is the full-window settings page: a section nav on the left
// and the selected section's content on the right.
func View(c *ui.Context, a *state.State) {
	t := c.Theme()
	ui.Row(c).Fill().Children(func() {
		settingsNav(c, a, t)
		ui.Column(c).Grow(1).FillHeight().MinWidth(0).Children(func() {
			settingsPageHeader(c, a, t)
			switch a.Settings.Tab {
			case state.SettingsGeneral:
				generalSettings(c, a, t)
			case state.SettingsSkills:
				skillsSettings(c, a, t)
			case state.SettingsSnippets:
				snippetsSettings(c, a, t)
			case state.SettingsPolicy:
				policySettings(c, a, t)
			case state.SettingsAudit:
				auditSettings(c, a, t)
			case state.SettingsAbout:
				aboutSettings(c, a, t)
			default:
				modelSettings(c, a, t)
			}
		})
	})
}

const settingsNavWidth float32 = 240

// settingsContentWidth keeps a card column readable and centered without
// overflowing narrow windows.
func settingsContentWidth(c *ui.Context) float32 {
	w, _ := c.Size()
	width := w - settingsNavWidth - 56
	if width > 880 {
		width = 880
	}
	if width < 320 {
		width = 320
	}
	return width
}

func settingsNav(c *ui.Context, a *state.State, t *ui.Theme) {
	ui.Column(c).Width(settingsNavWidth).FillHeight().Background(t.Surface).
		Border(1, t.Border).Children(func() {
		ui.Row(c).Padding(14, 16).Gap(8).AlignItems(ui.Center).Children(func() {
			if s := assets.ObjectSVG("sliders"); s != nil {
				ui.Icon(c, s).Size(16, 16)
			}
			ui.Text(c, "NextOpsX").FontSize(theme.TextLabel()).Bold()
		})
		ui.Row(c).Padding(6, 10).Children(func() {
			components.NavButton(c, t, i18n.T("settings.back"), "back", false, a.CloseSettings)
		})
		ui.Row(c).Padding(14, 8).Children(func() {
			ui.Text(c, i18n.T("settings.title")).FontSize(theme.TextSmall()).TextColor(t.TextMuted)
		})
		ui.Column(c).Padding(6).Gap(2).Children(func() {
			settingsNavItem(c, a, t, state.SettingsGeneral, i18n.T("settings.nav.general"), "sliders")
			settingsNavItem(c, a, t, state.SettingsModel, i18n.T("settings.nav.model"), "cpu")
			settingsNavItem(c, a, t, state.SettingsSkills, i18n.T("settings.nav.skills"), "spark")
			settingsNavItem(c, a, t, state.SettingsSnippets, i18n.T("settings.nav.snippets"), "file")
			settingsNavItem(c, a, t, state.SettingsPolicy, i18n.T("settings.nav.policy"), "shield")
			settingsNavItem(c, a, t, state.SettingsAudit, i18n.T("settings.nav.audit"), "chart")
			settingsNavItem(c, a, t, state.SettingsAbout, i18n.T("settings.nav.about"), "spark")
		})
		ui.Spacer(c)
		ui.Divider(c)
		ui.Row(c).Padding(14, 10).Children(func() {
			ui.Text(c, "NextOpsX").FontSize(theme.TextSmall()).TextColor(t.TextMuted)
		})
	})
}

func settingsNavItem(c *ui.Context, a *state.State, t *ui.Theme, tab state.SettingsTab, label, icon string) {
	components.NavButton(c, t, label, icon, a.Settings.Tab == tab, func() {
		// 点击当前分区不应重新加载，否则会丢掉未保存的编辑。
		if a.Settings.Tab != tab {
			a.OpenSettings(tab)
		}
	})
}

func settingsPageHeader(c *ui.Context, a *state.State, t *ui.Theme) {
	title, icon := settingsSectionMeta(a.Settings.Tab)
	ui.Row(c).Padding(14, 18).Gap(10).AlignItems(ui.Center).Children(func() {
		if s := assets.ObjectSVG(icon); s != nil {
			ui.Icon(c, s).Size(16, 16)
		}
		ui.Text(c, title).FontSize(theme.TextTitle()).Bold()
	})
	ui.Divider(c)
}

func settingsSectionMeta(tab state.SettingsTab) (title, icon string) {
	switch tab {
	case state.SettingsGeneral:
		return i18n.T("settings.nav.general"), "sliders"
	case state.SettingsSkills:
		return i18n.T("settings.nav.skills"), "spark"
	case state.SettingsSnippets:
		return i18n.T("snippets.title"), "file"
	case state.SettingsPolicy:
		return i18n.T("settings.nav.policy"), "shield"
	case state.SettingsAudit:
		return i18n.T("settings.nav.audit"), "chart"
	case state.SettingsAbout:
		return i18n.T("settings.nav.about"), "spark"
	default:
		return i18n.T("settings.nav.model"), "cpu"
	}
}

// settingsCard is a rounded group of settings rows.
func settingsCard(c *ui.Context, t *ui.Theme, fn func()) {
	components.Card(c, t, fn)
}

// settingsRow puts a label on the left and its control on the right.
func settingsRow(c *ui.Context, label string, control func()) {
	components.LabeledRow(c, c.Theme(), label, control)
}

func settingsSectionTitle(c *ui.Context, t *ui.Theme, title string) {
	components.SectionTitle(c, t, title)
}
