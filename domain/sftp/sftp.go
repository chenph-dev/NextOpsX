// Package sftp 提供基于 SSH 的 SFTP 文件传输（目录浏览、上传、下载、删除、重命名、新建目录）。
// 上传/下载为可暂停/继续/取消的传输任务，支持进度回调。
package sftp

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/pkg/sftp"

	"nextopsx/domain/sshexec"
)

// Entry 远端目录项。
type Entry struct {
	Name    string `json:"name"`
	IsDir   bool   `json:"isDir"`
	Size    int64  `json:"size"`
	Mode    string `json:"mode"`
	ModTime int64  `json:"modTime"`
}

// TaskStatus 传输任务状态。
type TaskStatus string

const (
	TaskQueued    TaskStatus = "queued"
	TaskRunning   TaskStatus = "running"
	TaskPaused    TaskStatus = "paused"
	TaskCancelled TaskStatus = "cancelled"
	TaskDone      TaskStatus = "done"
	TaskError     TaskStatus = "error"
)

// maxConcurrent 同时执行的传输任务数上限，其余进入队列等待。
const maxConcurrent = 2

// Task 一个上传/下载传输任务。
type Task struct {
	ID         string
	HostID     string
	Direction  string // "upload" | "download"
	LocalPath  string
	RemotePath string
	Total      int64
	Done       int64
	Status     TaskStatus
	ErrMsg     string

	mu   sync.Mutex
	cond *sync.Cond

	lastEmitted int64 // 进度事件节流（单 goroutine 访问）
}

// TaskInfo 任务对外快照（handler 返回前端）。
type TaskInfo struct {
	ID         string `json:"id"`
	HostID     string `json:"hostId"`
	Direction  string `json:"direction"`
	LocalPath  string `json:"localPath"`
	RemotePath string `json:"remotePath"`
	Total      int64  `json:"total"`
	Done       int64  `json:"done"`
	Status     string `json:"status"`
	Error      string `json:"error,omitempty"`
}

// progressEmit 传输进度回调（由调用方注入）。
type progressEmit func(t *Task)

// Manager 管理每资产的 SFTP 连接（懒建立、复用、随应用退出释放）与传输任务。
type Manager struct {
	mu       sync.Mutex
	tasks    map[string]*Task
	taskSeq  int
	hostFor  func(hostID string) (*sshexec.Host, error)
	progress progressEmit // 进度/终态
	start    progressEmit // 任务创建（开始）

	sem     chan struct{} // 并发槽信号量
	pending []*Task       // 排队等待启动的任务
}

// NewManager 构造 Manager。hostFor 按 hostID 解析资产凭据；progress/start 回调（可为 nil）。
func NewManager(
	hostFor func(hostID string) (*sshexec.Host, error),
	progress progressEmit,
	start progressEmit,
) *Manager {
	return &Manager{
		tasks:   map[string]*Task{},
		hostFor: hostFor, progress: progress, start: start,
		sem: make(chan struct{}, maxConcurrent),
	}
}

// dial opens a fresh SFTP connection. Connections are not cached: a
// dropped SSH session must not poison every later operation, and a desktop
// browser does not need a long-lived idle connection per host.
func (m *Manager) dial(ctx context.Context, hostID string) (*sftp.Client, error) {
	host, err := m.hostFor(hostID)
	if err != nil {
		return nil, fmt.Errorf("获取资产凭据: %w", err)
	}
	conn, err := sshexec.Dial(ctx, *host)
	if err != nil {
		return nil, err
	}
	client, err := sftp.NewClient(conn)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("建立 SFTP: %w", err)
	}
	return client, nil
}

// ErrFileTooLarge is returned when a file exceeds the caller's byte limit.
var ErrFileTooLarge = errors.New("file too large")

// ErrFileNotFound is returned when the remote file does not exist.
var ErrFileNotFound = errors.New("file not found")

// FileMeta is the remote file metadata used for change detection.
type FileMeta struct {
	Size    int64
	ModTime int64
	Mode    string
}

func fileMeta(info os.FileInfo) FileMeta {
	return FileMeta{Size: info.Size(), ModTime: info.ModTime().Unix(), Mode: info.Mode().String()}
}

func remoteNotFound(err error) bool {
	if errors.Is(err, os.ErrNotExist) {
		return true
	}
	var se *sftp.StatusError
	return errors.As(err, &se) && se.FxCode() == sftp.ErrSSHFxNoSuchFile
}

