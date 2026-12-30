package state

import (
	"bytes"
	"errors"
	"path"
	"unicode/utf8"

	"github.com/egoist/mygo/ui/editor"

	sftppkg "nextopsx/domain/sftp"
	"nextopsx/i18n"
)

// maxEditorFileBytes caps files opened in the online editor (2 MiB).
const maxEditorFileBytes int64 = 2 << 20

// EditorState holds the online editor window's open files and dialogs.
type EditorState struct {
	Files  []EditorFile
	Active int

	CloseTabOpen    bool
	CloseTabKey     string
	CloseWindowOpen bool
}

// EditorFile is one remote file open in the online editor.
type EditorFile struct {
	Key      string
	HostID   string
	HostName string
	Path     string
	Name     string

	Editor   *editor.State
	Loading  bool
	Saving   bool
	ReadOnly bool
	Err      string
	Notice   string

	seq uint64
}

// Dirty reports whether the file has unsaved edits (or is a text buffer).
func (f *EditorFile) Dirty() bool {
	return f != nil && f.Editor != nil && f.Editor.Buffer != nil && f.Editor.Buffer.Modified()
}

// isEditableText reports whether data looks like UTF-8 text without NULs.
func isEditableText(data []byte) bool {
	return bytes.IndexByte(data, 0) < 0 && utf8.Valid(data)
}

func editorKey(hostID, remotePath string) string {
	return hostID + "\x00" + remotePath
}

// EditorActiveFile returns the active file, or nil.
func (a *State) EditorActiveFile() *EditorFile {
	if len(a.Editor.Files) == 0 {
		return nil
	}
	idx := a.Editor.Active
	if idx < 0 || idx >= len(a.Editor.Files) {
		idx = len(a.Editor.Files) - 1
		a.Editor.Active = idx
	}
	return &a.Editor.Files[idx]
}

// EditorFileByKey returns the open file with key, or nil.
func (a *State) EditorFileByKey(key string) *EditorFile {
	for i := range a.Editor.Files {
		if a.Editor.Files[i].Key == key {
			return &a.Editor.Files[i]
		}
	}
	return nil
}

// EditorDirtyCount reports how many open files have unsaved edits.
func (a *State) EditorDirtyCount() int {
	n := 0
	for i := range a.Editor.Files {
		if a.Editor.Files[i].Dirty() {
			n++
		}
	}
	return n
}

// OpenSFTPFile opens a remote file in the online editor window, or focuses it
// when already open, and shows the editor window.
func (a *State) OpenSFTPFile(hostID, hostName, remotePath string) {
	if hostID == "" || remotePath == "" {
		return
	}
	if a.Editor.Active < 0 && len(a.Editor.Files) == 0 {
		a.Editor.Active = -1
	}
	key := editorKey(hostID, remotePath)
	for i := range a.Editor.Files {
		if a.Editor.Files[i].Key == key {
			a.Editor.Active = i
			a.showEditorWindow()
			a.invalidateEditor()
			return
		}
	}
	a.Editor.Files = append(a.Editor.Files, EditorFile{
		Key: key, HostID: hostID, HostName: hostName,
		Path: remotePath, Name: path.Base(remotePath), Loading: true,
	})
	a.Editor.Active = len(a.Editor.Files) - 1
	a.showEditorWindow()
	a.editorLoad(key)
}

// EditorReloadFile reloads a file from the remote host.
func (a *State) EditorReloadFile(key string) {
	if f := a.EditorFileByKey(key); f == nil {
		return
	}
	a.editorLoad(key)
}

func (a *State) editorLoad(key string) {
	f := a.EditorFileByKey(key)
	if f == nil {
		return
	}
	f.Loading = true
	f.Err = ""
	f.Notice = ""
	f.ReadOnly = false
	f.Editor = nil
	a.editorSeq++
	f.seq = a.editorSeq
	seq := f.seq
	hostID, remotePath, name := f.HostID, f.Path, f.Name
	a.editorChanged()
	b := a.Backend
	if b == nil {
		f.Loading = false
		f.Err = i18n.T("editor.error.backendNotReady")
		a.editorChanged()
		return
	}
	go func() {
		data, err := b.SFTP.ReadSFTPFile(hostID, remotePath, maxEditorFileBytes)
		a.Post(func() {
			f := a.EditorFileByKey(key)
			if f == nil || f.seq != seq {
				return
			}
			defer a.editorChanged()
			f.Loading = false
			if err != nil {
				if errors.Is(err, sftppkg.ErrFileTooLarge) {
					f.Err = i18n.T("editor.error.tooLarge")
					return
				}
				f.Err = i18n.Tf("editor.error.read", err.Error())
				return
			}
			if !isEditableText(data) {
				f.Err = i18n.T("editor.error.binary")
				f.ReadOnly = true
				return
			}
			buf := editor.NewBuffer(string(data))
			if lang := editor.LanguageFor(name); lang != nil {
				buf.SetLanguage(lang)
			}
			f.Editor = &editor.State{
				Buffer: buf,
				Label:  path.Base(remotePath),
			}
		})
	}()
}

