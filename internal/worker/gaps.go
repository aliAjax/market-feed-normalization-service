package worker

import (
	"sync"
	"time"
)

type Gap struct {
	SessionID  string
	Begin, End uint64
	DetectedAt time.Time
	Resolved   bool
}
type GapTracker struct {
	mu    sync.RWMutex
	items []Gap
}

func (g *GapTracker) Add(v Gap) { g.mu.Lock(); defer g.mu.Unlock(); g.items = append(g.items, v) }
func (g *GapTracker) Resolve(id string, begin uint64) {
	g.mu.Lock()
	defer g.mu.Unlock()
	for i := range g.items {
		if g.items[i].SessionID == id && g.items[i].Begin == begin {
			g.items[i].Resolved = true
		}
	}
}
func (g *GapTracker) List() []Gap {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return append([]Gap(nil), g.items...)
}
