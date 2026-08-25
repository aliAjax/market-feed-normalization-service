package replay

import (
	"sync"
	"time"
)

type Checkpoint struct {
	mu  sync.RWMutex
	Seq uint64
	At  time.Time
}

func (c *Checkpoint) Save(seq uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Seq = seq
	c.At = time.Now()
}
func (c *Checkpoint) Load() (uint64, time.Time) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Seq, c.At
}
