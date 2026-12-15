package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var ErrStaffSubstitutionUncoveredConflict = errors.New("lesson already has active cover or an open uncovered decision")

type StaffSubstitutionUncoveredPeriod struct {
	ID int64 `json:"id"`
	TimetableEntryID int64 `json:"timetable_entry_id"`
	CoverDate string `json:"cover_date"`
	ClassName string `json:"class_name"`
	SectionName string `json:"section_name"`
	SubjectName string `json:"subject_name"`
	OriginalTeacherPrincipalID int64 `json:"original_teacher_principal_id"`
	OriginalTeacherName string `json:"original_teacher_name"`
	PeriodNumber int `json:"period_number"`
	PeriodName string `json:"period_name"`
	StartsAt string `json:"starts_at"`
	EndsAt string `json:"ends_at"`
	Room *string `json:"room,omitempty"`
	Reason string `json:"reason"`
	Status string `json:"status"`
	RecordedByPrincipalID int64 `json:"recorded_by_principal_id"`
	RecordedAt string `json:"recorded_at"`
	ResolvedByPrincipalID *int64 `json:"resolved_by_principal_id,omitempty"`
	ResolvedAt *string `json:"resolved_at,omitempty"`
	ResolvedSubstitutionID *int64 `json:"resolved_substitution_id,omitempty"`
}

type StaffSubstitutionUncoveredPage struct {
	Items []StaffSubstitutionUncoveredPeriod
	Total int64
}

func (r *AcademicRepository) MarkStaffSubstitutionUncovered(ctx context.Context, actorID, schoolID, timetableEntryID int64, coverDate, reason string) (*StaffSubstitutionUncoveredPeriod, error) {
	if r == nil || r.db == nil || actorID <= 0 || schoolID <= 0 {
		return nil, ErrInvalidStaffSubstitution
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin uncovered-period decision: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := staffSubstitutionAuthorize(ctx, tx, actorID, schoolID, "staff.substitutions.manage"); err != nil {
		return nil, err
	}
	// Match the other substitution operations: an unauthorized actor is denied
	// before malformed workflow input can be distinguished from valid input.
	if timetableEntryID <= 0 || validateStaffSubstitutionDateRange(coverDate, coverDate) != nil {
		return nil, ErrInvalidStaffSubstitution
	}
	reason = strings.TrimSpace(reason)
	if reason == "" || len([]rune(reason)) > 1000 {
		return nil, ErrInvalidStaffSubstitution
	}
	timezone, _, calendarErr := staffSubstitutionCalendarSnapshot(ctx, time.Now().UTC())
	if calendarErr != nil {
		return nil, calendarErr
	}
	if err := lockAndVerifySchoolTimezone(ctx, tx, schoolID, timezone); err != nil {
		return nil, err
	}
	if err := lockSchoolScheduleWrite(ctx, tx, schoolID); err != nil {
		return nil, err
	}
	var operationalEntry bool
	if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM public.timetable_entries WHERE id=$1 AND school_id=$2 AND timetable_version_id IS NULL)", timetableEntryID, schoolID).Scan(&operationalEntry); err != nil {
		return nil, fmt.Errorf("verify operational timetable entry for uncovered decision: %w", err)
	}
	if !operationalEntry { return nil, ErrInvalidStaffSubstitution }
	var id int64
	err = tx.QueryRow(ctx, `INSERT INTO staff_substitution_uncovered_periods
		(school_id,timetable_entry_id,cover_date,reason,recorded_by_principal_id)
		VALUES($1,$2,$3::date,$4,$5) RETURNING id`,
		schoolID, timetableEntryID, coverDate, reason, actorID).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrStaffSubstitutionUncoveredConflict
		}
		if errors.As(err, &pgErr) && (pgErr.Code == "23503" || pgErr.Code == "23514" || pgErr.Code == "22001") {
			return nil, ErrInvalidStaffSubstitution
		}
		return nil, fmt.Errorf("insert uncovered-period decision: %w", err)
	}
	item, err := scanStaffSubstitutionUncovered(tx.QueryRow(ctx, `SELECT `+staffSubstitutionUncoveredSelect+`
		FROM staff_substitution_uncovered_periods WHERE school_id=$1 AND id=$2`, schoolID, id))
	if err != nil {
		return nil, fmt.Errorf("read uncovered-period decision: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit uncovered-period decision: %w", err)
	}
	return item, nil
}

