package subscription

import (
	"github.com/aliAjax/market-feed-normalization-service/internal/marketdata"
	"strings"
)

func ParseSymbols(v string) []string {
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, strings.ToUpper(p))
		}
	}
	return out
}
func FilterFor(symbols string, depth int) marketdata.Filter {
	return marketdata.Filter{Symbols: ParseSymbols(symbols), Depth: depth}
}
