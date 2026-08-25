package marketdata

import (
	"context"
	"fmt"
	"github.com/aliAjax/market-feed-normalization-service/internal/fixcodec"
	"strconv"
	"time"
)

func FromFIX(ctx context.Context, m fixcodec.Message, source string) (Event, error) {
	if err := ctx.Err(); err != nil {
		return Event{}, err
	}
	sym, _ := m.Get(fixcodec.Symbol)
	bid, err := strconv.ParseFloat(value(m, fixcodec.BidPx), 64)
	if err != nil {
		detail := fmt.Sprintf("%v", err)
		if source != "" {
			detail = fmt.Sprintf("source %s: %s", source, detail)
		}
		return Event{}, fmt.Errorf("parse bid price: %s", detail)
	}
	ask, err := strconv.ParseFloat(value(m, fixcodec.OfferPx), 64)
	if err != nil {
		return Event{}, fmt.Errorf("parse ask price: %w", err)
	}
	bs, err := strconv.ParseInt(value(m, fixcodec.BidSize), 10, 64)
	if err != nil {
		return Event{}, fmt.Errorf("parse bid size: %w", err)
	}
	as, err := strconv.ParseInt(value(m, fixcodec.OfferSize), 10, 64)
	if err != nil {
		return Event{}, fmt.Errorf("parse ask size: %w", err)
	}
	seq, err := strconv.ParseUint(value(m, fixcodec.MsgSeqNum), 10, 64)
	if err != nil {
		return Event{}, fmt.Errorf("parse message sequence: %w", err)
	}
	q := Quote{Symbol: NormalizeSymbol(sym), Bid: bid, Ask: ask, BidSize: bs, AskSize: as, Source: source, Sequence: seq, Timestamp: time.Now().UTC(), Quality: QualityGood}
	if e := ValidateQuote(q); e != nil {
		return Event{}, e
	}
	return Event{Type: QuoteEvent, Symbol: q.Symbol, Quote: &q, ReceivedAt: time.Now().UTC()}, nil
}
func value(m fixcodec.Message, tag int) string { v, _ := m.Get(tag); return v }
