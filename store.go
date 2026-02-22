package main

import (
	"errors"
	"sync"
	"sync/atomic"
	"time"
)

type Store struct {
	mu     sync.RWMutex
	tasks  map[int64]*Task
	nextID int64
}

func NewStore() *Store {
	return &Store{tasks: make(map[int64]*Task)}
}

func (s *Store) Create(t *Task) *Task {
	id := atomic.AddInt64(&s.nextID, 1)
	now := time.Now()
	nt := &Task{
		ID:          id,
		Title:       t.Title,
		Description: t.Description,
		DueDate:     t.DueDate,
		Completed:   t.Completed,
		CreatedAt:   now,
	}
	s.mu.Lock()
	s.tasks[id] = nt
	s.mu.Unlock()
	return nt
}

func (s *Store) List() []*Task {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Task, 0, len(s.tasks))
	for _, v := range s.tasks {
		// return copies to avoid races
		copy := *v
		out = append(out, &copy)
	}
	return out
}

func (s *Store) Get(id int64) (*Task, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.tasks[id]
	if !ok {
		return nil, false
	}
	copy := *t
	return &copy, true
}

func (s *Store) Update(id int64, upd *Task) (*Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, ok := s.tasks[id]
	if !ok {
		return nil, errors.New("not found")
	}
	if upd.Title != "" {
		cur.Title = upd.Title
	}
	cur.Description = upd.Description
	cur.DueDate = upd.DueDate
	cur.Completed = upd.Completed
	copy := *cur
	return &copy, nil
}

func (s *Store) Delete(id int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.tasks[id]; !ok {
		return false
	}
	delete(s.tasks, id)
	return true
}

func (s *Store) Toggle(id int64) (*Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, ok := s.tasks[id]
	if !ok {
		return nil, errors.New("not found")
	}
	cur.Completed = !cur.Completed
	copy := *cur
	return &copy, nil
}
