package session

import "time"

func InWindow(now time.Time, start, end string) bool {
	if start == "" || end == "" {
		return true
	}
	s, e1 := time.Parse("15:04", start)
	e, e2 := time.Parse("15:04", end)
	if e1 != nil || e2 != nil {
		return false
	}
	n := now.Hour()*60 + now.Minute()
	sm, em := s.Hour()*60+s.Minute(), e.Hour()*60+e.Minute()
	if sm <= em {
		return n >= sm && n <= em
	}
	return n >= sm || n <= em
}
