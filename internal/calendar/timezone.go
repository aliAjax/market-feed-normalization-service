package calendar

import (
	"fmt"
	"time"
)

func LoadLocation(name string) (*time.Location, error) {
	if name == "" {
		name = "UTC"
	}
	loc, e := time.LoadLocation(name)
	if e != nil {
		return time.UTC, fmt.Errorf("load timezone %s: %w", name, e)
	}
	return loc, nil
}
func TradingDate(t time.Time, loc *time.Location) string {
	return t.In(locationOrUTC(loc)).Format("2006-01-02")
}
