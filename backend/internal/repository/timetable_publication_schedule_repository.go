package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"school-management-system/internal/schooltime"
)

var ErrTimetablePublicationScheduleNotCancellable = fmt.Errorf("timetable publication schedule is not cancellable")

type TimetablePublicationSchedule struct {
	ID int64 `json:"id"`
	SchoolID int64 `json:"school_id"`
	AcademicYearID int64 `json:"academic_year_id"`
	TimetableVersionID int64 `json:"timetable_version_id"`
	ActorPrincipalID int64 `json:"actor_principal_id"`
	EffectiveFrom string `json:"effective_from"`
	SchoolTimezone string `json:"school_timezone"`
	Reason string `json:"reason"`
	Status string `json:"status"`
	Attempts int `json:"attempts"`
	LeaseToken string `json:"-"`
	PublicationID *int64 `json:"publication_id,omitempty"`
	LastError *string `json:"last_error,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

type TimetablePublicationScheduleResult struct {
	Schedule *TimetablePublicationSchedule
	Impact *TimetablePublicationImpactSnapshot
}

type TimetablePublicationAlert struct {
	ID int64 `json:"id"`
	SchoolID int64 `json:"school_id"`
	AlertType string `json:"alert_type"`
	Title string `json:"title"`
	Message string `json:"message"`
	TimetableVersionID *int64 `json:"timetable_version_id,omitempty"`
	ScheduleID *int64 `json:"schedule_id,omitempty"`
	PublicationID *int64 `json:"publication_id,omitempty"`
	AlertDate string `json:"alert_date"`
	CreatedAt time.Time `json:"created_at"`
}

func scanTimetablePublicationSchedule(row interface{ Scan(...any) error }) (*TimetablePublicationSchedule, error) {
	var item TimetablePublicationSchedule
	var leaseToken *string
	var leaseExpiresAt *time.Time
	err := row.Scan(
		&item.ID, &item.SchoolID, &item.AcademicYearID, &item.TimetableVersionID,
		&item.ActorPrincipalID, &item.EffectiveFrom, &item.SchoolTimezone, &item.Reason,
		&item.Status, &item.Attempts, &leaseToken, &leaseExpiresAt, &item.PublicationID,
		&item.LastError, &item.CreatedAt, &item.UpdatedAt, &item.CompletedAt,
	)
	if err != nil {
		return nil, timetableWriteError(err)
	}
	if leaseToken != nil { item.LeaseToken = *leaseToken }
	return &item, nil
}

const timetablePublicationScheduleColumns = `id,school_id,academic_year_id,timetable_version_id,
	actor_principal_id,to_char(effective_from,'YYYY-MM-DD'),school_timezone,reason,status,
	attempts,lease_token,lease_expires_at,publication_id,last_error,created_at,updated_at,completed_at`

// ScheduleTimetableVersionPublication validates the candidate against the
// current publication ledger while holding the same timezone and school
// schedule-write locks used by timetable writes, then persists the schedule.
func (r *AcademicRepository) ScheduleTimetableVersionPublication(
	ctx context.Context, actorID, schoolID, versionID int64, effectiveFrom, reason string,
) (*TimetablePublicationScheduleResult, error) {
	if r == nil || r.db == nil || actorID <= 0 || schoolID <= 0 || versionID <= 0 {
		return nil, ErrInvalidTimetableInput
	}
	effectiveFrom = strings.TrimSpace(effectiveFrom)
	reason = strings.TrimSpace(reason)
	if _, err := parseTimetablePublicationDate(effectiveFrom); err != nil || len(reason) == 0 || len(reason) > 500 {
		return nil, ErrInvalidTimetableInput
	}
	calendar, err := schooltime.CalendarFromContext(ctx)
	if err != nil {
		return nil, ErrSchoolTimezoneNotConfigured
	}
	timezone, err := calendar.Timezone()
	if err != nil {
		return nil, ErrSchoolTimezoneNotConfigured
	}
	if err := timetableAuthorize(ctx, r.db, actorID, schoolID, "timetable.manage"); err != nil {
		return nil, err
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin timetable publication schedule: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := timetableAuthorize(ctx, tx, actorID, schoolID, "timetable.manage"); err != nil {
		return nil, err
	}
	if err := lockSchoolScheduleWriteAndVerifyTimezone(ctx, tx, schoolID, timezone); err != nil {
		return nil, err
	}
	var yearID int64
	var versionStartDate string
	var autoPublish bool
	if err := tx.QueryRow(ctx, `
		SELECT academic_year_id,COALESCE(to_char(start_date,'YYYY-MM-DD'),''),auto_publish
		FROM public.timetable_versions
		WHERE id=$1 AND school_id=$2
	`, versionID, schoolID).Scan(&yearID,&versionStartDate,&autoPublish); err != nil {
		return nil, timetableWriteError(err)
	}
	if err := rejectTimetableWorkspaceChild(ctx, tx, schoolID, yearID, versionID); err != nil { return nil, err }
	if !autoPublish || versionStartDate=="" || effectiveFrom!=versionStartDate {
		return nil, ErrTimetablePublicationScheduleInvalid
	}

	txRepo := NewAcademicRepository(tx)
	impact, err := txRepo.LoadTimetablePublicationImpact(
		ctx, actorID, schoolID, yearID, versionID,
		TimetablePublicationImpactInput{EffectiveFrom: effectiveFrom, Reason: reason},
	)
	if err != nil {
		return nil, err
	}
	if !impact.CanPublish {
		return &TimetablePublicationScheduleResult{Impact: impact}, ErrTimetablePublicationBlocked
	}
	item, err := scanTimetablePublicationSchedule(tx.QueryRow(ctx, `
		SELECT `+timetablePublicationScheduleColumns+`
		FROM public.schedule_timetable_version_publication($1,$2,$3,$4,$5::date,$6)
	`, actorID, schoolID, yearID, versionID, effectiveFrom, reason))
	if err != nil {
		// V155's owner-controlled SECURITY DEFINER trigger performs the
		// authoritative conflict check without granting runtime table SELECT.
		if errors.Is(err, ErrTimetablePublicationScheduleConflict) {
			return nil, ErrTimetablePublicationScheduleConflict
		}
		return nil, fmt.Errorf("persist timetable publication schedule: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit timetable publication schedule: %w", err)
	}
	return &TimetablePublicationScheduleResult{Schedule: item, Impact: impact}, nil
}

func (r *AcademicRepository) ListTimetableVersionPublicationSchedules(
	ctx context.Context, actorID, schoolID, versionID int64,
) ([]TimetablePublicationSchedule, error) {
	items := make([]TimetablePublicationSchedule, 0)
	if r == nil || r.db == nil || actorID <= 0 || schoolID <= 0 || versionID <= 0 {
		return items, ErrInvalidTimetableInput
	}
	if err := timetableAuthorize(ctx, r.db, actorID, schoolID, "timetable.read"); err != nil {
		return items, err
	}
	var yearID int64
	if err := r.db.QueryRow(ctx, `
		SELECT academic_year_id FROM public.timetable_versions
		WHERE id=$1 AND school_id=$2
	`, versionID, schoolID).Scan(&yearID); err != nil {
		return items, timetableWriteError(err)
	}
	if err := rejectTimetableWorkspaceChild(ctx, r.db, schoolID, yearID, versionID); err != nil { return items, err }
	rows, err := r.db.Query(ctx, `
		SELECT `+timetablePublicationScheduleColumns+`
		FROM public.list_timetable_publication_schedules($1,$2)
		WHERE timetable_version_id=$3
		ORDER BY effective_from DESC,id DESC
	`, schoolID, yearID, versionID)
	if err != nil {
		return items, fmt.Errorf("list timetable publication schedules: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		item, scanErr := scanTimetablePublicationSchedule(rows)
		if scanErr != nil {
			return items, fmt.Errorf("scan timetable publication schedule: %w", scanErr)
		}
		items = append(items, *item)
	}
	if err := rows.Err(); err != nil {
		return items, fmt.Errorf("iterate timetable publication schedules: %w", err)
	}
	return items, nil
}


// CancelTimetableVersionPublicationSchedule permits cancellation only while a
// job is still scheduled. The database function performs the status transition
// and audit insert atomically; processing jobs are left to the active worker.
func (r *AcademicRepository) CancelTimetableVersionPublicationSchedule(
	ctx context.Context, actorID, schoolID, scheduleID int64,
) error {
	if r == nil || r.db == nil || actorID <= 0 || schoolID <= 0 || scheduleID <= 0 {
		return ErrInvalidTimetableInput
	}
	if err := timetableAuthorize(ctx, r.db, actorID, schoolID, "timetable.manage"); err != nil {
		return err
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin timetable publication schedule cancellation: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := timetableAuthorize(ctx, tx, actorID, schoolID, "timetable.manage"); err != nil {
		return err
	}
	var cancelled bool
	if err := tx.QueryRow(ctx, `
		SELECT public.cancel_timetable_publication_schedule($1,$2,$3)
	`, actorID, schoolID, scheduleID).Scan(&cancelled); err != nil {
		return fmt.Errorf("cancel timetable publication schedule: %w", timetableWriteError(err))
	}
	if !cancelled {
		return ErrTimetablePublicationScheduleNotCancellable
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit timetable publication schedule cancellation: %w", err)
	}
	return nil
}

func (r *AcademicRepository) RefreshTimetablePublicationAlerts(ctx context.Context) error {
	if r==nil || r.db==nil { return ErrAcademicAccessDenied }
	var inserted int
	if err:=r.db.QueryRow(ctx,`SELECT public.refresh_timetable_publication_alerts()`).Scan(&inserted);err!=nil {
		return fmt.Errorf("refresh timetable publication alerts: %w",err)
	}
	return nil
}

func (r *AcademicRepository) ListTimetablePublicationAlerts(ctx context.Context,actorID,schoolID int64) ([]TimetablePublicationAlert,error) {
	items:=make([]TimetablePublicationAlert,0)
	if r==nil || r.db==nil || actorID<=0 || schoolID<=0 { return items,ErrInvalidTimetableInput }
	if err:=timetableAuthorize(ctx,r.db,actorID,schoolID,"timetable.manage");err!=nil { return items,err }
	// Refresh on read as well as in the background worker so an admin opening
	// the timetable page receives reminders even after a worker restart.
	var refreshed int
	if err:=r.db.QueryRow(ctx,`SELECT public.refresh_timetable_publication_alerts()`).Scan(&refreshed);err!=nil {
		return items,fmt.Errorf("refresh timetable publication alerts before listing: %w",err)
	}
	rows,err:=r.db.Query(ctx,`
		SELECT id,school_id,alert_type,title,message,timetable_version_id,schedule_id,
		       publication_id,to_char(alert_date,'YYYY-MM-DD'),created_at
		FROM public.list_timetable_publication_alerts($1,$2)
	`,actorID,schoolID)
	if err!=nil { return items,fmt.Errorf("list timetable publication alerts: %w",err) }
	defer rows.Close()
	for rows.Next() {
		var item TimetablePublicationAlert
		if err:=rows.Scan(&item.ID,&item.SchoolID,&item.AlertType,&item.Title,&item.Message,
			&item.TimetableVersionID,&item.ScheduleID,&item.PublicationID,&item.AlertDate,&item.CreatedAt);err!=nil {
			return items,fmt.Errorf("scan timetable publication alert: %w",err)
		}
		items=append(items,item)
	}
	if err:=rows.Err();err!=nil { return items,fmt.Errorf("iterate timetable publication alerts: %w",err) }
	return items,nil
}

func (r *AcademicRepository) AcknowledgeTimetablePublicationAlert(ctx context.Context,actorID,schoolID,alertID int64) error {
	if r==nil || r.db==nil || actorID<=0 || schoolID<=0 || alertID<=0 { return ErrInvalidTimetableInput }
	if err:=timetableAuthorize(ctx,r.db,actorID,schoolID,"timetable.manage");err!=nil { return err }
	var acknowledged bool
	if err:=r.db.QueryRow(ctx,`
		SELECT public.acknowledge_timetable_publication_alert($1,$2,$3)
	`,actorID,schoolID,alertID).Scan(&acknowledged);err!=nil { return timetableWriteError(err) }
	if !acknowledged { return ErrTimetableNotFound }
	return nil
}
