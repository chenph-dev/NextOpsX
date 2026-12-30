// Package skills holds the skill-management section state of the settings page.
package skills

import (
	"os"

	"github.com/egoist/mygo"

	"nextopsx/domain/skill"
	"nextopsx/i18n"
	"nextopsx/service/backend"
)

// maxSkillZipBytes caps a single skill zip archive; the unpacked total is
// capped by skill.MaxZipBytes.
const maxSkillZipBytes = 20 << 20

// Env is the host State surface the skills panel needs.
type Env interface {
	Backend() *backend.Backend
	Post(fn func())
}

// State is the skill management section of the settings page.
type State struct {
	Items    []*skill.Skill
	Loading  bool
	Err      string
	Notice   string
	Selected string

	Markdown        string
	MarkdownLoading bool
	MarkdownErr     string

	ConfirmDelete string

	seq   uint64
	mdSeq uint64
	env   Env
}

// Bind sets the host environment for subsequent actions.
func (s *State) Bind(env Env) { s.env = env }

// Load refreshes the installed skills.
func (s *State) Load() {
	env := s.env
	s.seq++
	seq := s.seq
	s.Loading = true
	s.Err = ""
	s.Notice = ""
	if env.Backend() == nil {
		s.Loading = false
		s.Err = i18n.T("settings.err.backendNotInitialized")
		return
	}
	b := env.Backend()
	go func() {
		items, err := b.Skills.ListSkills()
		env.Post(func() {
			if seq != s.seq {
				return
			}
			s.Loading = false
			if err != nil {
				s.Err = i18n.Tf("settings.err.loadSkillsFailed", err.Error())
				return
			}
			s.Items = items
			if s.Selected != "" && !exists(items, s.Selected) {
				s.Selected = ""
				s.Markdown = ""
			}
		})
	}()
}

func exists(items []*skill.Skill, name string) bool {
	for _, item := range items {
		if item.Name == name {
			return true
		}
	}
	return false
}

// Select previews a skill's SKILL.md.
func (s *State) Select(name string) {
	env := s.env
	s.Selected = name
	s.Markdown = ""
	s.MarkdownErr = ""
	s.mdSeq++
	seq := s.mdSeq
	if env.Backend() == nil {
		s.MarkdownErr = i18n.T("settings.err.backendNotInitialized")
		return
	}
	s.MarkdownLoading = true
	b := env.Backend()
	go func() {
		md, err := b.Skills.ReadSkillMarkdown(name)
		env.Post(func() {
			if seq != s.mdSeq || name != s.Selected {
				return
			}
			s.MarkdownLoading = false
			if err != nil {
				s.MarkdownErr = i18n.Tf("settings.err.readSkillMarkdownFailed", err.Error())
				return
			}
			s.Markdown = md
		})
	}()
}

// InstallZip asks for a ZIP file and installs it.
func (s *State) InstallZip() {
	env := s.env
	if env.Backend() == nil {
		s.Err = i18n.T("settings.err.backendNotInitialized")
		return
	}
	b := env.Backend()
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:       i18n.T("settings.skills.selectZipTitle"),
			ButtonLabel: i18n.T("settings.skills.installButton"),
			Filters:     []mygo.FileFilter{{Name: i18n.T("settings.skills.zipFilter"), Extensions: []string{"zip"}}},
		})
		if err != nil {
			env.Post(func() { s.Err = i18n.Tf("settings.err.selectFileFailed", err.Error()) })
			return
		}
		if len(paths) == 0 {
			return
		}
		info, err := os.Stat(paths[0])
		if err != nil {
			env.Post(func() { s.Err = i18n.Tf("settings.err.readFileFailed", err.Error()) })
			return
		}
		if info.Size() > maxSkillZipBytes {
			env.Post(func() {
				s.Err = i18n.Tf("settings.err.zipTooLarge", maxSkillZipBytes>>20)
			})
			return
		}
		data, err := os.ReadFile(paths[0])
		if err != nil {
			env.Post(func() { s.Err = i18n.Tf("settings.err.readFileFailed", err.Error()) })
			return
		}
		item, err := b.Skills.InstallSkill(data)
		env.Post(func() {
			if err != nil {
				s.Err = i18n.Tf("settings.err.installSkillFailed", err.Error())
				return
			}
			s.Bind(env)
			s.Load()
			s.Select(item.Name)
			s.Notice = i18n.Tf("settings.err.skillInstalled", item.Name)
		})
	}()
}

// SetEnabled toggles a skill optimistically, reloading only on failure.
func (s *State) SetEnabled(name string, enabled bool) {
	env := s.env
	if env.Backend() == nil {
		return
	}
	b := env.Backend()
	go func() {
		err := b.Skills.SetSkillEnabled(name, enabled)
		env.Post(func() {
			if err != nil {
				s.Bind(env)
				s.Load()
				s.Err = i18n.Tf("settings.err.updateSkillFailed", err.Error())
				return
			}
			for _, item := range s.Items {
				if item.Name == name {
					item.Enabled = enabled
				}
			}
			noticeKey := "settings.err.skillDisabled"
			if enabled {
				noticeKey = "settings.err.skillEnabled"
			}
			s.Err = ""
			s.Notice = i18n.Tf(noticeKey, name)
		})
	}()
}

// OpenDelete asks for confirmation.
func (s *State) OpenDelete(name string) {
	if name == "" {
		return
	}
	s.ConfirmDelete = name
}

// ConfirmDeleteSkill deletes the confirmed skill.
func (s *State) ConfirmDeleteSkill() {
	env := s.env
	name := s.ConfirmDelete
	if name == "" || env.Backend() == nil {
		return
	}
	b := env.Backend()
	go func() {
		err := b.Skills.DeleteSkill(name)
		env.Post(func() {
			s.ConfirmDelete = ""
			if err != nil {
				s.Err = i18n.Tf("settings.err.deleteSkillFailed", err.Error())
				return
			}
			if s.Selected == name {
				s.Selected = ""
				s.Markdown = ""
			}
			s.Bind(env)
			s.Load()
			s.Notice = i18n.Tf("settings.err.skillDeleted", name)
		})
	}()
}
