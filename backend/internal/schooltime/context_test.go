package schooltime

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestCalendarContextRoundTrip(t *testing.T) {
	calendar, err := NewCalendar("Asia/Dubai")
	if err != nil { t.Fatal(err) }
	ctx, err := WithCalendar(context.Background(), calendar)
	if err != nil { t.Fatal(err) }
	got, err := CalendarFromContext(ctx)
	if err != nil { t.Fatal(err) }
	if zone, err := got.Timezone(); err != nil || zone != "Asia/Dubai" {
		t.Fatalf("Timezone() = %q, %v; want Asia/Dubai", zone, err)
	}
	date, err := got.DateAt(mustParseInstant(t, "2026-12-08T20:30:00Z"))
	if err != nil { t.Fatal(err) }
	if date != "2026-12-09" { t.Fatalf("DateAt() = %q; want 2026-12-09", date) }
}

func TestCalendarContextRejectsMissingOrInvalidCalendar(t *testing.T) {
	if _, err := CalendarFromContext(context.Background()); !errors.Is(err, ErrCalendarContextMissing) {
		t.Fatalf("CalendarFromContext(missing) error = %v", err)
	}
	if _, err := CalendarFromContext(nil); !errors.Is(err, ErrCalendarContextMissing) {
		t.Fatalf("CalendarFromContext(nil) error = %v", err)
	}
	if _, err := WithCalendar(context.Background(), Calendar{}); !errors.Is(err, ErrTimezoneNotConfigured) {
		t.Fatalf("WithCalendar(zero) error = %v", err)
	}
	if _, err := WithCalendar(nil, Calendar{}); !errors.Is(err, ErrCalendarContextMissing) {
		t.Fatalf("WithCalendar(nil) error = %v", err)
	}
}

func mustParseInstant(t *testing.T, value string) time.Time {
	t.Helper()
	instant, err := time.Parse(time.RFC3339, value)
	if err != nil { t.Fatal(err) }
	return instant
}
