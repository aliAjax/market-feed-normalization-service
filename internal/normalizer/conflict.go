package normalizer

import (
	"sort"
	"sync"
	"time"
)

type Conflict struct {
	Symbol  string
	Sources []string
	At      time.Time
	Reason  string
}
type ConflictLog struct {
	mu    sync.RWMutex
	items []Conflict
}

func (c *ConflictLog) Add(v Conflict) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v.Sources = append([]string(nil), v.Sources...)
	c.items = append(c.items, v)
}
func (c *ConflictLog) List() []Conflict {
	c.mu.RLock()
	defer c.mu.RUnlock()
	o := append([]Conflict(nil), c.items...)
	for i := range o {
		o[i].Sources = append([]string(nil), o[i].Sources...)
	}
	sort.Slice(o, func(i, j int) bool { return o[i].At.Before(o[j].At) })
	return o
}
