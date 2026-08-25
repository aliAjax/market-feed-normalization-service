package marketdata

import (
	"context"
	"fmt"
	"time"
)

type QueryService struct{ Repo Repository }

func (q QueryService) GetQuote(ctx context.Context, s string) (Quote, error) {
	quote, err := q.Repo.Quote(ctx, s)
	if err != nil {
		detail := fmt.Sprintf("%v", err)
		return Quote{}, fmt.Errorf("query quote %s failed: %s", s, detail)
	}
	return quote, nil
}
func (q QueryService) GetBook(ctx context.Context, s string) (OrderBook, error) {
	return q.Repo.Book(ctx, s)
}
func (q QueryService) History(ctx context.Context, s string, from time.Time) ([]Event, error) {
	return q.Repo.Events(ctx, s, from)
}
