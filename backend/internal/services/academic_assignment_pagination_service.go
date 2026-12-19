package services

import (
	"context"
	"school-management-system/internal/repository"
)

func (s *AcademicService) ListTeacherSubjectAssignmentsPage(ctx context.Context, actorID, schoolID, yearID, sectionID, subjectID int64, limit, offset int) ([]repository.TeacherSubjectAssignment, int64, error) {
	if s == nil || s.repository == nil { return nil, 0, repository.ErrAcademicAccessDenied }
	repo, ok := s.repository.(interface {
		ListTeacherSubjectAssignmentsPage(context.Context, int64, int64, int64, int64, int64, int, int) ([]repository.TeacherSubjectAssignment, int64, error)
	})
	if !ok { return nil, 0, repository.ErrAcademicAccessDenied }
	return repo.ListTeacherSubjectAssignmentsPage(ctx, actorID, schoolID, yearID, sectionID, subjectID, limit, offset)
}

func (s *AcademicService) ListClassInchargeAssignmentsPage(ctx context.Context, actorID, schoolID, yearID int64, limit, offset int) ([]repository.ClassInchargeAssignment, int64, error) {
	if s == nil || s.repository == nil { return nil, 0, repository.ErrAcademicAccessDenied }
	repo, ok := s.repository.(interface {
		ListClassInchargeAssignmentsPage(context.Context, int64, int64, int64, int, int) ([]repository.ClassInchargeAssignment, int64, error)
	})
	if !ok { return nil, 0, repository.ErrAcademicAccessDenied }
	return repo.ListClassInchargeAssignmentsPage(ctx, actorID, schoolID, yearID, limit, offset)
}
