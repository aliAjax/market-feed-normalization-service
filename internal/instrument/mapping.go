package instrument

import (
	"strings"
	"sync"
)

type Mapping struct {
	mu      sync.RWMutex
	aliases map[string]string
}

func NewMapping() *Mapping { return &Mapping{aliases: map[string]string{}} }
func (m *Mapping) Put(alias, symbol string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.aliases[strings.ToUpper(alias)] = strings.ToUpper(symbol)
}
func (m *Mapping) Resolve(alias string) string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if v, ok := m.aliases[strings.ToUpper(alias)]; ok {
		return v
	}
	return strings.ToUpper(alias)
}
