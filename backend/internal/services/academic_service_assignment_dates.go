package services

import (
	"context"
	"time"

	"school-management-system/internal/repository"
)

// CreateClassInchargeAssignmentWithDates exposes the date-aware permanent
// assignment contract without widening the legacy repository interface.
func (s *AcademicService) CreateClassInchargeAssignmentWithDates(
	ctx context.Context, actorID, schoolID, yearID, sectionID, teacherID int64,
	effectiveFrom time.Time, effectiveTo *time.Time,
) (*repository.ClassInchargeAssignment, error) {
	if s == nil || s.repository == nil {
		return nil, repository.ErrAcademicAccessDenied
	}
	repo, ok := s.repository.(interface {
		CreateClassInchargeAssignmentWithDates(context.Context, int64, int64, int64, int64, int64, time.Time, *time.Time) (*repository.ClassInchargeAssignment, error)
	})
	if !ok {
		return nil, repository.ErrAcademicAccessDenied
	}
	return repo.CreateClassInchargeAssignmentWithDates(ctx, actorID, schoolID, yearID, sectionID, teacherID, effectiveFrom, effectiveTo)
}
