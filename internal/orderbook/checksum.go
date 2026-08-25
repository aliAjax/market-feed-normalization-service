package orderbook

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"github.com/aliAjax/market-feed-normalization-service/internal/marketdata"
)

func Checksum(b marketdata.OrderBook) string {
	h := sha256.New()
	for _, l := range b.Bids {
		fmt.Fprintf(h, "B%.8f:%d;", l.Price, l.Size)
	}
	for _, l := range b.Asks {
		fmt.Fprintf(h, "A%.8f:%d;", l.Price, l.Size)
	}
	return hex.EncodeToString(h.Sum(nil))
}
