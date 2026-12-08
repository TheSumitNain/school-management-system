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

func TestCreateClassInchargeAssignmentWithDatesRejectsUnavailableService(t *testing.T) {
	var service *AcademicService
	_, err := service.CreateClassInchargeAssignmentWithDates(
		context.Background(), 1, 2, 3, 4, 5, time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC), nil,
	)
	if err != repository.ErrAcademicAccessDenied {
		t.Fatalf("error = %v, want %v", err, repository.ErrAcademicAccessDenied)
	}
}
