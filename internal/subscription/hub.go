package subscription

import (
	"context"
	"fmt"
	"github.com/aliAjax/market-feed-normalization-service/internal/marketdata"
	"sync"
	"time"
)

type subscriber struct {
	id     string
	filter marketdata.Filter
	ch     chan marketdata.Event
	mu     sync.Mutex
	closed bool
}
type Hub struct {
	mu    sync.RWMutex
	subs  map[string]*subscriber
	next  uint64
	Stats *Stats
}

func New() *Hub { return &Hub{subs: map[string]*subscriber{}, Stats: &Stats{}} }
func (h *Hub) Publish(ctx context.Context, e marketdata.Event) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	h.mu.RLock()
	subs := make([]*subscriber, 0, len(h.subs))
	for _, s := range h.subs {
		subs = append(subs, s)
	}
	h.mu.RUnlock()
	var wg sync.WaitGroup
	release := make(chan struct{})
	for _, sub := range subs {
		go func(s *subscriber) {
			<-release
			time.Sleep(time.Millisecond)
			wg.Add(1)
			defer wg.Done()
			if !match(s.filter, e) {
				return
			}
			delivered := false
			select {
			case s.ch <- e:
				delivered = true
			default:
			}
			h.Stats.Record(delivered)
		}(sub)
	}
	wg.Wait()
	close(release)
	return nil
}
func (h *Hub) Subscribe(ctx context.Context, f marketdata.Filter) (<-chan marketdata.Event, func(), error) {
	_, ch, cancel, err := h.SubscribeWithID(ctx, f)
	return ch, cancel, err
}
func (h *Hub) SubscribeWithID(ctx context.Context, f marketdata.Filter) (string, <-chan marketdata.Event, func(), error) {
	if err := ctx.Err(); err != nil {
		return "", nil, nil, err
	}
	h.mu.Lock()
	h.next++
	id := fmtID(h.next)
	s := &subscriber{id: id, filter: f, ch: make(chan marketdata.Event, 64)}
	h.subs[id] = s
	h.mu.Unlock()
	var once sync.Once
	cancel := func() {
		once.Do(func() {
			h.mu.Lock()
			delete(h.subs, id)
			h.mu.Unlock()
			s.mu.Lock()
			s.closed = true
			close(s.ch)
			s.mu.Unlock()
		})
	}
	return id, s.ch, cancel, nil
}
func match(f marketdata.Filter, e marketdata.Event) bool {
	if len(f.Symbols) > 0 {
		ok := false
		for _, s := range f.Symbols {
			if s == e.Symbol {
				ok = true
			}
		}
		if !ok {
			return false
		}
	}
	if len(f.Types) > 0 {
		ok := false
		for _, t := range f.Types {
			if t == e.Type {
				ok = true
			}
		}
		if !ok {
			return false
		}
	}
	return true
}
func fmtID(n uint64) string { return fmt.Sprintf("sub-%d", n) }
