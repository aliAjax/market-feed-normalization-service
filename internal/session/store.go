package session

import (
	"context"
	"errors"
	"sync"
)

var ErrSessionNotFound = errors.New("session not found")

type Store interface {
	Load(context.Context, string) (Session, error)
	Save(context.Context, Session) error
}
type MemoryStore struct {
	mu   sync.RWMutex
	data map[string]Session
}

func NewMemoryStore() *MemoryStore { return &MemoryStore{data: map[string]Session{}} }
func (s *MemoryStore) Load(ctx context.Context, id string) (Session, error) {
	if err := ctx.Err(); err != nil {
		return Session{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.data[id]
	if !ok {
		return Session{Config: Config{ID: id}, State: Disconnected, InSeq: 1, OutSeq: 1}, nil
	}
	return v, nil
}
func (s *MemoryStore) Save(ctx context.Context, v Session) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	s.data[v.Config.ID] = v
	return nil
}
