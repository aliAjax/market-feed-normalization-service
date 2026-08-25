package replay

import (
	"encoding/json"
	"github.com/aliAjax/market-feed-normalization-service/internal/marketdata"
	"os"
)

func WriteSegment(path string, events []marketdata.Event) error {
	f, e := os.Create(path)
	if e != nil {
		return e
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	for _, v := range events {
		if e := enc.Encode(v); e != nil {
			return e
		}
	}
	return nil
}
