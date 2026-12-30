package core

import "nextopsx/ui/state/about"

// AboutState is the settings page's "About" section.
type AboutState = about.State

type aboutEnv struct{ a *State }

func (e aboutEnv) Post(fn func()) { e.a.Post(fn) }

// LoadAbout refreshes the version and whether this build can update itself.
func (a *State) LoadAbout() {
	a.Settings.About.Bind(aboutEnv{a})
	a.Settings.About.Load()
}

// CheckForUpdates asks the configured feed for a newer version.
func (a *State) CheckForUpdates() {
	a.Settings.About.Bind(aboutEnv{a})
	a.Settings.About.CheckForUpdates()
}

// InstallUpdate downloads and installs the found update.
func (a *State) InstallUpdate() {
	a.Settings.About.Bind(aboutEnv{a})
	a.Settings.About.InstallUpdate()
}

// RelaunchApp starts the new version after an update has been installed.
func (a *State) RelaunchApp() { a.Settings.About.RelaunchApp() }

// UpdatePercent is the download progress percentage, or -1 when unknown.
func (a *State) UpdatePercent() int { return a.Settings.About.UpdatePercent() }