const staffSubstitutionUncoveredSelect = `id,timetable_entry_id,cover_date::text,
	class_name_snapshot,section_name_snapshot,subject_name_snapshot,
	original_teacher_principal_id,original_teacher_name_snapshot,period_number_snapshot,period_name_snapshot,
	to_char(period_starts_at_snapshot,'HH24:MI'),to_char(period_ends_at_snapshot,'HH24:MI'),
	room_snapshot,reason,status,recorded_by_principal_id,recorded_at::text,
	resolved_by_principal_id,resolved_at::text,resolved_substitution_id`

type substitutionUncoveredScanner interface {
	Scan(...any) error
}

func scanStaffSubstitutionUncovered(row substitutionUncoveredScanner) (*StaffSubstitutionUncoveredPeriod, error) {
	var item StaffSubstitutionUncoveredPeriod
	err := row.Scan(&item.ID,&item.TimetableEntryID,&item.CoverDate,
		&item.ClassName,&item.SectionName,&item.SubjectName,
		&item.OriginalTeacherPrincipalID,&item.OriginalTeacherName,&item.PeriodNumber,&item.PeriodName,
		&item.StartsAt,&item.EndsAt,&item.Room,&item.Reason,&item.Status,&item.RecordedByPrincipalID,
		&item.RecordedAt,&item.ResolvedByPrincipalID,&item.ResolvedAt,&item.ResolvedSubstitutionID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrStaffSubstitutionNotFound
	}
	return &item, err
}

func (r *AcademicRepository) ListStaffSubstitutionUncoveredPage(ctx context.Context, actorID, schoolID int64, fromDate, toDate string, page, pageSize int) (StaffSubstitutionUncoveredPage, error) {
	result := StaffSubstitutionUncoveredPage{Items: []StaffSubstitutionUncoveredPeriod{}}
	if r == nil || r.db == nil || actorID <= 0 || schoolID <= 0 {
		return result, ErrInvalidStaffSubstitution
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return result, fmt.Errorf("begin uncovered-period history snapshot: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, callerOwnsTransaction := r.db.(pgx.Tx); !callerOwnsTransaction {
		if _, err := tx.Exec(ctx, "SET TRANSACTION ISOLATION LEVEL REPEATABLE READ READ ONLY"); err != nil {
			return result, fmt.Errorf("set uncovered-period history snapshot: %w", err)
		}
	}
	if err := staffSubstitutionAuthorize(ctx, tx, actorID, schoolID, "staff.substitutions.read"); err != nil {
		return result, err
	}
	// Authorize before validating filters/pagination, consistent with the
	// substitution list and write paths; no history query runs before this gate.
	if page < 1 || pageSize < 1 || pageSize > 100 || page-1 > int(^uint(0)>>1)/pageSize {
		return result, ErrInvalidStaffSubstitution
	}
	offset := (page - 1) * pageSize
	if offset > 1000000 || validateStaffSubstitutionDateRange(fromDate, toDate) != nil {
		return result, ErrInvalidStaffSubstitution
	}
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM staff_substitution_uncovered_periods
		WHERE school_id=$1 AND cover_date BETWEEN $2::date AND $3::date`, schoolID, fromDate, toDate).Scan(&result.Total); err != nil {
		return result, fmt.Errorf("count uncovered-period history: %w", err)
	}
	rows, err := tx.Query(ctx, `SELECT `+staffSubstitutionUncoveredSelect+`
		FROM staff_substitution_uncovered_periods
		WHERE school_id=$1 AND cover_date BETWEEN $2::date AND $3::date
		ORDER BY cover_date,period_number_snapshot,id
		LIMIT $4 OFFSET $5`, schoolID, fromDate, toDate, pageSize, offset)
	if err != nil {
		return result, fmt.Errorf("list uncovered-period history: %w", err)
	}
	for rows.Next() {
		item, scanErr := scanStaffSubstitutionUncovered(rows)
		if scanErr != nil {
			rows.Close()
			return result, fmt.Errorf("scan uncovered-period history: %w", scanErr)
		}
		result.Items = append(result.Items, *item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return result, err
	}
	rows.Close()
	if err := tx.Commit(ctx); err != nil {
		return result, fmt.Errorf("commit uncovered-period history snapshot: %w", err)
	}
	return result, nil
}
