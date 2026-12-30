// Package rdp launches the Windows Remote Desktop client for WinRM assets.
package rdp

import (
	"nextopsx/i18n"
	"nextopsx/service/backend"
	hoststore "nextopsx/store/hosts"
)

// Env is the host State surface Open needs.
type Env interface {
	Backend() *backend.Backend
	Post(fn func())
	Selected() *hoststore.TreeNode
	SetErrMsg(msg string)
}

// Open launches the Windows Remote Desktop client for the selected WinRM
// asset. Errors are surfaced in the asset header's error strip.
func Open(env Env) {
	n := env.Selected()
	if env.Backend() == nil || n == nil || n.NodeType != "host" || n.Protocol != "winrm" {
		return
	}
	hostID := n.ID
	env.SetErrMsg("")
	b := env.Backend()
	go func() {
		if err := b.RDP.OpenRdp(hostID); err != nil {
			env.Post(func() {
				// The user may have switched assets; don't attach the error
				// to an unrelated asset.
				if sel := env.Selected(); sel == nil || sel.ID != hostID {
					return
				}
				env.SetErrMsg(i18n.Tf("rdp.openFailed", err.Error()))
			})
		}
	}()
}
