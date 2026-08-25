package normalizer

import (
	"github.com/aliAjax/market-feed-normalization-service/internal/marketdata"
	"time"
)

func QualityFor(source Source, at, timeNow time.Time) marketdata.Quality {
	if !source.Enabled {
		return marketdata.QualityStale
	}
	if timeNow.Sub(at) > time.Minute {
		return marketdata.QualityStale
	}
	return marketdata.QualityGood
}
