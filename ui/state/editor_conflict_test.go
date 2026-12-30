package state

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	sftppkg "nextopsx/domain/sftp"
)

type fakeEditorSFTP struct {
	mu       sync.Mutex
	content  []byte
	meta     sftppkg.FileMeta
	statErr  error
	readErr  error
	writeErr error
	writes   []fakeWrite
}

type fakeWrite struct {
	path   string
	data   string
	create bool
}

func (f *fakeEditorSFTP) ReadSFTPFile(hostID, remotePath string, maxBytes int64) ([]byte, sftppkg.FileMeta, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.readErr != nil {
		return nil, sftppkg.FileMeta{}, f.readErr
	}
	return append([]byte(nil), f.content...), f.meta, nil
}

func (f *fakeEditorSFTP) StatSFTPFile(hostID, remotePath string) (sftppkg.FileMeta, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.statErr != nil {
		return sftppkg.FileMeta{}, f.statErr
	}
	return f.meta, nil
}

func (f *fakeEditorSFTP) WriteSFTPFile(hostID, remotePath string, data []byte, create bool) (sftppkg.FileMeta, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.writeErr != nil {
		return sftppkg.FileMeta{}, f.writeErr
	}
	f.writes = append(f.writes, fakeWrite{path: remotePath, data: string(data), create: create})
	f.content = append([]byte(nil), data...)
	f.meta.Size = int64(len(data))
	f.meta.ModTime++
	return f.meta, nil
}

func (f *fakeEditorSFTP) setRemote(content string, modTime int64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.content = []byte(content)
	f.meta = sftppkg.FileMeta{Size: int64(len(content)), ModTime: modTime}
}

func (f *fakeEditorSFTP) writeCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.writes)
}

func waitEditor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timeout waiting for %s", what)
		}
		time.Sleep(time.Millisecond)
	}
}

func openEditorTestFile(t *testing.T, fake *fakeEditorSFTP) (*State, *EditorFile) {
	t.Helper()
	a := &State{sftpFiles: fake}
	a.Editor.Active = -1
	a.OpenSFTPFile("h1", "web-01", "/etc/app.conf")
	waitEditor(t, "file load", func() bool {
		f := a.EditorFileByKey(editorKey("h1", "/etc/app.conf"))
		return f != nil && !f.Loading && f.Editor != nil
	})
	return a, a.EditorActiveFile()
}

func TestEditorSaveUnchangedUpdatesBaseline(t *testing.T) {
	fake := &fakeEditorSFTP{}
	fake.setRemote("hello", 100)
	a, f := openEditorTestFile(t, fake)
	if f.RemoteSize != 5 || f.RemoteModTime != 100 {
		t.Fatalf("baseline = %d/%d", f.RemoteSize, f.RemoteModTime)
	}
	f.Editor.Buffer.Set("hello2")
	a.EditorSaveActive()
	waitEditor(t, "save", func() bool {
		f := a.EditorActiveFile()
		return f != nil && !f.Saving && !f.Dirty()
	})
	f = a.EditorActiveFile()
	if f.RemoteSize != 6 || f.RemoteModTime != 101 {
		t.Fatalf("baseline after save = %d/%d", f.RemoteSize, f.RemoteModTime)
	}
	if fake.writeCount() != 1 || fake.writes[0].data != "hello2" || fake.writes[0].create {
		t.Fatalf("writes = %+v", fake.writes)
	}
	if f.Err != "" || f.RemoteChanged || f.Notice == "" {
		t.Fatalf("state after save = %+v", f)
	}
}

func TestEditorSaveConflictCancelOverwriteReload(t *testing.T) {
	fake := &fakeEditorSFTP{}
	fake.setRemote("hello", 100)
	a, f := openEditorTestFile(t, fake)
	key := f.Key

	// Remote changed; saving must ask first.
	fake.setRemote("remote!", 200)
	f.Editor.Buffer.Set("local")
	a.EditorSaveActive()
	waitEditor(t, "conflict", func() bool { return a.Editor.ConflictOpen })
	if a.Editor.ConflictKind != "changed" || fake.writeCount() != 0 {
		t.Fatalf("conflict kind=%q writes=%d", a.Editor.ConflictKind, fake.writeCount())
	}
	if f := a.EditorActiveFile(); !f.RemoteChanged || !f.Dirty() || f.Saving {
		t.Fatalf("state during conflict = %+v", f)
	}
	a.EditorCancelConflict()
	if a.Editor.ConflictOpen || !a.EditorActiveFile().Dirty() {
		t.Fatalf("cancel state = %+v", a.Editor)
	}

	// Overwrite writes despite the conflict and updates the baseline.
	a.EditorSaveActive()
	waitEditor(t, "conflict again", func() bool { return a.Editor.ConflictOpen })
	a.EditorOverwriteConflict()
	waitEditor(t, "overwrite save", func() bool {
		f := a.EditorActiveFile()
		return f != nil && !f.Saving && !f.Dirty()
	})
	if fake.writeCount() != 1 || fake.writes[0].data != "local" {
		t.Fatalf("overwrite writes = %+v", fake.writes)
	}
	if f := a.EditorActiveFile(); f.RemoteSize != 5 || f.RemoteChanged {
		t.Fatalf("baseline after overwrite = %+v", f)
	}

	// Reload discards local edits and reads the newer remote content.
	fake.setRemote("remote-new", 300)
	f.Editor.Buffer.Set("local-2")
	a.EditorSaveActive()
	waitEditor(t, "conflict for reload", func() bool { return a.Editor.ConflictOpen })
	a.EditorReloadConflict()
	waitEditor(t, "reload", func() bool {
		f := a.EditorFileByKey(key)
		return f != nil && !f.Loading && f.Editor != nil && !f.Dirty()
	})
	f = a.EditorFileByKey(key)
	if f.Editor.Buffer.String() != "remote-new" || f.RemoteModTime != 300 {
		t.Fatalf("reloaded = %q meta=%+v", f.Editor.Buffer.String(), f)
	}
	if fake.writeCount() != 1 {
		t.Fatalf("reload should not write: %d", fake.writeCount())
	}
}

