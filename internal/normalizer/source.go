package normalizer

import "sync"

type SourceRegistry struct {
	mu      sync.RWMutex
	sources map[string]Source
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
	o := make([]Source, 0, len(r.sources))
	for _, v := range r.sources {
		o = append(o, v)
	}
	return o
}
