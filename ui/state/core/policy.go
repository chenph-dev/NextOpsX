package core

import (
	"nextopsx/service/backend"
	"nextopsx/ui/state/policy"
)

// PolicyState is the approval-policy section of the settings page.
type PolicyState = policy.State

type policyEnv struct{ a *State }

func (e policyEnv) Backend() *backend.Backend { return e.a.Backend }
func (e policyEnv) Post(fn func())            { e.a.Post(fn) }

// LoadApprovalPolicy reads the global approval policy.
func (a *State) LoadApprovalPolicy() {
	a.Policy.Bind(policyEnv{a})
	a.Policy.Load()
}

// SaveApprovalPolicy persists the global approval policy.
func (a *State) SaveApprovalPolicy() {
	a.Policy.Bind(policyEnv{a})
	a.Policy.Save()
}

// parseWhitelist is kept for tests in this package.
func parseWhitelist(text string) []string { return policy.ParseWhitelist(text) }
