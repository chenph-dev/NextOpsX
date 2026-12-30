package state

import (
	"fmt"
	"path"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	sftppkg "nextopsx/domain/sftp"
	"nextopsx/i18n"
	hoststore "nextopsx/store/hosts"
)

// SFTP task tabs, in display order.
const (
	SFTPTasksRunning = iota
	SFTPTasksQueued
	SFTPTasksPaused
	SFTPTasksCancelled
	SFTPTasksDone
)

// SFTPState is the remote file browser and transfer panel state.
type SFTPState struct {
	HostID   string
	HostName string
	Path     string
	Entries  []sftppkg.Entry
	Loading  bool
	LoadErr  string
	Err      string
	Notice   string

	SelectedRow int
	Grid        ui.ListState

	Tasks         []sftppkg.TaskInfo
	TaskPanelOpen bool
	TaskTab       int

	NewFolderOpen bool
	NewFolderName string
	RenameOpen    bool
	RenameName    string
	RenamePath    string
	ConfirmDelete bool
	DeletePath    string

	listSeq uint64
}

// EnsureSFTP attaches SFTP for the selected SSH asset when needed.
func (a *State) EnsureSFTP() {
	n := a.Selected
	if n == nil || n.NodeType != "host" || !a.IsSSHProtocol(n.Protocol) {
		return
	}
	if a.SFTP.HostID != n.ID {
		a.AttachSFTPFor(n)
		return
	}
	if !a.SFTP.Loading {
		a.SFTPRefresh()
	}
}

// AttachSFTPFor loads the root of an SSH asset's filesystem.
func (a *State) AttachSFTPFor(n *hoststore.TreeNode) {
	if n == nil || n.NodeType != "host" || !a.IsSSHProtocol(n.Protocol) {
		return
	}
	if a.SFTP.HostID == n.ID {
		a.SFTP.HostName = n.Name
		return
	}
	tasks := a.SFTP.Tasks
	a.SFTP = SFTPState{
		HostID: n.ID, HostName: n.Name, Path: "/", Loading: true,
		SelectedRow: -1, Tasks: tasks, TaskTab: SFTPTasksRunning,
	}
	a.loadSFTPDir(n.ID, "/")
	a.SFTPRefreshTasks()
}

func (a *State) loadSFTPDir(hostID, dir string) {
	a.SFTP.listSeq++
	seq := a.SFTP.listSeq
	a.SFTP.Loading = true
	a.SFTP.LoadErr = ""
	if a.Backend == nil {
		a.SFTP.Loading = false
		a.SFTP.LoadErr = i18n.T("sftp.backendNotReady")
		return
	}
	b := a.Backend
	go func() {
		entries, err := b.SFTP.ListSFTP(hostID, dir)
		a.Post(func() {
			if hostID != a.SFTP.HostID || seq != a.SFTP.listSeq {
				return
			}
			a.SFTP.Loading = false
			if err != nil {
				a.SFTP.LoadErr = i18n.Tf("sftp.error.listDir", err.Error())
				return
			}
			a.SFTP.Entries = entries
			a.SFTP.Path = dir
			a.SFTP.SelectedRow = -1
		})
	}()
}

// SFTPRefresh reloads the current directory.
func (a *State) SFTPRefresh() {
	if a.SFTP.HostID == "" {
		return
	}
	a.SFTP.Notice = ""
	a.SFTP.Err = ""
	a.loadSFTPDir(a.SFTP.HostID, a.SFTP.Path)
}

// SFTPParentPath returns the parent of the current remote path.
func (a *State) SFTPParentPath() string {
	p := strings.TrimRight(a.SFTP.Path, "/")
	if p == "" {
		return "/"
	}
	parent := path.Dir(p)
	if parent == "." {
		return "/"
	}
	return parent
}

// SFTPGoParent navigates one directory up.
func (a *State) SFTPGoParent() {
	if a.SFTP.Path == "/" {
		return
	}
	a.loadSFTPDir(a.SFTP.HostID, a.SFTPParentPath())
}

// SFTPSelectedEntry returns the selected entry, if any.
func (a *State) SFTPSelectedEntry() *sftppkg.Entry {
	i := a.SFTP.SelectedRow
	if i < 0 || i >= len(a.SFTP.Entries) {
		return nil
	}
	return &a.SFTP.Entries[i]
}

