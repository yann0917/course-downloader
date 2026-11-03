// Package jobs 管理下载任务：把每个平台的下载跑在后台，并把进度汇报给界面。
package jobs

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/yann0917/course-downloader/internal/platform"
)

// File 是一个已经处理完的文件。
type File struct {
	// Name 是文件名。
	Name string
	// Path 是完整路径。
	Path string
	// OK 表示这个文件处理成功了。
	OK bool
	// Message 是失败原因。
	Message string
}

// Task 是一个下载任务。
type Task struct {
	// ID 是任务的唯一标识。
	ID string
	// Platform 是任务属于哪个平台。
	Platform platform.Kind
	// Title 是内容标题。
	Title string
	// Name 是当前处理到的那一节。
	Name string
	// Index 是当前第几节，从 1 开始。
	Index int
	// Total 一共多少节。
	Total int
	// Done 成功多少节。
	Done int
	// Failed 失败多少节。
	Failed int
	// Dir 是下载目录。
	Dir string
	// Message 是提示信息。
	Message string
	// Running 表示任务还在跑。
	Running bool
	// Files 是处理完的文件列表。
	Files []File
	// Started 是开始时间。
	Started time.Time
	// Updated 是最近一次变化的时间。
	Updated time.Time

	cancel context.CancelFunc
}

// Percent 是完成的百分比。
func (t *Task) Percent() float64 {
	if t.Total <= 0 {
		if t.Running {
			return 0
		}
		return 1
	}
	p := float64(t.Done+t.Failed) / float64(t.Total)
	if p > 1 {
		p = 1
	}
	return p
}

// Manager 管理所有下载任务。
type Manager struct {
	mu     sync.Mutex
	tasks  []*Task
	byID   map[string]*Task
	seq    int
	notify func()
}

// New 创建一个任务管理器。
func New() *Manager {
	return &Manager{byID: map[string]*Task{}}
}

// SetNotify 设置状态变化时的回调。回调在后台线程上被调用，
// 它应该安排一次界面刷新。
func (m *Manager) SetNotify(fn func()) {
	m.mu.Lock()
	m.notify = fn
	m.mu.Unlock()
}

// Notify 通知界面刷新。
func (m *Manager) Notify() {
	m.mu.Lock()
	fn := m.notify
	m.mu.Unlock()
	if fn != nil {
		fn()
	}
}

// Start 开始一个下载任务，返回任务的标识。
func (m *Manager) Start(p platform.Platform, contentID, format, chapterID, title string) (string, error) {
	m.mu.Lock()
	m.seq++
	id := fmt.Sprintf("%s-%d-%d", p.ID(), time.Now().UnixNano(), m.seq)
	task := &Task{
		ID:       id,
		Platform: p.ID(),
		Title:    title,
		Running:  true,
		Started:  time.Now(),
		Updated:  time.Now(),
	}
	ctx, cancel := context.WithCancel(context.Background())
	task.cancel = cancel
	m.tasks = append(m.tasks, task)
	m.byID[id] = task
	m.mu.Unlock()

	go func() {
		defer cancel()
		err := p.Download(ctx, contentID, format, chapterID, func(pr platform.Progress) {
			m.apply(id, pr)
		})
		m.mu.Lock()
		task.Running = false
		if err != nil {
			task.Message = err.Error()
		}
		task.Updated = time.Now()
		m.mu.Unlock()
		m.Notify()
	}()

	m.Notify()
	return id, nil
}

// apply 把一次进度汇报并进任务状态。
func (m *Manager) apply(id string, pr platform.Progress) {
	m.mu.Lock()
	task, ok := m.byID[id]
	if !ok {
		m.mu.Unlock()
		return
	}
	if pr.Title != "" {
		task.Title = pr.Title
	}
	if pr.Name != "" {
		task.Name = pr.Name
	}
	if pr.Dir != "" {
		task.Dir = pr.Dir
	}
	if pr.Index > 0 {
		task.Index = pr.Index
	}
	if pr.Total > 0 {
		task.Total = pr.Total
	}
	task.Done = pr.Done
	task.Failed = pr.Failed
	if pr.Stage == platform.StageFile && pr.Path != "" {
		task.Files = append(task.Files, File{
			Name:    pr.Name,
			Path:    pr.Path,
			OK:      pr.Message == "",
			Message: pr.Message,
		})
	}
	if pr.Message != "" {
		task.Message = pr.Message
	}
	task.Updated = time.Now()
	m.mu.Unlock()
	m.Notify()
}

// Tasks 返回所有任务的快照。
func (m *Manager) Tasks() []Task {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Task, 0, len(m.tasks))
	for _, t := range m.tasks {
		out = append(out, *t)
	}
	return out
}

// RunningCount 返回还在跑的任务数。
func (m *Manager) RunningCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, t := range m.tasks {
		if t.Running {
			n++
		}
	}
	return n
}

// Dismiss 从列表里去掉一个任务。还在跑的会先停掉。
func (m *Manager) Dismiss(id string) {
	m.mu.Lock()
	task, ok := m.byID[id]
	if ok && task.cancel != nil {
		task.cancel()
		delete(m.byID, id)
	}
	out := m.tasks[:0]
	for _, t := range m.tasks {
		if t.ID != id {
			out = append(out, t)
		}
	}
	m.tasks = out
	m.mu.Unlock()
	m.Notify()
}

// DismissFinished 去掉所有已经结束的任务。
func (m *Manager) DismissFinished() {
	m.mu.Lock()
	out := m.tasks[:0]
	for _, t := range m.tasks {
		if t.Running {
			out = append(out, t)
		}
	}
	m.tasks = out
	m.mu.Unlock()
	m.Notify()
}

// Cancel 停掉一个还在跑的任务。
func (m *Manager) Cancel(id string) {
	m.mu.Lock()
	task, ok := m.byID[id]
	if ok && task.cancel != nil {
		task.cancel()
	}
	m.mu.Unlock()
	m.Notify()
}
