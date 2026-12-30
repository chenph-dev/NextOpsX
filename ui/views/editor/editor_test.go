package editor_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	uieditor "github.com/egoist/mygo/ui/editor"

	"nextopsx/ui/state"
	"nextopsx/ui/views/editor"
)

func editorViewState() *state.State {
	a := &state.State{}
	a.Editor.Active = 0
	a.Editor.Files = []state.EditorFile{
		{Key: "h1\x00/etc/app.conf", HostID: "h1", HostName: "web-01", Path: "/etc/app.conf", Name: "app.conf",
			Editor: &uieditor.State{Buffer: uieditor.NewBuffer("server {\n}\n")}},
		{Key: "h1\x00/etc/other.conf", HostID: "h1", HostName: "web-01", Path: "/etc/other.conf", Name: "other.conf",
			Editor: &uieditor.State{Buffer: func() *uieditor.Buffer {
				b := uieditor.NewBuffer("old\n")
				b.Set("changed\n")
				return b
			}()}},
	}
	return a
}

func TestEditorViewTabsAndSave(t *testing.T) {
	a := editorViewState()
	tt := ui.NewTester(editor.View(a), 900, 600)
	for _, want := range []string{"app.conf", "other.conf ●", "web-01:/etc/app.conf", "保存"} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q in %q", want, tt.Texts())
		}
	}
	if err := tt.Click("other.conf ●"); err != nil {
		t.Fatal(err)
	}
	if a.Editor.Active != 1 {
		t.Fatalf("tab click did not switch: active=%d", a.Editor.Active)
	}
	tt.Frame()
	if !tt.HasText("web-01:/etc/other.conf") {
		t.Fatalf("path did not follow active tab: %q", tt.Texts())
	}
}

func TestEditorViewEmptyAndDialogs(t *testing.T) {
	a := &state.State{}
	a.Editor.Active = -1
	tt := ui.NewTester(editor.View(a), 900, 600)
	if !tt.HasText("双击文件") {
		t.Fatalf("empty hint missing: %q", tt.Texts())
	}

	a = editorViewState()
	a.Editor.CloseTabOpen = true
	a.Editor.CloseTabKey = a.Editor.Files[1].Key
	tt = ui.NewTester(editor.View(a), 900, 600)
	for _, want := range []string{"未保存的修改", "放弃修改", "保存并关闭"} {
		if !tt.HasText(want) {
			t.Fatalf("close tab dialog missing %q: %q", want, tt.Texts())
		}
	}

	a.Editor.CloseTabOpen = false
	a.Editor.CloseWindowOpen = true
	tt = ui.NewTester(editor.View(a), 900, 600)
	for _, want := range []string{"有未保存的文件", "放弃并关闭"} {
		if !tt.HasText(want) {
			t.Fatalf("close window dialog missing %q: %q", want, tt.Texts())
		}
	}
}

func TestEditorViewTitleBarControls(t *testing.T) {
	a := editorViewState()
	min, max, closed := 0, 0, 0
	a.SetEditorWindowControls(
		func() { min++ },
		func() { max++ },
		func() { closed++ },
		func() bool { return false },
	)
	tt := ui.NewTester(editor.View(a), 900, 600)
	for _, label := range []string{"最小化", "最大化", "关闭窗口"} {
		if err := tt.Click(label); err != nil {
			t.Fatalf("title bar button %q: %v", label, err)
		}
	}
	if min != 1 || max != 1 || closed != 1 {
		t.Fatalf("controls = %d/%d/%d", min, max, closed)
	}
}

func TestEditorViewRemoteChangedBanner(t *testing.T) {
	a := editorViewState()
	a.Editor.Files[0].RemoteChanged = true
	tt := ui.NewTester(editor.View(a), 900, 600)
	for _, want := range []string{"远端文件已变更", "重新加载", "app.conf !"} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q in %q", want, tt.Texts())
		}
	}
	a.Editor.Files[0].RemoteChanged = false
	a.Editor.Files[0].RemoteMissing = true
	tt.Frame()
	if !tt.HasText("远端文件已删除") {
		t.Fatalf("missing remote deleted banner: %q", tt.Texts())
	}
}

func TestEditorViewConflictDialogs(t *testing.T) {
	a := editorViewState()
	a.Editor.ConflictOpen = true
	a.Editor.ConflictKey = a.Editor.Files[0].Key
	a.Editor.ConflictKind = "changed"
	tt := ui.NewTester(editor.View(a), 900, 600)
	for _, want := range []string{"远端文件已变更", "仍然覆盖保存", "重新加载远端", "取消"} {
		if !tt.HasText(want) {
			t.Fatalf("changed conflict missing %q: %q", want, tt.Texts())
		}
	}
	a.Editor.ConflictKind = "deleted"
	tt.Frame()
	for _, want := range []string{"远端文件已删除", "是否重新创建并保存"} {
		if !tt.HasText(want) {
			t.Fatalf("deleted conflict missing %q: %q", want, tt.Texts())
		}
	}
	a.Editor.ConflictOpen = false
	a.Editor.ReloadOpen = true
	a.Editor.ReloadKey = a.Editor.Files[0].Key
	tt.Frame()
	for _, want := range []string{"重新加载远端文件", "丢弃本地未保存的修改"} {
		if !tt.HasText(want) {
			t.Fatalf("reload dialog missing %q: %q", want, tt.Texts())
		}
	}
}