// SFTPSelectedPath returns the full remote path of the selection.
func (a *State) SFTPSelectedPath() string {
	e := a.SFTPSelectedEntry()
	if e == nil {
		return ""
	}
	return a.SFTPPathFor(e.Name)
}

// SFTPOpenSelected enters the selected directory or opens the selected file
// in the online editor window.
func (a *State) SFTPOpenSelected() {
	e := a.SFTPSelectedEntry()
	if e == nil {
		return
	}
	if e.IsDir {
		a.loadSFTPDir(a.SFTP.HostID, a.SFTPPathFor(e.Name))
		return
	}
	a.OpenSFTPFile(a.SFTP.HostID, a.SFTP.HostName, a.SFTPPathFor(e.Name))
}

// SFTPOpenNewFolder opens the new-folder dialog.
func (a *State) SFTPOpenNewFolder() {
	a.SFTP.NewFolderName = ""
	a.SFTP.NewFolderOpen = true
}

// SFTPCreateFolder creates the folder named in the dialog.
func (a *State) SFTPCreateFolder() {
	name := strings.TrimSpace(a.SFTP.NewFolderName)
	if name == "" {
		a.SFTP.Err = i18n.T("sftp.error.folderNameRequired")
		return
	}
	hostID := a.SFTP.HostID
	dir := a.SFTPPathFor(name)
	a.SFTP.Err = ""
	if a.Backend == nil {
		a.SFTP.Err = i18n.T("sftp.backendNotReady")
		return
	}
	b := a.Backend
	go func() {
		err := b.SFTP.SFTPMkdir(hostID, dir)
		a.Post(func() {
			if hostID != a.SFTP.HostID {
				return
			}
			if err != nil {
				a.SFTP.Err = i18n.Tf("sftp.error.createFolder", err.Error())
				return
			}
			a.SFTP.NewFolderOpen = false
			a.loadSFTPDir(hostID, a.SFTP.Path)
		})
	}()
}

// SFTPOpenRename opens the rename dialog for the selection.
func (a *State) SFTPOpenRename() {
	e := a.SFTPSelectedEntry()
	if e == nil {
		return
	}
	a.SFTP.RenameName = e.Name
	a.SFTP.RenamePath = a.SFTPSelectedPath()
	a.SFTP.RenameOpen = true
}

// SFTPRename applies the rename dialog.
func (a *State) SFTPRename() {
	name := strings.TrimSpace(a.SFTP.RenameName)
	oldPath := a.SFTP.RenamePath
	if oldPath == "" {
		a.SFTP.Err = i18n.T("sftp.error.noRenameEntry")
		return
	}
	if name == "" {
		a.SFTP.Err = i18n.T("sftp.error.newNameRequired")
		return
	}
	hostID := a.SFTP.HostID
	newPath := path.Join(path.Dir(oldPath), name)
	if a.Backend == nil {
		a.SFTP.Err = i18n.T("sftp.backendNotReady")
		return
	}
	b := a.Backend
	go func() {
		err := b.SFTP.SFTPRename(hostID, oldPath, newPath)
		a.Post(func() {
			if hostID != a.SFTP.HostID {
				return
			}
			if err != nil {
				a.SFTP.Err = i18n.Tf("sftp.error.rename", err.Error())
				return
			}
			a.SFTP.RenameOpen = false
			a.SFTP.RenamePath = ""
			a.loadSFTPDir(hostID, a.SFTP.Path)
		})
	}()
}

// SFTPOpenDelete opens the delete confirmation.
func (a *State) SFTPOpenDelete() {
	p := a.SFTPSelectedPath()
	if p == "" {
		return
	}
	a.SFTP.DeletePath = p
	a.SFTP.ConfirmDelete = true
}

// SFTPConfirmDelete deletes the confirmed path.
func (a *State) SFTPConfirmDelete() {
	p := a.SFTP.DeletePath
	if p == "" || a.Backend == nil {
		return
	}
	hostID := a.SFTP.HostID
	a.SFTP.Err = ""
	b := a.Backend
	go func() {
		err := b.SFTP.SFTPDelete(hostID, p)
		a.Post(func() {
			if hostID != a.SFTP.HostID {
				return
			}
			if err != nil {
				a.SFTP.Err = i18n.Tf("sftp.error.delete", err.Error())
				return
			}
			a.SFTP.DeletePath = ""
			a.loadSFTPDir(hostID, a.SFTP.Path)
		})
	}()
}

