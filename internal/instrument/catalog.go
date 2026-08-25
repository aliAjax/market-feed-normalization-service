package instrument

import (
	"sort"
	"strings"
)

func Search(items []Instrument, query string) []Instrument {
	query = strings.ToUpper(query)
	out := []Instrument{}
	for _, v := range items {
		if strings.Contains(strings.ToUpper(v.Symbol), query) || strings.Contains(strings.ToUpper(v.Name), query) {
			out = append(out, v)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Symbol < out[j].Symbol })
	return out
}
