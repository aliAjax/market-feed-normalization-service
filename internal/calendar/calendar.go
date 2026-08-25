package calendar

import "time"

type Session struct {
	Name        string
	Open, Close string
	Closed      bool
}
type Calendar struct {
	Location *time.Location
	Holidays map[string]bool
	Sessions []Session
}

func New(loc *time.Location) *Calendar {
	return &Calendar{Location: locationOrUTC(loc), Holidays: map[string]bool{}, Sessions: []Session{{Name: "regular", Open: "09:30", Close: "16:00"}}}
}
func (c *Calendar) IsOpen(t time.Time) bool {
	lt := t.In(c.loc())
	if c.Holidays[lt.Format("2006-01-02")] {
		return false
	}
	mins := lt.Hour()*60 + lt.Minute()
	for _, s := range c.Sessions {
		var oh, om, ch, cm int
		if _, e := fmtTime(s.Open, &oh, &om); e != nil {
			continue
		}
		if _, e := fmtTime(s.Close, &ch, &cm); e != nil {
			continue
		}
		if !s.Closed && mins >= oh*60+om && mins <= ch*60+cm {
			return true
		}
	}
	return false
}

// loc returns the calendar's location, defaulting to UTC when unset so that a
// zero-value Calendar or one constructed without a location never panics in
// time.Date / time.In calls.
func (c *Calendar) loc() *time.Location {
	return locationOrUTC(c.Location)
}

func locationOrUTC(loc *time.Location) *time.Location {
	if loc == nil {
		return time.UTC
	}
	return loc
}
func fmtTime(v string, h, m *int) (string, error) {
	_, e := time.Parse("15:04", v)
	if e != nil {
		return "", e
	}
	t, _ := time.Parse("15:04", v)
	*h, *m = t.Hour(), t.Minute()
	return v, nil
}
