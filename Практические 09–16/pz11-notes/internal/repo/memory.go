package repo

import (
	"context"
	"example.com/mirea/notes/internal/core"
	"sort"
	"sync"
	"time"
)

type Memory struct {
	mu    sync.RWMutex
	next  int64
	notes map[int64]core.Note
}

func NewMemory() *Memory { return &Memory{notes: make(map[int64]core.Note)} }
func (m *Memory) List(_ context.Context) ([]core.Note, error) {
	m.mu.RLock()
	list := make([]core.Note, 0, len(m.notes))
	for _, n := range m.notes {
		list = append(list, n)
	}
	m.mu.RUnlock()
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	return list, nil
}
func (m *Memory) Get(_ context.Context, id int64) (core.Note, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	n, ok := m.notes[id]
	if !ok {
		return core.Note{}, core.ErrNotFound
	}
	return n, nil
}
func (m *Memory) Create(_ context.Context, in core.Input) (core.Note, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.next++
	now := time.Now().UTC()
	n := core.Note{ID: m.next, Title: in.Title, Content: in.Content, CreatedAt: now, UpdatedAt: now}
	m.notes[n.ID] = n
	return n, nil
}
func (m *Memory) Update(_ context.Context, id int64, in core.Input) (core.Note, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n, ok := m.notes[id]
	if !ok {
		return core.Note{}, core.ErrNotFound
	}
	n.Title, n.Content, n.UpdatedAt = in.Title, in.Content, time.Now().UTC()
	m.notes[id] = n
	return n, nil
}
func (m *Memory) Delete(_ context.Context, id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.notes[id]; !ok {
		return core.ErrNotFound
	}
	delete(m.notes, id)
	return nil
}
