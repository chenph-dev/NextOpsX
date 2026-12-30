// Package editor holds the standalone online editor window state: remote
// file tabs, save / conflict flows and window hooks.
package editor

import (
	"bytes"
	"errors"
	"path"
	"unicode/utf8"

	uieditor "github.com/egoist/mygo/ui/editor"

	sftppkg "nextopsx/domain/sftp"
	"nextopsx/i18n"
	"nextopsx/service/backend"
)

// maxEditorFileBytes caps files opened in the online editor (2 MiB).
const maxEditorFileBytes int64 = 2 << 20

// FileClient is the SFTP file API the editor needs; tests substitute a fake.
type FileClient interface {
	ReadSFTPFile(hostID, remotePath string, maxBytes int64) ([]byte, sftppkg.FileMeta, error)
	StatSFTPFile(hostID, remotePath string) (sftppkg.FileMeta, error)
	WriteSFTPFile(hostID, remotePath string, data []byte, create bool) (sftppkg.FileMeta, error)
}

// Env is the host State surface the editor window needs.
type Env interface {
	Backend() *backend.Backend
	Post(fn func())
	FileClient() FileClient
	RefreshSFTPAfterSave(hostID, remoteDir string)
}

// Bind sets the host environment for subsequent actions.
func (s *State) Bind(env Env) { s.env = env }

// State holds the online editor window's open files and dialogs.
type State struct {
	Files  []EditorFile
	Active int

	CloseTabOpen    bool
	CloseTabKey     string
	CloseWindowOpen bool

	ConflictOpen       bool
	ConflictKey        string
	ConflictKind       string // "changed" | "deleted"
	ConflictCloseAfter bool

	ReloadOpen bool
	ReloadKey  string

	showHook       func()
	closeHook      func()
	invalidateHook func()
	minimizeHook   func()
	toggleMaxHook  func()
	closeWinHook   func()
	fullScreenHook func() bool
	customTitle    bool
	seq            uint64
	env            Env
}

// EditorFile is one remote file open in the online editor.
type EditorFile struct {
	Key      string
	HostID   string
	HostName string
	Path     string
	Name     string

	Editor   *uieditor.State
	Loading  bool
	Saving   bool
	ReadOnly bool
	Err      string
	Notice   string

	// Baseline remote metadata for change detection.
	RemoteSize    int64
	RemoteModTime int64
	RemoteChanged bool
	RemoteMissing bool

	seq uint64
}

// Dirty reports whether the file has unsaved edits (or is a text buffer).
func (f *EditorFile) Dirty() bool {
	return f != nil && f.Editor != nil && f.Editor.Buffer != nil && f.Editor.Buffer.Modified()
}

// IsEditableText reports whether data looks like UTF-8 text without NULs.
func IsEditableText(data []byte) bool {
	return bytes.IndexByte(data, 0) < 0 && utf8.Valid(data)
}

func editorKey(hostID, remotePath string) string {
	return hostID + "\x00" + remotePath
}

// ActiveFile returns the active file, or nil.
func (s *State) ActiveFile() *EditorFile {
	if len(s.Files) == 0 {
		return nil
	}
	idx := s.Active
	if idx < 0 || idx >= len(s.Files) {
		idx = len(s.Files) - 1
		s.Active = idx
	}
	return &s.Files[idx]
}

// FileByKey returns the open file with key, or nil.
func (s *State) FileByKey(key string) *EditorFile {
	for i := range s.Files {
		if s.Files[i].Key == key {
			return &s.Files[i]
		}
	}
	return nil
}

// DirtyCount reports how many open files have unsaved edits.
func (s *State) DirtyCount() int {
	n := 0
	for i := range s.Files {
		if s.Files[i].Dirty() {
			n++
		}
	}
	return n
}