// StatFile returns a remote file's metadata.
func (m *Manager) StatFile(ctx context.Context, hostID, remotePath string) (FileMeta, error) {
	if err := ctx.Err(); err != nil {
		return FileMeta{}, err
	}
	c, err := m.dial(ctx, hostID)
	if err != nil {
		return FileMeta{}, err
	}
	defer c.Close()
	info, err := c.Stat(remotePath)
	if err != nil {
		if remoteNotFound(err) {
			return FileMeta{}, fmt.Errorf("%w: %s", ErrFileNotFound, remotePath)
		}
		return FileMeta{}, fmt.Errorf("stat %s: %w", remotePath, err)
	}
	return fileMeta(info), nil
}

// ReadFile reads a remote file up to maxBytes (0 means no limit) and returns
// ErrFileTooLarge when it is larger, so huge files are not loaded into memory.
// It also returns the metadata of the opened file for change detection.
func (m *Manager) ReadFile(ctx context.Context, hostID, remotePath string, maxBytes int64) ([]byte, FileMeta, error) {
	if err := ctx.Err(); err != nil {
		return nil, FileMeta{}, err
	}
	c, err := m.dial(ctx, hostID)
	if err != nil {
		return nil, FileMeta{}, err
	}
	defer c.Close()
	f, err := c.Open(remotePath)
	if err != nil {
		if remoteNotFound(err) {
			return nil, FileMeta{}, fmt.Errorf("%w: %s", ErrFileNotFound, remotePath)
		}
		return nil, FileMeta{}, fmt.Errorf("打开 %s: %w", remotePath, err)
	}
	defer f.Close()
	info, statErr := f.Stat()
	var r io.Reader = f
	if maxBytes > 0 {
		r = io.LimitReader(f, maxBytes+1)
	}
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, FileMeta{}, fmt.Errorf("读取 %s: %w", remotePath, err)
	}
	if maxBytes > 0 && int64(len(data)) > maxBytes {
		return nil, FileMeta{}, ErrFileTooLarge
	}
	var meta FileMeta
	if statErr == nil {
		meta = fileMeta(info)
	}
	return data, meta, nil
}

// WriteFile overwrites an existing remote file in place (or creates it when
// create is true), preserving its permissions where the server keeps them for
// a truncating open. It returns the metadata after writing.
func (m *Manager) WriteFile(ctx context.Context, hostID, remotePath string, data []byte, create bool) (FileMeta, error) {
	if err := ctx.Err(); err != nil {
		return FileMeta{}, err
	}
	c, err := m.dial(ctx, hostID)
	if err != nil {
		return FileMeta{}, err
	}
	defer c.Close()
	flags := os.O_WRONLY | os.O_TRUNC
	if create {
		flags |= os.O_CREATE
	}
	f, err := c.OpenFile(remotePath, flags)
	if err != nil {
		return FileMeta{}, fmt.Errorf("打开 %s: %w", remotePath, err)
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return FileMeta{}, fmt.Errorf("写入 %s: %w", remotePath, err)
	}
	meta := FileMeta{}
	if info, err := f.Stat(); err == nil {
		meta = fileMeta(info)
	}
	if err := f.Close(); err != nil {
		return FileMeta{}, fmt.Errorf("关闭 %s: %w", remotePath, err)
	}
	return meta, nil
}

// List 列目录，返回排序后的条目。
func (m *Manager) List(ctx context.Context, hostID, dir string) ([]Entry, error) {
	c, err := m.dial(ctx, hostID)
	if err != nil {
		return nil, err
	}
	defer c.Close()
	infos, err := c.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("列目录 %s: %w", dir, err)
	}
	entries := make([]Entry, 0, len(infos))
	for _, fi := range infos {
		entries = append(entries, Entry{
			Name: fi.Name(), IsDir: fi.IsDir(), Size: fi.Size(),
			Mode: fi.Mode().String(), ModTime: fi.ModTime().Unix(),
		})
	}
	return sortEntries(entries), nil
}

// sortEntries puts directories first, then names case-insensitively.
func sortEntries(entries []Entry) []Entry {
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].IsDir != entries[j].IsDir {
			return entries[i].IsDir
		}
		return strings.ToLower(entries[i].Name) < strings.ToLower(entries[j].Name)
	})
	return entries
}

// Mkdir 新建目录。
func (m *Manager) Mkdir(ctx context.Context, hostID, dir string) error {
	c, err := m.dial(ctx, hostID)
	if err != nil {
		return err
	}
	defer c.Close()
	if err := c.Mkdir(dir); err != nil {
		return fmt.Errorf("新建目录 %s: %w", dir, err)
	}
	return nil
}

// Remove 删除文件或空目录。
func (m *Manager) Remove(ctx context.Context, hostID, p string) error {
	c, err := m.dial(ctx, hostID)
	if err != nil {
		return err
	}
	defer c.Close()
	if err := c.Remove(p); err != nil {
		return fmt.Errorf("删除 %s: %w", p, err)
	}
	return nil
}