// EditorSetActive switches the active editor tab.
func (a *State) EditorSetActive(i int) {
	if i < 0 || i >= len(a.Editor.Files) {
		return
	}
	a.Editor.Active = i
	a.editorChanged()
}

// EditorSaveActive saves the active file.
func (a *State) EditorSaveActive() {
	f := a.EditorActiveFile()
	if f == nil {
		return
	}
	a.EditorSaveFile(f.Key, false)
}

// EditorSaveFile writes a file back to the remote host. When closeAfter is
// true the tab closes once the save succeeds and no newer edits appeared.
func (a *State) EditorSaveFile(key string, closeAfter bool) {
	f := a.EditorFileByKey(key)
	if f == nil || f.Loading || f.Saving || f.ReadOnly || f.Editor == nil || f.Editor.Buffer == nil {
		return
	}
	buf := f.Editor.Buffer
	if !buf.Modified() {
		if closeAfter {
			a.closeEditorFileNow(key)
		}
		return
	}
	var out bytes.Buffer
	if _, err := buf.WriteTo(&out); err != nil {
		f.Err = i18n.Tf("editor.error.save", err.Error())
		return
	}
	content := out.Bytes()
	version := buf.Version()
	hostID, remotePath := f.HostID, f.Path
	a.editorSeq++
	f.seq = a.editorSeq
	seq := f.seq
	f.Saving = true
	f.Err = ""
	f.Notice = ""
	a.editorChanged()
	b := a.Backend
	if b == nil {
		f.Saving = false
		f.Err = i18n.T("editor.error.backendNotReady")
		a.editorChanged()
		return
	}
	go func() {
		err := b.SFTP.WriteSFTPFile(hostID, remotePath, content)
		a.Post(func() {
			f := a.EditorFileByKey(key)
			if f == nil || f.seq != seq {
				return
			}
			defer a.editorChanged()
			f.Saving = false
			if err != nil {
				f.Err = i18n.Tf("editor.error.save", err.Error())
				return
			}
			if f.Editor != nil && f.Editor.Buffer != nil {
				if f.Editor.Buffer.Version() == version {
					f.Editor.Buffer.MarkSaved()
					f.Err = ""
					f.Notice = i18n.T("editor.status.saved")
				} else {
					f.Notice = i18n.T("editor.status.savedAgain")
				}
			}
			a.refreshSFTPAfterEditorSave(hostID, remotePath)
			if closeAfter {
				if f.Dirty() {
					return
				}
				a.closeEditorFileNow(key)
			}
		})
	}()
}

func (a *State) refreshSFTPAfterEditorSave(hostID, remotePath string) {
	if a.SFTP.HostID != hostID || !a.Layout.SFTPOpen {
		return
	}
	if a.SFTP.Path != path.Dir(remotePath) {
		return
	}
	a.loadSFTPDir(hostID, a.SFTP.Path)
}

// EditorCloseFile closes a tab, asking first when the file has unsaved edits.
func (a *State) EditorCloseFile(key string) {
	f := a.EditorFileByKey(key)
	if f == nil {
		return
	}
	if f.Dirty() {
		a.Editor.CloseTabOpen = true
		a.Editor.CloseTabKey = key
		a.editorChanged()
		return
	}
	a.closeEditorFileNow(key)
}

// EditorCancelCloseTab dismisses the unsaved-changes dialog.
func (a *State) EditorCancelCloseTab() {
	a.Editor.CloseTabOpen = false
	a.Editor.CloseTabKey = ""
	a.editorChanged()
}

// EditorDiscardCloseTab closes the tab without saving.
func (a *State) EditorDiscardCloseTab() {
	key := a.Editor.CloseTabKey
	a.Editor.CloseTabOpen = false
	a.Editor.CloseTabKey = ""
	if key != "" {
		a.closeEditorFileNow(key)
	}
}

