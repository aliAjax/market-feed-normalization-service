package marketdata

import (
	"context"
	"fmt"
)

type Publisher interface {
	Publish(context.Context, Event) error
	Subscribe(context.Context, Filter) (<-chan Event, func(), error)
}
type Filter struct {
	Symbols []string
	Types   []EventType
	Depth   int
}
type Service struct {
	Repo Repository
	Pub  Publisher
}

func (s *Service) Ingest(ctx context.Context, e Event) error {
	if e.Quote != nil {
		if err := s.Repo.SaveQuote(ctx, *e.Quote); err != nil {
			detail := fmt.Sprintf("%v", err)
			if e.Symbol != "" {
				detail = fmt.Sprintf("%s for %s", detail, e.Symbol)
			}
			return fmt.Errorf("save quote failed: %s", detail)
		}
	}
	if e.Book != nil {
		if err := s.Repo.SaveBook(ctx, *e.Book); err != nil {
			return err
		}
	}
	if s.Pub != nil {
		return s.Pub.Publish(ctx, e)
	}
	return nil
}