// OpenSFTPFile opens a remote file in the online editor window, or focuses it
// when already open, and shows the editor window.
func (s *State) OpenSFTPFile(hostID, hostName, remotePath string) {
	if hostID == "" || remotePath == "" {
		return
	}
	if s.Active < 0 && len(s.Files) == 0 {
		s.Active = -1
	}
	key := editorKey(hostID, remotePath)
	for i := range s.Files {
		if s.Files[i].Key == key {
			s.Active = i
			s.showWindow()
			s.Invalidate()
			return
		}
	}
	s.Files = append(s.Files, EditorFile{
		Key: key, HostID: hostID, HostName: hostName,
		Path: remotePath, Name: path.Base(remotePath), Loading: true,
	})
	s.Active = len(s.Files) - 1
	s.showWindow()
	s.loadFile(key)
}

// ReloadFile reloads a file from the remote host, discarding local edits.
func (s *State) ReloadFile(key string) {
	if f := s.FileByKey(key); f == nil {
		return
	}
	s.loadFile(key)
}

// RequestReload asks before reloading a dirty file.
func (s *State) RequestReload(key string) {
	f := s.FileByKey(key)
	if f == nil {
		return
	}
	if f.Dirty() {
		s.ReloadOpen = true
		s.ReloadKey = key
		s.changed()
		return
	}
	s.loadFile(key)
}

// CancelReload dismisses the reload confirmation.
func (s *State) CancelReload() {
	s.ReloadOpen = false
	s.ReloadKey = ""
	s.changed()
}

// ConfirmReload reloads the file, discarding unsaved edits.
func (s *State) ConfirmReload() {
	key := s.ReloadKey
	s.ReloadOpen = false
	s.ReloadKey = ""
	if key != "" {
		s.loadFile(key)
	}
}

func (s *State) loadFile(key string) {
	f := s.FileByKey(key)
	if f == nil {
		return
	}
	f.Loading = true
	f.Err = ""
	f.Notice = ""
	f.ReadOnly = false
	f.RemoteChanged = false
	f.RemoteMissing = false
	f.Editor = nil
	s.seq++
	f.seq = s.seq
	seq := f.seq
	hostID, remotePath, name := f.HostID, f.Path, f.Name
	s.changed()
	client := s.env.FileClient()
	if client == nil {
		f.Loading = false
		f.Err = i18n.T("editor.error.backendNotReady")
		s.changed()
		return
	}
	go func() {
		data, meta, err := client.ReadSFTPFile(hostID, remotePath, maxEditorFileBytes)
		s.env.Post(func() {
			f := s.FileByKey(key)
			if f == nil || f.seq != seq {
				return
			}
			defer s.changed()
			f.Loading = false
			if err != nil {
				if errors.Is(err, sftppkg.ErrFileTooLarge) {
					f.Err = i18n.T("editor.error.tooLarge")
					return
				}
				f.Err = i18n.Tf("editor.error.read", err.Error())
				return
			}
			if !IsEditableText(data) {
				f.Err = i18n.T("editor.error.binary")
				f.ReadOnly = true
				return
			}
			f.RemoteSize = meta.Size
			f.RemoteModTime = meta.ModTime
			f.RemoteChanged = false
			f.RemoteMissing = false
			buf := uieditor.NewBuffer(string(data))
			if lang := uieditor.LanguageFor(name); lang != nil {
				buf.SetLanguage(lang)
			}
			f.Editor = &uieditor.State{
				Buffer: buf,
				Label:  path.Base(remotePath),
			}
		})
	}()
}

// SetActive switches the active editor tab and checks it for remote
// changes.
func (s *State) SetActive(i int) {
	if i < 0 || i >= len(s.Files) {
		return
	}
	s.Active = i
	s.changed()
	s.CheckRemoteChanges()
}

