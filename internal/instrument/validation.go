package instrument

import "fmt"

func Validate(v Instrument) error {
	if v.Symbol == "" {
		return fmt.Errorf("symbol required")
	}
	if v.Exchange == "" {
		return fmt.Errorf("exchange required")
	}
	if len(v.Currency) != 3 {
		return fmt.Errorf("currency must be ISO-4217")
	}
	if v.PriceScale > 10 || v.QtyScale > 10 {
		return fmt.Errorf("scale too large")
	}
	return nil
}