func TestEditorSaveDeletedConflictRecreates(t *testing.T) {
	fake := &fakeEditorSFTP{}
	fake.setRemote("hello", 100)
	a, f := openEditorTestFile(t, fake)
	f.Editor.Buffer.Set("local")
	fake.mu.Lock()
	fake.statErr = fmt.Errorf("%w: /etc/app.conf", sftppkg.ErrFileNotFound)
	fake.mu.Unlock()
	a.EditorSaveActive()
	waitEditor(t, "deleted conflict", func() bool { return a.Editor.ConflictOpen })
	if a.Editor.ConflictKind != "deleted" {
		t.Fatalf("kind = %q", a.Editor.ConflictKind)
	}
	a.EditorOverwriteConflict()
	waitEditor(t, "recreated save", func() bool {
		f := a.EditorActiveFile()
		return f != nil && !f.Saving && !f.Dirty()
	})
	if fake.writeCount() != 1 || !fake.writes[0].create {
		t.Fatalf("deleted overwrite writes = %+v", fake.writes)
	}
}

func TestEditorPassiveRemoteCheck(t *testing.T) {
	fake := &fakeEditorSFTP{}
	fake.setRemote("hello", 100)
	a, _ := openEditorTestFile(t, fake)
	fake.setRemote("changed", 200)
	a.EditorCheckRemoteChanges()
	waitEditor(t, "remote changed flag", func() bool {
		f := a.EditorActiveFile()
		return f != nil && f.RemoteChanged
	})
	fake.mu.Lock()
	fake.statErr = fmt.Errorf("%w: /etc/app.conf", sftppkg.ErrFileNotFound)
	fake.mu.Unlock()
	a.EditorCheckRemoteChanges()
	waitEditor(t, "remote missing flag", func() bool {
		f := a.EditorActiveFile()
		return f != nil && f.RemoteMissing
	})
}

func TestEditorRequestReloadDirtyAsks(t *testing.T) {
	fake := &fakeEditorSFTP{}
	fake.setRemote("hello", 100)
	a, f := openEditorTestFile(t, fake)
	key := f.Key
	f.Editor.Buffer.Set("local")
	a.EditorRequestReload(key)
	if !a.Editor.ReloadOpen || a.Editor.ReloadKey != key {
		t.Fatalf("reload confirm not shown: %+v", a.Editor)
	}
	a.EditorCancelReload()
	if a.Editor.ReloadOpen || !a.EditorActiveFile().Dirty() {
		t.Fatalf("cancel reload changed state: %+v", a.Editor)
	}
	a.EditorRequestReload(key)
	a.EditorConfirmReload()
	waitEditor(t, "reload after confirm", func() bool {
		f := a.EditorFileByKey(key)
		return f != nil && !f.Loading && f.Editor != nil && !f.Dirty()
	})
	if a.EditorFileByKey(key).Editor.Buffer.String() != "hello" {
		t.Fatalf("reload content = %q", a.EditorFileByKey(key).Editor.Buffer.String())
	}
}

func TestEditorSaveErrorKeepsModified(t *testing.T) {
	fake := &fakeEditorSFTP{}
	fake.setRemote("hello", 100)
	a, f := openEditorTestFile(t, fake)
	f.Editor.Buffer.Set("local")
	fake.mu.Lock()
	fake.writeErr = errors.New("disk full")
	fake.mu.Unlock()
	a.EditorSaveActive()
	waitEditor(t, "save error", func() bool {
		f := a.EditorActiveFile()
		return f != nil && !f.Saving && f.Err != ""
	})
	f = a.EditorActiveFile()
	if !f.Dirty() || f.Err == "" {
		t.Fatalf("save error state = %+v", f)
	}
}
