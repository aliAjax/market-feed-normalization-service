package session

import (
	"sync"
	"time"
)

type AuditEntry struct {
	SessionID, Direction, MessageType string
	Sequence                          uint64
	At                                time.Time
	Error                             string
}
type AuditLog struct {
	mu      sync.RWMutex
	entries []AuditEntry
}

func (a *AuditLog) Append(v AuditEntry) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.entries = append(a.entries, v)
}
func (a *AuditLog) List(id string) []AuditEntry {
	a.mu.RLock()
	defer a.mu.RUnlock()
	o := []AuditEntry{}
	for _, v := range a.entries {
		if id == "" || v.SessionID == id {
			o = append(o, v)
		}
	}
	return o
}