// SFTPUpload picks a local file and queues an upload into the current dir.
func (a *State) SFTPUpload() {
	hostID, dir := a.SFTP.HostID, a.SFTP.Path
	seq := a.SFTP.listSeq
	if hostID == "" || a.Backend == nil {
		return
	}
	a.SFTP.Err = ""
	b := a.Backend
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:       i18n.T("sftp.dialog.upload.title"),
			ButtonLabel: i18n.T("sftp.action.upload"),
		})
		if err != nil {
			a.Post(func() { a.SFTP.Err = i18n.Tf("sftp.error.selectFile", err.Error()) })
			return
		}
		if len(paths) == 0 {
			return
		}
		a.Post(func() {
			if hostID != a.SFTP.HostID || seq != a.SFTP.listSeq || dir != a.SFTP.Path {
				a.SFTP.Err = i18n.T("sftp.error.dirChanged")
				return
			}
			go func() {
				id, err := b.SFTP.StartSFTPUpload(hostID, paths[0], dir)
				a.Post(func() {
					if hostID != a.SFTP.HostID {
						return
					}
					if err != nil {
						a.SFTP.Err = i18n.Tf("sftp.error.upload", err.Error())
						return
					}
					a.SFTP.Notice = i18n.Tf("sftp.notice.uploadQueued", id)
					a.SFTPRefreshTasks()
				})
			}()
		})
	}()
}

// SFTPDownload picks a local destination and queues a download.
func (a *State) SFTPDownload() {
	e := a.SFTPSelectedEntry()
	if e == nil || e.IsDir || a.Backend == nil {
		return
	}
	hostID := a.SFTP.HostID
	remote := a.SFTPSelectedPath()
	a.SFTP.Err = ""
	b := a.Backend
	go func() {
		local, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Title:       i18n.T("sftp.dialog.download.title"),
			DefaultPath: filepath.Base(e.Name),
			ButtonLabel: i18n.T("sftp.action.download"),
		})
		if err != nil {
			a.Post(func() { a.SFTP.Err = i18n.Tf("sftp.error.selectSaveLocation", err.Error()) })
			return
		}
		if strings.TrimSpace(local) == "" {
			return
		}
		id, err := b.SFTP.StartSFTPDownload(hostID, remote, local)
		a.Post(func() {
			if hostID != a.SFTP.HostID {
				return
			}
			if err != nil {
				a.SFTP.Err = i18n.Tf("sftp.error.download", err.Error())
				return
			}
			a.SFTP.Notice = i18n.Tf("sftp.notice.downloadQueued", id)
			a.SFTPRefreshTasks()
		})
	}()
}

// SFTPRefreshTasks reloads the transfer task list.
func (a *State) SFTPRefreshTasks() {
	if a.Backend == nil {
		return
	}
	b := a.Backend
	go func() {
		tasks := b.SFTP.ListSFTPTasks()
		a.Post(func() { a.SFTP.Tasks = tasks })
	}()
}

// HandleSFTPEvent is the backend's transfer event sink.
func (a *State) HandleSFTPEvent(event string, task sftppkg.TaskInfo) {
	a.Post(func() {
		found := false
		prevStatus := ""
		for i := range a.SFTP.Tasks {
			if a.SFTP.Tasks[i].ID == task.ID {
				prevStatus = a.SFTP.Tasks[i].Status
				a.SFTP.Tasks[i] = task
				found = true
				break
			}
		}
		if !found {
			a.SFTP.Tasks = append(a.SFTP.Tasks, task)
		}
		if event == "sftp:start" {
			a.SFTP.TaskPanelOpen = true
		}
		if found && prevStatus != task.Status {
			switch task.Status {
			case string(sftppkg.TaskDone):
				a.notifyUser(i18n.T("sftp.notify.done"), sftpTaskName(task))
			case string(sftppkg.TaskError):
				body := sftpTaskName(task)
				if task.Error != "" {
					body += i18n.T("sftp.notify.errorSeparator") + task.Error
				}
				a.notifyUser(i18n.T("sftp.notify.failed"), body)
			}
		}
	})
}

// sftpTaskName picks a readable file name for a notification.
func sftpTaskName(t sftppkg.TaskInfo) string {
	name := filepath.Base(t.RemotePath)
	if name == "" || name == "." || name == "/" || name == string(filepath.Separator) {
		name = filepath.Base(t.LocalPath)
	}
	if name == "" || name == "." || name == "/" {
		return i18n.T("sftp.taskName.fallback")
	}
	return name
}

