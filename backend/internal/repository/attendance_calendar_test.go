package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"school-management-system/internal/schooltime"
)

func TestAttendanceCalendarSnapshotUsesTenantTimezone(t *testing.T) {
	instant := time.Date(2026, 12, 9, 1, 0, 0, 0, time.UTC)
	tests := []struct {
		timezone string
		wantDate string
	}{
		{"Asia/Kolkata", "2026-12-09"},
		{"Asia/Dubai", "2026-12-09"},
		{"Europe/London", "2026-12-09"},
		{"America/Los_Angeles", "2026-12-08"},
	}
	for _, tt := range tests {
		t.Run(tt.timezone, func(t *testing.T) {
			calendar, err := schooltime.NewCalendar(tt.timezone)
			if err != nil { t.Fatalf("create school calendar: %v", err) }
			ctx, err := schooltime.WithCalendar(context.Background(), calendar)
			if err != nil { t.Fatalf("attach school calendar: %v", err) }
			timezone, today, err := attendanceCalendarSnapshot(ctx, instant)
			if err != nil { t.Fatalf("attendanceCalendarSnapshot: %v", err) }
			if timezone != tt.timezone { t.Fatalf("timezone=%q; want %q", timezone, tt.timezone) }
			if today != tt.wantDate { t.Fatalf("school-local date=%q; want %q", today, tt.wantDate) }
		})
	}
}

func TestAttendanceCalendarSnapshotFailsClosedWithoutTimezone(t *testing.T) {
	_, _, err := attendanceCalendarSnapshot(context.Background(), time.Date(2026, 12, 9, 1, 0, 0, 0, time.UTC))
	if !errors.Is(err, ErrSchoolTimezoneNotConfigured) {
		t.Fatalf("snapshot without authenticated school calendar error=%v; want ErrSchoolTimezoneNotConfigured", err)
	}
}