// Rename 重命名/移动。
func (m *Manager) Rename(ctx context.Context, hostID, oldPath, newPath string) error {
	c, err := m.dial(ctx, hostID)
	if err != nil {
		return err
	}
	defer c.Close()
	if err := c.Rename(oldPath, newPath); err != nil {
		return fmt.Errorf("重命名 %s: %w", oldPath, err)
	}
	return nil
}

// ============ 传输任务 ============

// newTask 创建任务并登记。
func (m *Manager) newTask(hostID, direction, localPath, remotePath string, total int64) *Task {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.taskSeq++
	id := fmt.Sprintf("task-%d", m.taskSeq)
	t := &Task{
		ID: id, HostID: hostID, Direction: direction,
		LocalPath: localPath, RemotePath: remotePath,
		Total: total, Status: TaskRunning,
	}
	t.cond = sync.NewCond(&t.mu)
	m.tasks[id] = t
	// 任务开始事件：前端自动打开传输任务弹窗
	if m.start != nil {
		m.start(t)
	}
	return t
}

// StartUpload 启动上传任务：本地文件 → 远端目录，入队列等待执行。返回 taskID。
func (m *Manager) StartUpload(ctx context.Context, hostID, localPath, remoteDir string) (string, error) {
	stat, err := os.Stat(localPath)
	if err != nil {
		return "", fmt.Errorf("stat 本地文件: %w", err)
	}
	remotePath := path.Join(remoteDir, filepath.Base(localPath))
	t := m.newTask(hostID, "upload", localPath, remotePath, stat.Size())
	m.enqueue(t)
	return t.ID, nil
}

// StartDownload 启动下载任务：远端文件 → 本地路径，入队列等待执行。返回 taskID。
func (m *Manager) StartDownload(ctx context.Context, hostID, remotePath, localPath string) (string, error) {
	client, err := m.dial(ctx, hostID)
	if err != nil {
		return "", err
	}
	defer client.Close()
	st, err := client.Stat(remotePath)
	if err != nil {
		return "", fmt.Errorf("stat 远端文件: %w", err)
	}
	t := m.newTask(hostID, "download", localPath, remotePath, st.Size())
	m.enqueue(t)
	return t.ID, nil
}

// enqueue 任务入队：标记 queued，加入等待队列，并尝试调度启动。
func (m *Manager) enqueue(t *Task) {
	t.mu.Lock()
	t.Status = TaskQueued
	t.mu.Unlock()
	m.mu.Lock()
	m.pending = append(m.pending, t)
	m.mu.Unlock()
	m.startNext()
}

// startNext 尽力调度：在有并发槽时逐个启动排队任务（跳过已取消的）。
func (m *Manager) startNext() {
	for {
		m.mu.Lock()
		if len(m.pending) == 0 {
			m.mu.Unlock()
			return
		}
		select {
		case m.sem <- struct{}{}:
			t := m.pending[0]
			m.pending = m.pending[1:]
			// t.Status 受 t.mu 保护（CancelTask 并发写）
			t.mu.Lock()
			if t.Status == TaskCancelled {
				t.mu.Unlock()
				<-m.sem // 已被取消，释放槽继续下一个
				m.mu.Unlock()
				continue
			}
			t.Status = TaskRunning
			t.mu.Unlock()
			m.mu.Unlock()
			if m.progress != nil {
				m.progress(t)
			}
			go m.runTask(t)
		default:
			m.mu.Unlock()
			return
		}
	}
}

// runTask 执行任务并在结束时释放并发槽、调度下一个。
func (m *Manager) runTask(t *Task) {
	defer func() {
		// Every path, including pre-copy errors and cancellation, reports
		// its final state to the UI exactly once.
		m.emitFinal(t)
		<-m.sem
		m.startNext()
	}()
	switch t.Direction {
	case "upload":
		m.runUpload(t)
	case "download":
		m.runDownload(t)
	}
}

// PauseTask 暂停任务。
func (m *Manager) PauseTask(id string) error {
	t := m.getTask(id)
	if t == nil {
		return fmt.Errorf("任务不存在")
	}
	t.mu.Lock()
	if t.Status == TaskRunning {
		t.Status = TaskPaused
	}
	t.mu.Unlock()
	return nil
}

// ResumeTask 继续任务。
func (m *Manager) ResumeTask(id string) error {
	t := m.getTask(id)
	if t == nil {
		return fmt.Errorf("任务不存在")
	}
	t.mu.Lock()
	if t.Status == TaskPaused {
		t.Status = TaskRunning
		t.cond.Signal()
	}
	t.mu.Unlock()
	return nil
}

