package core

import (
	"nextopsx/service/backend"
	hoststore "nextopsx/store/hosts"
	"nextopsx/ui/state/rdp"
)

type rdpEnv struct{ a *State }

func (e rdpEnv) Backend() *backend.Backend     { return e.a.Backend }
func (e rdpEnv) Post(fn func())                { e.a.Post(fn) }
func (e rdpEnv) Selected() *hoststore.TreeNode { return e.a.Selected }
func (e rdpEnv) SetErrMsg(msg string)          { e.a.ErrMsg = msg }

// OpenRDP launches the Windows Remote Desktop client for the selected WinRM
// asset.
func (a *State) OpenRDP() { rdp.Open(rdpEnv{a}) }
