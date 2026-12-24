package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// ListMyTimetableSubstitutionCovers returns only upcoming dated covers assigned
// to the authenticated teacher. It never modifies recurring timetable entries.
func (r *AcademicRepository) ListMyTimetableSubstitutionCovers(ctx context.Context, actorID, schoolID, yearID int64, page, pageSize int) (StaffSubstitutionPage, error) {
	result := StaffSubstitutionPage{Items: []StaffSubstitution{}}
	if r == nil || r.db == nil || actorID <= 0 || schoolID <= 0 || yearID <= 0 || page < 1 || pageSize < 1 || pageSize > 100 || page-1 > int(^uint(0)>>1)/pageSize {
		return result, ErrInvalidTimetableInput
	}
	offset := (page - 1) * pageSize
	if offset > 1000000 { return result, ErrInvalidTimetableInput }
	tx, err := r.db.Begin(ctx)
	if err != nil { return result, fmt.Errorf("begin own substitution cover snapshot: %w", err) }
	defer func() { _ = tx.Rollback(ctx) }()
	if _, callerOwnsTransaction := r.db.(pgx.Tx); !callerOwnsTransaction {
		if _, err := tx.Exec(ctx, "SET TRANSACTION ISOLATION LEVEL REPEATABLE READ READ ONLY"); err != nil {
			return result, fmt.Errorf("set own substitution cover snapshot: %w", err)
		}
	}
	if err := timetableAuthorize(ctx, tx, actorID, schoolID, "timetable.read"); err != nil { return result, err }
	eligible, err := isActiveTeachingStaff(ctx, tx, actorID, schoolID)
	if err != nil { return result, fmt.Errorf("check own substitution teacher eligibility: %w", err) }
	if !eligible { return result, nil }
	_, today, err := staffSubstitutionCalendarSnapshot(ctx, time.Now().UTC())
	if err != nil { return result, err }
	var yearExists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM academic_years WHERE id=$1 AND school_id=$2)`, yearID, schoolID).Scan(&yearExists); err != nil {
		return result, fmt.Errorf("validate own substitution academic year: %w", err)
	}
	if !yearExists { return result, ErrTimetableNotFound }

	// Keep the substitution's immutable display snapshots, but validate its
	// entry/period identity against the exact publication episode for cover_date.
	rows, err := tx.Query(ctx, `SELECT `+staffSubstitutionSelect+`,ss.period_id
		FROM staff_substitutions ss
		JOIN timetable_entries te ON te.id=ss.timetable_entry_id AND te.school_id=ss.school_id
		JOIN academic_years ay ON ay.id=te.academic_year_id AND ay.school_id=te.school_id
		WHERE ss.school_id=$1 AND ay.id=$2
		  AND ss.substitute_teacher_principal_id=$3
		  AND ss.status='active' AND ss.cover_date >= $4::date
		  AND ss.cover_date BETWEEN ay.starts_on AND ay.ends_on
		ORDER BY ss.cover_date,ss.period_number_snapshot,ss.id`,
		schoolID, yearID, actorID, today)
	if err != nil { return result, fmt.Errorf("list candidate own substitution covers: %w", err) }
	candidates := make([]StaffSubstitution, 0)
	periodIDs := make(map[int64]int64)
	for rows.Next() {
		var item StaffSubstitution
		var periodID int64
		if err := rows.Scan(&item.ID, &item.TimetableEntryID, &item.CoverDate, &item.OriginalTeacherPrincipalID, &item.OriginalTeacherName,
			&item.SubstituteTeacherPrincipalID, &item.SubstituteTeacherName, &item.ApprovedLeaveRequestID, &item.Reason, &item.Status,
			&item.SectionName, &item.ClassName, &item.SubjectName, &item.PeriodNumber, &item.PeriodName, &item.StartsAt, &item.EndsAt,
			&item.Room, &item.CreatedByPrincipalID, &item.CreatedAt, &item.CancelledByPrincipalID, &item.CancelledAt, &periodID); err != nil {
			rows.Close()
			return result, fmt.Errorf("scan candidate own substitution cover: %w", err)
		}
		candidates = append(candidates, item)
		periodIDs[item.ID] = periodID
	}
	if err := rows.Err(); err != nil { rows.Close(); return result, fmt.Errorf("iterate candidate own substitution covers: %w", err) }
	rows.Close()

	operational := make([]StaffSubstitution, 0, len(candidates))
	for _, item := range candidates {
		entry, resolveErr := resolveOperationalTimetableEntryReference(ctx, tx, schoolID, item.TimetableEntryID, item.CoverDate)
		if resolveErr == ErrTimetableNotFound { continue }
		if resolveErr != nil { return result, fmt.Errorf("validate substitution cover against publication snapshot: %w", resolveErr) }
		if entry.TeacherPrincipalID != item.OriginalTeacherPrincipalID || entry.PeriodID != periodIDs[item.ID] {
			continue
		}
		operational = append(operational, item)
	}
	result.Total = int64(len(operational))
	if offset < len(operational) {
		end := offset + pageSize
		if end > len(operational) { end = len(operational) }
		result.Items = append(result.Items, operational[offset:end]...)
	}
	if err := tx.Commit(ctx); err != nil { return result, fmt.Errorf("commit own substitution cover snapshot: %w", err) }
	return result, nil
}
