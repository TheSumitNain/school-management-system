package repository

import (
	"testing"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestTimetableWriteErrorIdentifiesSlotConflict(t *testing.T) {
	tests := []struct {
		name string
		constraint string
		want error
	}{
		{name: "teacher slot", constraint: "ux_timetable_entries_teacher_slot", want: ErrTimetableTeacherConflict},
		{name: "section slot", constraint: "ux_timetable_entries_section_slot", want: ErrTimetableSectionConflict},
		{name: "unknown unique constraint", constraint: "some_other_unique_constraint", want: ErrTimetableConflict},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := timetableWriteError(&pgconn.PgError{Code: "23505", ConstraintName: tt.constraint})
			if got != tt.want {
				t.Fatalf("timetableWriteError() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTimetableWriteErrorMapsExclusionConflict(t *testing.T) {
	got := timetableWriteError(&pgconn.PgError{Code: "23P01", ConstraintName: "period_overlap"})
	if got != ErrTimetableConflict {
		t.Fatalf("timetableWriteError() = %v, want %v", got, ErrTimetableConflict)
	}
}


func TestTimetableWriteErrorMapsSubstitutionHistoryGuards(t *testing.T) {
	tests := []struct {
		name string
		message string
		want error
	}{
		{name: "active or future substitute", message: "cancel current or future dated substitutions before changing the recurring schedule", want: ErrTimetableSubstitutionConflict},
		{name: "retained substitution history", message: "timetable entry has substitution history and cannot be deleted", want: ErrTimetableHistoryProtected},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := timetableWriteError(&pgconn.PgError{Code: "23514", Message: tt.message})
			if got != tt.want {
				t.Fatalf("timetableWriteError() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTimetableWriteErrorMapsPublishedVersionImmutability(t *testing.T) {
	got := timetableWriteError(&pgconn.PgError{Code: "55000", Message: "published timetable content is immutable; create a new draft revision"})
	if got != ErrTimetablePublishedVersionImmutable { t.Fatalf("got %v, want %v", got, ErrTimetablePublishedVersionImmutable) }
}

func TestTimetableWriteErrorDoesNotMislabelOtherObjectStateErrors(t *testing.T) {
	got := timetableWriteError(&pgconn.PgError{Code: "55000", Message: "school schedule write mutex must be acquired before writing timetable_entries"})
	if got == ErrTimetablePublishedVersionImmutable { t.Fatal("unrelated SQLSTATE 55000 was mislabelled as published-version immutability") }
}


func TestTimetableWriteErrorPreservesAutoPublishOverlapDetails(t *testing.T) {
	message := `Auto-publish date range conflicts with timetable "Winter" (ID 42); overlapping dates: 2027-01-10 to 2027-01-20`
	got := timetableWriteError(&pgconn.PgError{Code: "23P01", Message: message})
	if !errors.Is(got, ErrTimetableAutoPublishOverlap) {
		t.Fatalf("timetableWriteError() = %v, want ErrTimetableAutoPublishOverlap", got)
	}
	if !strings.Contains(got.Error(), "Winter") || !strings.Contains(got.Error(), "2027-01-10 to 2027-01-20") {
		t.Fatalf("overlap details were not preserved: %v", got)
	}
}


func TestTimetableWriteErrorMapsUnsupportedTimetableScope(t *testing.T) {
	got:=timetableWriteError(&pgconn.PgError{Code:"23514",Message:"only School Default + All Week timetable versions are supported; include every class and section"})
	if got!=ErrTimetableScopeUnsupported { t.Fatalf("scope guard mapped to %v, want ErrTimetableScopeUnsupported",got) }
}

func TestTimetableWriteErrorMapsSchoolWideScheduleGuard(t *testing.T) {
	for _, message := range []string{
		"Auto-publish is OFF; a pending automatic schedule is not allowed",
		"only a school-wide All Week timetable can have an Auto-publish schedule",
		"Auto-publish schedule date must equal the timetable configured Start Date",
	} {
		if got := timetableWriteError(&pgconn.PgError{Code:"23514",Message:message}); got != ErrTimetablePublicationScheduleInvalid {
			t.Errorf("message %q mapped to %v, want ErrTimetablePublicationScheduleInvalid",message,got)
		}
	}
	got:=timetableWriteError(&pgconn.PgError{Code:"23505",ConstraintName:"ux_timetable_publication_schedule_school_effective_date"})
	if got!=ErrTimetablePublicationScheduleConflict { t.Fatalf("school-wide schedule unique index mapped to %v",got) }
}

func TestTimetableWriteErrorMapsAutoPublishInFlightScheduleState(t *testing.T) {
	messages := []string{
		"Auto-publish schedule is already processing and cannot be turned off yet",
		"Auto-publish schedule is already processing; its configured Start Date cannot be changed now",
		"Existing Auto-publish schedule could not be rescheduled",
		"Auto-publish schedule can only be cancelled by turning Auto-publish OFF in the timetable editor",
		"timetable publication schedule is not cancellable",
	}
	for _, message := range messages {
		if got := timetableWriteError(&pgconn.PgError{Code:"55000", Message:message}); got != ErrTimetablePublicationScheduleNotCancellable {
			t.Errorf("message %q mapped to %v, want ErrTimetablePublicationScheduleNotCancellable", message, got)
		}
	}
}


func TestTimetableWriteErrorMapsIncompleteConfigurationToPublicationBlocked(t *testing.T) {
	got:=timetableWriteError(&pgconn.PgError{Code:"P0001",Message:"timetable version configuration is not ready"})
	if got!=ErrTimetablePublicationBlocked {
		t.Fatalf("configuration readiness error mapped to %v, want ErrTimetablePublicationBlocked",got)
	}
}