// CancelTask 取消任务（保留记录，状态置 cancelled；进行中的后台 goroutine 检测后退出，
// 队列中的任务由 startNext 跳过）。前端「已删除」页签查看，可再用 RemoveTask 移除记录。
func (m *Manager) CancelTask(id string) error {
	m.mu.Lock()
	t, ok := m.tasks[id]
	m.mu.Unlock()
	if !ok {
		return fmt.Errorf("任务不存在")
	}
	t.mu.Lock()
	if t.Status == TaskRunning || t.Status == TaskPaused || t.Status == TaskQueued {
		t.Status = TaskCancelled
		t.cond.Signal()
	}
	t.mu.Unlock()
	return nil
}

// RemoveTask 从记录中移除任务（清理已结束/已取消的任务）。
func (m *Manager) RemoveTask(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.tasks[id]; !ok {
		return fmt.Errorf("任务不存在")
	}
	delete(m.tasks, id)
	return nil
}

// ListTasks 返回任务快照。
func (m *Manager) ListTasks() []TaskInfo {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]TaskInfo, 0, len(m.tasks))
	for _, t := range m.tasks {
		out = append(out, t.Snapshot())
	}
	return out
}

// Snapshot returns a consistent view of a task for the UI or an event.
func (t *Task) Snapshot() TaskInfo {
	t.mu.Lock()
	defer t.mu.Unlock()
	return TaskInfo{
		ID: t.ID, HostID: t.HostID, Direction: t.Direction,
		LocalPath: t.LocalPath, RemotePath: t.RemotePath,
		Total: t.Total, Done: t.Done,
		Status: string(t.Status), Error: t.ErrMsg,
	}
}

func (m *Manager) getTask(id string) *Task {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.tasks[id]
}

// runUpload 上传任务主体。
func (m *Manager) runUpload(t *Task) {
	client, err := m.dial(context.Background(), t.HostID)
	if err != nil {
		t.finish(TaskError, err.Error())
		return
	}
	defer client.Close()
	local, err := os.Open(t.LocalPath)
	if err != nil {
		t.finish(TaskError, err.Error())
		return
	}
	defer local.Close()
	remote, err := client.Create(t.RemotePath)
	if err != nil {
		t.finish(TaskError, err.Error())
		return
	}
	defer remote.Close()
	m.copyLoop(t, local, remote)
}

// runDownload 下载任务主体。
func (m *Manager) runDownload(t *Task) {
	client, err := m.dial(context.Background(), t.HostID)
	if err != nil {
		t.finish(TaskError, err.Error())
		return
	}
	defer client.Close()
	remote, err := client.Open(t.RemotePath)
	if err != nil {
		t.finish(TaskError, err.Error())
		return
	}
	defer remote.Close()
	local, err := os.Create(t.LocalPath)
	if err != nil {
		t.finish(TaskError, err.Error())
		return
	}
	defer local.Close()
	m.copyLoop(t, remote, local)
}

// copyLoop 块级复制循环：支持暂停（cond.Wait）、取消、进度回调与节流。
func (m *Manager) copyLoop(t *Task, r io.Reader, w io.Writer) {
	buf := make([]byte, 32*1024)
	for {
		t.mu.Lock()
		for t.Status == TaskPaused {
			t.cond.Wait()
		}
		if t.Status == TaskCancelled {
			t.mu.Unlock()
			return
		}
		t.mu.Unlock()

		n, rerr := r.Read(buf)
		if n > 0 {
			if _, werr := w.Write(buf[:n]); werr != nil {
				t.finish(TaskError, werr.Error())
				return
			}
			t.mu.Lock()
			t.Done += int64(n)
			status := t.Status
			t.mu.Unlock()
			// 进度节流：每 512KB 或状态变化时回调
			if m.progress != nil && (t.Done-t.lastEmitted >= 512*1024 || status != TaskRunning) {
				t.lastEmitted = t.Done
				m.progress(t)
			}
			if status == TaskCancelled {
				return
			}
		}
		if rerr == io.EOF {
			t.finish(TaskDone, "")
			return
		}
		if rerr != nil {
			t.finish(TaskError, rerr.Error())
			return
		}
	}
}

// emitFinal 发送最终状态（绕过节流）——任务完成/失败后必须调用，
// 否则前端收不到 done/error 状态，进度到 100% 但状态标签与按钮不更新。
func (m *Manager) emitFinal(t *Task) {
	if m.progress != nil {
		m.progress(t)
	}
}

// finish 结束任务（取消优先级最高）。
func (t *Task) finish(s TaskStatus, errMsg string) {
	t.mu.Lock()
	if t.Status != TaskCancelled {
		t.Status = s
		t.ErrMsg = errMsg
	}
	t.mu.Unlock()
}

// Close 关闭全部连接与任务（应用退出时调用）。
func (m *Manager) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tasks = map[string]*Task{}
}
