// Package settings holds the settings page state: UI preferences and AI
// provider configuration.
package settings

import (
	"strings"

	"nextopsx/i18n"
	"nextopsx/service/backend"
	configstore "nextopsx/store/config"
	"nextopsx/ui/state/about"
)

// Env is the host State surface the settings page needs.
type Env interface {
	Backend() *backend.Backend
	Post(fn func())
	EnterSettingsView()
	ExitSettingsView()
	OnOpenTab(tab SettingsTab)
	ApplyTheme(theme string)
	SyncHostFormLabels()
	InvalidateEditor()
	SaveUIPrefs()
	RebuildChrome()
	RefreshAIProviderContext()
}

// Bind sets the host environment for subsequent actions.
func (s *State) Bind(env Env) { s.env = env }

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

// State is the global settings page.
type State struct {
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
	About about.State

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

	env Env
}

// Open switches the window to the settings page and selects tab.
func (s *State) Open(tab SettingsTab) {
	s.env.EnterSettingsView()
	s.Tab = tab
	s.Notice = ""
	s.env.OnOpenTab(tab)
}

// Close returns to the asset view.
func (s *State) Close() {
	s.env.ExitSettingsView()
	s.Notice = ""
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
func (s *State) SetTheme(theme string) {
	theme = configstore.NormalizeTheme(theme)
	s.Theme = theme
	s.ThemeIndex = ThemeIndex(theme)
	s.UIErr = ""
	s.env.ApplyTheme(theme)
	s.env.InvalidateEditor()
	s.env.SaveUIPrefs()
}

// SetScale applies a UI scale immediately and persists it.
func (s *State) SetScale(scale int) {
	scale = configstore.NormalizeScale(scale)
	s.Scale = scale
	s.ScaleIndex = ScaleIndex(scale)
	s.UIErr = ""
	s.env.InvalidateEditor()
	s.env.SaveUIPrefs()
}

// SetLanguage switches the UI language immediately and persists it. Views
// rebuild every frame; the menu and tray are rebuilt through the hook main
// installs.
func (s *State) SetLanguage(lang string) {
	lang = configstore.NormalizeLanguage(lang)
	s.Language = lang
	s.LanguageIndex = i18n.LangIndex(i18n.Lang(lang))
	s.UIErr = ""
	i18n.SetLanguage(i18n.Lang(lang))
	s.env.SyncHostFormLabels()
	s.env.InvalidateEditor()
	s.env.SaveUIPrefs()
	s.env.RebuildChrome()
}

// LoadAIProviders refreshes the provider list.
func (s *State) LoadAIProviders() {
	s.providerSeq++
	seq := s.providerSeq
	s.ProvidersLoading = true
	s.ProvidersErr = ""
	if s.env.Backend() == nil {
		s.ProvidersLoading = false
		s.ProvidersErr = i18n.T("settings.err.backendNotInitialized")
		return
	}
	b := s.env.Backend()
	go func() {
		list, err := b.AI.ListAIProviders()
		s.env.Post(func() {
			if seq != s.providerSeq {
				return
			}
			s.ProvidersLoading = false
			if err != nil {
				s.ProvidersErr = i18n.Tf("settings.err.loadProvidersFailed", err.Error())
				return
			}
			s.Providers = list
			if s.SelectedProvider != "" && !providerExists(list, s.SelectedProvider) {
				s.SelectedProvider = ""
				s.Draft = configstore.AIProvider{}
				s.DraftIsNew = false
			}
			if s.SelectedProvider == "" && !s.DraftIsNew && len(list) > 0 {
				s.SelectAIProvider(defaultProviderID(list))
			}
		})
	}()
}

// SelectAIProvider loads one provider into the editor.
func (s *State) SelectAIProvider(id string) {
	if id == "" {
		return
	}
	if s.env.Backend() == nil {
		s.ProvidersErr = i18n.T("settings.err.backendNotInitialized")
		return
	}
	s.draftSeq++
	seq := s.draftSeq
	s.SelectedProvider = id
	s.DraftIsNew = false
	s.DraftLoading = true
	s.ProvidersErr = ""
	b := s.env.Backend()
	go func() {
		p, err := b.AI.GetAIProvider(id)
		s.env.Post(func() {
			if seq != s.draftSeq || s.SelectedProvider != id {
				return
			}
			s.DraftLoading = false
			if err != nil {
				s.ProvidersErr = i18n.Tf("settings.err.loadProvidersFailed", err.Error())
				// 清掉旧草稿，避免把另一个供应商的数据保存到当前选中项。
				s.Draft = configstore.AIProvider{ID: id}
				return
			}
			s.Draft = p
		})
	}()
}

// NewAIProvider starts an empty provider draft.
func (s *State) NewAIProvider() {
	s.draftSeq++
	s.SelectedProvider = ""
	s.DraftIsNew = true
	s.DraftLoading = false
	s.DraftSaving = false
	s.ProvidersErr = ""
	s.Draft = configstore.AIProvider{Protocol: "openai"}
}

// CancelNewAIProvider discards an unsaved new-provider draft.
func (s *State) CancelNewAIProvider() {
	s.draftSeq++
	s.DraftIsNew = false
	s.Draft = configstore.AIProvider{}
	s.ProvidersErr = ""
}

// SaveAIProvider creates or updates the provider draft.
func (s *State) SaveAIProvider() {
	d := s.Draft
	d.Name = strings.TrimSpace(d.Name)
	d.Protocol = strings.TrimSpace(d.Protocol)
	d.Model = strings.TrimSpace(d.Model)
	d.BaseURL = strings.TrimSpace(d.BaseURL)
	d.APIKey = strings.TrimSpace(d.APIKey)
	s.Notice = ""
	if d.Name == "" || d.Protocol == "" || d.Model == "" {
		s.ProvidersErr = i18n.T("settings.err.providerRequired")
		return
	}
	if s.env.Backend() == nil {
		s.ProvidersErr = i18n.T("settings.err.backendNotInitialized")
		return
	}
	s.ProvidersErr = ""
	s.DraftSaving = true
	isNew := s.DraftIsNew
	if !isNew && (d.ID == "" || d.ID != s.SelectedProvider) {
		s.DraftSaving = false
		s.ProvidersErr = i18n.T("settings.err.providerNotLoaded")
		return
	}
	// 保存期间用户可能切换/新建了草稿；用序号判断是否还应回填编辑区。
	draftSeq := s.draftSeq
	b := s.env.Backend()
	go func() {
		id := d.ID
		var err error
		if isNew {
			id, err = b.AI.CreateAIProvider(d)
		} else {
			err = b.AI.UpdateAIProvider(d)
		}
		s.env.Post(func() {
			s.DraftSaving = false
			if err != nil {
				s.ProvidersErr = i18n.Tf("settings.err.saveProviderFailed", err.Error())
				return
			}
			s.Notice = i18n.T("settings.err.providerSaved")
			s.LoadAIProviders()
			if draftSeq == s.draftSeq {
				s.DraftIsNew = false
				s.SelectedProvider = id
				s.SelectAIProvider(id)
			}
			s.env.RefreshAIProviderContext()
		})
	}()
}

// OpenDeleteAIProvider asks for confirmation before deleting a provider.
func (s *State) OpenDeleteAIProvider(id string) {
	if id != "" {
		s.ConfirmDelete = id
	}
}

// ConfirmDeleteAIProvider deletes the confirmed provider.
func (s *State) ConfirmDeleteAIProvider() {
	id := s.ConfirmDelete
	if id == "" || s.env.Backend() == nil {
		return
	}
	b := s.env.Backend()
	go func() {
		err := b.AI.DeleteAIProvider(id)
		s.env.Post(func() {
			s.ConfirmDelete = ""
			if err != nil {
				s.ProvidersErr = i18n.Tf("settings.err.deleteProviderFailed", err.Error())
				return
			}
			s.Notice = i18n.T("settings.err.providerDeleted")
			if s.SelectedProvider == id {
				s.SelectedProvider = ""
				s.Draft = configstore.AIProvider{}
				s.DraftIsNew = false
			}
			s.LoadAIProviders()
			s.env.RefreshAIProviderContext()
		})
	}()
}

// SetDefaultAIProvider marks id as the default for new conversations.
func (s *State) SetDefaultAIProvider(id string) {
	if id == "" || s.env.Backend() == nil {
		return
	}
	b := s.env.Backend()
	go func() {
		err := b.AI.SetDefaultAIProvider(id)
		s.env.Post(func() {
			if err != nil {
				s.ProvidersErr = i18n.Tf("settings.err.setDefaultProviderFailed", err.Error())
				return
			}
			s.Notice = i18n.T("settings.err.defaultProviderSet")
			s.LoadAIProviders()
			if s.SelectedProvider != "" {
				s.SelectAIProvider(s.SelectedProvider)
			}
			s.env.RefreshAIProviderContext()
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
