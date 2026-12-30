// Package sftp holds the remote file browser and transfer panel state.
package sftp

import (
	"fmt"
	"path"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	sftppkg "nextopsx/domain/sftp"
	"nextopsx/i18n"
	"nextopsx/service/backend"
	hoststore "nextopsx/store/hosts"
)

// SFTP task tabs, in display order.
const (
	TasksRunning = iota
	TasksQueued
	TasksPaused
	TasksCancelled
	TasksDone
)

// Env is the host State surface the SFTP panel needs.
type Env interface {
	Backend() *backend.Backend
	Post(fn func())
	Notify(title, body string)
	Selected() *hoststore.TreeNode
	IsSSHProtocol(protocol string) bool
	OpenSFTPFile(hostID, hostName, remotePath string)
}

// Bind sets the host environment for subsequent actions.
func (s *State) Bind(env Env) { s.env = env }

// State is the remote file browser and transfer panel state.
type State struct {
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
	env     Env
}

// EnsureSFTP attaches SFTP for the selected SSH asset when needed.
func (s *State) Ensure() {
	n := s.env.Selected()
	if n == nil || n.NodeType != "host" || !s.env.IsSSHProtocol(n.Protocol) {
		return
	}
	if s.HostID != n.ID {
		s.Attach(n)
		return
	}
	if !s.Loading {
		s.Refresh()
	}
}

// AttachSFTPFor loads the root of an SSH asset's filesystem.
func (s *State) Attach(n *hoststore.TreeNode) {
	if n == nil || n.NodeType != "host" || !s.env.IsSSHProtocol(n.Protocol) {
		return
	}
	if s.HostID == n.ID {
		s.HostName = n.Name
		return
	}
	env := s.env
	tasks := s.Tasks
	*s = State{
		HostID: n.ID, HostName: n.Name, Path: "/", Loading: true,
		SelectedRow: -1, Tasks: tasks, TaskTab: TasksRunning,
		env: env,
	}
	s.LoadDir(n.ID, "/")
	s.RefreshTasks()
}

func (s *State) LoadDir(hostID, dir string) {
	s.listSeq++
	seq := s.listSeq
	s.Loading = true
	s.LoadErr = ""
	if s.env.Backend() == nil {
		s.Loading = false
		s.LoadErr = i18n.T("sftp.backendNotReady")
		return
	}
	b := s.env.Backend()
	go func() {
		entries, err := b.SFTP.ListSFTP(hostID, dir)
		s.env.Post(func() {
			if hostID != s.HostID || seq != s.listSeq {
				return
			}
			s.Loading = false
			if err != nil {
				s.LoadErr = i18n.Tf("sftp.error.listDir", err.Error())
				return
			}
			s.Entries = entries
			s.Path = dir
			s.SelectedRow = -1
		})
	}()
}

// SFTPRefresh reloads the current directory.
func (s *State) Refresh() {
	if s.HostID == "" {
		return
	}
	s.Notice = ""
	s.Err = ""
	s.LoadDir(s.HostID, s.Path)
}

