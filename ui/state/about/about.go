// Package about holds the settings page's "About" section state: running
// version and automatic update check/install.
package about

import (
	"context"
	"errors"
	"time"

	"github.com/egoist/mygo"

	"nextopsx/i18n"
)

// Env is the host State surface the about section needs.
type Env interface {
	Post(fn func())
}

// State is the settings page's "About" section.
type State struct {
	Version string
	Enabled bool

	Checking  bool
	Checked   bool
	Available bool
	Latest    string
	Notes     string
	Err       string

	Installing bool
	Downloaded int64
	Total      int64
	Installed  bool

	update *mygo.Update
	env    Env
}

// Bind sets the host environment for subsequent actions.
func (s *State) Bind(env Env) { s.env = env }

// Load refreshes the version and whether this build can update itself.
func (s *State) Load() {
	v := mygo.App.Version()
	if v == "" {
		v = i18n.T("settings.about.devVersion")
	}
	s.Version = v
	s.Enabled = mygo.Updater.Enabled()
}

// CheckForUpdates asks the configured feed for a newer version. It runs off
// the UI thread and reports through State.
func (s *State) CheckForUpdates() {
	env := s.env
	if s.Checking {
		return
	}
	if !mygo.Updater.Enabled() {
		s.Checking = false
		s.Checked = true
		s.Err = i18n.T("settings.about.disabled")
		return
	}
	s.Checking = true
	s.Checked = false
	s.Err = ""
	s.Available = false
	s.update = nil

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		up, err := mygo.Updater.Check(ctx)
		env.Post(func() {
			s.Checking = false
			s.Checked = true
			if err != nil {
				if errors.Is(err, mygo.ErrUpdatesDisabled) {
					s.Enabled = false
					s.Err = i18n.T("settings.about.disabled")
				} else {
					s.Err = i18n.Tf("settings.about.checkFailed", err.Error())
				}
				return
			}
			if up == nil {
				return
			}
			s.Available = true
			s.Latest = up.Version
			s.Notes = up.Notes
			s.update = up
		})
	}()
}

// InstallUpdate downloads and installs the update found by CheckForUpdates.
// The new version runs after RelaunchApp (or the next launch).
func (s *State) InstallUpdate() {
	env := s.env
	if s.update == nil || s.Installing || s.Installed {
		return
	}
	s.Installing = true
	s.Err = ""
	s.Downloaded = 0
	s.Total = 0
	up := s.update

	go func() {
		err := up.Install(context.Background(), func(downloaded, total int64) {
			env.Post(func() {
				s.Downloaded = downloaded
				s.Total = total
			})
		})
		env.Post(func() {
			s.Installing = false
			if err != nil {
				s.Err = i18n.Tf("settings.about.installFailed", err.Error())
				return
			}
			s.Installed = true
			s.Available = false
		})
	}()
}

// RelaunchApp starts the new version after an update has been installed.
func (s *State) RelaunchApp() {
	mygo.App.Relaunch()
}

// UpdatePercent is the download progress as a whole percentage, or -1 when
// the total size is not known yet.
func (s *State) UpdatePercent() int {
	if s.Total <= 0 {
		return -1
	}
	p := int(s.Downloaded * 100 / s.Total)
	if p > 100 {
		p = 100
	}
	return p
}
