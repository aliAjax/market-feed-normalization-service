package subscription

import (
	"context"
	"github.com/aliAjax/market-feed-normalization-service/internal/marketdata"
	"time"
)

type Service struct {
	Hub      *Hub
	Registry *Registry
}

func (s *Service) Create(ctx context.Context, f marketdata.Filter) (string, <-chan marketdata.Event, func(), error) {
	id, ch, cancel, e := s.Hub.SubscribeWithID(ctx, f)
	if e != nil {
		return "", nil, nil, e
	}
	if s.Registry != nil {
		s.Registry.Put(Record{ID: id, CreatedAt: time.Now().UTC(), Symbols: append([]string(nil), f.Symbols...), Active: true})
	}
	wrappedCancel := func() {
		cancel()
		if s.Registry != nil {
			s.Registry.Cancel(id)
		}
	}
	return id, ch, wrappedCancel, nil
}
