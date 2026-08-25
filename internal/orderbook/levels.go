package orderbook

import "github.com/aliAjax/market-feed-normalization-service/internal/marketdata"

func Midpoint(b marketdata.OrderBook) float64 {
	if len(b.Bids) == 0 || len(b.Asks) == 0 {
		return 0
	}
	return (b.Bids[0].Price + b.Asks[0].Price) / 2
}
func Spread(b marketdata.OrderBook) float64 {
	if len(b.Bids) == 0 || len(b.Asks) == 0 {
		return 0
	}
	return b.Asks[0].Price - b.Bids[0].Price
}
func Notional(l marketdata.Level) float64 { return l.Price * float64(l.Size) }
