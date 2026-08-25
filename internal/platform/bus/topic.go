package bus

import (
	"github.com/aliAjax/market-feed-normalization-service/internal/marketdata"
	"sync"
)

type Topic struct {
	mu          sync.RWMutex
	subscribers []chan marketdata.Event
}

func NewTopic() *Topic { return &Topic{} }
func (t *Topic) Subscribe(size int) <-chan marketdata.Event {
	t.mu.Lock()
	defer t.mu.Unlock()
	ch := make(chan marketdata.Event, size)
	t.subscribers = append(t.subscribers, ch)
	return ch
}
func (t *Topic) Publish(e marketdata.Event) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	for _, ch := range t.subscribers {
		select {
		case ch <- e:
		default:
		}
	}
}