// SFTPParentPath returns the parent of the current remote path.
func (s *State) ParentPath() string {
	p := strings.TrimRight(s.Path, "/")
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
func (s *State) GoParent() {
	if s.Path == "/" {
		return
	}
	s.LoadDir(s.HostID, s.ParentPath())
}

// SFTPSelectedEntry returns the selected entry, if any.
func (s *State) SelectedEntry() *sftppkg.Entry {
	i := s.SelectedRow
	if i < 0 || i >= len(s.Entries) {
		return nil
	}
	return &s.Entries[i]
}

// SFTPSelectedPath returns the full remote path of the selection.
func (s *State) SelectedPath() string {
	e := s.SelectedEntry()
	if e == nil {
		return ""
	}
	return s.PathFor(e.Name)
}

// SFTPOpenSelected enters the selected directory or opens the selected file
// in the online editor window.
func (s *State) OpenSelected() {
	e := s.SelectedEntry()
	if e == nil {
		return
	}
	if e.IsDir {
		s.LoadDir(s.HostID, s.PathFor(e.Name))
		return
	}
	s.env.OpenSFTPFile(s.HostID, s.HostName, s.PathFor(e.Name))
}

// SFTPOpenNewFolder opens the new-folder dialog.
func (s *State) OpenNewFolder() {
	s.NewFolderName = ""
	s.NewFolderOpen = true
}

// SFTPCreateFolder creates the folder named in the dialog.
func (s *State) CreateFolder() {
	name := strings.TrimSpace(s.NewFolderName)
	if name == "" {
		s.Err = i18n.T("sftp.error.folderNameRequired")
		return
	}
	hostID := s.HostID
	dir := s.PathFor(name)
	s.Err = ""
	if s.env.Backend() == nil {
		s.Err = i18n.T("sftp.backendNotReady")
		return
	}
	b := s.env.Backend()
	go func() {
		err := b.SFTP.SFTPMkdir(hostID, dir)
		s.env.Post(func() {
			if hostID != s.HostID {
				return
			}
			if err != nil {
				s.Err = i18n.Tf("sftp.error.createFolder", err.Error())
				return
			}
			s.NewFolderOpen = false
			s.LoadDir(hostID, s.Path)
		})
	}()
}

// SFTPOpenRename opens the rename dialog for the selection.
func (s *State) OpenRename() {
	e := s.SelectedEntry()
	if e == nil {
		return
	}
	s.RenameName = e.Name
	s.RenamePath = s.SelectedPath()
	s.RenameOpen = true
}

// SFTPRename applies the rename dialog.
func (s *State) Rename() {
	name := strings.TrimSpace(s.RenameName)
	oldPath := s.RenamePath
	if oldPath == "" {
		s.Err = i18n.T("sftp.error.noRenameEntry")
		return
	}
	if name == "" {
		s.Err = i18n.T("sftp.error.newNameRequired")
		return
	}
	hostID := s.HostID
	newPath := path.Join(path.Dir(oldPath), name)
	if s.env.Backend() == nil {
		s.Err = i18n.T("sftp.backendNotReady")
		return
	}
	b := s.env.Backend()
	go func() {
		err := b.SFTP.SFTPRename(hostID, oldPath, newPath)
		s.env.Post(func() {
			if hostID != s.HostID {
				return
			}
			if err != nil {
				s.Err = i18n.Tf("sftp.error.rename", err.Error())
				return
			}
			s.RenameOpen = false
			s.RenamePath = ""
			s.LoadDir(hostID, s.Path)
		})
	}()
}

// SFTPOpenDelete opens the delete confirmation.
func (s *State) OpenDelete() {
	p := s.SelectedPath()
	if p == "" {
		return
	}
	s.DeletePath = p
	s.ConfirmDelete = true
}

// ConfirmDeletePath deletes the confirmed path.
func (s *State) ConfirmDeletePath() {
	p := s.DeletePath
	if p == "" || s.env.Backend() == nil {
		return
	}
	hostID := s.HostID
	s.Err = ""
	b := s.env.Backend()
	go func() {
		err := b.SFTP.SFTPDelete(hostID, p)
		s.env.Post(func() {
			if hostID != s.HostID {
				return
			}
			if err != nil {
				s.Err = i18n.Tf("sftp.error.delete", err.Error())
				return
			}
			s.DeletePath = ""
			s.LoadDir(hostID, s.Path)
		})
	}()
}

// SFTPUpload picks a local file and queues an upload into the current dir.
func (s *State) Upload() {
	hostID, dir := s.HostID, s.Path
	seq := s.listSeq
	if hostID == "" || s.env.Backend() == nil {
		return
	}
	s.Err = ""
	b := s.env.Backend()
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:       i18n.T("sftp.dialog.upload.title"),
			ButtonLabel: i18n.T("sftp.action.upload"),
		})
		if err != nil {
			s.env.Post(func() { s.Err = i18n.Tf("sftp.error.selectFile", err.Error()) })
			return
		}
		if len(paths) == 0 {
			return
		}
		s.env.Post(func() {
			if hostID != s.HostID || seq != s.listSeq || dir != s.Path {
				s.Err = i18n.T("sftp.error.dirChanged")
				return
			}
			go func() {
				id, err := b.SFTP.StartSFTPUpload(hostID, paths[0], dir)
				s.env.Post(func() {
					if hostID != s.HostID {
						return
					}
					if err != nil {
						s.Err = i18n.Tf("sftp.error.upload", err.Error())
						return
					}
					s.Notice = i18n.Tf("sftp.notice.uploadQueued", id)
					s.RefreshTasks()
				})
			}()
		})
	}()
}

