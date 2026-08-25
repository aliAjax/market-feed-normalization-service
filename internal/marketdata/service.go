package marketdata

import (
	"context"
	"time"
)

type QueryService struct{ Repo Repository }

func (q QueryService) GetQuote(ctx context.Context, s string) (Quote, error) {
	return q.Repo.Quote(ctx, s)
}
func (q QueryService) GetBook(ctx context.Context, s string) (OrderBook, error) {
	return q.Repo.Book(ctx, s)
}
func (q QueryService) History(ctx context.Context, s string, from time.Time) ([]Event, error) {
	return q.Repo.Events(ctx, s, from)
}
