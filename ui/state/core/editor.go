package core

import (
	"nextopsx/service/backend"
	"nextopsx/ui/state/editor"
)

// EditorState holds the online editor window's open files and dialogs.
type EditorState = editor.State

// EditorFile is one remote file open in the online editor.
type EditorFile = editor.EditorFile

// sftpFileClient is kept as an alias for tests in this package.
type sftpFileClient = editor.FileClient

type editorEnv struct{ a *State }

func (e editorEnv) Backend() *backend.Backend { return e.a.Backend }
func (e editorEnv) Post(fn func())            { e.a.Post(fn) }
func (e editorEnv) FileClient() editor.FileClient {
	if e.a.sftpFiles != nil {
		return e.a.sftpFiles
	}
	if e.a.Backend != nil {
		return e.a.Backend.SFTP
	}
	return nil
}
func (e editorEnv) RefreshSFTPAfterSave(hostID, remoteDir string) {
	if e.a.SFTP.HostID != hostID || !e.a.Layout.SFTPOpen {
		return
	}
	if e.a.SFTP.Path != remoteDir {
		return
	}
	e.a.loadSFTPDir(hostID, e.a.SFTP.Path)
}

func (a *State) bindEditor() {
	a.Editor.Bind(editorEnv{a})
}

func editorKey(hostID, remotePath string) string {
	return hostID + "\x00" + remotePath
}

func (a *State) EditorActiveFile() *EditorFile { return a.Editor.ActiveFile() }
func (a *State) EditorFileByKey(key string) *EditorFile {
	return a.Editor.FileByKey(key)
}
func (a *State) EditorDirtyCount() int { return a.Editor.DirtyCount() }

func (a *State) OpenSFTPFile(hostID, hostName, remotePath string) {
	a.bindEditor()
	a.Editor.OpenSFTPFile(hostID, hostName, remotePath)
}
func (a *State) EditorReloadFile(key string) {
	a.bindEditor()
	a.Editor.ReloadFile(key)
}
func (a *State) EditorRequestReload(key string) {
	a.bindEditor()
	a.Editor.RequestReload(key)
}
func (a *State) EditorCancelReload() { a.Editor.CancelReload() }
func (a *State) EditorConfirmReload() {
	a.bindEditor()
	a.Editor.ConfirmReload()
}
func (a *State) EditorSetActive(i int) {
	a.bindEditor()
	a.Editor.SetActive(i)
}
func (a *State) EditorCheckRemoteChanges() {
	a.bindEditor()
	a.Editor.CheckRemoteChanges()
}
func (a *State) EditorSaveActive() {
	a.bindEditor()
	a.Editor.SaveActive()
}
func (a *State) EditorSaveFile(key string, closeAfter bool) {
	a.bindEditor()
	a.Editor.SaveFile(key, closeAfter)
}
func (a *State) EditorCancelConflict() { a.Editor.CancelConflict() }
func (a *State) EditorReloadConflict() {
	a.bindEditor()
	a.Editor.ReloadConflict()
}
func (a *State) EditorOverwriteConflict() {
	a.bindEditor()
	a.Editor.OverwriteConflict()
}
func (a *State) EditorCloseFile(key string) {
	a.bindEditor()
	a.Editor.CloseFile(key)
}
func (a *State) EditorCancelCloseTab()  { a.Editor.CancelCloseTab() }
func (a *State) EditorDiscardCloseTab() { a.Editor.DiscardCloseTab() }
func (a *State) EditorSaveAndCloseTab() {
	a.bindEditor()
	a.Editor.SaveAndCloseTab()
}
func (a *State) EditorWindowCloseRequested() bool { return a.Editor.WindowCloseRequested() }
func (a *State) EditorCancelCloseWindow()         { a.Editor.CancelCloseWindow() }
func (a *State) EditorDiscardCloseWindow() {
	a.Editor.DiscardCloseWindow()
}
func (a *State) EditorWindowClosed() { a.Editor.WindowClosed() }
func (a *State) SetEditorWindowHooks(show, closeWin, invalidate func()) {
	a.Editor.SetWindowHooks(show, closeWin, invalidate)
}
func (a *State) SetEditorWindowControls(minimize, toggleMaximize, closeFn func(), fullScreen func() bool) {
	a.Editor.SetWindowControls(minimize, toggleMaximize, closeFn, fullScreen)
}
func (a *State) EditorCustomTitleBar() bool   { return a.Editor.CustomTitleBar() }
func (a *State) EditorWindowFullScreen() bool { return a.Editor.WindowFullScreen() }
func (a *State) EditorMinimizeWindow()        { a.Editor.MinimizeWindow() }
func (a *State) EditorToggleMaximizeWindow()  { a.Editor.ToggleMaximizeWindow() }
func (a *State) EditorCloseWindow()           { a.Editor.CloseWindow() }
func (a *State) invalidateEditor()            { a.Editor.Invalidate() }
func (a *State) editorChanged()               { a.Editor.Invalidate() }

func isEditableText(data []byte) bool { return editor.IsEditableText(data) }
