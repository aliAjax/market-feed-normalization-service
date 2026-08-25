package session

import "time"

type Backoff struct {
	attempts int
	max      time.Duration
}

func NewBackoff() *Backoff { return &Backoff{max: 30 * time.Second} }
func (b *Backoff) Next() time.Duration {
	b.attempts++
	d := time.Duration(1<<min(b.attempts, 5)) * 100 * time.Millisecond
	if d > b.max {
		d = b.max
	}
	return d
}
func (b *Backoff) Reset() { b.attempts = 0 }
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
