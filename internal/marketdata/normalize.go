package marketdata

import (
	"fmt"
	"math"
	"strings"
	"time"
)

func NormalizeSymbol(v string) string             { return strings.ToUpper(strings.TrimSpace(v)) }
func NormalizePrice(v float64, scale int) float64 { p := math.Pow10(scale); return math.Round(v*p) / p }
func NormalizeQuantity(v int64) int64 {
	if v < 0 {
		return 0
	}
	return v
}
func ValidateQuote(q Quote) error {
	if NormalizeSymbol(q.Symbol) == "" {
		return fmt.Errorf("empty symbol")
	}
	if q.Bid < 0 || q.Ask < 0 {
		return fmt.Errorf("negative quote")
	}
	if !q.Timestamp.IsZero() && q.Timestamp.After(time.Now().Add(24*time.Hour)) {
		return fmt.Errorf("future timestamp")
	}
	return nil
}
