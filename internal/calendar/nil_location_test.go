package calendar

import (
	"testing"
	"time"
)

func TestNewNilLocationUsesUTC(t *testing.T) {
	c := New(nil)
	if c.Location != time.UTC {
		t.Fatalf("location=%v, want UTC", c.Location)
	}
}

func TestIsOpenZeroValueCalendar(t *testing.T) {
	c := &Calendar{Sessions: []Session{{Name: "regular", Open: "09:30", Close: "16:00"}}}
	if !c.IsOpen(time.Date(2026, 8, 25, 14, 0, 0, 0, time.UTC)) {
		t.Fatal("UTC regular session should be open")
	}
}

func TestSegmentsForNilLocation(t *testing.T) {
	c := &Calendar{Sessions: []Session{{Name: "regular", Open: "09:30", Close: "16:00"}}}
	segments := c.SegmentsFor(time.Date(2026, 8, 25, 0, 0, 0, 0, time.UTC))
	if len(segments) != 1 || segments[0].Open.Location() != time.UTC || segments[0].Close.Location() != time.UTC {
		t.Fatalf("unexpected UTC segments: %#v", segments)
	}
}

func TestAddHolidayZeroValueCalendar(t *testing.T) {
	c := &Calendar{}
	AddHoliday(c, time.Date(2026, 8, 25, 1, 0, 0, 0, time.UTC))
	if !c.Holidays["2026-08-25"] {
		t.Fatalf("holiday was not stored: %#v", c.Holidays)
	}
}

func TestRemoveHolidayZeroValueCalendar(t *testing.T) {
	c := &Calendar{}
	RemoveHoliday(c, time.Date(2026, 8, 25, 1, 0, 0, 0, time.UTC))
	if len(c.Holidays) != 0 {
		t.Fatalf("zero-value removal created data: %#v", c.Holidays)
	}
}

func TestTradingDateNilLocation(t *testing.T) {
	got := TradingDate(time.Date(2026, 8, 25, 23, 30, 0, 0, time.UTC), nil)
	if got != "2026-08-25" {
		t.Fatalf("trading date=%q", got)
	}
}
