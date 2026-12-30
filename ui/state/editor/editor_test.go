package editor_test

import (
	"testing"

	uieditor "github.com/egoist/mygo/ui/editor"

	sftppkg "nextopsx/domain/sftp"
	. "nextopsx/ui/state"
	editorpkg "nextopsx/ui/state/editor"
)

func editorTestState() *State {
	a := &State{}
	a.Editor.Active = -1
	a.SFTP = SFTPState{
		HostID: "h1", HostName: "web-01", Path: "/etc",
		SelectedRow: 1,
		Entries: []sftppkg.Entry{
			{Name: "nginx", IsDir: true},
			{Name: "app.conf", Size: 128},
		},
	}
	return a
}

func TestEditorTabsSwitchAndClose(t *testing.T) {
	a := editorTestState()
	a.OpenSFTPFile("h1", "web-01", "/etc/a.conf")
	a.OpenSFTPFile("h1", "web-01", "/etc/b.conf")
	a.OpenSFTPFile("h2", "db-01", "/etc/c.conf")
	if len(a.Editor.Files) != 3 || a.Editor.Active != 2 {
		t.Fatalf("files=%d active=%d", len(a.Editor.Files), a.Editor.Active)
	}
	a.EditorSetActive(0)
	if a.EditorActiveFile().Name != "a.conf" {
		t.Fatalf("active = %+v", a.EditorActiveFile())
	}
	a.EditorCloseFile(a.Editor.Files[1].Key)
	if len(a.Editor.Files) != 2 || a.EditorActiveFile().Name != "a.conf" {
		t.Fatalf("after close: %+v active=%+v", a.Editor.Files, a.EditorActiveFile())
	}
	a.EditorCloseFile(a.Editor.Files[0].Key)
	a.EditorCloseFile(a.Editor.Files[0].Key)
	if len(a.Editor.Files) != 0 || a.Editor.Active != -1 {
		t.Fatalf("after closing all: files=%+v active=%d", a.Editor.Files, a.Editor.Active)
	}
}

func TestEditorDirtyCloseConfirm(t *testing.T) {
	a := editorTestState()
	a.OpenSFTPFile("h1", "web-01", "/etc/app.conf")
	f := &a.Editor.Files[0]
	f.Loading = false
	f.Err = ""
	buf := uieditor.NewBuffer("line\n")
	buf.Set("changed\n")
	f.Editor = &uieditor.State{Buffer: buf}
	key := f.Key

	a.EditorCloseFile(key)
	if !a.Editor.CloseTabOpen || a.Editor.CloseTabKey != key {
		t.Fatalf("dirty close did not ask: %+v", a.Editor)
	}
	a.EditorCancelCloseTab()
	if a.Editor.CloseTabOpen || len(a.Editor.Files) != 1 {
		t.Fatalf("cancel should keep the tab: %+v", a.Editor)
	}
	a.EditorCloseFile(key)
	a.EditorDiscardCloseTab()
	if len(a.Editor.Files) != 0 || a.Editor.CloseTabOpen {
		t.Fatalf("discard should close the tab: %+v", a.Editor)
	}
}

func TestEditorWindowCloseConfirm(t *testing.T) {
	a := editorTestState()
	a.Editor.Files = []EditorFile{{
		Key: "h1\x00/etc/app.conf", Name: "app.conf",
		Editor: &uieditor.State{Buffer: func() *uieditor.Buffer {
			b := uieditor.NewBuffer("old")
			b.Set("new")
			return b
		}()},
	}}
	a.Editor.Active = 0
	if a.EditorWindowCloseRequested() {
		t.Fatal("dirty editor window close should be held for confirmation")
	}
	if !a.Editor.CloseWindowOpen {
		t.Fatal("close confirmation missing")
	}
	a.EditorCancelCloseWindow()
	if a.Editor.CloseWindowOpen || len(a.Editor.Files) != 1 {
		t.Fatalf("cancel state = %+v", a.Editor)
	}
	closed := 0
	a.SetEditorWindowHooks(nil, func() { closed++ }, nil)
	a.EditorDiscardCloseWindow()
	if closed != 1 || len(a.Editor.Files) != 0 {
		t.Fatalf("discard close: closed=%d files=%d", closed, len(a.Editor.Files))
	}
	a.EditorWindowClosed()
	if a.Editor.Active != -1 || len(a.Editor.Files) != 0 {
		t.Fatalf("reset state = %+v", a.Editor)
	}
}

func TestEditorSaveWithoutBackendKeepsTab(t *testing.T) {
	a := editorTestState()
	a.Editor.Files = []EditorFile{{
		Key: "h1\x00/etc/app.conf", Name: "app.conf", HostID: "h1", Path: "/etc/app.conf",
		Editor: &uieditor.State{Buffer: func() *uieditor.Buffer {
			b := uieditor.NewBuffer("old")
			b.Set("new")
			return b
		}()},
	}}
	a.Editor.Active = 0
	a.EditorSaveActive()
	f := &a.Editor.Files[0]
	if !f.Dirty() || f.Err == "" || f.Saving {
		t.Fatalf("save without backend = %+v", f)
	}
}

func TestIsEditableText(t *testing.T) {
	if !editorpkg.IsEditableText([]byte("hello\n世界")) {
		t.Fatal("UTF-8 text should be editable")
	}
	if editorpkg.IsEditableText([]byte{0x00, 0x01}) || editorpkg.IsEditableText([]byte{0xff, 0xfe}) {
		t.Fatal("binary data should be rejected")
	}
}
