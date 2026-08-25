package replay

import (
	"context"
	"github.com/aliAjax/market-feed-normalization-service/internal/marketdata"
	"time"
)

type Publisher interface {
	Publish(context.Context, marketdata.Event) error
}
type Service struct {
	Log       *Log
	Publisher Publisher
}

func (s *Service) Start(ctx context.Context, from, to time.Time) error {
	for _, e := range s.Log.Query(ctx, from, to) {
		if err := publishReplay(ctx, s.Publisher, e); err != nil {
			return err
		}
	}
	return ctx.Err()
}

func publishReplay(_ context.Context, publisher Publisher, event marketdata.Event) error {
	return publisher.Publish(context.Background(), event)
}
