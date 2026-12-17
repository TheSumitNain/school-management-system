package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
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
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin date-resolved substitution candidate read: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, callerOwnsTransaction := r.db.(pgx.Tx); !callerOwnsTransaction {
		if _, err := tx.Exec(ctx, "SET TRANSACTION ISOLATION LEVEL REPEATABLE READ READ ONLY"); err != nil {
			return nil, fmt.Errorf("set substitution candidate snapshot: %w", err)
		}
	}
	if err := staffSubstitutionAuthorize(ctx, tx, actorID, schoolID, "staff.substitutions.manage"); err != nil {
		return nil, err
	}
	// Deny unauthorized callers before exposing whether lesson/date/exclusion
	// input is valid, then resolve the exact recurring row for this date.
	parsedDate, dateErr := time.Parse("2006-01-02", coverDate)
	if timetableEntryID <= 0 || excludeSubstitutionID < 0 || dateErr != nil ||
		parsedDate.Format("2006-01-02") != coverDate {
		return nil, ErrInvalidStaffSubstitution
	}
	if excludeSubstitutionID > 0 {
		var sourceMatches bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1
				FROM public.staff_substitutions
				WHERE id=$1 AND school_id=$2 AND timetable_entry_id=$3
				  AND cover_date=$4::date AND status='active'
			)
		`, excludeSubstitutionID, schoolID, timetableEntryID, coverDate).Scan(&sourceMatches); err != nil {
			return nil, fmt.Errorf("verify replacement source substitution: %w", err)
		}
		if !sourceMatches {
			return nil, ErrStaffSubstitutionNotFound
		}
	}
	selectedEntry, err := resolveOperationalTimetableEntryReference(ctx, tx, schoolID, timetableEntryID, coverDate)
	if err != nil {
		if err == ErrTimetableNotFound {
			return nil, ErrStaffSubstitutionNotFound
		}
		if err == ErrInvalidTimetableInput {
			return nil, ErrInvalidStaffSubstitution
		}
		return nil, err
	}
	if selectedEntry == nil {
		return nil, ErrStaffSubstitutionNotFound
	}

	// The SQL resolver mirrors the Go selection for busy rows and historical
	// covers. Period overlap is clock-time based because different publications
	// may use different timing sets and therefore different period IDs.
	rows, err := tx.Query(ctx, `
		WITH selected AS (
			SELECT te.id, te.school_id, te.academic_year_id, te.section_id,
			       te.subject_id, te.teacher_principal_id, te.day_of_week,
			       te.period_id, ay.starts_on, ay.ends_on
			  FROM public.timetable_entries te
			  JOIN public.academic_years ay ON ay.id=te.academic_year_id AND ay.school_id=te.school_id
			 WHERE te.id=$1 AND te.school_id=$2
			   AND ay.status<>'closed'
			   AND $3::date BETWEEN ay.starts_on AND ay.ends_on
			   AND EXTRACT(ISODOW FROM $3::date)::integer=te.day_of_week
			   AND EXISTS (
			     SELECT 1 FROM public.staff_profiles original_sp
			      WHERE original_sp.principal_id=te.teacher_principal_id
			        AND original_sp.school_id=te.school_id
			        AND original_sp.employment_status='active'
			        AND (original_sp.employment_end_date IS NULL OR original_sp.employment_end_date >= $3::date)
			   )
			   AND ($4=0 OR EXISTS (
			     SELECT 1 FROM public.staff_substitutions replacing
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
		  JOIN public.timetable_periods target_period
		    ON target_period.id=sel.period_id AND target_period.school_id=sel.school_id
		   AND target_period.academic_year_id=sel.academic_year_id
		  JOIN public.staff_profiles sp
		    ON sp.school_id=sel.school_id
		   AND sp.staff_type='teaching'
		   AND sp.employment_status='active'
		   AND (sp.employment_end_date IS NULL OR sp.employment_end_date >= $3::date)
		  JOIN public.users u
		    ON u.school_id=sp.school_id AND u.principal_id=sp.principal_id AND u.status='active'
		  JOIN public.teacher_subject_assignments tsa
		    ON tsa.school_id=sel.school_id
		   AND tsa.academic_year_id=sel.academic_year_id
		   AND tsa.section_id=sel.section_id
		   AND tsa.subject_id=sel.subject_id
		   AND tsa.teacher_principal_id=sp.principal_id
		   AND tsa.revoked_at IS NULL
		   AND tsa.effective_from<=$3::date
		   AND (tsa.effective_to IS NULL OR tsa.effective_to >= $3::date)
		  LEFT JOIN public.staff_substitutions ss
		    ON ss.school_id=sp.school_id
		   AND ss.substitute_teacher_principal_id=sp.principal_id
		   AND ss.status='active'
		   AND ss.id<>$4
		   AND ss.cover_date >= date_trunc('week',$3::date)::date
		   AND ss.cover_date < date_trunc('week',$3::date)::date + 7
		   AND public.v135_timetable_entry_is_operational_on_date(ss.school_id,ss.timetable_entry_id,ss.cover_date)
		 WHERE sp.principal_id<>sel.teacher_principal_id
		   AND ($4=0 OR sp.principal_id<>(
		     SELECT replacing.substitute_teacher_principal_id FROM public.staff_substitutions replacing
		      WHERE replacing.id=$4 AND replacing.school_id=sel.school_id
		        AND replacing.timetable_entry_id=sel.id AND replacing.cover_date=$3::date
		        AND replacing.status='active'
		   ))
		   AND NOT EXISTS (
		     SELECT 1 FROM public.timetable_entries busy
		     JOIN public.timetable_periods busy_period
		       ON busy_period.id=busy.period_id AND busy_period.school_id=busy.school_id
		      AND busy_period.academic_year_id=busy.academic_year_id
		      WHERE busy.school_id=sel.school_id
		        		        AND busy.teacher_principal_id=sp.principal_id
		        AND busy.day_of_week=sel.day_of_week
		        AND busy_period.starts_at < target_period.ends_at
		        AND busy_period.ends_at > target_period.starts_at
		        AND public.v135_timetable_entry_is_operational_on_date(busy.school_id,busy.id,$3::date)
		   )
		   AND NOT EXISTS (
		     SELECT 1 FROM public.staff_leave_requests lr
		      WHERE lr.school_id=sel.school_id
		        AND lr.staff_principal_id=sp.principal_id
		        AND lr.status='approved'
		        AND lr.start_date<=$3::date AND lr.effective_end_date >= $3::date
		   )
		   AND NOT EXISTS (
		     SELECT 1 FROM public.staff_substitutions occupied
		     JOIN public.timetable_periods occupied_period
		       ON occupied_period.id=occupied.period_id AND occupied_period.school_id=occupied.school_id
		      		      WHERE occupied.school_id=sel.school_id
		        AND occupied.substitute_teacher_principal_id=sp.principal_id
		        AND occupied_period.starts_at < target_period.ends_at
		        AND occupied_period.ends_at > target_period.starts_at
		        AND occupied.cover_date=$3::date
		        AND occupied.status='active'
		        AND occupied.id<>$4
		        AND public.v135_timetable_entry_is_operational_on_date(occupied.school_id,occupied.timetable_entry_id,occupied.cover_date)
		   )
		 GROUP BY sp.principal_id, sp.full_name, sp.designation
		 ORDER BY COUNT(DISTINCT CASE WHEN ss.cover_date=$3::date AND ss.status='active' THEN ss.id END),
		          COUNT(DISTINCT CASE WHEN ss.cover_date >= date_trunc('week',$3::date)::date
		                               AND ss.cover_date < date_trunc('week',$3::date)::date + 7
		                               AND ss.status='active' THEN ss.id END),
		          lower(sp.full_name), sp.principal_id
	`, timetableEntryID, schoolID, coverDate, excludeSubstitutionID)
	if err != nil {
		return nil, fmt.Errorf("list eligible date-resolved staff substitution candidates: %w", err)
	}
	items := make([]StaffSubstitutionCandidate, 0)
	for rows.Next() {
		var item StaffSubstitutionCandidate
		if err := rows.Scan(&item.PrincipalID, &item.FullName, &item.Designation, &item.DailyCoverCount, &item.WeeklyCoverCount); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan eligible staff substitution candidate: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("iterate eligible staff substitution candidates: %w", err)
	}
	rows.Close()
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit date-resolved substitution candidate read: %w", err)
	}
	return items, nil
}
