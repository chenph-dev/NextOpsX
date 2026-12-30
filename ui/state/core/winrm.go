package core

import (
	"strings"

	"nextopsx/service/backend"
	hoststore "nextopsx/store/hosts"
	"nextopsx/ui/state/winrm"
)

// WinRM connection probe states.
const (
	WinRMStatusConnecting = winrm.StatusConnecting
	WinRMStatusReady      = winrm.StatusReady
	WinRMStatusFailed     = winrm.StatusFailed
)

// WinRMLine is one command or output line in the WinRM console.
type WinRMLine = winrm.Line

// WinRMState is one Windows asset's PowerShell console.
type WinRMState = winrm.State

type winrmEnv struct{ a *State }

func (e winrmEnv) Backend() *backend.Backend { return e.a.Backend }
func (e winrmEnv) Post(fn func())            { e.a.Post(fn) }

// IsWinRMProtocol reports whether a protocol is WinRM.
func (a *State) IsWinRMProtocol(protocol string) bool {
	return strings.EqualFold(protocol, "winrm")
}

// attachWinRM shows the console of a Windows asset, creating it on first use.
func (a *State) attachWinRM(n *hoststore.TreeNode) {
	if n == nil || n.NodeType != "host" || !a.IsWinRMProtocol(n.Protocol) {
		return
	}
	if a.WinRM.HostID == n.ID {
		a.WinRM.HostName = n.Name
		return
	}
	a.saveWinRMActive()
	if st, ok := a.winrmStates[n.ID]; ok {
		a.WinRM = st
		a.WinRM.HostName = n.Name
		a.resumeWinRMState()
		return
	}
	a.WinRM = WinRMState{HostID: n.ID, HostName: n.Name}
	a.WinRMProbe()
}

// resumeWinRMState drops a command whose output was lost while the tab was
// inactive; the user can run it again. A connection probe interrupted by
// the switch runs again.
func (a *State) resumeWinRMState() {
	a.WinRM.Running = false
	if a.WinRM.Status == WinRMStatusConnecting {
		a.WinRM.Status = ""
		a.WinRMProbe()
	}
}

// WinRMProbe connects once and loads the PowerShell banner.
func (a *State) WinRMProbe() {
	a.WinRM.Bind(winrmEnv{a})
	a.WinRM.Probe()
}

// WinRMRunCommand runs the console input as a PowerShell command.
func (a *State) WinRMRunCommand() {
	a.WinRM.Bind(winrmEnv{a})
	a.WinRM.RunCommand()
}
