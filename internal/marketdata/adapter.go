package marketdata

import "context"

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
			return err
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
