package replay

import (
	"context"
	"github.com/aliAjax/market-feed-normalization-service/internal/marketdata"
	"sync"
	"time"
)

type Log struct {
	mu     sync.RWMutex
	events []marketdata.Event
}

func New() *Log { return &Log{} }
func (l *Log) Append(ctx context.Context, e marketdata.Event) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	l.events = append(l.events, e)
	return nil
}
func (l *Log) Query(ctx context.Context, from, to time.Time) []marketdata.Event {
	if ctx.Err() != nil {
		return nil
	}
	l.mu.RLock()
	defer l.mu.RUnlock()
	o := make([]marketdata.Event, 0)
	for _, e := range l.events {
		if ctx.Err() != nil {
			return nil
		}
		if e.ReceivedAt.After(from) && e.ReceivedAt.Before(to) {
			o = append(o, e)
		}
	}
	return o
}
