package orderbook

import "github.com/aliAjax/market-feed-normalization-service/internal/marketdata"

type Update struct {
	Action   byte
	Bid      bool
	Level    marketdata.Level
	Sequence uint64
}

func ApplyUpdate(b *Book, u Update) {
	if u.Bid {
		b.UpsertBid(u.Level)
	} else {
		b.UpsertAsk(u.Level)
	}
}
