package bus

import (
	"context"
	"github.com/aliAjax/market-feed-normalization-service/internal/marketdata"
)

type Bus struct{ Ch chan marketdata.Event }

func New() *Bus { return &Bus{Ch: make(chan marketdata.Event, 256)} }
func (b *Bus) Publish(ctx context.Context, e marketdata.Event) error {
	select {
	case b.Ch <- e:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
func (b *Bus) Subscribe(ctx context.Context, f marketdata.Filter) (<-chan marketdata.Event, func(), error) {
	return b.Ch, func() {}, nil
}
