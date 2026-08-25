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
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := s.Publisher.Publish(ctx, e); err != nil {
			return err
		}
	}
	return ctx.Err()
}
