package repository

import (
	"context"
	"fmt"
)

// ListTeacherSubjectAssignmentsPage returns a stable, newest-effective-first page
// while preserving all historical rows for the selected school/year.
func (r *AcademicRepository) ListTeacherSubjectAssignmentsPage(ctx context.Context, actorID, schoolID, yearID, sectionID, subjectID int64, limit, offset int) ([]TeacherSubjectAssignment, int64, error) {
	if r == nil || r.db == nil { return nil, 0, ErrAcademicAccessDenied }
	if limit < 1 || limit > 100 || offset < 0 { return nil, 0, ErrInvalidAcademicInput }
	if err := authorizeAcademic(ctx, r.db, actorID, schoolID, "teacher_assignments.read"); err != nil { return nil, 0, err }
	var total int64
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM teacher_subject_assignments a
		WHERE a.school_id=$1 AND ($2=0 OR a.academic_year_id=$2) AND ($3=0 OR a.section_id=$3) AND ($4=0 OR a.subject_id=$4)`,
		schoolID, yearID, sectionID, subjectID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count teacher subject assignments: %w", err)
	}
	rows, err := r.db.Query(ctx, `SELECT a.id,a.school_id,a.academic_year_id,a.section_id,s.name,c.name,
		a.subject_id,sub.name,a.teacher_principal_id,u.username,a.assigned_by_principal_id,a.assigned_at,a.revoked_at,a.effective_from,a.effective_to
		FROM teacher_subject_assignments a
		JOIN sections s ON s.id=a.section_id AND s.school_id=a.school_id
		JOIN classes c ON c.id=s.class_id AND c.school_id=s.school_id
		JOIN subjects sub ON sub.id=a.subject_id AND sub.school_id=a.school_id
		JOIN users u ON u.principal_id=a.teacher_principal_id AND u.school_id=a.school_id
		WHERE a.school_id=$1 AND ($2=0 OR a.academic_year_id=$2) AND ($3=0 OR a.section_id=$3) AND ($4=0 OR a.subject_id=$4)
		ORDER BY a.effective_from DESC,a.assigned_at DESC,s.class_id,s.display_order,a.section_id,sub.name,a.id DESC
		LIMIT $5 OFFSET $6`, schoolID, yearID, sectionID, subjectID, limit, offset)
	if err != nil { return nil, 0, fmt.Errorf("list paginated teacher subject assignments: %w", err) }
	defer rows.Close()
	items := make([]TeacherSubjectAssignment, 0)
	for rows.Next() {
		var v TeacherSubjectAssignment
		if err := rows.Scan(&v.ID,&v.SchoolID,&v.AcademicYearID,&v.SectionID,&v.SectionName,&v.ClassName,
			&v.SubjectID,&v.SubjectName,&v.TeacherPrincipalID,&v.TeacherUsername,&v.AssignedByPrincipalID,
			&v.AssignedAt,&v.RevokedAt,&v.EffectiveFrom,&v.EffectiveTo); err != nil {
			return nil, 0, fmt.Errorf("scan paginated teacher subject assignment: %w", err)
		}
		items = append(items, v)
	}
	if err := rows.Err(); err != nil { return nil, 0, fmt.Errorf("iterate paginated teacher subject assignments: %w", err) }
	return items, total, nil
}

// ListClassInchargeAssignmentsPage returns a stable, newest-effective-first page.
func (r *AcademicRepository) ListClassInchargeAssignmentsPage(ctx context.Context, actorID, schoolID, yearID int64, limit, offset int) ([]ClassInchargeAssignment, int64, error) {
	if r == nil || r.db == nil { return nil, 0, ErrAcademicAccessDenied }
	if limit < 1 || limit > 100 || offset < 0 { return nil, 0, ErrInvalidAcademicInput }
	if err := authorizeAcademic(ctx, r.db, actorID, schoolID, "class_incharge_assignments.read"); err != nil { return nil, 0, err }
	var total int64
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM class_incharge_assignments a
		WHERE a.school_id=$1 AND ($2=0 OR a.academic_year_id=$2)`, schoolID, yearID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count class in-charge assignments: %w", err)
	}
	rows, err := r.db.Query(ctx, `SELECT a.id,a.school_id,a.academic_year_id,a.section_id,s.name,c.name,
		a.teacher_principal_id,u.username,a.assigned_by_principal_id,a.assigned_at,a.revoked_at,a.effective_from,a.effective_to
		FROM class_incharge_assignments a
		JOIN sections s ON s.id=a.section_id AND s.school_id=a.school_id
		JOIN classes c ON c.id=s.class_id AND c.school_id=s.school_id
		JOIN users u ON u.principal_id=a.teacher_principal_id AND u.school_id=a.school_id
		WHERE a.school_id=$1 AND ($2=0 OR a.academic_year_id=$2)
		ORDER BY a.effective_from DESC,a.assigned_at DESC,s.class_id,s.display_order,a.section_id,a.id DESC
		LIMIT $3 OFFSET $4`, schoolID, yearID, limit, offset)
	if err != nil { return nil, 0, fmt.Errorf("list paginated class in-charge assignments: %w", err) }
	defer rows.Close()
	items := make([]ClassInchargeAssignment, 0)
	for rows.Next() {
		var v ClassInchargeAssignment
		if err := rows.Scan(&v.ID,&v.SchoolID,&v.AcademicYearID,&v.SectionID,&v.SectionName,&v.ClassName,
			&v.TeacherPrincipalID,&v.TeacherUsername,&v.AssignedByPrincipalID,&v.AssignedAt,&v.RevokedAt,
			&v.EffectiveFrom,&v.EffectiveTo); err != nil {
			return nil, 0, fmt.Errorf("scan paginated class in-charge assignment: %w", err)
		}
		items = append(items, v)
	}
	if err := rows.Err(); err != nil { return nil, 0, fmt.Errorf("iterate paginated class in-charge assignments: %w", err) }
	return items, total, nil
}
