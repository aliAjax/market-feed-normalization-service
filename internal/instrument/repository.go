package instrument

import "sync"

type Repository struct {
	mu   sync.RWMutex
	data map[string]Instrument
}

func NewRepository() *Repository       { return &Repository{data: map[string]Instrument{}} }
func (r *Repository) Put(v Instrument) { r.mu.Lock(); defer r.mu.Unlock(); r.data[v.Symbol] = v }
func (r *Repository) Get(s string) (Instrument, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	v, ok := r.data[s]
	return v, ok
}
func (r *Repository) List() []Instrument {
	r.mu.RLock()
	defer r.mu.RUnlock()
	o := make([]Instrument, 0, len(r.data))
	for _, v := range r.data {
		o = append(o, v)
	}
	return o
}
