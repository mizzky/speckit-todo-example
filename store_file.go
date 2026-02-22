package main

import (
	"encoding/json"
	"io/ioutil"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"
)

type fileData struct {
	NextID int64   `json:"next_id"`
	Tasks  []*Task `json:"tasks"`
}

// FileStore はファイルに永続化する Store 実装です。
type FileStore struct {
	mu     sync.RWMutex
	tasks  map[int64]*Task
	nextID int64
	path   string
}

// NewFileStore ファイルパスを指定して FileStore を初期化します。
// 存在する場合はファイルからロードします。ロードに失敗した場合は空ストアで返します。
func NewFileStore(path string) (*FileStore, error) {
	fs := &FileStore{tasks: make(map[int64]*Task), path: path}
	if err := fs.load(); err != nil {
		// ロード失敗はエラーを返すが呼び出し側でログを取る想定
		return fs, err
	}
	return fs, nil
}

func (f *FileStore) load() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	data, err := ioutil.ReadFile(f.path)
	if err != nil {
		if os.IsNotExist(err) {
			// no file -> empty store
			f.nextID = 0
			f.tasks = make(map[int64]*Task)
			return nil
		}
		return err
	}
	var fd fileData
	if err := json.Unmarshal(data, &fd); err != nil {
		return err
	}
	m := make(map[int64]*Task, len(fd.Tasks))
	for _, t := range fd.Tasks {
		// copy to avoid shared pointers
		copy := *t
		m[t.ID] = &copy
	}
	f.tasks = m
	f.nextID = fd.NextID
	return nil
}

func (f *FileStore) persist() error {
	// assume caller holds f.mu for writing
	fd := fileData{NextID: f.nextID}
	fd.Tasks = make([]*Task, 0, len(f.tasks))
	for _, t := range f.tasks {
		copy := *t
		fd.Tasks = append(fd.Tasks, &copy)
	}
	b, err := json.MarshalIndent(fd, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(f.path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	tmp := f.path + ".tmp"
	if err := ioutil.WriteFile(tmp, b, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, f.path)
}

// Create implements StoreInterface
func (f *FileStore) Create(t *Task) *Task {
	id := atomic.AddInt64(&f.nextID, 1)
	now := time.Now()
	nt := &Task{
		ID:          id,
		Title:       t.Title,
		Description: t.Description,
		DueDate:     t.DueDate,
		Completed:   t.Completed,
		CreatedAt:   now,
	}
	f.mu.Lock()
	f.tasks[id] = nt
	// persist synchronously
	_ = f.persist()
	f.mu.Unlock()
	// return a copy
	copy := *nt
	return &copy
}

func (f *FileStore) List() []*Task {
	f.mu.RLock()
	defer f.mu.RUnlock()
	out := make([]*Task, 0, len(f.tasks))
	for _, v := range f.tasks {
		copy := *v
		out = append(out, &copy)
	}
	return out
}

func (f *FileStore) Get(id int64) (*Task, bool) {
	f.mu.RLock()
	defer f.mu.RUnlock()
	t, ok := f.tasks[id]
	if !ok {
		return nil, false
	}
	copy := *t
	return &copy, true
}

func (f *FileStore) Update(id int64, upd *Task) (*Task, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	cur, ok := f.tasks[id]
	if !ok {
		return nil, ErrNotFound
	}
	if upd.Title != "" {
		cur.Title = upd.Title
	}
	cur.Description = upd.Description
	cur.DueDate = upd.DueDate
	cur.Completed = upd.Completed
	if err := f.persist(); err != nil {
		return nil, err
	}
	copy := *cur
	return &copy, nil
}

func (f *FileStore) Delete(id int64) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.tasks[id]; !ok {
		return false
	}
	delete(f.tasks, id)
	_ = f.persist()
	return true
}

func (f *FileStore) Toggle(id int64) (*Task, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	cur, ok := f.tasks[id]
	if !ok {
		return nil, ErrNotFound
	}
	cur.Completed = !cur.Completed
	if err := f.persist(); err != nil {
		return nil, err
	}
	copy := *cur
	return &copy, nil
}
