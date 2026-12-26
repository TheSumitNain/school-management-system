package repository

import (
	"errors"
	"testing"
)

func TestScheduledTimetablePublicationErrorClassification(t *testing.T) {
	tests := []struct {
		name string
		err error
		terminal bool
	}{
		{name: "live conflict", err: ErrTimetablePublicationBlocked, terminal: true},
		{name: "newly overlapping published date window", err: &TimetablePublicationOverlapError{
			PublicationID: 19, TimetableVersionID: 12, TimetableName: "March timetable",
			EffectiveFrom: "2027-03-15", ConflictingStartDate: "2027-03-01", ConflictingEndDate: "2027-03-31",
		}, terminal: true},
		{name: "revoked permission", err: ErrTimetablePublicationAuthorization, terminal: true},
		{name: "access denied", err: ErrTimetableAccessDenied, terminal: true},
		{name: "invalid schedule", err: ErrInvalidTimetableInput, terminal: true},
		{name: "missing version", err: ErrTimetableNotFound, terminal: true},
		{name: "publisher unavailable", err: ErrTimetablePublisherUnavailable, terminal: false},
		{name: "temporary database failure", err: errors.New("database connection reset"), terminal: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isTerminalScheduledTimetablePublicationError(tt.err); got != tt.terminal {
				t.Fatalf("terminal classification = %v, want %v", got, tt.terminal)
			}
		})
	}
}
