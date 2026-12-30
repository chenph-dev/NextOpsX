// Package winrm holds one Windows asset's PowerShell console state and actions.
package winrm

import (
	"context"
	"math"
	"strings"

	"github.com/egoist/mygo/ui"

	"nextopsx/i18n"
	"nextopsx/service/backend"
)

// maxLines caps the console scrollback.
const maxLines = 2000

// Connection probe states.
const (
	StatusConnecting = "connecting"
	StatusReady      = "ready"
	StatusFailed     = "error"
)

// probeCommand asks PowerShell for the version, user, host and default
// working directory, shown as the console's connection banner.
const probeCommand = `"PowerShell " + $PSVersionTable.PSVersion.ToString() + " · " + $env:USERNAME + "@" + $env:COMPUTERNAME + " · " + (Get-Location).Path`

// Line is one command or output line in the WinRM console.
type Line struct {
	Stream string // "cmd" | "stdout" | "stderr" | "exit" | "error"
	Text   string
}

// Env is the host State surface the console actions need.
type Env interface {
	Backend() *backend.Backend
	Post(fn func())
}

// State is one Windows asset's PowerShell console.
type State struct {
	HostID   string
	HostName string
	Input    string
	Lines    []Line
	Running  bool
	Scroll   ui.ScrollState
	Status   string
	Info     string

	seq      uint64
	probeSeq uint64
	env      Env
}

// Bind sets the host environment for subsequent actions.
func (s *State) Bind(env Env) { s.env = env }

// Probe connects once and loads the PowerShell banner: version, user, host
// and default working directory.
func (s *State) Probe() {
	env := s.env
	if s.HostID == "" {
		return
	}
	s.probeSeq++
	seq := s.probeSeq
	hostID := s.HostID
	s.Status = StatusConnecting
	s.Info = ""
	b := env.Backend()
	if b == nil || b.Executor == nil {
		s.Status = StatusFailed
		s.Info = i18n.T("winrm.error.backend")
		return
	}
	ex := b.Executor.ExecFor(hostID)
	if ex == nil {
		s.Status = StatusFailed
		s.Info = i18n.T("winrm.error.executor")
		return
	}
	go func() {
		ch, err := ex.Exec(context.Background(), probeCommand)
		if err != nil {
			env.Post(func() {
				if s.HostID != hostID || s.probeSeq != seq {
					return
				}
				s.Status = StatusFailed
				s.Info = err.Error()
			})
			return
		}
		var out []string
		failure := ""
		for line := range ch {
			switch line.Stream {
			case "stdout":
				if text := strings.TrimSpace(line.Text); text != "" {
					out = append(out, text)
				}
			case "error", "exit":
				failure = line.Text
			}
		}
		env.Post(func() {
			if s.HostID != hostID || s.probeSeq != seq {
				return
			}
			switch {
			case len(out) > 0:
				s.Status = StatusReady
				s.Info = strings.Join(out, " ")
			case failure != "":
				s.Status = StatusFailed
				s.Info = failure
			default:
				s.Status = StatusReady
			}
		})
	}()
}

// RunCommand runs the console input as a PowerShell command.
func (s *State) RunCommand() {
	env := s.env
	cmd := strings.TrimSpace(s.Input)
	if s.HostID == "" || s.Running || s.Status == StatusConnecting || cmd == "" {
		return
	}
	s.Input = ""
	s.Running = true
	s.seq++
	seq := s.seq
	hostID := s.HostID
	s.appendLine(Line{Stream: "cmd", Text: cmd})
	b := env.Backend()
	if b == nil || b.Executor == nil {
		s.Running = false
		s.appendLine(Line{Stream: "error", Text: i18n.T("winrm.error.backend")})
		return
	}
	ex := b.Executor.ExecFor(hostID)
	if ex == nil {
		s.Running = false
		s.appendLine(Line{Stream: "error", Text: i18n.T("winrm.error.executor")})
		return
	}
	go func() {
		ch, err := ex.Exec(context.Background(), cmd)
		if err != nil {
			env.Post(func() {
				if s.HostID != hostID || s.seq != seq {
					return
				}
				s.Running = false
				s.appendLine(Line{Stream: "error", Text: err.Error()})
			})
			return
		}
		for line := range ch {
			line := line
			env.Post(func() {
				if s.HostID != hostID || s.seq != seq {
					return
				}
				s.appendLine(Line{Stream: line.Stream, Text: line.Text})
			})
		}
		env.Post(func() {
			if s.HostID != hostID || s.seq != seq {
				return
			}
			s.Running = false
		})
	}()
}

func (s *State) appendLine(line Line) {
	s.Lines = append(s.Lines, line)
	if len(s.Lines) > maxLines {
		s.Lines = append([]Line(nil), s.Lines[len(s.Lines)-maxLines:]...)
	}
	s.Scroll.Y = math.MaxFloat32
}
