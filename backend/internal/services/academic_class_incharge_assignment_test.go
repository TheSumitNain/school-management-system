package services

import (
	"context"
	"testing"
	"time"

	"school-management-system/internal/repository"
)

// Keep the date-aware service method available to AcademicHandler. The handler
// uses this exact contract for the public Class In-charge creation endpoint.
var _ interface {
	CreateClassInchargeAssignmentWithDates(context.Context, int64, int64, int64, int64, int64, time.Time, *time.Time) (*repository.ClassInchargeAssignment, error)
} = (*AcademicService)(nil)

type dateAwareClassInchargeRepository struct {
	academicRepository
	called bool
	actorID, schoolID, yearID, sectionID, teacherID int64
	effectiveFrom time.Time
	effectiveTo *time.Time
	result *repository.ClassInchargeAssignment
	err error
}

func (r *dateAwareClassInchargeRepository) CreateClassInchargeAssignmentWithDates(
	_ context.Context, actorID, schoolID, yearID, sectionID, teacherID int64,
	effectiveFrom time.Time, effectiveTo *time.Time,
) (*repository.ClassInchargeAssignment, error) {
	r.called = true
	r.actorID, r.schoolID, r.yearID, r.sectionID, r.teacherID = actorID, schoolID, yearID, sectionID, teacherID
	r.effectiveFrom, r.effectiveTo = effectiveFrom, effectiveTo
	return r.result, r.err
}

func TestCreateClassInchargeAssignmentWithDatesDelegatesExplicitDateRange(t *testing.T) {
	from := time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, time.December, 31, 0, 0, 0, 0, time.UTC)
	want := &repository.ClassInchargeAssignment{}
	repo := &dateAwareClassInchargeRepository{result: want}
	service := NewAcademicService(repo)

	got, err := service.CreateClassInchargeAssignmentWithDates(context.Background(), 11, 22, 33, 44, 55, from, &to)
	if err != nil {
		t.Fatalf("CreateClassInchargeAssignmentWithDates() error = %v", err)
	}
	if got != want {
		t.Fatalf("result = %p, want %p", got, want)
	}
	if !repo.called {
		t.Fatal("date-aware repository method was not called")
	}
	if repo.actorID != 11 || repo.schoolID != 22 || repo.yearID != 33 || repo.sectionID != 44 || repo.teacherID != 55 {
		t.Fatalf("repository received IDs actor=%d school=%d year=%d section=%d teacher=%d", repo.actorID, repo.schoolID, repo.yearID, repo.sectionID, repo.teacherID)
	}
	if !repo.effectiveFrom.Equal(from) || repo.effectiveTo == nil || !repo.effectiveTo.Equal(to) {
		t.Fatalf("repository received date range %v..%v, want %v..%v", repo.effectiveFrom, repo.effectiveTo, from, to)
	}
}

func TestCreateClassInchargeAssignmentWithDatesRejectsUnavailableService(t *testing.T) {
	var service *AcademicService
	_, err := service.CreateClassInchargeAssignmentWithDates(
		context.Background(), 1, 2, 3, 4, 5, time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC), nil,
	)
	if err != repository.ErrAcademicAccessDenied {
		t.Fatalf("error = %v, want %v", err, repository.ErrAcademicAccessDenied)
	}
}
