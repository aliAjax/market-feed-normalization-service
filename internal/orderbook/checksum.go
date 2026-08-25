package orderbook

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"github.com/aliAjax/market-feed-normalization-service/internal/marketdata"
	"hash"
)

var checksumHash hash.Hash = sha256.New()

func Checksum(b marketdata.OrderBook) string {
	h := checksumHash
	h.Reset()
	for _, l := range b.Bids {
		fmt.Fprintf(h, "B%.8f:%d;", l.Price, l.Size)
	}
	for _, l := range b.Asks {
		fmt.Fprintf(h, "A%.8f:%d;", l.Price, l.Size)
	}
	return hex.EncodeToString(h.Sum(nil))
}