// CheckRemoteChanges stats the active file and flags remote edits
// without overwriting or reloading local content.
func (s *State) CheckRemoteChanges() {
	f := s.ActiveFile()
	if f == nil || f.Loading || f.Saving || f.Editor == nil {
		return
	}
	client := s.env.FileClient()
	if client == nil {
		return
	}
	key, hostID, remotePath := f.Key, f.HostID, f.Path
	seq, baseSize, baseMod := f.seq, f.RemoteSize, f.RemoteModTime
	go func() {
		meta, err := client.StatSFTPFile(hostID, remotePath)
		s.env.Post(func() {
			f := s.FileByKey(key)
			if f == nil || f.seq != seq {
				return
			}
			defer s.changed()
			if err != nil {
				if errors.Is(err, sftppkg.ErrFileNotFound) {
					f.RemoteMissing = true
					f.RemoteChanged = false
				}
				return
			}
			f.RemoteMissing = false
			f.RemoteChanged = meta.Size != baseSize || meta.ModTime != baseMod
		})
	}()
}

// SaveActive saves the active file.
func (s *State) SaveActive() {
	f := s.ActiveFile()
	if f == nil {
		return
	}
	s.SaveFile(f.Key, false)
}

// SaveFile checks the remote file for changes, then writes it back.
// When closeAfter is true the tab closes once the save succeeds and no newer
// edits appeared.
func (s *State) SaveFile(key string, closeAfter bool) {
	f := s.FileByKey(key)
	if f == nil || f.Loading || f.Saving || f.ReadOnly || f.Editor == nil || f.Editor.Buffer == nil {
		return
	}
	buf := f.Editor.Buffer
	if !buf.Modified() {
		if closeAfter {
			s.closeEditorFileNow(key)
		}
		return
	}
	content, version, err := snapshotBuffer(buf)
	if err != nil {
		f.Err = i18n.Tf("editor.error.save", err.Error())
		s.changed()
		return
	}
	client := s.env.FileClient()
	if client == nil {
		f.Err = i18n.T("editor.error.backendNotReady")
		s.changed()
		return
	}
	hostID, remotePath := f.HostID, f.Path
	baseSize, baseMod := f.RemoteSize, f.RemoteModTime
	s.seq++
	f.seq = s.seq
	seq := f.seq
	f.Saving = true
	f.Err = ""
	f.Notice = ""
	s.changed()
	go func() {
		meta, statErr := client.StatSFTPFile(hostID, remotePath)
		if statErr != nil {
			s.env.Post(func() {
				f := s.FileByKey(key)
				if f == nil || f.seq != seq {
					return
				}
				defer s.changed()
				f.Saving = false
				if errors.Is(statErr, sftppkg.ErrFileNotFound) {
					s.openEditorConflict(key, "deleted", closeAfter)
					return
				}
				f.Err = i18n.Tf("editor.error.save", statErr.Error())
			})
			return
		}
		if meta.Size != baseSize || meta.ModTime != baseMod {
			s.env.Post(func() {
				f := s.FileByKey(key)
				if f == nil || f.seq != seq {
					return
				}
				defer s.changed()
				f.Saving = false
				f.RemoteChanged = true
				s.openEditorConflict(key, "changed", closeAfter)
			})
			return
		}
		newMeta, writeErr := client.WriteSFTPFile(hostID, remotePath, content, false)
		s.env.Post(func() {
			f := s.FileByKey(key)
			if f == nil || f.seq != seq {
				return
			}
			defer s.changed()
			f.Saving = false
			if writeErr != nil {
				f.Err = i18n.Tf("editor.error.save", writeErr.Error())
				return
			}
			s.finishEditorSave(f, newMeta, version, closeAfter)
		})
	}()
}

func snapshotBuffer(buf *uieditor.Buffer) ([]byte, uint64, error) {
	var out bytes.Buffer
	if _, err := buf.WriteTo(&out); err != nil {
		return nil, 0, err
	}
	return out.Bytes(), buf.Version(), nil
}

func (s *State) openEditorConflict(key, kind string, closeAfter bool) {
	s.ConflictOpen = true
	s.ConflictKey = key
	s.ConflictKind = kind
	s.ConflictCloseAfter = closeAfter
}

