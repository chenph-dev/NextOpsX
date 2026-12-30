package core

import (
	"nextopsx/service/backend"
	"nextopsx/ui/state/skills"
)

// SkillsState is the skill management section of the settings page.
type SkillsState = skills.State

type skillsEnv struct{ a *State }

func (e skillsEnv) Backend() *backend.Backend { return e.a.Backend }
func (e skillsEnv) Post(fn func())            { e.a.Post(fn) }

// LoadSkills refreshes the installed skills.
func (a *State) LoadSkills() {
	a.Skills.Bind(skillsEnv{a})
	a.Skills.Load()
}

// SelectSkill previews a skill's SKILL.md.
func (a *State) SelectSkill(name string) {
	a.Skills.Bind(skillsEnv{a})
	a.Skills.Select(name)
}

// InstallSkillZip asks for a ZIP file and installs it.
func (a *State) InstallSkillZip() {
	a.Skills.Bind(skillsEnv{a})
	a.Skills.InstallZip()
}

// SetSkillEnabled toggles a skill.
func (a *State) SetSkillEnabled(name string, enabled bool) {
	a.Skills.Bind(skillsEnv{a})
	a.Skills.SetEnabled(name, enabled)
}

// OpenDeleteSkill asks for confirmation.
func (a *State) OpenDeleteSkill(name string) {
	a.Skills.OpenDelete(name)
}

// ConfirmDeleteSkill deletes the confirmed skill.
func (a *State) ConfirmDeleteSkill() {
	a.Skills.Bind(skillsEnv{a})
	a.Skills.ConfirmDeleteSkill()
}
