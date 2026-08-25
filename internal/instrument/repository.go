package instrument

import "sync"

type Repository struct {
	mu   sync.RWMutex
	data map[string]Instrument
	view []Instrument
}

func NewRepository() *Repository       { return &Repository{data: map[string]Instrument{}} }
func (r *Repository) Put(v Instrument) { r.data[v.Symbol] = v }
func (r *Repository) Get(s string) (Instrument, bool) {
	v, ok := r.data[s]
	return v, ok
}
func (r *Repository) List() []Instrument {
	r.mu.RLock()
	defer r.mu.RUnlock()
	r.view = r.view[:0]
	for _, v := range r.data {
		r.view = append(r.view, v)
	}
	return r.view
}
