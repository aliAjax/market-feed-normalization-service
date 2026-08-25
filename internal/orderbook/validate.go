package orderbook

import (
	"fmt"
	"github.com/aliAjax/market-feed-normalization-service/internal/marketdata"
)

func Validate(b marketdata.OrderBook) error {
	if b.Symbol == "" {
		return fmt.Errorf("book symbol required")
	}
	for i := range b.Bids {
		if b.Bids[i].Price < 0 || b.Bids[i].Size < 0 {
			return fmt.Errorf("invalid bid level")
		}
	}
	for i := range b.Asks {
		if b.Asks[i].Price < 0 || b.Asks[i].Size < 0 {
			return fmt.Errorf("invalid ask level")
		}
	}
	return nil
}
