package marketdata

import "time"

type EventType string

const (
	QuoteEvent EventType = "quote"
	Trade      EventType = "trade"
	Book       EventType = "book"
	Reference  EventType = "reference"
)

type Quality string

const (
	QualityGood      Quality = "good"
	QualityStale     Quality = "stale"
	QualityCorrected Quality = "corrected"
)

type Quote struct {
	Symbol, Exchange, Currency string
	Bid, Ask, Last             float64
	BidSize, AskSize, LastSize int64
	Timestamp                  time.Time
	Source                     string
	Sequence                   uint64
	Quality                    Quality
}
type TradeTick struct {
	Symbol, Exchange string
	Price            float64
	Size             int64
	Timestamp        time.Time
	Source           string
	Sequence         uint64
}
type Level struct {
	Price  float64
	Size   int64
	Orders int
}
type OrderBook struct {
	Symbol     string
	Bids, Asks []Level
	Timestamp  time.Time
	Source     string
	Sequence   uint64
	Depth      int
}
type Event struct {
	Type       EventType
	Symbol     string
	Quote      *Quote
	Trade      *TradeTick
	Book       *OrderBook
	ReceivedAt time.Time
	Reason     string
}