// SFTPPause pauses a task.
func (a *State) SFTPPause(id string) { a.sftpTaskAction(id, "pause") }

// SFTPResume resumes a task.
func (a *State) SFTPResume(id string) { a.sftpTaskAction(id, "resume") }

// SFTPCancel cancels a task.
func (a *State) SFTPCancel(id string) { a.sftpTaskAction(id, "cancel") }

// SFTPRemoveTask removes a finished task record.
func (a *State) SFTPRemoveTask(id string) { a.sftpTaskAction(id, "remove") }

func (a *State) sftpTaskAction(id, action string) {
	if id == "" || a.Backend == nil {
		return
	}
	a.SFTP.Err = ""
	b := a.Backend
	go func() {
		var err error
		switch action {
		case "pause":
			err = b.SFTP.SFTPPause(id)
		case "resume":
			err = b.SFTP.SFTPResume(id)
		case "cancel":
			err = b.SFTP.SFTPCancel(id)
		case "remove":
			err = b.SFTP.SFTPRemoveTask(id)
		}
		tasks := b.SFTP.ListSFTPTasks()
		a.Post(func() {
			a.SFTP.Tasks = tasks
			if err != nil {
				a.SFTP.Err = i18n.Tf("sftp.error.taskAction", err.Error())
			}
		})
	}()
}

func sftpTaskInTab(tab int, status string) bool {
	switch tab {
	case SFTPTasksRunning:
		return status == string(sftppkg.TaskRunning)
	case SFTPTasksQueued:
		return status == string(sftppkg.TaskQueued)
	case SFTPTasksPaused:
		return status == string(sftppkg.TaskPaused)
	case SFTPTasksCancelled:
		return status == string(sftppkg.TaskCancelled)
	case SFTPTasksDone:
		return status == string(sftppkg.TaskDone) || status == string(sftppkg.TaskError)
	}
	return false
}

// SFTPVisibleTasks filters tasks by the selected task tab.
func (a *State) SFTPVisibleTasks() []sftppkg.TaskInfo {
	out := make([]sftppkg.TaskInfo, 0, len(a.SFTP.Tasks))
	for _, t := range a.SFTP.Tasks {
		if sftpTaskInTab(a.SFTP.TaskTab, t.Status) {
			out = append(out, t)
		}
	}
	return out
}

// SFTPTaskCount counts tasks in a tab without touching the active tab.
func (a *State) SFTPTaskCount(tab int) int {
	n := 0
	for _, t := range a.SFTP.Tasks {
		if sftpTaskInTab(tab, t.Status) {
			n++
		}
	}
	return n
}

// SFTPTaskActiveCount counts running and queued tasks for the toolbar badge.
func (a *State) SFTPTaskActiveCount() int {
	n := 0
	for _, t := range a.SFTP.Tasks {
		if t.Status == string(sftppkg.TaskRunning) || t.Status == string(sftppkg.TaskQueued) {
			n++
		}
	}
	return n
}

// SFTPPathFor returns the full path of an entry name in the current dir.
func (a *State) SFTPPathFor(name string) string {
	return path.Join(a.SFTP.Path, name)
}

// SFTPStatusText renders a task status in Chinese.
func SFTPStatusText(status string) string {
	switch status {
	case string(sftppkg.TaskQueued):
		return i18n.T("sftp.status.queued")
	case string(sftppkg.TaskRunning):
		return i18n.T("sftp.status.running")
	case string(sftppkg.TaskPaused):
		return i18n.T("sftp.status.paused")
	case string(sftppkg.TaskCancelled):
		return i18n.T("sftp.status.cancelled")
	case string(sftppkg.TaskDone):
		return i18n.T("sftp.status.done")
	case string(sftppkg.TaskError):
		return i18n.T("sftp.status.error")
	default:
		return status
	}
}

// SFTPFormatSize formats bytes for display.
func SFTPFormatSize(n int64) string {
	switch {
	case n < 1024:
		return fmt.Sprintf("%d B", n)
	case n < 1024*1024:
		return fmt.Sprintf("%.1f KB", float64(n)/1024)
	case n < 1024*1024*1024:
		return fmt.Sprintf("%.1f MB", float64(n)/(1024*1024))
	default:
		return fmt.Sprintf("%.1f GB", float64(n)/(1024*1024*1024))
	}
}
