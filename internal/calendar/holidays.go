package calendar

import "time"

func AddHoliday(c *Calendar, t time.Time) {
	if c.Holidays == nil {
		c.Holidays = map[string]bool{}
	}
	c.Holidays[t.In(locationOrUTC(c.Location)).Format("2006-01-02")] = true
}
func RemoveHoliday(c *Calendar, t time.Time) {
	if c.Holidays == nil {
		return
	}
	delete(c.Holidays, t.In(locationOrUTC(c.Location)).Format("2006-01-02"))
}
