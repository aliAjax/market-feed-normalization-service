package subscription

import (
	"sync"
	"time"
)

type Record struct {
	ID        string
	CreatedAt time.Time
	Symbols   []string
	Active    bool
}
type Registry struct {
	mu   sync.RWMutex
	data map[string]Record
}

func NewRegistry() *Registry { return &Registry{data: map[string]Record{}} }
func (r *Registry) Put(v Record) {
	r.mu.Lock()
	defer r.mu.Unlock()
	v.Symbols = append([]string(nil), v.Symbols...)
	r.data[v.ID] = v
}
func (r *Registry) Cancel(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := r.data[id]
	if !ok {
		v = Record{ID: id, CreatedAt: time.Now().UTC()}
	}
	v.Active = false
	r.data[id] = v
}
func (r *Registry) List() []Record {
	r.mu.RLock()
	defer r.mu.RUnlock()
	o := []Record{}
	for _, v := range r.data {
		v.Symbols = append([]string(nil), v.Symbols...)
		o = append(o, v)
	}
	return o
}
