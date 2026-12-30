// Package audit holds the audit-log section state of the settings page.
package audit

import (
	"github.com/egoist/mygo/ui"

	"nextopsx/i18n"
	"nextopsx/service/backend"
	logsstore "nextopsx/store/logs"
)

// logLimit is the number of audit records loaded per refresh (store cap 500).
const logLimit = 200

// PageSize is the number of audit rows shown on one page.
const PageSize = 50

// Env is the host State surface the audit panel needs.
type Env interface {
	Backend() *backend.Backend
	Post(fn func())
}

// State is the audit section of the settings page.
type State struct {
	Logs     []logsstore.CallLog
	Summary  logsstore.TokenSummary
	Loading  bool
	Err      string
	Selected int // current page selected row, -1 for none
	Page     int // current page, zero-based
	List     ui.ListState

	seq uint64
	env Env
}

// Bind sets the host environment for subsequent actions.
func (s *State) Bind(env Env) { s.env = env }

// PageCount returns the number of pages for the loaded logs.
func (s *State) PageCount() int {
	pages := (len(s.Logs) + PageSize - 1) / PageSize
	if pages == 0 {
		return 1
	}
	return pages
}

// PrevPage moves to the previous audit page.
func (s *State) PrevPage() { s.setPage(s.Page - 1) }

// NextPage moves to the next audit page.
func (s *State) NextPage() { s.setPage(s.Page + 1) }

func (s *State) setPage(page int) {
	pages := s.PageCount()
	if page < 0 {
		page = 0
	}
	if page >= pages {
		page = pages - 1
	}
	if page == s.Page {
		return
	}
	s.Page = page
	s.Selected = -1
	s.List.ScrollTo(0, ui.Start)
}

// Load refreshes the audit log list and token summary.
func (s *State) Load() {
	env := s.env
	s.seq++
	seq := s.seq
	s.Loading = true
	s.Err = ""
	if env.Backend() == nil {
		s.Loading = false
		s.Err = i18n.T("settings.err.backendNotInitialized")
		return
	}
	b := env.Backend()
	go func() {
		list, err := b.Audit.ListAICallLogs(logLimit)
		summary, sumErr := b.Audit.AITokenSummary()
		env.Post(func() {
			if seq != s.seq {
				return
			}
			s.Loading = false
			if err != nil {
				s.Err = i18n.Tf("settings.err.loadAuditFailed", err.Error())
				return
			}
			s.Logs = list
			if sumErr != nil {
				s.Err = i18n.Tf("settings.err.loadTokenStatsFailed", sumErr.Error())
			} else {
				s.Summary = summary
			}
			if s.Page < 0 {
				s.Page = 0
			}
			if pages := s.PageCount(); s.Page >= pages {
				s.Page = pages - 1
			}
			s.Selected = -1
			s.List.ScrollTo(0, ui.Start)
		})
	}()
}