// SFTPDownload picks a local destination and queues a download.
func (s *State) Download() {
	e := s.SelectedEntry()
	if e == nil || e.IsDir || s.env.Backend() == nil {
		return
	}
	hostID := s.HostID
	remote := s.SelectedPath()
	s.Err = ""
	b := s.env.Backend()
	go func() {
		local, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Title:       i18n.T("sftp.dialog.download.title"),
			DefaultPath: filepath.Base(e.Name),
			ButtonLabel: i18n.T("sftp.action.download"),
		})
		if err != nil {
			s.env.Post(func() { s.Err = i18n.Tf("sftp.error.selectSaveLocation", err.Error()) })
			return
		}
		if strings.TrimSpace(local) == "" {
			return
		}
		id, err := b.SFTP.StartSFTPDownload(hostID, remote, local)
		s.env.Post(func() {
			if hostID != s.HostID {
				return
			}
			if err != nil {
				s.Err = i18n.Tf("sftp.error.download", err.Error())
				return
			}
			s.Notice = i18n.Tf("sftp.notice.downloadQueued", id)
			s.RefreshTasks()
		})
	}()
}

// SFTPRefreshTasks reloads the transfer task list.
func (s *State) RefreshTasks() {
	if s.env.Backend() == nil {
		return
	}
	b := s.env.Backend()
	go func() {
		tasks := b.SFTP.ListSFTPTasks()
		s.env.Post(func() { s.Tasks = tasks })
	}()
}

// HandleSFTPEvent is the backend's transfer event sink.
func (s *State) HandleEvent(event string, task sftppkg.TaskInfo) {
	s.env.Post(func() {
		found := false
		prevStatus := ""
		for i := range s.Tasks {
			if s.Tasks[i].ID == task.ID {
				prevStatus = s.Tasks[i].Status
				s.Tasks[i] = task
				found = true
				break
			}
		}
		if !found {
			s.Tasks = append(s.Tasks, task)
		}
		if event == "sftp:start" {
			s.TaskPanelOpen = true
		}
		if found && prevStatus != task.Status {
			switch task.Status {
			case string(sftppkg.TaskDone):
				s.env.Notify(i18n.T("sftp.notify.done"), taskName(task))
			case string(sftppkg.TaskError):
				body := taskName(task)
				if task.Error != "" {
					body += i18n.T("sftp.notify.errorSeparator") + task.Error
				}
				s.env.Notify(i18n.T("sftp.notify.failed"), body)
			}
		}
	})
}

// sftpTaskName picks a readable file name for a notification.
func taskName(t sftppkg.TaskInfo) string {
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
func (s *State) Pause(id string) { s.taskAction(id, "pause") }

// SFTPResume resumes a task.
func (s *State) Resume(id string) { s.taskAction(id, "resume") }

// SFTPCancel cancels a task.
func (s *State) Cancel(id string) { s.taskAction(id, "cancel") }

// SFTPRemoveTask removes a finished task record.
func (s *State) RemoveTask(id string) { s.taskAction(id, "remove") }

func (s *State) taskAction(id, action string) {
	if id == "" || s.env.Backend() == nil {
		return
	}
	s.Err = ""
	b := s.env.Backend()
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
		s.env.Post(func() {
			s.Tasks = tasks
			if err != nil {
				s.Err = i18n.Tf("sftp.error.taskAction", err.Error())
			}
		})
	}()
}

func taskInTab(tab int, status string) bool {
	switch tab {
	case TasksRunning:
		return status == string(sftppkg.TaskRunning)
	case TasksQueued:
		return status == string(sftppkg.TaskQueued)
	case TasksPaused:
		return status == string(sftppkg.TaskPaused)
	case TasksCancelled:
		return status == string(sftppkg.TaskCancelled)
	case TasksDone:
		return status == string(sftppkg.TaskDone) || status == string(sftppkg.TaskError)
	}
	return false
}

// SFTPVisibleTasks filters tasks by the selected task tab.
func (s *State) VisibleTasks() []sftppkg.TaskInfo {
	out := make([]sftppkg.TaskInfo, 0, len(s.Tasks))
	for _, t := range s.Tasks {
		if taskInTab(s.TaskTab, t.Status) {
			out = append(out, t)
		}
	}
	return out
}

// SFTPTaskCount counts tasks in a tab without touching the active tab.
func (s *State) TaskCount(tab int) int {
	n := 0
	for _, t := range s.Tasks {
		if taskInTab(tab, t.Status) {
			n++
		}
	}
	return n
}

// SFTPTaskActiveCount counts running and queued tasks for the toolbar badge.
func (s *State) TaskActiveCount() int {
	n := 0
	for _, t := range s.Tasks {
		if t.Status == string(sftppkg.TaskRunning) || t.Status == string(sftppkg.TaskQueued) {
			n++
		}
	}
	return n
}

// SFTPPathFor returns the full path of an entry name in the current dir.
func (s *State) PathFor(name string) string {
	return path.Join(s.Path, name)
}

// SFTPStatusText renders a task status in Chinese.
func StatusText(status string) string {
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
func FormatSize(n int64) string {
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
