package orderbook

import (
	"github.com/aliAjax/market-feed-normalization-service/internal/marketdata"
	"sync"
)

type Aggregator struct {
	mu    sync.Mutex
	books map[string]*Book
}

func NewAggregator() *Aggregator { return &Aggregator{books: map[string]*Book{}} }
func (a *Aggregator) Book(symbol string) *Book {
	a.mu.Lock()
	defer a.mu.Unlock()
	if b, ok := a.books[symbol]; ok {
		return b
	}
	b := New(symbol)
	a.books[symbol] = b
	return b
}
func (a *Aggregator) Apply(symbol string, bid bool, l marketdata.Level) {
	if bid {
		a.Book(symbol).UpsertBid(l)
	} else {
		a.Book(symbol).UpsertAsk(l)
	}
}