func (s *State) finishEditorSave(f *EditorFile, meta sftppkg.FileMeta, version uint64, closeAfter bool) {
	f.RemoteSize = meta.Size
	f.RemoteModTime = meta.ModTime
	f.RemoteChanged = false
	f.RemoteMissing = false
	f.Err = ""
	if f.Editor != nil && f.Editor.Buffer != nil {
		if f.Editor.Buffer.Version() == version {
			f.Editor.Buffer.MarkSaved()
			f.Notice = i18n.T("editor.status.saved")
		} else {
			f.Notice = i18n.T("editor.status.savedAgain")
		}
	}
	s.refreshSFTPAfter(f.HostID, f.Path)
	if closeAfter && !f.Dirty() {
		s.closeEditorFileNow(f.Key)
	}
}

// CancelConflict keeps local content and stops saving.
func (s *State) CancelConflict() {
	s.ConflictOpen = false
	s.ConflictKey = ""
	s.ConflictKind = ""
	s.ConflictCloseAfter = false
	s.changed()
}

// ReloadConflict discards local edits and reloads the remote file.
func (s *State) ReloadConflict() {
	key := s.ConflictKey
	s.ConflictOpen = false
	s.ConflictKey = ""
	s.ConflictKind = ""
	s.ConflictCloseAfter = false
	if key != "" {
		s.loadFile(key)
	} else {
		s.changed()
	}
}

// OverwriteConflict writes the local content over the remote file
// despite the conflict; a deleted remote file is recreated.
func (s *State) OverwriteConflict() {
	key := s.ConflictKey
	kind := s.ConflictKind
	closeAfter := s.ConflictCloseAfter
	s.ConflictOpen = false
	s.ConflictKey = ""
	s.ConflictKind = ""
	s.ConflictCloseAfter = false
	if key == "" {
		s.changed()
		return
	}
	s.writeNow(key, closeAfter, kind == "deleted")
}

func (s *State) writeNow(key string, closeAfter, create bool) {
	f := s.FileByKey(key)
	if f == nil || f.Loading || f.Saving || f.ReadOnly || f.Editor == nil || f.Editor.Buffer == nil {
		return
	}
	buf := f.Editor.Buffer
	content, version, err := snapshotBuffer(buf)
	if err != nil {
		f.Err = i18n.Tf("editor.error.save", err.Error())
		s.changed()
		return
	}
	client := s.env.FileClient()
	if client == nil {
		f.Err = i18n.T("editor.error.backendNotReady")
		s.changed()
		return
	}
	hostID, remotePath := f.HostID, f.Path
	s.seq++
	f.seq = s.seq
	seq := f.seq
	f.Saving = true
	f.Err = ""
	f.Notice = ""
	s.changed()
	go func() {
		meta, writeErr := client.WriteSFTPFile(hostID, remotePath, content, create)
		s.env.Post(func() {
			f := s.FileByKey(key)
			if f == nil || f.seq != seq {
				return
			}
			defer s.changed()
			f.Saving = false
			if writeErr != nil {
				f.Err = i18n.Tf("editor.error.save", writeErr.Error())
				return
			}
			s.finishEditorSave(f, meta, version, closeAfter)
		})
	}()
}

func (s *State) refreshSFTPAfter(hostID, remotePath string) {
	s.env.RefreshSFTPAfterSave(hostID, path.Dir(remotePath))
}

// CloseFile closes a tab, asking first when the file has unsaved edits.
func (s *State) CloseFile(key string) {
	f := s.FileByKey(key)
	if f == nil {
		return
	}
	if f.Dirty() {
		s.CloseTabOpen = true
		s.CloseTabKey = key
		s.changed()
		return
	}
	s.closeEditorFileNow(key)
}

// CancelCloseTab dismisses the unsaved-changes dialog.
func (s *State) CancelCloseTab() {
	s.CloseTabOpen = false
	s.CloseTabKey = ""
	s.changed()
}

// DiscardCloseTab closes the tab without saving.
func (s *State) DiscardCloseTab() {
	key := s.CloseTabKey
	s.CloseTabOpen = false
	s.CloseTabKey = ""
	if key != "" {
		s.closeEditorFileNow(key)
	}
}

