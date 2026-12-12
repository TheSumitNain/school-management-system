package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"school-management-system/internal/schooltime"
)

func TestValidateStaffLeaveNotBackdated(t *testing.T) {
	today := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name    string
		start   time.Time
		wantErr bool
	}{
		{name: "yesterday is rejected", start: today.AddDate(0, 0, -1), wantErr: true},
		{name: "today is allowed", start: today},
		{name: "future date is allowed", start: today.AddDate(0, 0, 1)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateStaffLeaveNotBackdated(tt.start, today)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateStaffLeaveNotBackdated() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}


func TestStaffLeaveCalendarSnapshotUsesTenantTimezone(t *testing.T) {
    instant := time.Date(2026, 12, 9, 1, 0, 0, 0, time.UTC)
    tests := []struct {
        timezone string
        wantDate string
    }{
        {timezone: "Asia/Kolkata", wantDate: "2026-12-09"},
        {timezone: "Asia/Dubai", wantDate: "2026-12-09"},
        {timezone: "Europe/London", wantDate: "2026-12-09"},
        {timezone: "America/Los_Angeles", wantDate: "2026-12-08"},
    }
    for _, tt := range tests {
        t.Run(tt.timezone, func(t *testing.T) {
            calendar, err := schooltime.NewCalendar(tt.timezone)
            if err != nil { t.Fatalf("create school calendar: %v", err) }
            ctx, err := schooltime.WithCalendar(context.Background(), calendar)
            if err != nil { t.Fatalf("attach school calendar: %v", err) }
            gotDate, gotTimezone, err := staffLeaveCalendarSnapshot(ctx, instant)
            if err != nil { t.Fatalf("staffLeaveCalendarSnapshot: %v", err) }
            if gotDate != tt.wantDate { t.Fatalf("local date=%s; want %s", gotDate, tt.wantDate) }
            if gotTimezone != tt.timezone { t.Fatalf("timezone=%s; want %s", gotTimezone, tt.timezone) }
        })
    }
}

func TestStaffLeaveCalendarSnapshotRejectsMissingTenantCalendar(t *testing.T) {
    _, _, err := staffLeaveCalendarSnapshot(context.Background(), time.Date(2026, 12, 9, 1, 0, 0, 0, time.UTC))
    if !errors.Is(err, ErrSchoolTimezoneNotConfigured) {
        t.Fatalf("snapshot without authenticated calendar error=%v; want ErrSchoolTimezoneNotConfigured", err)
    }
}
