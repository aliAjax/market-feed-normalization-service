package normalizer

import (
	"context"
	"fmt"
	"github.com/aliAjax/market-feed-normalization-service/internal/marketdata"
	"sort"
	"sync"
	"time"
)

type Source struct {
	ID, Name, Exchange string
	Priority           int
	Enabled            bool
}
type Input struct {
	Source Source
	Quote  marketdata.Quote
}
type Normalizer struct {
	mu        sync.Mutex
	latest    map[string]Input
	conflicts uint64
}

func New() *Normalizer { return &Normalizer{latest: map[string]Input{}} }
func (n *Normalizer) Merge(_ context.Context, in Input) (marketdata.Quote, string, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if in.Quote.Symbol == "" {
		return marketdata.Quote{}, "", fmt.Errorf("symbol is required")
	}
	in.Quote.Timestamp = in.Quote.Timestamp.UTC()
	if in.Quote.Timestamp.IsZero() {
		in.Quote.Timestamp = time.Now().UTC()
	}
	old, ok := n.latest[in.Quote.Symbol]
	if !ok || in.Source.Priority > old.Source.Priority || in.Quote.Timestamp.After(old.Quote.Timestamp) || in.Quote.Sequence > old.Quote.Sequence {
		reason := "priority"
		if ok {
			reason = "newer timestamp or sequence"
		}
		n.latest[in.Quote.Symbol] = in
		return in.Quote, reason, nil
	}
	n.conflicts++
	return old.Quote, "existing source won", nil
}
func (n *Normalizer) Sources() []Input {
	n.mu.Lock()
	defer n.mu.Unlock()
	out := make([]Input, 0, len(n.latest))
	for _, v := range n.latest {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Quote.Symbol < out[j].Quote.Symbol })
	return out
}
