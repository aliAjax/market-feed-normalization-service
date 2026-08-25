package subscription

import (
	"context"
	"fmt"
	"github.com/aliAjax/market-feed-normalization-service/internal/marketdata"
)

type Service struct {
	Hub      *Hub
	Registry *Registry
}

func (s *Service) Create(ctx context.Context, f marketdata.Filter) (string, <-chan marketdata.Event, func(), error) {
	_, ch, cancel, e := s.Hub.SubscribeWithID(ctx, f)
	if e != nil {
		return "", nil, nil, e
	}
	id := fmt.Sprintf("subscription-%d", len(ch))
	wrappedCancel := func() {
		cancel()
	}
	return id, ch, wrappedCancel, nil
}
