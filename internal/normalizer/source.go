package normalizer

import "sync"

type SourceRegistry struct {
	mu      sync.RWMutex
	sources map[string]Source
	view    []Source
}

func NewSourceRegistry() *SourceRegistry { return &SourceRegistry{sources: map[string]Source{}} }
func (r *SourceRegistry) Put(s Source)   { r.mu.Lock(); defer r.mu.Unlock(); r.sources[s.ID] = s }
func (r *SourceRegistry) Get(id string) (Source, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	v, ok := r.sources[id]
	return v, ok
}
func (r *SourceRegistry) List() []Source {
	r.mu.RLock()
	defer r.mu.RUnlock()
	r.view = r.view[:0]
	for _, v := range r.sources {
		r.view = append(r.view, v)
	}
	return r.view
}
