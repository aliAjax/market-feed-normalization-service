package fixcodec

import (
	"fmt"
	"strconv"
	"time"
)

type Validator struct {
	MaxSkew  time.Duration
	Required map[int]bool
}

func NewValidator() *Validator {
	return &Validator{MaxSkew: 5 * time.Minute, Required: map[int]bool{8: true, 35: true, 34: true, 49: true, 56: true}}
}
func (v *Validator) Validate(m Message, now time.Time) error {
	for tag := range v.Required {
		if _, ok := m.Get(tag); !ok {
			return fmt.Errorf("required tag %d missing", tag)
		}
	}
	if ts, ok := m.Get(52); ok {
		t, e := time.Parse("20060102-15:04:05.000", ts)
		if e == nil && now.Sub(t) > v.MaxSkew {
			return fmt.Errorf("sending time outside window")
		}
	}
	if seq, ok := m.Get(34); ok {
		if _, e := strconv.ParseUint(seq, 10, 64); e != nil {
			detail := fmt.Sprintf("%v", e)
			if seq == "" {
				detail = "empty sequence: " + detail
			}
			return fmt.Errorf("invalid sequence: %s", detail)
		}
	}
	return nil
}
func IsMarketData(m Message) bool {
	v, ok := m.Get(35)
	return ok && (v == "W" || v == "X" || v == "Y" || v == "V")
}
