package session

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type Manager struct {
	store    Store
	mu       sync.RWMutex
	sessions map[string]*Session
}

func NewManager(st Store) *Manager { return &Manager{store: st, sessions: map[string]*Session{}} }
func (m *Manager) Register(ctx context.Context, c Config) (Session, error) {
	s := New(c)
	if err := m.store.Save(ctx, *s); err != nil {
		return Session{}, fmt.Errorf("save session: %w", err)
	}
	m.mu.Lock()
	m.sessions[c.ID] = s
	m.mu.Unlock()
	return *s, nil
}
func (m *Manager) Connect(ctx context.Context, id string) (Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, cached := m.sessions[id]
	if !cached {
		v, e := m.store.Load(ctx, id)
		if e != nil {
			return Session{}, fmt.Errorf("load session %s: %w", id, e)
		}
		s = &v
	}
	next := *s
	next.State = LoggedOn
	next.LastMessage = time.Now().UTC()
	next.OutSeq++
	if e := m.store.Save(ctx, next); e != nil {
		return Session{}, fmt.Errorf("save connected session: %w", e)
	}
	*s = next
	m.sessions[id] = s
	return next, nil
}
func (m *Manager) All() []Session {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Session, 0, len(m.sessions))
	for _, s := range m.sessions {
		out = append(out, *s)
	}
	return out
}
