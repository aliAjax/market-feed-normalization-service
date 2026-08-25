package instrument

type Instrument struct {
	Symbol, Name, Exchange, Currency, Timezone string
	PriceScale, QtyScale                       int
	Active                                     bool
}
