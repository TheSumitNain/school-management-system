package schooltime

import (
	"errors"
	"testing"
	"time"
)

func TestCalendarDateAtUsesConfiguredSchoolTimezone(t *testing.T) {
	instant := time.Date(2026, time.December, 31, 18, 30, 0, 0, time.UTC)
	tests := []struct {
		timezone string
		want     string
	}{
		{timezone: "Asia/Kolkata", want: "2027-01-01"},
		{timezone: "Asia/Dubai", want: "2026-12-31"},
		{timezone: "Europe/London", want: "2026-12-31"},
		{timezone: "America/Los_Angeles", want: "2026-12-31"},
	}
	for _, tt := range tests {
		t.Run(tt.timezone, func(t *testing.T) {
			calendar, err := NewCalendar(tt.timezone)
			if err != nil {
				t.Fatalf("NewCalendar() error = %v", err)
			}
			got, err := calendar.DateAt(instant)
			if err != nil {
				t.Fatalf("DateAt() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("DateAt() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCalendarForTimezoneRejectsUnresolvedAndInvalidTimezone(t *testing.T) {
	if _, err := CalendarForTimezone(nil); !errors.Is(err, ErrTimezoneNotConfigured) {
		t.Fatalf("nil timezone error = %v, want ErrTimezoneNotConfigured", err)
	}
	blank := ""
	if _, err := CalendarForTimezone(&blank); !errors.Is(err, ErrTimezoneNotConfigured) {
		t.Fatalf("blank timezone error = %v, want ErrTimezoneNotConfigured", err)
	}
	invalid := " Asia/Kolkata"
	if _, err := CalendarForTimezone(&invalid); !errors.Is(err, ErrInvalidTimeZone) {
		t.Fatalf("invalid timezone error = %v, want ErrInvalidTimeZone", err)
	}
}

func TestCalendarStartOfDayAtUsesSchoolLocalDate(t *testing.T) {
	calendar, err := NewCalendar("Asia/Dubai")
	if err != nil {
		t.Fatal(err)
	}
	instant := time.Date(2026, time.December, 31, 21, 30, 0, 0, time.UTC)
	start, err := calendar.StartOfDayAt(instant)
	if err != nil {
		t.Fatal(err)
	}
	if got := start.Format("2006-01-02 15:04:05 -0700"); got != "2027-01-01 00:00:00 +0400" {
		t.Fatalf("StartOfDayAt() = %q", got)
	}
}

func TestZeroCalendarFailsClosed(t *testing.T) {
	var calendar Calendar
	if _, err := calendar.DateAt(time.Now()); !errors.Is(err, ErrTimezoneNotConfigured) {
		t.Fatalf("DateAt() error = %v, want ErrTimezoneNotConfigured", err)
	}
	if _, err := calendar.Timezone(); !errors.Is(err, ErrTimezoneNotConfigured) {
		t.Fatalf("Timezone() error = %v, want ErrTimezoneNotConfigured", err)
	}
}
