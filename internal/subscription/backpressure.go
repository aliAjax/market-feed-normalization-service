package subscription

import "sync/atomic"

type Stats struct {
	Delivered atomic.Uint64
	Dropped   atomic.Uint64
}

func (s *Stats) Record(ok bool) {
	if ok {
		s.Delivered.Store(s.Delivered.Load() + 1)
	} else {
		s.Dropped.Store(s.Dropped.Load() + 1)
	}
}
func (s *Stats) Values() (uint64, uint64) { return s.Delivered.Load(), s.Dropped.Load() }