// SaveAndCloseTab saves the tab and closes it on success.
func (s *State) SaveAndCloseTab() {
	key := s.CloseTabKey
	s.CloseTabOpen = false
	s.CloseTabKey = ""
	if key != "" {
		s.SaveFile(key, true)
	}
}

func (s *State) closeEditorFileNow(key string) {
	idx := -1
	for i := range s.Files {
		if s.Files[i].Key == key {
			idx = i
			break
		}
	}
	if idx < 0 {
		return
	}
	s.Files = append(s.Files[:idx], s.Files[idx+1:]...)
	if len(s.Files) == 0 {
		s.Active = -1
		s.CloseTabOpen = false
		s.CloseTabKey = ""
		s.changed()
		if s.closeHook != nil {
			s.closeHook()
		}
		return
	}
	if s.Active > idx {
		s.Active--
	} else if s.Active >= len(s.Files) {
		s.Active = len(s.Files) - 1
	}
	s.changed()
}

// WindowCloseRequested checks whether the editor window may close; when
// dirty files exist it opens the confirmation dialog instead.
func (s *State) WindowCloseRequested() bool {
	if s.DirtyCount() > 0 {
		s.CloseTabOpen = false
		s.ReloadOpen = false
		s.ConflictOpen = false
		s.CloseWindowOpen = true
		s.changed()
		return false
	}
	return true
}

// CancelCloseWindow dismisses the window-close dialog.
func (s *State) CancelCloseWindow() {
	s.CloseWindowOpen = false
	s.changed()
}

// DiscardCloseWindow discards all edits and closes the editor window.
func (s *State) DiscardCloseWindow() {
	s.CloseWindowOpen = false
	s.Files = nil
	s.Active = -1
	s.CloseTabOpen = false
	s.CloseTabKey = ""
	if s.closeHook != nil {
		s.closeHook()
	}
	s.changed()
}

// WindowClosed resets editor state after the window has closed.
func (s *State) WindowClosed() {
	s.Files = nil
	s.Active = -1
	s.CloseTabOpen = false
	s.CloseTabKey = ""
	s.CloseWindowOpen = false
	s.ConflictOpen = false
	s.ConflictKey = ""
	s.ConflictKind = ""
	s.ConflictCloseAfter = false
	s.ReloadOpen = false
	s.ReloadKey = ""
	s.Invalidate()
}

// SetWindowHooks installs main's editor-window callbacks.
func (s *State) SetWindowHooks(show, closeWin, invalidate func()) {
	s.showHook = show
	s.closeHook = closeWin
	s.invalidateHook = invalidate
}

// SetWindowControls installs the frameless editor title-bar controls.
func (s *State) SetWindowControls(minimize, toggleMaximize, closeFn func(), fullScreen func() bool) {
	s.minimizeHook = minimize
	s.toggleMaxHook = toggleMaximize
	s.closeWinHook = closeFn
	s.fullScreenHook = fullScreen
	s.customTitle = minimize != nil || toggleMaximize != nil || closeFn != nil
}

// CustomTitleBar reports whether the editor window draws its own title bar.
func (s *State) CustomTitleBar() bool { return s.customTitle }

// WindowFullScreen reports the editor window's full-screen state.
func (s *State) WindowFullScreen() bool {
	return s.fullScreenHook != nil && s.fullScreenHook()
}

// MinimizeWindow minimizes the editor window.
func (s *State) MinimizeWindow() {
	if s.minimizeHook != nil {
		s.minimizeHook()
	}
}

// ToggleMaximizeWindow maximizes or restores the editor window.
func (s *State) ToggleMaximizeWindow() {
	if s.toggleMaxHook != nil {
		s.toggleMaxHook()
	}
}

// CloseWindow closes the editor window.
func (s *State) CloseWindow() {
	if s.closeWinHook != nil {
		s.closeWinHook()
	}
}

func (s *State) showWindow() {
	if s.showHook != nil {
		s.showHook()
	}
}

func (s *State) changed() {
	s.Invalidate()
}

func (s *State) Invalidate() {
	if s.invalidateHook != nil {
		s.invalidateHook()
	}
}
