package repository

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestAcademicWriteErrorIdentifiesAdmissionNumberConstraint(t *testing.T) {
	err := &pgconn.PgError{
		Code: "23505",
		ConstraintName: "ux_student_enrollments_school_year_admission_number",
	}
	if got := academicWriteError(err); !errors.Is(got, ErrAcademicAdmissionNumberConflict) {
		t.Fatalf("academicWriteError() = %v, want admission-number conflict", got)
	}
}

func TestAcademicWriteErrorKeepsOtherUniqueConflictsGeneric(t *testing.T) {
	err := &pgconn.PgError{Code: "23505", ConstraintName: "student_enrollments_student_year_key"}
	if got := academicWriteError(err); !errors.Is(got, ErrAcademicConflict) {
		t.Fatalf("academicWriteError() = %v, want generic academic conflict", got)
	}
	if errors.Is(academicWriteError(err), ErrAcademicAdmissionNumberConflict) {
		t.Fatal("non-admission unique constraint was incorrectly classified as an admission-number conflict")
	}
}

func TestAcademicWriteErrorIdentifiesActiveRollConstraint(t *testing.T) {
	err := &pgconn.PgError{
		Code: "23505",
		ConstraintName: "ux_student_enrollments_active_roll",
	}
	if got := academicWriteError(err); !errors.Is(got, ErrAcademicRollNumberConflict) {
		t.Fatalf("academicWriteError() = %v, want active roll-number conflict", got)
	}
}

func TestAcademicReplacementAssignmentErrorRejectsStaleID(t *testing.T) {
	if got := academicReplacementAssignmentError(pgx.ErrNoRows); !errors.Is(got, ErrInvalidAcademicInput) {
		t.Fatalf("academicReplacementAssignmentError() = %v, want invalid academic input", got)
	}
}

func TestAcademicReplacementAssignmentErrorPreservesDatabaseFailure(t *testing.T) {
	cause := errors.New("database connection lost")
	got := academicReplacementAssignmentError(cause)
	if !errors.Is(got, cause) {
		t.Fatalf("academicReplacementAssignmentError() = %v, want wrapped database error", got)
	}
	if errors.Is(got, ErrInvalidAcademicInput) {
		t.Fatal("unexpected database failure was incorrectly classified as invalid input")
	}
}
