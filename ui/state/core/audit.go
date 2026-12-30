package core

import (
	"nextopsx/service/backend"
	"nextopsx/ui/state/audit"
)

// AuditState is the audit section of the settings page.
type AuditState = audit.State

// AuditPageSize is the number of audit rows shown on one page.
const AuditPageSize = audit.PageSize

type auditEnv struct{ a *State }

func (e auditEnv) Backend() *backend.Backend { return e.a.Backend }
func (e auditEnv) Post(fn func())            { e.a.Post(fn) }

// AuditPageCount returns the number of pages for the loaded logs.
func (a *State) AuditPageCount() int { return a.Audit.PageCount() }

// AuditPrevPage moves to the previous audit page.
func (a *State) AuditPrevPage() { a.Audit.PrevPage() }

// AuditNextPage moves to the next audit page.
func (a *State) AuditNextPage() { a.Audit.NextPage() }

// LoadAudit refreshes the audit log list and token summary.
func (a *State) LoadAudit() {
	a.Audit.Bind(auditEnv{a})
	a.Audit.Load()
}
