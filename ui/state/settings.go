package state

import (
	"slices"
	"strings"

	"nextopsx/i18n"
	configstore "nextopsx/store/config"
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
type SettingsTab int

const (
	SettingsGeneral SettingsTab = iota
	SettingsModel
	SettingsSkills
	SettingsSnippets
	SettingsPolicy
	SettingsAudit
	SettingsAbout
)

// SettingsState is the global settings page.
type SettingsState struct {
	Tab    SettingsTab
	Notice string

	// 通用：界面偏好。
	Theme         string // system | light | dark
	ThemeIndex    int    // 0 system, 1 light, 2 dark（Segmented 的绑定值）
	Scale         int    // 界面缩放百分比：90/100/110/125
	ScaleIndex    int    // Scales 的下标（Segmented 的绑定值）
	Language      string // zh-CN | en-US
	LanguageIndex int    // i18n.Languages 的下标（Segmented 的绑定值）
	UISaving      bool
	UIErr         string
	DataDir       string

	// 关于分区：版本与自动更新。
	About AboutState

	// 模型分区：供应商列表与编辑草稿。
	Providers        []configstore.AIProvider
	ProvidersLoading bool
	ProvidersErr     string
	SelectedProvider string
	Draft            configstore.AIProvider
	DraftIsNew       bool
	DraftLoading     bool
	DraftSaving      bool
	ConfirmDelete    string // 待确认删除的供应商 ID

	providerSeq uint64
	draftSeq    uint64
}

// OpenSettings switches the window to the settings page and selects tab.
func (a *State) OpenSettings(tab SettingsTab) {
	a.View = ViewSettings
	a.Settings.Tab = tab
	a.Settings.Notice = ""
	switch tab {
	case SettingsModel:
		a.LoadAIProviders()
	case SettingsSkills:
		a.LoadSkills()
	case SettingsSnippets:
		a.LoadSnippets()
	case SettingsPolicy:
		a.LoadApprovalPolicy()
	case SettingsAudit:
		a.LoadAudit()
	case SettingsAbout:
		a.LoadAbout()
	}
}

// CloseSettings returns to the asset view.
func (a *State) CloseSettings() {
	a.View = ViewAssets
	a.Settings.Notice = ""
}

// ThemeIndex maps a theme to the segmented control's index.
func ThemeIndex(theme string) int {
	switch configstore.NormalizeTheme(theme) {
	case configstore.ThemeLight:
		return 1
	case configstore.ThemeDark:
		return 2
	default:
		return 0
	}
}

// ThemeAt maps a segmented control index to a theme.
func ThemeAt(index int) string {
	switch index {
	case 1:
		return configstore.ThemeLight
	case 2:
		return configstore.ThemeDark
	default:
		return configstore.ThemeSystem
	}
}

// ScaleIndex maps a scale percentage to the segmented control's index.
func ScaleIndex(scale int) int {
	scale = configstore.NormalizeScale(scale)
	for i, s := range configstore.Scales {
		if s == scale {
			return i
		}
	}
	return 1 // 100%
}

// ScaleAt maps a segmented control index to a scale percentage.
func ScaleAt(index int) int {
	if index >= 0 && index < len(configstore.Scales) {
		return configstore.Scales[index]
	}
	return configstore.ScaleDefault
}

// SetTheme applies a theme immediately and persists it.
func (a *State) SetTheme(theme string) {
	theme = configstore.NormalizeTheme(theme)
	a.Settings.Theme = theme
	a.Settings.ThemeIndex = ThemeIndex(theme)
	a.Settings.UIErr = ""
	if a.applyTheme != nil {
		a.applyTheme(theme)
	}
	a.invalidateEditor()
	a.saveUIPrefs()
}

// SetScale applies a UI scale immediately and persists it.
func (a *State) SetScale(scale int) {
	scale = configstore.NormalizeScale(scale)
	a.Settings.Scale = scale
	a.Settings.ScaleIndex = ScaleIndex(scale)
	a.Settings.UIErr = ""
	a.invalidateEditor()
	a.saveUIPrefs()
}

// SetLanguage switches the UI language immediately and persists it. Views
// rebuild every frame; the menu and tray are rebuilt through the hook main
// installs.
func (a *State) SetLanguage(lang string) {
	lang = configstore.NormalizeLanguage(lang)
	a.Settings.Language = lang
	a.Settings.LanguageIndex = i18n.LangIndex(i18n.Lang(lang))
	a.Settings.UIErr = ""
	i18n.SetLanguage(i18n.Lang(lang))
	a.syncHostFormLabels()
	a.invalidateEditor()
	a.saveUIPrefs()
	if a.rebuildChrome != nil {
		a.rebuildChrome()
	}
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

// LoadAIProviders refreshes the provider list.
func (a *State) LoadAIProviders() {
	a.Settings.providerSeq++
	seq := a.Settings.providerSeq
	a.Settings.ProvidersLoading = true
	a.Settings.ProvidersErr = ""
	if a.Backend == nil {
		a.Settings.ProvidersLoading = false
		a.Settings.ProvidersErr = i18n.T("settings.err.backendNotInitialized")
		return
	}
	b := a.Backend
	go func() {
		list, err := b.AI.ListAIProviders()
		a.Post(func() {
			if seq != a.Settings.providerSeq {
				return
			}
			a.Settings.ProvidersLoading = false
			if err != nil {
				a.Settings.ProvidersErr = i18n.Tf("settings.err.loadProvidersFailed", err.Error())
				return
			}
			a.Settings.Providers = list
			if a.Settings.SelectedProvider != "" && !providerExists(list, a.Settings.SelectedProvider) {
				a.Settings.SelectedProvider = ""
				a.Settings.Draft = configstore.AIProvider{}
				a.Settings.DraftIsNew = false
			}
			if a.Settings.SelectedProvider == "" && !a.Settings.DraftIsNew && len(list) > 0 {
				a.SelectAIProvider(defaultProviderID(list))
			}
		})
	}()
}

// SelectAIProvider loads one provider into the editor.
func (a *State) SelectAIProvider(id string) {
	if id == "" {
		return
	}
	if a.Backend == nil {
		a.Settings.ProvidersErr = i18n.T("settings.err.backendNotInitialized")
		return
	}
	a.Settings.draftSeq++
	seq := a.Settings.draftSeq
	a.Settings.SelectedProvider = id
	a.Settings.DraftIsNew = false
	a.Settings.DraftLoading = true
	a.Settings.ProvidersErr = ""
	b := a.Backend
	go func() {
		p, err := b.AI.GetAIProvider(id)
		a.Post(func() {
			if seq != a.Settings.draftSeq || a.Settings.SelectedProvider != id {
				return
			}
			a.Settings.DraftLoading = false
			if err != nil {
				a.Settings.ProvidersErr = i18n.Tf("settings.err.loadProvidersFailed", err.Error())
				// 清掉旧草稿，避免把另一个供应商的数据保存到当前选中项。
				a.Settings.Draft = configstore.AIProvider{ID: id}
				return
			}
			a.Settings.Draft = p
		})
	}()
}

// NewAIProvider starts an empty provider draft.
func (a *State) NewAIProvider() {
	a.Settings.draftSeq++
	a.Settings.SelectedProvider = ""
	a.Settings.DraftIsNew = true
	a.Settings.DraftLoading = false
	a.Settings.DraftSaving = false
	a.Settings.ProvidersErr = ""
	a.Settings.Draft = configstore.AIProvider{Protocol: "openai"}
}

// CancelNewAIProvider discards an unsaved new-provider draft.
func (a *State) CancelNewAIProvider() {
	a.Settings.draftSeq++
	a.Settings.DraftIsNew = false
	a.Settings.Draft = configstore.AIProvider{}
	a.Settings.ProvidersErr = ""
}

// SaveAIProvider creates or updates the provider draft.
func (a *State) SaveAIProvider() {
	d := a.Settings.Draft
	d.Name = strings.TrimSpace(d.Name)
	d.Protocol = strings.TrimSpace(d.Protocol)
	d.Model = strings.TrimSpace(d.Model)
	d.BaseURL = strings.TrimSpace(d.BaseURL)
	d.APIKey = strings.TrimSpace(d.APIKey)
	a.Settings.Notice = ""
	if d.Name == "" || d.Protocol == "" || d.Model == "" {
		a.Settings.ProvidersErr = i18n.T("settings.err.providerRequired")
		return
	}
	if a.Backend == nil {
		a.Settings.ProvidersErr = i18n.T("settings.err.backendNotInitialized")
		return
	}
	a.Settings.ProvidersErr = ""
	a.Settings.DraftSaving = true
	isNew := a.Settings.DraftIsNew
	if !isNew && (d.ID == "" || d.ID != a.Settings.SelectedProvider) {
		a.Settings.DraftSaving = false
		a.Settings.ProvidersErr = i18n.T("settings.err.providerNotLoaded")
		return
	}
	// 保存期间用户可能切换/新建了草稿；用序号判断是否还应回填编辑区。
	draftSeq := a.Settings.draftSeq
	b := a.Backend
	go func() {
		id := d.ID
		var err error
		if isNew {
			id, err = b.AI.CreateAIProvider(d)
		} else {
			err = b.AI.UpdateAIProvider(d)
		}
		a.Post(func() {
			a.Settings.DraftSaving = false
			if err != nil {
				a.Settings.ProvidersErr = i18n.Tf("settings.err.saveProviderFailed", err.Error())
				return
			}
			a.Settings.Notice = i18n.T("settings.err.providerSaved")
			a.LoadAIProviders()
			if draftSeq == a.Settings.draftSeq {
				a.Settings.DraftIsNew = false
				a.Settings.SelectedProvider = id
				a.SelectAIProvider(id)
			}
			a.refreshAIProviderContext()
		})
	}()
}

// OpenDeleteAIProvider asks for confirmation before deleting a provider.
func (a *State) OpenDeleteAIProvider(id string) {
	if id != "" {
		a.Settings.ConfirmDelete = id
	}
}

// ConfirmDeleteAIProvider deletes the confirmed provider.
func (a *State) ConfirmDeleteAIProvider() {
	id := a.Settings.ConfirmDelete
	if id == "" || a.Backend == nil {
		return
	}
	b := a.Backend
	go func() {
		err := b.AI.DeleteAIProvider(id)
		a.Post(func() {
			a.Settings.ConfirmDelete = ""
			if err != nil {
				a.Settings.ProvidersErr = i18n.Tf("settings.err.deleteProviderFailed", err.Error())
				return
			}
			a.Settings.Notice = i18n.T("settings.err.providerDeleted")
			if a.Settings.SelectedProvider == id {
				a.Settings.SelectedProvider = ""
				a.Settings.Draft = configstore.AIProvider{}
				a.Settings.DraftIsNew = false
			}
			a.LoadAIProviders()
			a.refreshAIProviderContext()
		})
	}()
}

// SetDefaultAIProvider marks id as the default for new conversations.
func (a *State) SetDefaultAIProvider(id string) {
	if id == "" || a.Backend == nil {
		return
	}
	b := a.Backend
	go func() {
		err := b.AI.SetDefaultAIProvider(id)
		a.Post(func() {
			if err != nil {
				a.Settings.ProvidersErr = i18n.Tf("settings.err.setDefaultProviderFailed", err.Error())
				return
			}
			a.Settings.Notice = i18n.T("settings.err.defaultProviderSet")
			a.LoadAIProviders()
			if a.Settings.SelectedProvider != "" {
				a.SelectAIProvider(a.Settings.SelectedProvider)
			}
			a.refreshAIProviderContext()
		})
	}()
}

// refreshAIProviderContext re-reads the current conversation's provider after
// the provider list changed (delete, default switch, model edit).
func (a *State) refreshAIProviderContext() {
	sid := a.AI.SessionID
	if sid == "" || a.Backend == nil {
		return
	}
	a.AI.providerSeq++
	seq := a.AI.providerSeq
	b := a.Backend
	go func() {
		prov, provErr := b.AI.ProviderForConversation(sid)
		list, listErr := b.AI.ListAIProviders()
		a.Post(func() {
			if a.AI.SessionID != sid || seq != a.AI.providerSeq {
				return
			}
			if listErr == nil {
				a.AI.Providers = list
			}
			// 用户正在切换供应商时，以用户的显式选择为准。
			if !a.AI.switching {
				a.applyAIProvider(prov, provErr == nil)
			}
		})
	}()
}

func providerExists(list []configstore.AIProvider, id string) bool {
	for _, p := range list {
		if p.ID == id {
			return true
		}
	}
	return false
}

func defaultProviderID(list []configstore.AIProvider) string {
	for _, p := range list {
		if p.IsDefault {
			return p.ID
		}
	}
	if len(list) > 0 {
		return list[0].ID
	}
	return ""
}
