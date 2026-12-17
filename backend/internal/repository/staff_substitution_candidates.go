package repository

import (
	"context"
	"fmt"
	"time"
)

// StaffSubstitutionCandidate is a server-validated candidate for one dated lesson.
// Workload counts are advisory and never replace the transactional create guards.
type StaffSubstitutionCandidate struct {
	PrincipalID int64 `json:"principal_id"`
	FullName string `json:"full_name"`
	Designation string `json:"designation"`
	DailyCoverCount int `json:"daily_cover_count"`
	WeeklyCoverCount int `json:"weekly_cover_count"`
}

func (r *AcademicRepository) ListStaffSubstitutionCandidates(ctx context.Context, actorID, schoolID, timetableEntryID, excludeSubstitutionID int64, coverDate string) ([]StaffSubstitutionCandidate, error) {
	if r == nil || r.db == nil || actorID <= 0 || schoolID <= 0 {
		return nil, ErrInvalidStaffSubstitution
	}
	if err := staffSubstitutionAuthorize(ctx, r.db, actorID, schoolID, "staff.substitutions.manage"); err != nil {
		return nil, err
	}
	// Candidate availability is a management operation: deny unauthorized
	// callers before exposing whether lesson/date/exclusion input is valid.
	if timetableEntryID <= 0 || excludeSubstitutionID < 0 {
		return nil, ErrInvalidStaffSubstitution
	}
	if _, err := time.Parse("2006-01-02", coverDate); err != nil {
		return nil, ErrInvalidStaffSubstitution
	}

	// A single scoped query returns only candidates that satisfy the same
	// date-specific rules enforced again by the V60/V88/V106 database triggers.
	rows, err := r.db.Query(ctx, `
		WITH selected AS (
			SELECT te.id, te.school_id, te.academic_year_id, te.section_id,
			       te.subject_id, te.teacher_principal_id, te.day_of_week,
			       te.period_id, ay.starts_on, ay.ends_on
			  FROM timetable_entries te
			  JOIN academic_years ay ON ay.id=te.academic_year_id AND ay.school_id=te.school_id
			 WHERE te.id=$1 AND te.school_id=$2
			   AND te.timetable_version_id IS NULL
			   AND ay.status<>'closed'
			   AND $3::date BETWEEN ay.starts_on AND ay.ends_on
			   AND EXTRACT(ISODOW FROM $3::date)::integer=te.day_of_week
			   AND EXISTS (
			     SELECT 1 FROM staff_profiles original_sp
			      WHERE original_sp.principal_id=te.teacher_principal_id
			        AND original_sp.school_id=te.school_id
			        AND original_sp.employment_status='active'
			        AND (original_sp.employment_end_date IS NULL OR original_sp.employment_end_date >= $3::date)
			   )
			   AND ($4=0 OR EXISTS (
			     SELECT 1 FROM staff_substitutions replacing
			      WHERE replacing.id=$4 AND replacing.school_id=te.school_id
			        AND replacing.timetable_entry_id=te.id
			        AND replacing.cover_date=$3::date AND replacing.status='active'
			   ))
		)
		SELECT sp.principal_id, sp.full_name, COALESCE(sp.designation,''),
		       COUNT(DISTINCT CASE WHEN ss.cover_date=$3::date AND ss.status='active' THEN ss.id END)::integer,
		       COUNT(DISTINCT CASE WHEN ss.cover_date >= date_trunc('week',$3::date)::date
		                            AND ss.cover_date < date_trunc('week',$3::date)::date + 7
		                            AND ss.status='active' THEN ss.id END)::integer
		  FROM selected sel
		  JOIN staff_profiles sp
		    ON sp.school_id=sel.school_id
		   AND sp.staff_type='teaching'
		   AND sp.employment_status='active'
		   AND (sp.employment_end_date IS NULL OR sp.employment_end_date >= $3::date)
		  JOIN users u
		    ON u.school_id=sp.school_id AND u.principal_id=sp.principal_id AND u.status='active'
		  JOIN teacher_subject_assignments tsa
		    ON tsa.school_id=sel.school_id
		   AND tsa.academic_year_id=sel.academic_year_id
		   AND tsa.section_id=sel.section_id
		   AND tsa.subject_id=sel.subject_id
		   AND tsa.teacher_principal_id=sp.principal_id
		   AND tsa.revoked_at IS NULL
		   AND tsa.effective_from<=$3::date
		   AND (tsa.effective_to IS NULL OR tsa.effective_to >= $3::date)
		  LEFT JOIN staff_substitutions ss
		    ON ss.school_id=sp.school_id
		   AND ss.substitute_teacher_principal_id=sp.principal_id
		   AND ss.status='active'
		   AND ss.id<>$4
		   AND ss.cover_date >= date_trunc('week',$3::date)::date
		   AND ss.cover_date < date_trunc('week',$3::date)::date + 7
		 WHERE sp.principal_id<>sel.teacher_principal_id
		   AND ($4=0 OR sp.principal_id<>(
		     SELECT replacing.substitute_teacher_principal_id FROM staff_substitutions replacing
		      WHERE replacing.id=$4 AND replacing.school_id=sel.school_id
		        AND replacing.timetable_entry_id=sel.id AND replacing.cover_date=$3::date
		        AND replacing.status='active'
		   ))
		   AND NOT EXISTS (
		     SELECT 1 FROM timetable_entries busy
		      WHERE busy.school_id=sel.school_id
		        AND busy.academic_year_id=sel.academic_year_id
		        AND busy.teacher_principal_id=sp.principal_id
		        AND busy.day_of_week=sel.day_of_week
		        AND busy.period_id=sel.period_id
		   )
		   AND NOT EXISTS (
		     SELECT 1 FROM staff_leave_requests lr
		      WHERE lr.school_id=sel.school_id
		        AND lr.staff_principal_id=sp.principal_id
		        AND lr.status='approved'
		        AND lr.start_date<=$3::date AND lr.effective_end_date >= $3::date
		   )
		   AND NOT EXISTS (
		     SELECT 1 FROM staff_substitutions occupied
		      WHERE occupied.school_id=sel.school_id
		        AND occupied.substitute_teacher_principal_id=sp.principal_id
		        AND occupied.period_id=sel.period_id
		        AND occupied.cover_date=$3::date
		        AND occupied.status='active'
		        AND occupied.id<>$4
		   )
		 GROUP BY sp.principal_id, sp.full_name, sp.designation
		 ORDER BY COUNT(DISTINCT CASE WHEN ss.cover_date=$3::date AND ss.status='active' THEN ss.id END),
		          COUNT(DISTINCT CASE WHEN ss.cover_date >= date_trunc('week',$3::date)::date
		                               AND ss.cover_date < date_trunc('week',$3::date)::date + 7
		                               AND ss.status='active' THEN ss.id END),
		          lower(sp.full_name), sp.principal_id
	`, timetableEntryID, schoolID, coverDate, excludeSubstitutionID)
	if err != nil {
		return nil, fmt.Errorf("list eligible staff substitution candidates: %w", err)
	}
	defer rows.Close()
	items := make([]StaffSubstitutionCandidate, 0)
	for rows.Next() {
		var item StaffSubstitutionCandidate
		if err := rows.Scan(&item.PrincipalID, &item.FullName, &item.Designation, &item.DailyCoverCount, &item.WeeklyCoverCount); err != nil {
			return nil, fmt.Errorf("scan eligible staff substitution candidate: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate eligible staff substitution candidates: %w", err)
	}
	if len(items) == 0 {
		var exists bool
		err := r.db.QueryRow(ctx, `SELECT EXISTS(
			SELECT 1 FROM timetable_entries te
			JOIN academic_years ay ON ay.id=te.academic_year_id AND ay.school_id=te.school_id
			WHERE te.id=$1 AND te.school_id=$2 AND ay.status<>'closed'
			  AND $3::date BETWEEN ay.starts_on AND ay.ends_on
			  AND EXTRACT(ISODOW FROM $3::date)::integer=te.day_of_week
			  AND ($4=0 OR EXISTS (
			    SELECT 1 FROM staff_substitutions replacing
			     WHERE replacing.id=$4 AND replacing.school_id=te.school_id
			       AND replacing.timetable_entry_id=te.id
			       AND replacing.cover_date=$3::date AND replacing.status='active'
			  ))
		)`, timetableEntryID, schoolID, coverDate, excludeSubstitutionID).Scan(&exists)
		if err != nil { return nil, fmt.Errorf("verify substitution lesson: %w", err) }
		if !exists { return nil, ErrStaffSubstitutionNotFound }
	}
	return items, nil
}

