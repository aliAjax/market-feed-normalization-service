package calendar

import "sync"

type Registry struct {
	mu   sync.RWMutex
	data map[string]*Calendar
}

func NewRegistry() *Registry                     { return &Registry{data: map[string]*Calendar{}} }
func (r *Registry) Put(name string, c *Calendar) { r.mu.Lock(); defer r.mu.Unlock(); r.data[name] = c }
func (r *Registry) Get(name string) (*Calendar, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	v, ok := r.data[name]
	return v, ok
}
