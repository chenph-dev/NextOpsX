package core

import (
	sftppkg "nextopsx/domain/sftp"
	"nextopsx/service/backend"
	hoststore "nextopsx/store/hosts"
	"nextopsx/ui/state/sftp"
)

// SFTP task tabs, in display order.
const (
	SFTPTasksRunning   = sftp.TasksRunning
	SFTPTasksQueued    = sftp.TasksQueued
	SFTPTasksPaused    = sftp.TasksPaused
	SFTPTasksCancelled = sftp.TasksCancelled
	SFTPTasksDone      = sftp.TasksDone
)

// SFTPState is the remote file browser and transfer panel state.
type SFTPState = sftp.State

type sftpEnv struct{ a *State }

func (e sftpEnv) Backend() *backend.Backend     { return e.a.Backend }
func (e sftpEnv) Post(fn func())                { e.a.Post(fn) }
func (e sftpEnv) Notify(title, body string)     { e.a.notifyUser(title, body) }
func (e sftpEnv) Selected() *hoststore.TreeNode { return e.a.Selected }
func (e sftpEnv) IsSSHProtocol(protocol string) bool {
	return e.a.IsSSHProtocol(protocol)
}
func (e sftpEnv) OpenSFTPFile(hostID, hostName, remotePath string) {
	e.a.OpenSFTPFile(hostID, hostName, remotePath)
}

func (a *State) bindSFTP() { a.SFTP.Bind(sftpEnv{a}) }

// EnsureSFTP attaches SFTP for the selected SSH asset when needed.
func (a *State) EnsureSFTP() {
	a.bindSFTP()
	a.SFTP.Ensure()
}

// AttachSFTPFor loads the root of an SSH asset's filesystem.
func (a *State) AttachSFTPFor(n *hoststore.TreeNode) {
	a.bindSFTP()
	a.SFTP.Attach(n)
}

func (a *State) loadSFTPDir(hostID, dir string) {
	a.bindSFTP()
	a.SFTP.LoadDir(hostID, dir)
}

// SFTPRefresh reloads the current directory.
func (a *State) SFTPRefresh() {
	a.bindSFTP()
	a.SFTP.Refresh()
}

// SFTPParentPath returns the parent of the current remote path.
func (a *State) SFTPParentPath() string { return a.SFTP.ParentPath() }

// SFTPGoParent navigates one directory up.
func (a *State) SFTPGoParent() {
	a.bindSFTP()
	a.SFTP.GoParent()
}

// SFTPSelectedEntry returns the selected entry, if any.
func (a *State) SFTPSelectedEntry() *sftppkg.Entry { return a.SFTP.SelectedEntry() }

// SFTPSelectedPath returns the full remote path of the selection.
func (a *State) SFTPSelectedPath() string { return a.SFTP.SelectedPath() }

// SFTPOpenSelected enters the selected directory or opens the selected file
// in the online editor window.
func (a *State) SFTPOpenSelected() {
	a.bindSFTP()
	a.SFTP.OpenSelected()
}

// SFTPOpenNewFolder opens the new-folder dialog.
func (a *State) SFTPOpenNewFolder() { a.SFTP.OpenNewFolder() }

// SFTPCreateFolder creates the folder named in the dialog.
func (a *State) SFTPCreateFolder() {
	a.bindSFTP()
	a.SFTP.CreateFolder()
}

// SFTPOpenRename opens the rename dialog for the selection.
func (a *State) SFTPOpenRename() { a.SFTP.OpenRename() }

// SFTPRename applies the rename dialog.
func (a *State) SFTPRename() {
	a.bindSFTP()
	a.SFTP.Rename()
}

// SFTPOpenDelete opens the delete confirmation.
func (a *State) SFTPOpenDelete() { a.SFTP.OpenDelete() }

// SFTPConfirmDelete deletes the confirmed path.
func (a *State) SFTPConfirmDelete() {
	a.bindSFTP()
	a.SFTP.ConfirmDeletePath()
}

// SFTPUpload picks a local file and queues an upload into the current dir.
func (a *State) SFTPUpload() {
	a.bindSFTP()
	a.SFTP.Upload()
}

// SFTPDownload picks a local destination and queues a download.
func (a *State) SFTPDownload() {
	a.bindSFTP()
	a.SFTP.Download()
}

// SFTPRefreshTasks reloads the transfer task list.
func (a *State) SFTPRefreshTasks() {
	a.bindSFTP()
	a.SFTP.RefreshTasks()
}

// HandleSFTPEvent is the backend's transfer event sink.
func (a *State) HandleSFTPEvent(event string, task sftppkg.TaskInfo) {
	a.bindSFTP()
	a.SFTP.HandleEvent(event, task)
}

// SFTPPause pauses a task.
func (a *State) SFTPPause(id string) {
	a.bindSFTP()
	a.SFTP.Pause(id)
}

// SFTPResume resumes a task.
func (a *State) SFTPResume(id string) {
	a.bindSFTP()
	a.SFTP.Resume(id)
}

// SFTPCancel cancels a task.
func (a *State) SFTPCancel(id string) {
	a.bindSFTP()
	a.SFTP.Cancel(id)
}

// SFTPRemoveTask removes a finished task record.
func (a *State) SFTPRemoveTask(id string) {
	a.bindSFTP()
	a.SFTP.RemoveTask(id)
}

// SFTPVisibleTasks filters tasks by the selected task tab.
func (a *State) SFTPVisibleTasks() []sftppkg.TaskInfo { return a.SFTP.VisibleTasks() }

// SFTPTaskCount counts tasks in a tab without touching the active tab.
func (a *State) SFTPTaskCount(tab int) int { return a.SFTP.TaskCount(tab) }

// SFTPTaskActiveCount counts running and queued tasks for the toolbar badge.
func (a *State) SFTPTaskActiveCount() int { return a.SFTP.TaskActiveCount() }

// SFTPPathFor returns the full path of an entry name in the current dir.
func (a *State) SFTPPathFor(name string) string { return a.SFTP.PathFor(name) }

// SFTPStatusText renders a task status in Chinese.
func SFTPStatusText(status string) string { return sftp.StatusText(status) }

// SFTPFormatSize formats bytes for display.
func SFTPFormatSize(n int64) string { return sftp.FormatSize(n) }
