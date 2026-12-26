package repository

import (
	"context"
	"testing"
	"time"

	"school-management-system/internal/schooltime"
)

func TestValidateStaffSubstitutionDateRange(t *testing.T) {
	tests := []struct {
		name    string
		from    string
		to      string
		wantErr bool
	}{
		{name: "valid single day", from: "2026-11-23", to: "2026-11-23"},
		{name: "valid range", from: "2026-11-01", to: "2026-11-30"},
		{name: "missing start", to: "2026-11-30", wantErr: true},
		{name: "missing end", from: "2026-11-01", wantErr: true},
		{name: "both missing", wantErr: true},
		{name: "invalid start format", from: "2026-1-01", to: "2026-11-30", wantErr: true},
		{name: "invalid calendar date", from: "2026-02-30", to: "2026-03-01", wantErr: true},
		{name: "year zero", from: "0000-01-01", to: "0000-01-02", wantErr: true},
		{name: "invalid end date", from: "2026-11-01", to: "not-a-date", wantErr: true},
		{name: "reversed range", from: "2026-11-30", to: "2026-11-01", wantErr: true},
		{name: "whitespace is not canonical", from: " 2026-11-01", to: "2026-11-30", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateStaffSubstitutionDateRange(tt.from, tt.to)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error=%v wantErr=%v", err, tt.wantErr)
			}
		})
	}
}

func TestStaffSubstitutionCalendarSnapshotUsesTenantLocalDate(t *testing.T) {
	tests := []struct {
		name, timezone, instant, want string
	}{
		{"Dubai crosses into next local day", "Asia/Dubai", "2026-12-08T20:30:00Z", "2026-12-09"},
		{"Los Angeles remains on previous local day", "America/Los_Angeles", "2026-12-09T01:00:00Z", "2026-12-08"},
		{"London winter UTC date", "Europe/London", "2026-12-09T01:00:00Z", "2026-12-09"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calendar, err := schooltime.NewCalendar(tt.timezone)
			if err != nil { t.Fatalf("create calendar: %v", err) }
			ctx, err := schooltime.WithCalendar(context.Background(), calendar)
			if err != nil { t.Fatalf("attach calendar: %v", err) }
			instant, err := time.Parse(time.RFC3339, tt.instant)
			if err != nil { t.Fatalf("parse instant: %v", err) }
			timezone, today, err := staffSubstitutionCalendarSnapshot(ctx, instant)
			if err != nil { t.Fatalf("snapshot: %v", err) }
			if timezone != tt.timezone || today != tt.want {
				t.Fatalf("timezone=%q today=%q; want timezone=%q today=%q", timezone, today, tt.timezone, tt.want)
			}
		})
	}
}

func TestStaffSubstitutionCalendarSnapshotFailsClosedWithoutCalendar(t *testing.T) {
	if _, _, err := staffSubstitutionCalendarSnapshot(context.Background(), time.Now()); err != ErrSchoolTimezoneNotConfigured {
		t.Fatalf("missing calendar error=%v; want ErrSchoolTimezoneNotConfigured", err)
	}
}
