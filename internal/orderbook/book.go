package orderbook

import (
	"github.com/aliAjax/market-feed-normalization-service/internal/marketdata"
	"sort"
	"sync"
)

type Book struct {
	mu         sync.RWMutex
	symbol     string
	bids, asks map[float64]marketdata.Level
	seq        uint64
}

func New(symbol string) *Book {
	return &Book{symbol: symbol, bids: map[float64]marketdata.Level{}, asks: map[float64]marketdata.Level{}}
}
func (b *Book) UpsertBid(l marketdata.Level) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.bids[l.Price] = l
	b.seq++
}
func (b *Book) UpsertAsk(l marketdata.Level) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.asks[l.Price] = l
	b.seq++
}
func (b *Book) Snapshot(depth int) marketdata.OrderBook {
	b.mu.RLock()
	defer b.mu.RUnlock()
	bs := levels(b.bids, true, depth)
	as := levels(b.asks, false, depth)
	return marketdata.OrderBook{Symbol: b.symbol, Bids: bs, Asks: as, Depth: depth, Sequence: b.seq}
}
func levels(m map[float64]marketdata.Level, desc bool, d int) []marketdata.Level {
	o := make([]marketdata.Level, 0, len(m))
	for _, v := range m {
		o = append(o, v)
	}
	sort.Slice(o, func(i, j int) bool {
		if desc {
			return o[i].Price > o[j].Price
		}
		return o[i].Price < o[j].Price
	})
	if d > 0 && len(o) > d {
		o = o[:d]
	}
	return o
}