// EditorSaveAndCloseTab saves the tab and closes it on success.
func (a *State) EditorSaveAndCloseTab() {
	key := a.Editor.CloseTabKey
	a.Editor.CloseTabOpen = false
	a.Editor.CloseTabKey = ""
	if key != "" {
		a.EditorSaveFile(key, true)
	}
}

func (a *State) closeEditorFileNow(key string) {
	idx := -1
	for i := range a.Editor.Files {
		if a.Editor.Files[i].Key == key {
			idx = i
			break
		}
	}
	if idx < 0 {
		return
	}
	a.Editor.Files = append(a.Editor.Files[:idx], a.Editor.Files[idx+1:]...)
	if len(a.Editor.Files) == 0 {
		a.Editor.Active = -1
		a.Editor.CloseTabOpen = false
		a.Editor.CloseTabKey = ""
		a.editorChanged()
		if a.editorCloseWin != nil {
			a.editorCloseWin()
		}
		return
	}
	if a.Editor.Active > idx {
		a.Editor.Active--
	} else if a.Editor.Active >= len(a.Editor.Files) {
		a.Editor.Active = len(a.Editor.Files) - 1
	}
	a.editorChanged()
}

// EditorWindowCloseRequested checks whether the editor window may close; when
// dirty files exist it opens the confirmation dialog instead.
func (a *State) EditorWindowCloseRequested() bool {
	if a.EditorDirtyCount() > 0 {
		a.Editor.CloseWindowOpen = true
		a.editorChanged()
		return false
	}
	return true
}

// EditorCancelCloseWindow dismisses the window-close dialog.
func (a *State) EditorCancelCloseWindow() {
	a.Editor.CloseWindowOpen = false
	a.editorChanged()
}

// EditorDiscardCloseWindow discards all edits and closes the editor window.
func (a *State) EditorDiscardCloseWindow() {
	a.Editor.CloseWindowOpen = false
	a.Editor.Files = nil
	a.Editor.Active = -1
	a.Editor.CloseTabOpen = false
	a.Editor.CloseTabKey = ""
	if a.editorCloseWin != nil {
		a.editorCloseWin()
	}
	a.editorChanged()
}

// EditorWindowClosed resets editor state after the window has closed.
func (a *State) EditorWindowClosed() {
	a.Editor = EditorState{Active: -1}
	a.invalidateEditor()
}

// SetEditorWindowHooks installs main's editor-window callbacks.
func (a *State) SetEditorWindowHooks(show, closeWin, invalidate func()) {
	a.editorShow = show
	a.editorCloseWin = closeWin
	a.editorInvalidate = invalidate
}

// SetEditorWindowControls installs the frameless editor title-bar controls.
func (a *State) SetEditorWindowControls(minimize, toggleMaximize, closeFn func(), fullScreen func() bool) {
	a.editorMinimizeFn = minimize
	a.editorToggleMaxFn = toggleMaximize
	a.editorCloseFn = closeFn
	a.editorFullScreen = fullScreen
	a.editorCustomTitle = minimize != nil || toggleMaximize != nil || closeFn != nil
}

// EditorCustomTitleBar reports whether the editor window draws its own title bar.
func (a *State) EditorCustomTitleBar() bool { return a.editorCustomTitle }

// EditorWindowFullScreen reports the editor window's full-screen state.
func (a *State) EditorWindowFullScreen() bool {
	return a.editorFullScreen != nil && a.editorFullScreen()
}

// EditorMinimizeWindow minimizes the editor window.
func (a *State) EditorMinimizeWindow() {
	if a.editorMinimizeFn != nil {
		a.editorMinimizeFn()
	}
}

// EditorToggleMaximizeWindow maximizes or restores the editor window.
func (a *State) EditorToggleMaximizeWindow() {
	if a.editorToggleMaxFn != nil {
		a.editorToggleMaxFn()
	}
}

// EditorCloseWindow closes the editor window.
func (a *State) EditorCloseWindow() {
	if a.editorCloseFn != nil {
		a.editorCloseFn()
	}
}

func (a *State) showEditorWindow() {
	if a.editorShow != nil {
		a.editorShow()
	}
}

func (a *State) editorChanged() {
	a.invalidateEditor()
}

func (a *State) invalidateEditor() {
	if a.editorInvalidate != nil {
		a.editorInvalidate()
	}
}
