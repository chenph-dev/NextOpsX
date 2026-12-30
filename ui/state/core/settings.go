package core

import (
	"slices"

	"nextopsx/i18n"
	"nextopsx/service/backend"
	configstore "nextopsx/store/config"
	"nextopsx/ui/state/settings"
)

// MainView is the window's top-level view.
type MainView int

const (
	// ViewAssets is the asset tree plus the workbench/AI panel.
	ViewAssets MainView = iota
	// ViewSettings is the full-window settings page.
	ViewSettings
)

// SettingsTab identifies a section of the settings page.
type SettingsTab = settings.SettingsTab

const (
	SettingsGeneral  = settings.SettingsGeneral
	SettingsModel    = settings.SettingsModel
	SettingsSkills   = settings.SettingsSkills
	SettingsSnippets = settings.SettingsSnippets
	SettingsPolicy   = settings.SettingsPolicy
	SettingsAudit    = settings.SettingsAudit
	SettingsAbout    = settings.SettingsAbout
)

// SettingsState is the global settings page.
type SettingsState = settings.State

type settingsEnv struct{ a *State }

func (e settingsEnv) Backend() *backend.Backend { return e.a.Backend }
func (e settingsEnv) Post(fn func())            { e.a.Post(fn) }
func (e settingsEnv) EnterSettingsView()        { e.a.View = ViewSettings }
func (e settingsEnv) ExitSettingsView()         { e.a.View = ViewAssets }
func (e settingsEnv) OnOpenTab(tab SettingsTab) {
	switch tab {
	case SettingsModel:
		e.a.LoadAIProviders()
	case SettingsSkills:
		e.a.LoadSkills()
	case SettingsSnippets:
		e.a.LoadSnippets()
	case SettingsPolicy:
		e.a.LoadApprovalPolicy()
	case SettingsAudit:
		e.a.LoadAudit()
	case SettingsAbout:
		e.a.LoadAbout()
	}
}
func (e settingsEnv) ApplyTheme(theme string) {
	if e.a.applyTheme != nil {
		e.a.applyTheme(theme)
	}
}
func (e settingsEnv) SyncHostFormLabels() { e.a.syncHostFormLabels() }
func (e settingsEnv) InvalidateEditor()   { e.a.invalidateEditor() }
func (e settingsEnv) SaveUIPrefs()        { e.a.saveUIPrefs() }
func (e settingsEnv) RebuildChrome() {
	if e.a.rebuildChrome != nil {
		e.a.rebuildChrome()
	}
}
func (e settingsEnv) RefreshAIProviderContext() { e.a.refreshAIProviderContext() }

func (a *State) bindSettings() { a.Settings.Bind(settingsEnv{a}) }

// OpenSettings switches the window to the settings page and selects tab.
func (a *State) OpenSettings(tab SettingsTab) {
	a.bindSettings()
	a.Settings.Open(tab)
}

// CloseSettings returns to the asset view.
func (a *State) CloseSettings() {
	a.bindSettings()
	a.Settings.Close()
}

// ThemeIndex maps a theme to the segmented control's index.
func ThemeIndex(theme string) int { return settings.ThemeIndex(theme) }

// ThemeAt maps a segmented control index to a theme.
func ThemeAt(index int) string { return settings.ThemeAt(index) }

// ScaleIndex maps a scale percentage to the segmented control's index.
func ScaleIndex(scale int) int { return settings.ScaleIndex(scale) }

// ScaleAt maps a segmented control index to a scale percentage.
func ScaleAt(index int) int { return settings.ScaleAt(index) }

func (a *State) SetTheme(theme string) {
	a.bindSettings()
	a.Settings.SetTheme(theme)
}
func (a *State) SetScale(scale int) {
	a.bindSettings()
	a.Settings.SetScale(scale)
}
func (a *State) SetLanguage(lang string) {
	a.bindSettings()
	a.Settings.SetLanguage(lang)
}

// saveUIPrefs persists theme and scale. While a save is in flight the latest
// values are queued, so the last click wins.
func (a *State) saveUIPrefs() {
	if a.Backend == nil || a.Settings.UISaving {
		return
	}
	a.Settings.UISaving = true
	prefs := configstore.UISettings{
		Theme:          a.Settings.Theme,
		Scale:          a.Settings.Scale,
		Language:       a.Settings.Language,
		AIOpen:         a.Layout.AIOpen,
		AIHeight:       int(a.AIDrawerHeight()),
		SFTPOpen:       a.Layout.SFTPOpen,
		SFTPWidth:      int(a.SFTPDrawerWidth()),
		LastAssetID:    a.lastAssetID,
		RecentAssetIDs: slices.Clone(a.recentAssets),
	}
	a.writes.Add(1)
	b := a.Backend
	go func() {
		err := b.Settings.SaveUISettings(prefs)
		a.writes.Done()
		a.Post(func() {
			a.Settings.UISaving = false
			if err != nil {
				a.Settings.UIErr = i18n.Tf("settings.general.saveFailed", err.Error())
			} else {
				a.Settings.UIErr = ""
			}
			if a.Settings.Theme != prefs.Theme || a.Settings.Scale != prefs.Scale ||
				a.Settings.Language != prefs.Language ||
				a.Layout.AIOpen != prefs.AIOpen ||
				int(a.AIDrawerHeight()) != prefs.AIHeight ||
				a.Layout.SFTPOpen != prefs.SFTPOpen ||
				int(a.SFTPDrawerWidth()) != prefs.SFTPWidth ||
				a.lastAssetID != prefs.LastAssetID ||
				!slices.Equal(a.recentAssets, prefs.RecentAssetIDs) {
				a.saveUIPrefs()
			}
		})
	}()
}

func (a *State) LoadAIProviders() {
	a.bindSettings()
	a.Settings.LoadAIProviders()
}
func (a *State) SelectAIProvider(id string) {
	a.bindSettings()
	a.Settings.SelectAIProvider(id)
}
func (a *State) NewAIProvider() {
	a.bindSettings()
	a.Settings.NewAIProvider()
}
func (a *State) CancelNewAIProvider() {
	a.bindSettings()
	a.Settings.CancelNewAIProvider()
}
func (a *State) SaveAIProvider() {
	a.bindSettings()
	a.Settings.SaveAIProvider()
}
func (a *State) OpenDeleteAIProvider(id string) {
	a.Settings.OpenDeleteAIProvider(id)
}
func (a *State) ConfirmDeleteAIProvider() {
	a.bindSettings()
	a.Settings.ConfirmDeleteAIProvider()
}
func (a *State) SetDefaultAIProvider(id string) {
	a.bindSettings()
	a.Settings.SetDefaultAIProvider(id)
}
