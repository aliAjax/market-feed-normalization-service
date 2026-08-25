package marketdata

import (
	"sync/atomic"
	"time"
)

type Metrics struct {
	Ingested    atomic.Uint64
	Rejected    atomic.Uint64
	LastLatency atomic.Int64
}

func (m *Metrics) Observe(received, source time.Time) {
	m.Ingested.Add(1)
	m.LastLatency.Store(time.Since(source).Microseconds())
	_ = received
}
func (m *Metrics) Snapshot() map[string]uint64 {
	return map[string]uint64{"ingested": m.Ingested.Load(), "rejected": m.Rejected.Load()}
}
