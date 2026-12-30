// Package policy holds the approval-policy section state of the settings page.
package policy

import (
	"strings"

	"nextopsx/i18n"
	"nextopsx/service/backend"
	configstore "nextopsx/store/config"
)

// Env is the host State surface the policy panel needs.
type Env interface {
	Backend() *backend.Backend
	Post(fn func())
}

// State is the approval-policy section of the settings page.
type State struct {
	EnableAuto bool
	ReadOnly   string // one command per line; empty uses the built-in default
	Loaded     bool   // successfully read; saving is blocked before load
	Loading    bool
	Saving     bool
	Err        string
	Notice     string

	seq uint64
	env Env
}

// Bind sets the host environment for subsequent actions.
func (s *State) Bind(env Env) { s.env = env }

// Load reads the global approval policy.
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
		p, err := b.Policy.GetApprovalPolicy()
		env.Post(func() {
			if seq != s.seq {
				return
			}
			s.Loading = false
			if err != nil {
				s.Err = i18n.Tf("settings.err.loadPolicyFailed", err.Error())
				return
			}
			s.Loaded = true
			s.EnableAuto = p.EnableAuto
			s.ReadOnly = strings.Join(p.ReadOnlyList, "\n")
		})
	}()
}

// Save persists the global approval policy.
func (s *State) Save() {
	env := s.env
	if env.Backend() == nil {
		s.Err = i18n.T("settings.err.backendNotInitialized")
		return
	}
	if !s.Loaded {
		s.Err = i18n.T("settings.err.policyNotLoaded")
		return
	}
	// Invalidate reads issued before this save so stale snapshots cannot win.
	s.seq++
	s.Err = ""
	s.Notice = ""
	s.Saving = true
	p := configstore.ApprovalPolicy{
		EnableAuto:   s.EnableAuto,
		ReadOnlyList: ParseWhitelist(s.ReadOnly),
	}
	b := env.Backend()
	go func() {
		err := b.Policy.SaveApprovalPolicy(p)
		env.Post(func() {
			s.Saving = false
			if err != nil {
				s.Err = i18n.Tf("settings.err.savePolicyFailed", err.Error())
				return
			}
			// A read may have started while saving; advance again to ignore it.
			s.seq++
			s.Loaded = true
			s.Notice = i18n.T("settings.err.policySaved")
		})
	}()
}

// ParseWhitelist splits on lines and commas only, never on spaces: a whole
// command line must stay one entry so matching cannot silently broaden to its
// first word.
func ParseWhitelist(text string) []string {
	fields := strings.FieldsFunc(text, func(r rune) bool {
		return r == ',' || r == '\n' || r == '\r'
	})
	seen := make(map[string]struct{}, len(fields))
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		f = strings.TrimSpace(f)
		if f == "" {
			continue
		}
		if _, ok := seen[f]; ok {
			continue
		}
		seen[f] = struct{}{}
		out = append(out, f)
	}
	return out
}
