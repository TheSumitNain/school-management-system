package repository

import (
	"testing"
	"time"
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
