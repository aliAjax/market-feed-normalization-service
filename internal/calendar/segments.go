package calendar

import "time"

type Segment struct {
	Open, Close time.Time
	Label       string
}

func (c *Calendar) SegmentsFor(day time.Time) []Segment {
	out := []Segment{}
	loc := locationOrUTC(c.Location)
	for _, s := range c.Sessions {
		oh, om := 0, 0
		ch, cm := 0, 0
		if _, e := fmtTime(s.Open, &oh, &om); e != nil {
			continue
		}
		if _, e := fmtTime(s.Close, &ch, &cm); e != nil {
			continue
		}
		open := time.Date(day.Year(), day.Month(), day.Day(), oh, om, 0, 0, loc)
		close := time.Date(day.Year(), day.Month(), day.Day(), ch, cm, 0, 0, loc)
		out = append(out, Segment{open, close, s.Name})
	}
	return out
}
