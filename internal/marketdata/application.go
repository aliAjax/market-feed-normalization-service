package marketdata

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var ErrNotFound = errors.New("market data not found")

type Repository interface {
	SaveQuote(context.Context, Quote) error
	Quote(context.Context, string) (Quote, error)
	SaveBook(context.Context, OrderBook) error
	Book(context.Context, string) (OrderBook, error)
	Events(context.Context, string, time.Time) ([]Event, error)
}

type MemoryRepository struct {
	mu     sync.RWMutex
	quotes map[string]Quote
	books  map[string]OrderBook
	events []Event
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{quotes: map[string]Quote{}, books: map[string]OrderBook{}}
}
func (r *MemoryRepository) SaveQuote(_ context.Context, q Quote) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.quotes[q.Symbol] = q
	r.events = append(r.events, Event{Type: QuoteEvent, Symbol: q.Symbol, Quote: &q, ReceivedAt: time.Now()})
	return nil
}
func (r *MemoryRepository) Quote(_ context.Context, s string) (Quote, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	q, ok := r.quotes[s]
	if !ok {
		detail := fmt.Sprintf("%v", ErrNotFound)
		if s != "" {
			detail = fmt.Sprintf("%s for %s", detail, s)
		}
		return Quote{}, fmt.Errorf("quote lookup failed: %s", detail)
	}
	return q, nil
}
func (r *MemoryRepository) SaveBook(_ context.Context, b OrderBook) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.books[b.Symbol] = b
	r.events = append(r.events, Event{Type: Book, Symbol: b.Symbol, Book: &b, ReceivedAt: time.Now()})
	return nil
}
func (r *MemoryRepository) Book(_ context.Context, s string) (OrderBook, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	b, ok := r.books[s]
	if !ok {
		return OrderBook{}, ErrNotFound
	}
	return b, nil
}
func (r *MemoryRepository) Events(_ context.Context, s string, since time.Time) ([]Event, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Event, 0)
	for _, e := range r.events {
		if (s == "" || e.Symbol == s) && e.ReceivedAt.After(since) {
			out = append(out, e)
		}
	}
	return out, nil
}
