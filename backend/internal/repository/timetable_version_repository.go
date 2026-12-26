package repository

import (
	"encoding/json"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// rejectTimetableWorkspaceChild keeps hidden Published-edit staging revisions out of generic version APIs.
type timetableWorkspaceQueryer interface { QueryRow(context.Context, string, ...any) pgx.Row }
func rejectTimetableWorkspaceChild(ctx context.Context, q timetableWorkspaceQueryer, schoolID, yearID, versionID int64) error {
 var hidden bool
 err := q.QueryRow(ctx, `SELECT public.is_timetable_published_edit_workspace_child($1,$2,$3)`, schoolID, yearID, versionID).Scan(&hidden)
 if err != nil { return fmt.Errorf("verify timetable workspace boundary: %w", err) }
 if hidden { return ErrTimetableAccessDenied }; return nil
}

func rejectTimetableWorkspaceSource(ctx context.Context, q timetableWorkspaceQueryer, schoolID, yearID, versionID int64) error {
	var locked bool
	err := q.QueryRow(ctx, `SELECT public.has_active_timetable_published_edit_workspace_source($1,$2,$3)`, schoolID, yearID, versionID).Scan(&locked)
	if err != nil { return fmt.Errorf("verify Published timetable workspace source lock: %w", err) }
	if locked { return fmt.Errorf("%w: this Published timetable is being edited in an active workspace; discard the workspace or use its Apply action", ErrTimetableRevisionBlocked) }
	return nil
}

type TimetableVersion struct {
	ID int64 `json:"id"`
	SchoolID int64 `json:"school_id"`
	AcademicYearID int64 `json:"academic_year_id"`
	ScopeType string `json:"scope_type"`
	SectionID *int64 `json:"section_id,omitempty"`
	DayScopeType string `json:"day_scope_type"`
	WeekdayMask int `json:"weekday_mask"`
	Priority int `json:"priority"`
	Name string `json:"name"`
	RevisionNumber int `json:"revision_number"`
	Status string `json:"status"`
	LegacyCompatibility bool `json:"legacy_compatibility"`
	SourceVersionID *int64 `json:"source_version_id,omitempty"`
	CreatedByPrincipalID *int64 `json:"created_by_principal_id,omitempty"`
	UpdatedByPrincipalID *int64 `json:"updated_by_principal_id,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	StartDate *string `json:"start_date,omitempty"`
	EndDate *string `json:"end_date,omitempty"`
	AutoPublish bool `json:"auto_publish"`
	SchoolStartAt *string `json:"school_start_at,omitempty"`
	SchoolEndAt *string `json:"school_end_at,omitempty"`
	SchoolLocalToday string `json:"school_local_today,omitempty"`
	IsCurrentPublication bool `json:"is_currently_published"`
	PublishedEffectiveFrom *string `json:"published_effective_from,omitempty"`
}

type CreateTimetableVersionInput struct {
	AcademicYearID int64 `json:"academic_year_id"`
	ScopeType string `json:"scope_type"`
	SectionID *int64 `json:"section_id"`
	DayScopeType string `json:"day_scope_type"`
	WeekdayMask int `json:"weekday_mask"`
	Priority int `json:"priority"`
	Name string `json:"name"`
	StartDate *string `json:"start_date"`
	EndDate *string `json:"end_date"`
	AutoPublish bool `json:"auto_publish"`
	SchoolStartAt *string `json:"school_start_at"`
	SchoolEndAt *string `json:"school_end_at"`
	EffectiveFrom *string `json:"effective_from,omitempty"`
	Weekdays []TimetableVersionWeekday `json:"weekdays,omitempty"`
}


func isStrictTimetableHHMM(value string) bool {
	if len(value) != 5 || value[2] != ':' { return false }
	for index := 0; index < len(value); index++ {
		if index == 2 { continue }
		if value[index] < '0' || value[index] > '9' { return false }
	}
	return true
}

func normalizeTimetableSchoolHours(startAt, endAt *string) (*string, *string, error) {
	normalize := func(value *string) *string {
		if value == nil { return nil }
		trimmed := strings.TrimSpace(*value)
		if trimmed == "" { return nil }
		return &trimmed
	}
	startAt = normalize(startAt)
	endAt = normalize(endAt)
	if (startAt == nil) != (endAt == nil) {
		return nil, nil, ErrInvalidTimetableInput
	}
	if startAt == nil { return nil, nil, nil }
	if !isStrictTimetableHHMM(*startAt) || !isStrictTimetableHHMM(*endAt) { return nil, nil, ErrInvalidTimetableInput }
	start, startErr := time.Parse("15:04", *startAt)
	end, endErr := time.Parse("15:04", *endAt)
	if startErr != nil || endErr != nil || !start.Before(end) {
		return nil, nil, ErrInvalidTimetableInput
	}
	return startAt, endAt, nil
}

func scanTimetableVersionRaw(row interface{ Scan(...any) error }) (*TimetableVersion, error) {
	var item TimetableVersion
	err := row.Scan(
		&item.ID, &item.SchoolID, &item.AcademicYearID, &item.ScopeType, &item.SectionID,
		&item.DayScopeType, &item.WeekdayMask, &item.Priority, &item.Name, &item.RevisionNumber,
		&item.Status, &item.LegacyCompatibility, &item.SourceVersionID, &item.CreatedByPrincipalID,
		&item.UpdatedByPrincipalID, &item.CreatedAt, &item.UpdatedAt,
		&item.StartDate, &item.EndDate, &item.AutoPublish,
		&item.SchoolStartAt, &item.SchoolEndAt,
	)
	if err != nil { return nil, err }
	return &item, nil
}

func scanTimetableVersion(row interface{ Scan(...any) error }) (*TimetableVersion, error) {
	var item TimetableVersion
	err := row.Scan(
		&item.ID, &item.SchoolID, &item.AcademicYearID, &item.ScopeType, &item.SectionID,
		&item.DayScopeType, &item.WeekdayMask, &item.Priority, &item.Name, &item.RevisionNumber,
		&item.Status, &item.LegacyCompatibility, &item.SourceVersionID, &item.CreatedByPrincipalID,
		&item.UpdatedByPrincipalID, &item.CreatedAt, &item.UpdatedAt,
		&item.StartDate, &item.EndDate, &item.AutoPublish,
		&item.SchoolStartAt, &item.SchoolEndAt,
	)
	if err != nil { return nil, timetableWriteError(err) }
	return &item, nil
}

func scanTimetableVersionList(row interface{ Scan(...any) error }) (*TimetableVersion,error) {
 var item TimetableVersion
 err:=row.Scan(&item.ID,&item.SchoolID,&item.AcademicYearID,&item.ScopeType,&item.SectionID,&item.DayScopeType,
 &item.WeekdayMask,&item.Priority,&item.Name,&item.RevisionNumber,&item.Status,&item.LegacyCompatibility,
 &item.SourceVersionID,&item.CreatedByPrincipalID,&item.UpdatedByPrincipalID,&item.CreatedAt,&item.UpdatedAt,
 &item.StartDate,&item.EndDate,&item.AutoPublish,&item.SchoolStartAt,&item.SchoolEndAt,&item.IsCurrentPublication,&item.PublishedEffectiveFrom)
 if err!=nil{return nil,timetableWriteError(err)};return &item,nil
}

const timetableVersionColumns = `
	id, school_id, academic_year_id, scope_type, section_id, day_scope_type,
	weekday_mask, priority, name, revision_number, status, legacy_compatibility,
	source_version_id, created_by_principal_id, updated_by_principal_id, created_at, updated_at,
	to_char(start_date, 'YYYY-MM-DD'), to_char(end_date, 'YYYY-MM-DD'), auto_publish,
	to_char(school_start_at, 'HH24:MI'), to_char(school_end_at, 'HH24:MI')
`

const timetableVersionListColumns = `
	v.id,v.school_id,v.academic_year_id,v.scope_type,v.section_id,v.day_scope_type,
	v.weekday_mask,v.priority,v.name,v.revision_number,v.status,v.legacy_compatibility,
	v.source_version_id,v.created_by_principal_id,v.updated_by_principal_id,v.created_at,v.updated_at,
	to_char(v.start_date,'YYYY-MM-DD'),to_char(v.end_date,'YYYY-MM-DD'),v.auto_publish,
	to_char(v.school_start_at,'HH24:MI'),to_char(v.school_end_at,'HH24:MI')
`

func (r *AcademicRepository) ListTimetableVersions(ctx context.Context, actorID, schoolID, yearID int64) ([]TimetableVersion, error) {
	if r == nil || r.db == nil || yearID <= 0 { return nil, ErrInvalidTimetableInput }
	if err := timetableAuthorize(ctx, r.db, actorID, schoolID, "timetable.read"); err != nil { return nil, err }
	var yearExists bool
	if err := r.db.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM public.academic_years WHERE id=$1 AND school_id=$2)`,
		yearID, schoolID).Scan(&yearExists); err != nil {
		return nil, fmt.Errorf("verify timetable version academic year: %w", err)
	}
	if !yearExists { return nil, ErrTimetableNotFound }
	_, schoolLocalToday, calendarErr := attendanceCalendarSnapshot(ctx, time.Now().UTC())
	if calendarErr != nil { return nil, calendarErr }
	rows, err := r.db.Query(ctx, `
		WITH lifecycle AS MATERIALIZED (
			SELECT * FROM public.read_timetable_publication_lifecycle_snapshot($1)
		)
		SELECT `+timetableVersionListColumns+`,
		       (v.status='published' AND active.publication_effective_from<=$3::date),
		       CASE WHEN v.status='published' THEN to_char(active.publication_effective_from,'YYYY-MM-DD') END
		  FROM public.list_timetable_versions($1,$2) v
		  LEFT JOIN LATERAL (
			SELECT published.publication_effective_from
			  FROM lifecycle published
			 WHERE published.timetable_version_id=v.id
			   AND published.event_type='published'
			   AND NOT EXISTS (
				 SELECT 1 FROM lifecycle withdrawn
				  WHERE withdrawn.publication_id=published.publication_id
				    AND withdrawn.event_type='withdrawn'
			   )
			 ORDER BY published.publication_id DESC
			 LIMIT 1
		  ) active ON TRUE
		 ORDER BY v.scope_type,v.priority DESC,v.name,v.id
	`, schoolID, yearID, schoolLocalToday)
	if err != nil { return nil, fmt.Errorf("list timetable versions: %w", err) }
	defer rows.Close()
	items := make([]TimetableVersion, 0)
	for rows.Next() {
		item, err := scanTimetableVersionList(rows)
		if err != nil { return nil, fmt.Errorf("scan timetable version: %w", err) }
		item.SchoolLocalToday = schoolLocalToday
		items = append(items, *item)
	}
	if err := rows.Err(); err != nil { return nil, fmt.Errorf("iterate timetable versions: %w", err) }
	return items, nil
}

func (r *AcademicRepository) CreateTimetableVersion(ctx context.Context, actorID, schoolID int64, input CreateTimetableVersionInput) (*TimetableVersion, error) {
	if r == nil || r.db == nil || actorID <= 0 || schoolID <= 0 || input.AcademicYearID <= 0 {
		return nil, ErrInvalidTimetableInput
	}
	input.Name = strings.TrimSpace(input.Name)
	normalizedStart, normalizedEnd, hoursErr := normalizeTimetableSchoolHours(input.SchoolStartAt, input.SchoolEndAt)
	if hoursErr != nil { return nil, hoursErr }
	input.SchoolStartAt, input.SchoolEndAt = normalizedStart, normalizedEnd
	if input.AutoPublish && normalizedStart == nil { return nil, ErrTimetablePublicationBlocked }
	if input.StartDate == nil || input.EndDate == nil || strings.TrimSpace(*input.StartDate) == "" || strings.TrimSpace(*input.EndDate) == "" { return nil, ErrInvalidTimetableInput }
	startDate, startErr := time.Parse("2006-01-02", strings.TrimSpace(*input.StartDate))
	endDate, endErr := time.Parse("2006-01-02", strings.TrimSpace(*input.EndDate))
	if startErr != nil || endErr != nil || endDate.Before(startDate) { return nil, ErrInvalidTimetableInput }
	*input.StartDate = startDate.Format("2006-01-02")
	*input.EndDate = endDate.Format("2006-01-02")
	if len(input.Name) == 0 || len(input.Name) > 120 { return nil, ErrInvalidTimetableInput }
	if input.ScopeType!="school_default" || input.SectionID!=nil ||
		input.DayScopeType!="all_week" || input.WeekdayMask!=127 {
		return nil,ErrTimetableScopeUnsupported
	}
	if input.Priority < -1000 || input.Priority > 1000 { return nil, ErrInvalidTimetableInput }
	if err := timetableAuthorize(ctx, r.db, actorID, schoolID, "timetable.manage"); err != nil { return nil, err }

	tx, err := r.db.Begin(ctx)
	if err != nil { return nil, fmt.Errorf("begin timetable version create: %w", err) }
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockAcademicScheduleWrite(ctx, tx, schoolID); err != nil { return nil, err }

	var yearExists bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM public.academic_years
		 WHERE id=$1 AND school_id=$2 AND status <> 'closed')`,
		input.AcademicYearID, schoolID).Scan(&yearExists); err != nil {
		return nil, fmt.Errorf("verify timetable version academic year: %w", err)
	}
	if !yearExists { return nil, ErrTimetableNotFound }

	if input.SectionID != nil {
		var sectionExists bool
		if err := tx.QueryRow(ctx, `
			SELECT public.resolve_timetable_section_scope($2,$3,$1)>0`,
			*input.SectionID, schoolID, input.AcademicYearID).Scan(&sectionExists); err != nil {
			return nil, fmt.Errorf("verify timetable version section: %w", err)
		}
		if !sectionExists { return nil, ErrTimetableNotFound }
	}

	item, err := scanTimetableVersion(tx.QueryRow(ctx, `
		SELECT `+timetableVersionColumns+` FROM public.create_timetable_version_draft($1,$2,$3,$4,$5,$6,$7,$8,$9,$10::date,$11::date,$12)`,
		actorID, schoolID, input.AcademicYearID, input.ScopeType, input.SectionID,
		input.DayScopeType, input.WeekdayMask, input.Priority, input.Name, *input.StartDate, *input.EndDate, input.AutoPublish))
	if err != nil { return nil, fmt.Errorf("create timetable version: %w", err) }
	item, err = scanTimetableVersion(tx.QueryRow(ctx, `
		SELECT `+timetableVersionColumns+` FROM public.set_timetable_version_school_hours($1,$2,$3,$4,$5::time,$6::time)`,
		actorID, schoolID, input.AcademicYearID, item.ID, input.SchoolStartAt, input.SchoolEndAt))
	if err != nil { return nil, fmt.Errorf("set timetable school hours: %w", err) }

	if input.AutoPublish {
		impact, impactErr := NewAcademicRepository(tx).LoadTimetablePublicationImpact(
			ctx, actorID, schoolID, input.AcademicYearID, item.ID,
			TimetablePublicationImpactInput{EffectiveFrom: *input.StartDate, Reason: "Auto-publish configured for timetable: " + item.Name},
		)
		if impactErr != nil {
			if strings.Contains(strings.ToLower(impactErr.Error()), "timetable version configuration is not ready") {
				return nil,ErrTimetablePublicationBlocked
			}
			return nil,impactErr
		}
		if !impact.CanPublish { if len(impact.Conflicts)>0 { return nil, ErrTimetableAutoPublishOverlap }; return nil, ErrTimetablePublicationBlocked }
	}

	if err := tx.Commit(ctx); err != nil { return nil, fmt.Errorf("commit timetable version create: %w", err) }
	return item, nil
}


func applyTimetableVersionWeekdaysInTx(
	ctx context.Context, tx pgx.Tx, actorID, schoolID, yearID, versionID int64,
	updates []TimetableVersionWeekday,
) error {
	if tx == nil || len(updates) != 7 { return ErrInvalidTimetableInput }
	seen := [8]bool{}
	for _, update := range updates {
		if update.ISOWeekday < 1 || update.ISOWeekday > 7 || seen[update.ISOWeekday] { return ErrInvalidTimetableInput }
		seen[update.ISOWeekday] = true
		switch update.DayState {
		case "working":
			if update.TimingSetID == nil || *update.TimingSetID <= 0 { return ErrInvalidTimetableInput }
		case "non_working":
			if update.TimingSetID != nil { return ErrInvalidTimetableInput }
		default:
			return ErrInvalidTimetableInput
		}
	}
	for _, update := range updates {
		if _, err := scanTimetableVersionWeekday(tx.QueryRow(ctx, `SELECT `+timetableWeekdayColumns+` FROM public.set_timetable_version_weekday($1,$2,$3,$4,$5,$6,$7)`, actorID, schoolID, yearID, versionID, update.ISOWeekday, update.DayState, update.TimingSetID)); err != nil {
			return fmt.Errorf("set timetable version weekday %d in same-record edit: %w", update.ISOWeekday, err)
		}
	}
	return nil
}

func (r *AcademicRepository) UpdateTimetableVersion(ctx context.Context, actorID, schoolID, versionID int64, input CreateTimetableVersionInput) (*TimetableVersion, error) {
	if r == nil || r.db == nil || actorID <= 0 || schoolID <= 0 || versionID <= 0 || input.AcademicYearID <= 0 {
		return nil, ErrInvalidTimetableInput
	}
	input.Name = strings.TrimSpace(input.Name)
	normalizedStart, normalizedEnd, hoursErr := normalizeTimetableSchoolHours(input.SchoolStartAt, input.SchoolEndAt)
	if hoursErr != nil { return nil, hoursErr }
	input.SchoolStartAt, input.SchoolEndAt = normalizedStart, normalizedEnd
	if input.AutoPublish && normalizedStart == nil { return nil, ErrTimetablePublicationBlocked }
	if input.StartDate == nil || input.EndDate == nil || strings.TrimSpace(*input.StartDate) == "" || strings.TrimSpace(*input.EndDate) == "" { return nil, ErrInvalidTimetableInput }
	startDate, startErr := time.Parse("2006-01-02", strings.TrimSpace(*input.StartDate))
	endDate, endErr := time.Parse("2006-01-02", strings.TrimSpace(*input.EndDate))
	if startErr != nil || endErr != nil || endDate.Before(startDate) { return nil, ErrInvalidTimetableInput }
	*input.StartDate = startDate.Format("2006-01-02")
	*input.EndDate = endDate.Format("2006-01-02")
	if len(input.Name) == 0 || len(input.Name) > 120 {
		return nil, ErrInvalidTimetableInput
	}
	if input.ScopeType!="school_default" || input.SectionID!=nil ||
		input.DayScopeType!="all_week" || input.WeekdayMask!=127 {
		return nil,ErrTimetableScopeUnsupported
	}
	if input.Priority < -1000 || input.Priority > 1000 { return nil, ErrInvalidTimetableInput }
	if err := timetableAuthorize(ctx, r.db, actorID, schoolID, "timetable.manage"); err != nil { return nil, err }

	tx, err := r.db.Begin(ctx)
	if err != nil { return nil, fmt.Errorf("begin timetable version update: %w", err) }
	defer func() { _ = tx.Rollback(ctx) }()
	timezone, today, calendarErr := attendanceCalendarSnapshot(ctx, time.Now().UTC())
	if calendarErr != nil { return nil, calendarErr }
	if err := lockSchoolScheduleWriteAndVerifyTimezone(ctx, tx, schoolID, timezone); err != nil { return nil, err }
	if err := rejectTimetableWorkspaceSource(ctx, tx, schoolID, input.AcademicYearID, versionID); err != nil { return nil, err }
	edit, err := r.beginPublishedTimetableEditIfNeededInTx(ctx, tx, actorID, schoolID, input.AcademicYearID, versionID)
	if err != nil { return nil, err }
	if edit != nil && (input.EffectiveFrom == nil || *input.EffectiveFrom != edit.effectiveDate) { return nil, ErrTimetablePublicationConflict }
	if err := rejectTimetableWorkspaceChild(ctx, tx, schoolID, input.AcademicYearID, versionID); err != nil { return nil, err }
		item, err := scanTimetableVersion(tx.QueryRow(ctx, `
		SELECT `+timetableVersionColumns+` FROM public.update_timetable_version_draft($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11::date,$12::date,$13)`,
		actorID, schoolID, input.AcademicYearID, versionID, input.ScopeType, input.SectionID,
		input.DayScopeType, input.WeekdayMask, input.Priority, input.Name, *input.StartDate, *input.EndDate, input.AutoPublish))
	if err != nil {
		// Preserve PostgreSQL's PL/pgSQL call stack. The message alone does not
		// identify which nested SECURITY DEFINER function raised an ACL error.
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Where != "" {
			return nil, fmt.Errorf("update timetable version: %w (postgres context: %s)", err, pgErr.Where)
		}
		return nil, fmt.Errorf("update timetable version: %w", err)
	}
	item, err = scanTimetableVersion(tx.QueryRow(ctx, `
		SELECT `+timetableVersionColumns+` FROM public.set_timetable_version_school_hours($1,$2,$3,$4,$5::time,$6::time)`,
		actorID, schoolID, input.AcademicYearID, versionID, input.SchoolStartAt, input.SchoolEndAt))
	if err != nil { return nil, fmt.Errorf("set timetable school hours: %w", err) }
	if edit != nil {
		if err := applyTimetableVersionWeekdaysInTx(ctx, tx, actorID, schoolID, input.AcademicYearID, versionID, input.Weekdays); err != nil { return nil, err }
		impact, impactErr := NewAcademicRepository(tx).LoadTimetablePublicationImpact(ctx, actorID, schoolID, input.AcademicYearID, versionID, TimetablePublicationImpactInput{EffectiveFrom: edit.effectiveDate, Reason: edit.reason})
		if impactErr != nil { return nil, impactErr }
		if !impact.CanPublish || len(impact.Blockers) > 0 || len(impact.Conflicts) > 0 { return nil, ErrTimetablePublicationBlocked }
		if err := r.finishSameRecordTimetableEditInTx(ctx, tx, actorID, schoolID, input.AcademicYearID, versionID, edit); err != nil { return nil, err }
		item, err = scanTimetableVersion(tx.QueryRow(ctx, `SELECT `+timetableVersionColumns+` FROM public.timetable_versions WHERE id=$1 AND school_id=$2 AND academic_year_id=$3`, versionID, schoolID, input.AcademicYearID))
		if err != nil { return nil, timetableWriteError(err) }
		item.SchoolLocalToday = today
		item.IsCurrentPublication = edit.effectiveDate == today
	}
	if input.AutoPublish && edit == nil {
		impact, impactErr := NewAcademicRepository(tx).LoadTimetablePublicationImpact(
			ctx, actorID, schoolID, input.AcademicYearID, item.ID,
			TimetablePublicationImpactInput{EffectiveFrom: *input.StartDate, Reason: "Auto-publish configured for timetable: " + item.Name},
		)
		if impactErr != nil {
			if strings.Contains(strings.ToLower(impactErr.Error()), "timetable version configuration is not ready") {
				return nil,ErrTimetablePublicationBlocked
			}
			return nil,impactErr
		}
		if !impact.CanPublish { if len(impact.Conflicts)>0 { return nil, ErrTimetableAutoPublishOverlap }; return nil, ErrTimetablePublicationBlocked }
	}
		if err := tx.Commit(ctx); err != nil { return nil, fmt.Errorf("commit timetable version update: %w", err) }
	return item, nil
}


type TimetableTimingSet struct {
	ID int64 `json:"id"`
	SchoolID int64 `json:"school_id"`
	AcademicYearID int64 `json:"academic_year_id"`
	TimetableVersionID int64 `json:"timetable_version_id"`
	Name string `json:"name"`
	SortOrder int `json:"sort_order"`
	CreatedByPrincipalID *int64 `json:"created_by_principal_id,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type TimetableVersionReadiness struct {
 IsReady bool `json:"is_ready"`
 WeekdayCount int `json:"weekday_count"`
 UnresolvedWeekdayCount int `json:"unresolved_weekday_count"`
 ScopeMismatchCount int `json:"scope_mismatch_count"`
 WorkingWeekdayCount int `json:"working_weekday_count"`
 InvalidTimingSetCount int `json:"invalid_timing_set_count"`
 MissingPeriodCount int `json:"missing_period_count"`
 Blockers []string `json:"blockers"`
}
type TimetableVersionWeekday struct {
	SchoolID int64 `json:"school_id"`
	AcademicYearID int64 `json:"academic_year_id"`
	TimetableVersionID int64 `json:"timetable_version_id"`
	ISOWeekday int `json:"iso_weekday"`
	DayState string `json:"day_state"`
	TimingSetID *int64 `json:"timing_set_id,omitempty"`
	UpdatedByPrincipalID *int64 `json:"updated_by_principal_id,omitempty"`
	UpdatedAt time.Time `json:"updated_at"`
}

func scanTimetableTimingSet(row interface{ Scan(...any) error }) (*TimetableTimingSet,error) {
	var item TimetableTimingSet
	err:=row.Scan(&item.ID,&item.SchoolID,&item.AcademicYearID,&item.TimetableVersionID,&item.Name,&item.SortOrder,&item.CreatedByPrincipalID,&item.CreatedAt)
	if err!=nil{return nil,timetableWriteError(err)}
	return &item,nil
}
func scanTimetableVersionWeekday(row interface{ Scan(...any) error }) (*TimetableVersionWeekday,error) {
	var item TimetableVersionWeekday
	err:=row.Scan(&item.SchoolID,&item.AcademicYearID,&item.TimetableVersionID,&item.ISOWeekday,&item.DayState,&item.TimingSetID,&item.UpdatedByPrincipalID,&item.UpdatedAt)
	if err!=nil{return nil,timetableWriteError(err)}
	return &item,nil
}

const timetableTimingSetColumns = `id,school_id,academic_year_id,timetable_version_id,name,sort_order,created_by_principal_id,created_at`
const timetableWeekdayColumns = `school_id,academic_year_id,timetable_version_id,iso_weekday,day_state,timing_set_id,updated_by_principal_id,updated_at`

func (r *AcademicRepository) ListTimetableTimingSets(ctx context.Context,actorID,schoolID,yearID,versionID int64)([]TimetableTimingSet,error){
	if r==nil||r.db==nil||actorID<=0||schoolID<=0||yearID<=0||versionID<=0{return nil,ErrInvalidTimetableInput}
	if err:=timetableAuthorize(ctx,r.db,actorID,schoolID,"timetable.read");err!=nil{return nil,err}
	var exists bool
	if err:=r.db.QueryRow(ctx,`SELECT EXISTS(SELECT 1 FROM public.timetable_versions v WHERE v.id=$1 AND v.school_id=$2 AND v.academic_year_id=$3 AND NOT public.is_timetable_published_edit_workspace_child(v.school_id,v.academic_year_id,v.id))`,versionID,schoolID,yearID).Scan(&exists);err!=nil{return nil,fmt.Errorf("verify timetable version: %w",err)}
	if !exists{return nil,ErrTimetableNotFound}
	rows,err:=r.db.Query(ctx,`SELECT `+timetableTimingSetColumns+` FROM public.list_timetable_timing_sets($1,$2,$3)`,schoolID,yearID,versionID)
	if err!=nil{return nil,fmt.Errorf("list timetable timing sets: %w",err)}
	defer rows.Close()
	items:=make([]TimetableTimingSet,0)
	for rows.Next(){item,err:=scanTimetableTimingSet(rows);if err!=nil{return nil,fmt.Errorf("scan timetable timing set: %w",err)};items=append(items,*item)}
	if err:=rows.Err();err!=nil{return nil,fmt.Errorf("iterate timetable timing sets: %w",err)}
	return items,nil
}

func (r *AcademicRepository) ListTimetableVersionWeekdays(ctx context.Context,actorID,schoolID,yearID,versionID int64)([]TimetableVersionWeekday,error){
	if r==nil||r.db==nil||actorID<=0||schoolID<=0||yearID<=0||versionID<=0{return nil,ErrInvalidTimetableInput}
	if err:=timetableAuthorize(ctx,r.db,actorID,schoolID,"timetable.read");err!=nil{return nil,err}
	var exists bool
	if err:=r.db.QueryRow(ctx,`SELECT EXISTS(SELECT 1 FROM public.timetable_versions v WHERE v.id=$1 AND v.school_id=$2 AND v.academic_year_id=$3 AND NOT public.is_timetable_published_edit_workspace_child(v.school_id,v.academic_year_id,v.id))`,versionID,schoolID,yearID).Scan(&exists);err!=nil{return nil,fmt.Errorf("verify timetable version: %w",err)}
	if !exists{return nil,ErrTimetableNotFound}
	rows,err:=r.db.Query(ctx,`SELECT `+timetableWeekdayColumns+` FROM public.list_timetable_version_weekdays($1,$2,$3)`,schoolID,yearID,versionID)
	if err!=nil{return nil,fmt.Errorf("list timetable version weekdays: %w",err)}
	defer rows.Close()
	items:=make([]TimetableVersionWeekday,0,7)
	for rows.Next(){item,err:=scanTimetableVersionWeekday(rows);if err!=nil{return nil,fmt.Errorf("scan timetable version weekday: %w",err)};items=append(items,*item)}
	if err:=rows.Err();err!=nil{return nil,fmt.Errorf("iterate timetable version weekdays: %w",err)}
	return items,nil
}

func (r *AcademicRepository) CreateTimetableTimingSet(ctx context.Context,actorID,schoolID,yearID,versionID int64,name string,sortOrder int)(*TimetableTimingSet,error){
	if r==nil||r.db==nil||actorID<=0||schoolID<=0||yearID<=0||versionID<=0||sortOrder<=0{return nil,ErrInvalidTimetableInput}
	name=strings.TrimSpace(name)
	if len(name)==0||len(name)>80{return nil,ErrInvalidTimetableInput}
	if err:=timetableAuthorize(ctx,r.db,actorID,schoolID,"timetable.manage");err!=nil{return nil,err}
	tx,err:=r.db.Begin(ctx);if err!=nil{return nil,fmt.Errorf("begin timetable timing set create: %w",err)}
	defer func(){_ = tx.Rollback(ctx)}()
	if err:=lockAcademicScheduleWrite(ctx,tx,schoolID);err!=nil{return nil,err}
	if err:=rejectTimetableWorkspaceChild(ctx,tx,schoolID,yearID,versionID);err!=nil{return nil,err}
	sameRecordEdit, err := r.beginPublishedTimetableEditIfNeededInTx(ctx, tx, actorID, schoolID, yearID, versionID)
	if err != nil { return nil, err }
	item,err:=scanTimetableTimingSet(tx.QueryRow(ctx,`SELECT `+timetableTimingSetColumns+` FROM public.create_timetable_timing_set($1,$2,$3,$4,$5,$6)`,actorID,schoolID,yearID,versionID,name,sortOrder))
	if err!=nil{return nil,fmt.Errorf("create timetable timing set: %w",err)}
	if sameRecordEdit != nil {
		if err := r.finishSameRecordTimetableEditInTx(ctx, tx, actorID, schoolID, yearID, versionID, sameRecordEdit); err != nil { return nil, err }
	}
	if err:=tx.Commit(ctx);err!=nil{return nil,fmt.Errorf("commit timetable timing set: %w",err)}
	return item,nil
}

func (r *AcademicRepository) UpdateTimetableTimingSet(ctx context.Context,actorID,schoolID,yearID,versionID,timingSetID int64,name string,sortOrder int)(*TimetableTimingSet,error){
	if r==nil||r.db==nil||actorID<=0||schoolID<=0||yearID<=0||versionID<=0||timingSetID<=0||sortOrder<=0{return nil,ErrInvalidTimetableInput}
	name=strings.TrimSpace(name)
	if len(name)==0||len(name)>80{return nil,ErrInvalidTimetableInput}
	if err:=timetableAuthorize(ctx,r.db,actorID,schoolID,"timetable.manage");err!=nil{return nil,err}
	tx,err:=r.db.Begin(ctx);if err!=nil{return nil,fmt.Errorf("begin timetable timing set update: %w",err)}
	defer func(){_ = tx.Rollback(ctx)}()
	if err:=lockAcademicScheduleWrite(ctx,tx,schoolID);err!=nil{return nil,err}
	if err:=rejectTimetableWorkspaceChild(ctx,tx,schoolID,yearID,versionID);err!=nil{return nil,err}
	sameRecordEdit, err := r.beginPublishedTimetableEditIfNeededInTx(ctx, tx, actorID, schoolID, yearID, versionID)
	if err != nil { return nil, err }
	item,err:=scanTimetableTimingSet(tx.QueryRow(ctx,"SELECT "+timetableTimingSetColumns+" FROM public.update_timetable_timing_set($1,$2,$3,$4,$5,$6,$7)",actorID,schoolID,yearID,versionID,timingSetID,name,sortOrder))
	if err!=nil{return nil,fmt.Errorf("update timetable timing set: %w",err)}
	if sameRecordEdit != nil {
		if err := r.finishSameRecordTimetableEditInTx(ctx, tx, actorID, schoolID, yearID, versionID, sameRecordEdit); err != nil { return nil, err }
	}
	if err:=tx.Commit(ctx);err!=nil{return nil,fmt.Errorf("commit timetable timing set update: %w",err)}
	return item,nil
}

type TimetableVersionWeekdayUpdate struct {
	ISOWeekday int `json:"iso_weekday"`
	DayState string `json:"day_state"`
	TimingSetID *int64 `json:"timing_set_id"`
}

// SetTimetableVersionWeekdays applies a complete seven-day calendar atomically.
// Every row is validated before opening the transaction; the existing secured
// SQL function remains the authority for draft ownership, scope and timing-set checks.
func (r *AcademicRepository) SetTimetableVersionWeekdays(ctx context.Context, actorID, schoolID, yearID, versionID int64, updates []TimetableVersionWeekdayUpdate) ([]TimetableVersionWeekday, error) {
	if r == nil || r.db == nil || actorID <= 0 || schoolID <= 0 || yearID <= 0 || versionID <= 0 || len(updates) != 7 {
		return nil, ErrInvalidTimetableInput
	}
	seen := [8]bool{}
	for _, update := range updates {
		if update.ISOWeekday < 1 || update.ISOWeekday > 7 || seen[update.ISOWeekday] {
			return nil, ErrInvalidTimetableInput
		}
		seen[update.ISOWeekday] = true
		switch update.DayState {
		case "working":
			if update.TimingSetID == nil || *update.TimingSetID <= 0 { return nil, ErrInvalidTimetableInput }
		case "non_working":
			if update.TimingSetID != nil { return nil, ErrInvalidTimetableInput }
		default:
			return nil, ErrInvalidTimetableInput
		}
	}
	if err := timetableAuthorize(ctx, r.db, actorID, schoolID, "timetable.manage"); err != nil { return nil, err }
	tx, err := r.db.Begin(ctx)
	if err != nil { return nil, fmt.Errorf("begin timetable weekday calendar update: %w", err) }
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockAcademicScheduleWrite(ctx, tx, schoolID); err != nil { return nil, err }
	if err := rejectTimetableWorkspaceChild(ctx, tx, schoolID, yearID, versionID); err != nil { return nil, err }
	sameRecordEdit, err := r.beginPublishedTimetableEditIfNeededInTx(ctx, tx, actorID, schoolID, yearID, versionID)
	if err != nil { return nil, err }
	items := make([]TimetableVersionWeekday, 0, 7)
	for _, update := range updates {
		item, err := scanTimetableVersionWeekday(tx.QueryRow(ctx,
			`SELECT `+timetableWeekdayColumns+` FROM public.set_timetable_version_weekday($1,$2,$3,$4,$5,$6,$7)`,
			actorID, schoolID, yearID, versionID, update.ISOWeekday, update.DayState, update.TimingSetID))
		if err != nil { return nil, fmt.Errorf("set timetable version weekday %d: %w", update.ISOWeekday, err) }
		items = append(items, *item)
	}
	if sameRecordEdit != nil {
		if err := r.finishSameRecordTimetableEditInTx(ctx, tx, actorID, schoolID, yearID, versionID, sameRecordEdit); err != nil { return nil, err }
	}
	if err := tx.Commit(ctx); err != nil { return nil, fmt.Errorf("commit timetable weekday calendar update: %w", err) }
	return items, nil
}

func (r *AcademicRepository) SetTimetableVersionWeekday(ctx context.Context,actorID,schoolID,yearID,versionID int64,isoWeekday int,dayState string,timingSetID *int64)(*TimetableVersionWeekday,error){
	if r==nil||r.db==nil||actorID<=0||schoolID<=0||yearID<=0||versionID<=0||isoWeekday<1||isoWeekday>7{return nil,ErrInvalidTimetableInput}
	switch dayState{case "out_of_scope","needs_review","working","non_working":default:return nil,ErrInvalidTimetableInput}
	if dayState=="working"{if timingSetID==nil||*timingSetID<=0{return nil,ErrInvalidTimetableInput}}else if timingSetID!=nil{return nil,ErrInvalidTimetableInput}
	if err:=timetableAuthorize(ctx,r.db,actorID,schoolID,"timetable.manage");err!=nil{return nil,err}
	tx,err:=r.db.Begin(ctx);if err!=nil{return nil,fmt.Errorf("begin timetable weekday update: %w",err)}
	defer func(){_ = tx.Rollback(ctx)}()
	if err:=lockAcademicScheduleWrite(ctx,tx,schoolID);err!=nil{return nil,err}
	if err:=rejectTimetableWorkspaceChild(ctx,tx,schoolID,yearID,versionID);err!=nil{return nil,err}
	item,err:=scanTimetableVersionWeekday(tx.QueryRow(ctx,`SELECT `+timetableWeekdayColumns+` FROM public.set_timetable_version_weekday($1,$2,$3,$4,$5,$6,$7)`,actorID,schoolID,yearID,versionID,isoWeekday,dayState,timingSetID))
	if err!=nil{return nil,fmt.Errorf("set timetable version weekday: %w",err)}
	if err:=tx.Commit(ctx);err!=nil{return nil,fmt.Errorf("commit timetable weekday update: %w",err)}
	return item,nil
}

func (r *AcademicRepository) GetTimetableVersionReadiness(ctx context.Context,actorID,schoolID,yearID,versionID int64)(*TimetableVersionReadiness,error){
 if r==nil||r.db==nil||actorID<=0||schoolID<=0||yearID<=0||versionID<=0{return nil,ErrInvalidTimetableInput}
 if err:=timetableAuthorize(ctx,r.db,actorID,schoolID,"timetable.read");err!=nil{return nil,err}
 var exists bool
 if err:=r.db.QueryRow(ctx,"SELECT EXISTS(SELECT 1 FROM public.timetable_versions v WHERE v.id=$1 AND v.school_id=$2 AND v.academic_year_id=$3 AND NOT public.is_timetable_published_edit_workspace_child(v.school_id,v.academic_year_id,v.id))",versionID,schoolID,yearID).Scan(&exists);err!=nil{return nil,fmt.Errorf("verify timetable version readiness scope: %w",err)}
 if !exists{return nil,ErrTimetableNotFound}
 item:=&TimetableVersionReadiness{Blockers:make([]string,0)}
 err:=r.db.QueryRow(ctx,"SELECT is_ready,weekday_count,unresolved_weekday_count,scope_mismatch_count,working_weekday_count,invalid_timing_set_count,missing_period_count,blockers FROM public.get_timetable_version_readiness($1,$2,$3)",schoolID,yearID,versionID).Scan(&item.IsReady,&item.WeekdayCount,&item.UnresolvedWeekdayCount,&item.ScopeMismatchCount,&item.WorkingWeekdayCount,&item.InvalidTimingSetCount,&item.MissingPeriodCount,&item.Blockers)
 if err!=nil{return nil,fmt.Errorf("evaluate timetable version readiness: %w",err)}
 return item,nil
}

 
// timetablePublicationQueryer is implemented by both pgx transactions and
// pools. Keeping the ledger loader on this narrow interface lets assignment
// preview and confirmation resolve publications inside their existing locked
// transaction instead of taking a second, inconsistent database snapshot.
type timetablePublicationQueryer interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

// loadTimetablePublicationLifecycleSnapshot reads publications, immutable date
// windows, and the complete V169 event stream through the V171 owner-controlled
// function. Runtime never queries the protected snapshot/event tables directly.
func loadTimetablePublicationLifecycleSnapshot(
	ctx context.Context,
	queryer timetablePublicationQueryer,
	schoolID int64,
) ([]TimetablePublication, []TimetablePublicationLifecycleEvent, error) {
	if queryer == nil || schoolID <= 0 {
		return nil, nil, ErrInvalidTimetableInput
	}
	rows, err := queryer.Query(ctx, `
		SELECT event_id,event_school_id,event_type,publication_id,predecessor_event_id,
		       to_char(event_effective_school_date,'YYYY-MM-DD'),
		       publication_school_id,academic_year_id,scope_type,section_id,day_scope_type,
		       weekday_mask,priority,timetable_version_id,
		       to_char(publication_effective_from,'YYYY-MM-DD'),
		       to_char(configured_start_date,'YYYY-MM-DD'),
		       to_char(configured_end_date,'YYYY-MM-DD'),
		       supersedes_publication_id,predecessor_publication_id
		FROM public.read_timetable_publication_lifecycle_snapshot($1)
		ORDER BY event_id
	`, schoolID)
	if err != nil {
		return nil, nil, fmt.Errorf("read timetable publication lifecycle snapshot: %w", err)
	}
	defer rows.Close()

	publications := make([]TimetablePublication, 0)
	events := make([]TimetablePublicationLifecycleEvent, 0)
	publicationIndexes := make(map[int64]int)
	for rows.Next() {
		var event TimetablePublicationLifecycleEvent
		var publication TimetablePublication
		var configuredStartDate string
		if err := rows.Scan(
			&event.ID,&event.SchoolID,&event.EventType,&event.PublicationID,&event.PredecessorEventID,
			&event.EffectiveSchoolDate,
			&publication.SchoolID,&publication.AcademicYearID,&publication.ScopeType,&publication.SectionID,
			&publication.DayScopeType,&publication.WeekdayMask,&publication.Priority,
			&publication.TimetableVersionID,&publication.EffectiveFrom,&configuredStartDate,&publication.EndDate,
			&publication.SupersedesPublicationID,&publication.GlobalPredecessorPublicationID,
		); err != nil {
			return nil, nil, fmt.Errorf("scan timetable publication lifecycle snapshot: %w", err)
		}
		publication.ID = event.PublicationID
		if _, startErr := parseTimetablePublicationDate(configuredStartDate); startErr != nil ||
			publication.EffectiveFrom < configuredStartDate || publication.EffectiveFrom > publication.EndDate {
			return nil, nil, fmt.Errorf("publication %d has an invalid immutable configured date window", publication.ID)
		}
		if publication.SchoolID != schoolID || event.SchoolID != schoolID {
			return nil, nil, fmt.Errorf("timetable publication lifecycle snapshot crossed school boundary")
		}
		if index, exists := publicationIndexes[publication.ID]; exists {
			existing := publications[index]
			if existing.AcademicYearID != publication.AcademicYearID ||
				existing.TimetableVersionID != publication.TimetableVersionID ||
				existing.EffectiveFrom != publication.EffectiveFrom ||
				existing.EndDate != publication.EndDate {
				return nil, nil, fmt.Errorf("publication %d has inconsistent lifecycle snapshot rows", publication.ID)
			}
		} else {
			publicationIndexes[publication.ID] = len(publications)
			publications = append(publications, publication)
		}
		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("iterate timetable publication lifecycle snapshot: %w", err)
	}
	return publications, events, nil
}

// loadTimetablePublicationSnapshot reads the academic-year bounds and section,
// then loads the immutable lifecycle snapshot through the V171 reader. The caller
// owns the transaction/authorization boundary.
func loadTimetablePublicationSnapshot(
	ctx context.Context,
	queryer timetablePublicationQueryer,
	schoolID, academicYearID, sectionID int64,
) (string, string, []TimetablePublication, []TimetablePublicationLifecycleEvent, error) {
	if queryer == nil || schoolID <= 0 || academicYearID <= 0 || sectionID <= 0 {
		return "", "", nil, nil, ErrInvalidTimetableInput
	}

	var academicYearStart, academicYearEndExclusive string
	if err := queryer.QueryRow(ctx, `
		SELECT to_char(starts_on, 'YYYY-MM-DD'),
		       to_char(ends_on + 1, 'YYYY-MM-DD')
		FROM public.academic_years
		WHERE id = $1 AND school_id = $2
	`, academicYearID, schoolID).Scan(&academicYearStart, &academicYearEndExclusive); err != nil {
		return "", "", nil, nil, timetableWriteError(err)
	}

	var sectionExists bool
	if err := queryer.QueryRow(ctx, `
		SELECT public.resolve_timetable_section_scope($2,$3,$1)>0
	`, sectionID, schoolID, academicYearID).Scan(&sectionExists); err != nil {
		return "", "", nil, nil, fmt.Errorf("verify timetable resolver section scope: %w", err)
	}
	if !sectionExists {
		return "", "", nil, nil, ErrTimetableNotFound
	}

	publications, events, err := loadTimetablePublicationLifecycleSnapshot(ctx, queryer, schoolID)
	if err != nil {
		return "", "", nil, nil, err
	}
	return academicYearStart, academicYearEndExclusive, publications, events, nil
}

// ResolvePublishedTimetableForDate loads and resolves the lifecycle episode
// stream for one school/year and school-local calendar date.
func (r *AcademicRepository) ResolvePublishedTimetableForDate(
	ctx context.Context,
	actorID, schoolID, academicYearID, sectionID int64,
	schoolLocalDate string,
) (*TimetablePublication, error) {
	if r == nil || r.db == nil || actorID <= 0 || schoolID <= 0 || academicYearID <= 0 || sectionID <= 0 {
		return nil, ErrInvalidTimetableInput
	}
	if err := timetableAuthorize(ctx, r.db, actorID, schoolID, "timetable.read"); err != nil {
		return nil, err
	}
	yearStart, yearEndExclusive, publications, events, err := loadTimetablePublicationSnapshot(
		ctx, r.db, schoolID, academicYearID, sectionID,
	)
	if err != nil {
		return nil, err
	}
	return ResolveTimetablePublicationForDateFromLifecycle(
		publications, events, schoolID, academicYearID, sectionID,
		schoolLocalDate, yearStart, yearEndExclusive,
	)
}

// ListPublishedTimetableEntriesForDate returns the operational entries for one
// section and school-local date, using the same lifecycle resolver as operational week reads. A repeatable-read,
// read-only transaction keeps the selected publication and its immutable content
// snapshot in one database snapshot while a concurrent publication may append a successor.
func (r *AcademicRepository) ListPublishedTimetableEntriesForDate(
	ctx context.Context,
	actorID, schoolID, academicYearID, sectionID int64,
	schoolLocalDate string,
) ([]TimetableEntry, error) {
	items := make([]TimetableEntry, 0)
	if r == nil || r.db == nil || actorID <= 0 || schoolID <= 0 ||
		academicYearID <= 0 || sectionID <= 0 {
		return items, ErrInvalidTimetableInput
	}
	parsedDate, err := time.Parse("2006-01-02", schoolLocalDate)
	if err != nil || parsedDate.Year() < 1 || parsedDate.Format("2006-01-02") != schoolLocalDate {
		return items, ErrInvalidTimetableInput
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin resolved timetable read: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, "SET TRANSACTION ISOLATION LEVEL REPEATABLE READ READ ONLY"); err != nil {
		return nil, fmt.Errorf("set resolved timetable snapshot isolation: %w", err)
	}
	if err := timetableAuthorize(ctx, tx, actorID, schoolID, "timetable.read"); err != nil {
		return nil, err
	}
	teacherOnly, err := isTeacherWithoutSchoolAdmin(ctx, tx, actorID, schoolID)
	if err != nil {
		return nil, fmt.Errorf("check resolved timetable teacher boundary: %w", err)
	}
	if teacherOnly {
		eligible, eligibilityErr := isActiveTeachingStaff(ctx, tx, actorID, schoolID)
		if eligibilityErr != nil {
			return nil, eligibilityErr
		}
		if !eligible {
			return nil, ErrTimetableAccessDenied
		}
	}

	yearStart, yearEndExclusive, publications, events, err := loadTimetablePublicationSnapshot(
		ctx, tx, schoolID, academicYearID, sectionID,
	)
	if err != nil {
		return nil, err
	}
	publication, err := ResolveTimetablePublicationForDateFromLifecycle(
		publications, events, schoolID, academicYearID, sectionID, schoolLocalDate,
		yearStart, yearEndExclusive,
	)
	if err != nil {
		return nil, err
	}
	if publication == nil {
		if err := tx.Commit(ctx); err != nil {
			return nil, fmt.Errorf("commit empty resolved timetable read: %w", err)
		}
		return items, nil
	}

	isoWeekday := int(parsedDate.Weekday())
	if isoWeekday == 0 { isoWeekday = 7 }
	content, err := loadTimetablePublicationContentSnapshot(ctx, tx, schoolID, publication.ID)
	if err != nil { return nil, fmt.Errorf("load selected publication content snapshot: %w", err) }
	projection, err := decodeTimetablePublicationContentProjection(*content)
	if err != nil { return nil, fmt.Errorf("decode selected publication content snapshot: %w", err) }
	week, err := buildRecurringOperationalTimetableWeek(ctx, tx, *content, projection, sectionID)
	if err != nil { return nil, fmt.Errorf("map selected publication content snapshot: %w", err) }
	for _, entry := range week.Entries {
		if entry.DayOfWeek != isoWeekday { continue }
		if teacherOnly && entry.TeacherPrincipalID != actorID { continue }
		items = append(items, entry.TimetableEntry)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit resolved timetable read: %w", err)
	}
	return items, nil
}


// CreateTimetableRevisionFromInactive atomically clones an inactive publication into a new draft.
func (r *AcademicRepository) CreateTimetableRevisionFromInactive(ctx context.Context, actorID, schoolID, sourceVersionID int64) (*TimetableVersion, error) {
	if r == nil || r.db == nil || actorID <= 0 || schoolID <= 0 || sourceVersionID <= 0 {
		return nil, ErrInvalidTimetableInput
	}
	if err := timetableAuthorize(ctx, r.db, actorID, schoolID, "timetable.manage"); err != nil {
		return nil, err
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin inactive timetable revision: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockAcademicScheduleWrite(ctx, tx, schoolID); err != nil {
		return nil, err
	}
	item, err := scanTimetableVersionRaw(tx.QueryRow(ctx,
		`SELECT `+timetableVersionColumns+` FROM public.create_timetable_revision_from_inactive($1,$2,$3)`,
		actorID, schoolID, sourceVersionID))
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && (pgErr.Code == "55000" || pgErr.Code == "23P01" || pgErr.Code == "23503" || pgErr.Code == "23505" || pgErr.Code == "23514") {
			return nil, fmt.Errorf("%w: %s", ErrTimetableRevisionBlocked, pgErr.Message)
		}
		return nil, fmt.Errorf("create inactive timetable revision: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit inactive timetable revision: %w", err)
	}
	return item, nil
}

// DeleteTimetableVersion withdraws Published timetables when needed, then hides the same record with an audited tombstone while retaining all timetable and operational history.
func (r *AcademicRepository) DeleteTimetableVersion(ctx context.Context, actorID, schoolID, versionID int64) error {
	// A schedule worker may append a publication while this delete waits for
	// the school write mutex. Retry serialization/lifecycle conflicts in a fresh
	// transaction so each attempt reads the current publication-chain head.
	for attempt := 0; attempt < 3; attempt++ {
		err := r.deleteTimetableVersionOnce(ctx, actorID, schoolID, versionID)
		// The worker and deletion both serialize on the school mutex. If a
		// transaction began before the worker's publication commit, PostgreSQL
		// can surface the stale lifecycle head as either publication- or
		// general-transaction conflict. Retry only in a fresh transaction.
		if (errors.Is(err, ErrTimetablePublicationConflict) || errors.Is(err, ErrTimetableConflict)) && attempt < 2 {
			continue
		}
		return err
	}
	return ErrTimetablePublicationConflict
}

func (r *AcademicRepository) deleteTimetableVersionOnce(ctx context.Context,actorID,schoolID,versionID int64)error{
 if r==nil||r.db==nil||actorID<=0||schoolID<=0||versionID<=0{return ErrInvalidTimetableInput}
 if r.publicationDB==nil||r.publicationKeyID==""||len(r.publicationSigningKey)!=timetablePublicationAssertionKeyMinBytes{
  return ErrTimetablePublisherUnavailable
 }
 tx,err:=r.publicationDB.Begin(ctx);if err!=nil{return fmt.Errorf("begin timetable tombstone transaction: %w",err)}
 defer func(){_=tx.Rollback(ctx)}()
 if err:=timetableAuthorize(ctx,tx,actorID,schoolID,"timetable.manage");err!=nil{return err}
 timezone,_,calendarErr:=attendanceCalendarSnapshot(ctx,time.Now().UTC());if calendarErr!=nil{return calendarErr}
 if err:=lockSchoolScheduleWriteAndVerifyTimezone(ctx,tx,schoolID,timezone);err!=nil{return err}
 var status string
 if err:=tx.QueryRow(ctx,`
  SELECT status FROM public.lock_timetable_version_for_lifecycle($1,$2)
 `,schoolID,versionID).Scan(&status);err!=nil{return timetableWriteError(err)}
 var yearID int64
 if err:=tx.QueryRow(ctx,`SELECT academic_year_id FROM public.timetable_versions WHERE id=$1 AND school_id=$2`,versionID,schoolID).Scan(&yearID);err!=nil{return timetableWriteError(err)}
 if err:=rejectTimetableWorkspaceChild(ctx,tx,schoolID,yearID,versionID);err!=nil{return err}
 if err:=rejectTimetableWorkspaceSource(ctx,tx,schoolID,yearID,versionID);err!=nil{return err}
 if status=="published"{
  if _,err:=r.withdrawTimetablePublicationInTx(ctx,tx,actorID,schoolID,versionID,
   "Timetable deleted by an authorized school administrator");err!=nil{return err}
 }else if status!="draft"{
  return ErrTimetablePublicationConflict
 }
 var deleted bool
 if err:=tx.QueryRow(ctx,`
  SELECT public.delete_school_timetable_version_with_audit($1,$2,$3)
 `,actorID,schoolID,versionID).Scan(&deleted);err!=nil{
  var pgErr *pgconn.PgError
  if errors.As(err,&pgErr){
   switch pgErr.Code{
   case "40001","55000","23P01":
    return fmt.Errorf("%w: %s", ErrTimetablePublicationConflict, pgErr.Message)
   }
  }
  return fmt.Errorf("tombstone timetable version: %w",timetableWriteError(err))
 }
 if !deleted{return ErrTimetableNotFound}
 if err:=tx.Commit(ctx);err!=nil{return fmt.Errorf("commit timetable tombstone: %w",err)}
 return nil
}


type TimetablePublishedEditWorkspace struct {
	ID string `json:"id"`
	SchoolID int64 `json:"school_id"`
	AcademicYearID int64 `json:"academic_year_id"`
	SourceVersionID int64 `json:"source_version_id"`
	SourcePublicationID int64 `json:"source_publication_id"`
	SourceLifecycleHeadEventID int64 `json:"source_lifecycle_head_event_id"`
	ContentRevision int64 `json:"content_revision"`
	State string `json:"state"`
	ExpiresAt time.Time `json:"expires_at"`
}

// OpenTimetablePublishedEditWorkspace creates or resumes an actor-bound private child.
// The child version ID is deliberately scanned only into a local variable and is
// never included in the returned API model.
func (r *AcademicRepository) OpenTimetablePublishedEditWorkspace(ctx context.Context, actorID, schoolID, yearID, sourceVersionID int64) (*TimetablePublishedEditWorkspace, error) {
	if r == nil || r.db == nil || actorID <= 0 || schoolID <= 0 || yearID <= 0 || sourceVersionID <= 0 {
		return nil, ErrInvalidTimetableInput
	}
	if err := timetableAuthorize(ctx, r.db, actorID, schoolID, "timetable.manage"); err != nil {
		return nil, err
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin Published edit workspace: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockAcademicScheduleWrite(ctx, tx, schoolID); err != nil {
		return nil, err
	}
	item := &TimetablePublishedEditWorkspace{SchoolID: schoolID, AcademicYearID: yearID, SourceVersionID: sourceVersionID, State: "editing"}
	var childVersionID int64
	err = tx.QueryRow(ctx, `
		SELECT workspace_id::text,child_version_id,source_publication_id,
		       source_lifecycle_head_event_id,content_revision,expires_at
		  FROM public.open_timetable_published_edit_workspace($1,$2,$3,$4)
	`, actorID, schoolID, yearID, sourceVersionID).Scan(
		&item.ID, &childVersionID, &item.SourcePublicationID,
		&item.SourceLifecycleHeadEventID, &item.ContentRevision, &item.ExpiresAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "42501":
				return nil, ErrTimetableAccessDenied
			case "40001", "55000", "23505", "23503", "23514":
				return nil, fmt.Errorf("%w: %s", ErrTimetableRevisionBlocked, pgErr.Message)
			}
		}
		return nil, fmt.Errorf("open Published edit workspace: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit Published edit workspace: %w", err)
	}
	return item, nil
}


type TimetablePublishedEditWorkspaceSnapshot struct {
	Payload json.RawMessage
}

// ReadTimetablePublishedEditWorkspace resolves the opaque UUID and actor in a
// SECURITY DEFINER reader. The child version ID is never returned in the payload.
func (r *AcademicRepository) ReadTimetablePublishedEditWorkspace(ctx context.Context, actorID, schoolID int64, workspaceID string) (*TimetablePublishedEditWorkspaceSnapshot, error) {
	if r == nil || r.db == nil || actorID <= 0 || schoolID <= 0 || strings.TrimSpace(workspaceID) == "" {
		return nil, ErrInvalidTimetableInput
	}
	if err := timetableAuthorize(ctx, r.db, actorID, schoolID, "timetable.manage"); err != nil {
		return nil, err
	}
	var payload json.RawMessage
	err := r.db.QueryRow(ctx, `
		SELECT snapshot
		  FROM public.read_timetable_published_edit_workspace($1,$2,$3::uuid)
	`, actorID, schoolID, strings.TrimSpace(workspaceID)).Scan(&payload)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) { return nil, ErrTimetableNotFound }
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "22P02" { return nil, ErrInvalidTimetableInput }
		return nil, fmt.Errorf("read Published edit workspace: %w", err)
	}
	if len(payload) == 0 { return nil, ErrTimetableNotFound }
	return &TimetablePublishedEditWorkspaceSnapshot{Payload: payload}, nil
}


type TimetablePublishedEditWorkspaceCloseResult struct {
	State string `json:"state"`
	ClosedAt time.Time `json:"closed_at"`
}

// MutateTimetablePublishedEditWorkspacePeriod edits a period through the opaque workspace ID.
func (r *AcademicRepository) MutateTimetablePublishedEditWorkspacePeriod(
	ctx context.Context, actorID, schoolID int64, workspaceID string, expectedRevision int64,
	operation string, periodID, timingSetID int64, number int, name, startsAt, endsAt string, isBreak bool,
) (json.RawMessage, int64, error) {
	if r == nil || r.db == nil || actorID <= 0 || schoolID <= 0 ||
		strings.TrimSpace(workspaceID) == "" || expectedRevision <= 0 {
		return nil, 0, ErrInvalidTimetableInput
	}
	if operation != "create" && operation != "update" && operation != "delete" {
		return nil, 0, ErrInvalidTimetableInput
	}
	if err := timetableAuthorize(ctx, r.db, actorID, schoolID, "timetable.manage"); err != nil {
		return nil, 0, err
	}
	tx, err := r.db.Begin(ctx)
	if err != nil { return nil, 0, fmt.Errorf("begin workspace period mutation: %w", err) }
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockAcademicScheduleWrite(ctx, tx, schoolID); err != nil { return nil, 0, err }

	var period json.RawMessage
	var revision int64
	err = tx.QueryRow(ctx, `
		SELECT period,content_revision
		  FROM public.mutate_timetable_published_edit_workspace_period(
		    $1,$2,$3::uuid,$4,$5,$6,$7,$8,$9,$10,$11,$12
		  )
	`, actorID, schoolID, strings.TrimSpace(workspaceID), expectedRevision,
		operation, workspaceNullablePositiveID(periodID), workspaceNullablePositiveID(timingSetID),
		workspaceNullablePositiveInt(number), workspaceNullableNonEmptyString(name), workspaceNullableNonEmptyString(startsAt),
		workspaceNullableNonEmptyString(endsAt), isBreak).Scan(&period, &revision)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "22P02", "23514": return nil, 0, ErrInvalidTimetableInput
			case "42501": return nil, 0, ErrTimetableAccessDenied
			case "P0002": return nil, 0, ErrTimetableNotFound
			case "40001": return nil, 0, ErrTimetableConflict
			case "55000": return nil, 0, fmt.Errorf("%w: %s", ErrTimetableRevisionBlocked, pgErr.Message)
			case "23503": return nil, 0, ErrTimetablePeriodInUse
			}
		}
		return nil, 0, fmt.Errorf("mutate Published edit workspace period: %w", timetableWriteError(err))
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, 0, fmt.Errorf("commit workspace period mutation: %w", err)
	}
	return period, revision, nil
}


type TimetablePublishedEditWorkspaceConfigurationInput struct {
	Operation string
	TimingSetID int64
	Name string
	SortOrder int
	ISOWeekday int
	DayState string
	WeekdayTimingSetID *int64
}

// MutateTimetablePublishedEditWorkspaceConfiguration changes timing sets or
// one weekday only inside the actor-owned opaque workspace and revision.
func (r *AcademicRepository) MutateTimetablePublishedEditWorkspaceConfiguration(
	ctx context.Context, actorID, schoolID int64, workspaceID string, expectedRevision int64,
	input TimetablePublishedEditWorkspaceConfigurationInput,
) (json.RawMessage, int64, error) {
	if r == nil || r.db == nil || actorID <= 0 || schoolID <= 0 ||
		strings.TrimSpace(workspaceID) == "" || expectedRevision <= 0 {
		return nil, 0, ErrInvalidTimetableInput
	}
	switch input.Operation {
	case "timing_set_create":
		if strings.TrimSpace(input.Name) == "" || len(strings.TrimSpace(input.Name)) > 80 || input.SortOrder <= 0 {
			return nil, 0, ErrInvalidTimetableInput
		}
	case "timing_set_update":
		if input.TimingSetID <= 0 || strings.TrimSpace(input.Name) == "" ||
			len(strings.TrimSpace(input.Name)) > 80 || input.SortOrder <= 0 {
			return nil, 0, ErrInvalidTimetableInput
		}
	case "timing_set_delete":
		if input.TimingSetID <= 0 { return nil, 0, ErrInvalidTimetableInput }
	case "weekday_set":
		if input.ISOWeekday < 1 || input.ISOWeekday > 7 { return nil, 0, ErrInvalidTimetableInput }
		switch input.DayState {
		case "working":
			if input.WeekdayTimingSetID == nil || *input.WeekdayTimingSetID <= 0 {
				return nil, 0, ErrInvalidTimetableInput
			}
		case "non_working":
			if input.WeekdayTimingSetID != nil { return nil, 0, ErrInvalidTimetableInput }
		default:
			return nil, 0, ErrInvalidTimetableInput
		}
	default:
		return nil, 0, ErrInvalidTimetableInput
	}
	if err := timetableAuthorize(ctx, r.db, actorID, schoolID, "timetable.manage"); err != nil {
		return nil, 0, err
	}
	tx, err := r.db.Begin(ctx)
	if err != nil { return nil, 0, fmt.Errorf("begin workspace configuration mutation: %w", err) }
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockAcademicScheduleWrite(ctx, tx, schoolID); err != nil { return nil, 0, err }

	var item json.RawMessage
	var revision int64
	var weekday any
	if input.ISOWeekday > 0 { weekday = int16(input.ISOWeekday) }
	err = tx.QueryRow(ctx, `
		SELECT item,content_revision
		  FROM public.mutate_timetable_published_edit_workspace_configuration(
		    $1,$2,$3::uuid,$4,$5,$6,$7,$8,$9,$10,$11
		  )
	`, actorID, schoolID, strings.TrimSpace(workspaceID), expectedRevision,
		input.Operation, workspaceNullablePositiveID(input.TimingSetID),
		workspaceNullableNonEmptyString(input.Name), workspaceNullablePositiveInt(input.SortOrder),
		weekday, workspaceNullableNonEmptyString(input.DayState), input.WeekdayTimingSetID,
	).Scan(&item, &revision)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "22P02", "23514": return nil, 0, ErrInvalidTimetableInput
			case "42501": return nil, 0, ErrTimetableAccessDenied
			case "P0002": return nil, 0, ErrTimetableNotFound
			case "40001": return nil, 0, ErrTimetableConflict
			case "55000": return nil, 0, fmt.Errorf("%w: %s", ErrTimetableRevisionBlocked, pgErr.Message)
			case "23503": return nil, 0, ErrTimetablePeriodInUse
			}
		}
		return nil, 0, fmt.Errorf("mutate Published edit workspace configuration: %w", timetableWriteError(err))
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, 0, fmt.Errorf("commit workspace configuration mutation: %w", err)
	}
	return item, revision, nil
}


func workspaceNullablePositiveID(value int64) any {
	if value <= 0 { return nil }
	return value
}

func workspaceNullablePositiveInt(value int) any {
	if value <= 0 { return nil }
	return value
}

func workspaceNullableNonEmptyString(value string) any {
	value = strings.TrimSpace(value)
	if value == "" { return nil }
	return value
}

// DiscardTimetablePublishedEditWorkspace closes only the actor-owned workspace.
// The SQL routine serializes with publication and removes child-owned draft
// content while preserving the Published source and opaque workspace tombstone.
func (r *AcademicRepository) DiscardTimetablePublishedEditWorkspace(ctx context.Context, actorID, schoolID int64, workspaceID string) (*TimetablePublishedEditWorkspaceCloseResult, error) {
	if r == nil || r.db == nil || actorID <= 0 || schoolID <= 0 || strings.TrimSpace(workspaceID) == "" {
		return nil, ErrInvalidTimetableInput
	}
	if err := timetableAuthorize(ctx, r.db, actorID, schoolID, "timetable.manage"); err != nil {
		return nil, err
	}
	tx, err := r.db.Begin(ctx)
	if err != nil { return nil, fmt.Errorf("begin Published edit workspace discard: %w", err) }
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockAcademicScheduleWrite(ctx, tx, schoolID); err != nil { return nil, err }
	result := &TimetablePublishedEditWorkspaceCloseResult{}
	err = tx.QueryRow(ctx, `
		SELECT workspace_state,closed_at
		  FROM public.discard_timetable_published_edit_workspace($1,$2,$3::uuid)
	`, actorID, schoolID, strings.TrimSpace(workspaceID)).Scan(&result.State, &result.ClosedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) { return nil, ErrTimetableNotFound }
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "22P02": return nil, ErrInvalidTimetableInput
			case "42501": return nil, ErrTimetableAccessDenied
			case "P0002": return nil, ErrTimetableNotFound
			case "55000": return nil, fmt.Errorf("%w: %s", ErrTimetableRevisionBlocked, pgErr.Message)
			}
		}
		return nil, fmt.Errorf("discard Published edit workspace: %w", err)
	}
	if err := tx.Commit(ctx); err != nil { return nil, fmt.Errorf("commit Published edit workspace discard: %w", err) }
	return result, nil
}

type TimetablePublishedEditWorkspaceMetadata struct {
	Name string
	StartDate string
	EndDate string
}

// MutateTimetablePublishedEditWorkspaceMetadata changes only the staged child.
func (r *AcademicRepository) MutateTimetablePublishedEditWorkspaceMetadata(
	ctx context.Context, actorID, schoolID int64, workspaceID string, expectedRevision int64,
	input TimetablePublishedEditWorkspaceMetadata,
) (json.RawMessage, int64, error) {
	if r == nil || r.db == nil || actorID <= 0 || schoolID <= 0 ||
		strings.TrimSpace(workspaceID) == "" || expectedRevision <= 0 ||
		strings.TrimSpace(input.Name) == "" || len(strings.TrimSpace(input.Name)) > 120 {
		return nil, 0, ErrInvalidTimetableInput
	}
	startDate, err := time.Parse("2006-01-02", strings.TrimSpace(input.StartDate))
	if err != nil { return nil, 0, ErrInvalidTimetableInput }
	endDate, err := time.Parse("2006-01-02", strings.TrimSpace(input.EndDate))
	if err != nil || endDate.Before(startDate) { return nil, 0, ErrInvalidTimetableInput }
	if err := timetableAuthorize(ctx, r.db, actorID, schoolID, "timetable.manage"); err != nil { return nil, 0, err }
	tx, err := r.db.Begin(ctx)
	if err != nil { return nil, 0, fmt.Errorf("begin workspace metadata mutation: %w", err) }
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockAcademicScheduleWrite(ctx, tx, schoolID); err != nil { return nil, 0, err }
	var item json.RawMessage
	var revision int64
	err = tx.QueryRow(ctx, `
		SELECT item,content_revision
		  FROM public.mutate_timetable_published_edit_workspace_metadata(
		    $1,$2,$3::uuid,$4,$5,$6::date,$7::date
		  )
	`, actorID, schoolID, strings.TrimSpace(workspaceID), expectedRevision,
		strings.TrimSpace(input.Name), startDate.Format("2006-01-02"), endDate.Format("2006-01-02"),
	).Scan(&item, &revision)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "22P02", "23514": return nil, 0, ErrInvalidTimetableInput
			case "42501": return nil, 0, ErrTimetableAccessDenied
			case "P0002": return nil, 0, ErrTimetableNotFound
			case "40001": return nil, 0, ErrTimetableConflict
			case "55000": return nil, 0, fmt.Errorf("%w: %s", ErrTimetableRevisionBlocked, pgErr.Message)
			}
		}
		return nil, 0, fmt.Errorf("mutate Published edit workspace metadata: %w", timetableWriteError(err))
	}
	if err := tx.Commit(ctx); err != nil { return nil, 0, fmt.Errorf("commit workspace metadata mutation: %w", err) }
	return item, revision, nil
}

type TimetablePublishedEditWorkspaceAllocationInput struct {
	Operation string
	EntryID int64
	SectionID int64
	SubjectID int64
	TeacherPrincipalID int64
	TeacherSubjectAssignmentID int64
	PeriodID int64
	DayOfWeek int
	Room *string
}

// MutateTimetablePublishedEditWorkspaceAllocation changes only the staged child allocation.
func (r *AcademicRepository) MutateTimetablePublishedEditWorkspaceAllocation(
	ctx context.Context, actorID, schoolID int64, workspaceID string, expectedRevision int64,
	input TimetablePublishedEditWorkspaceAllocationInput,
) (json.RawMessage, int64, error) {
	if r == nil || r.db == nil || actorID <= 0 || schoolID <= 0 ||
		strings.TrimSpace(workspaceID) == "" || expectedRevision <= 0 {
		return nil, 0, ErrInvalidTimetableInput
	}
	if input.Operation != "create" && input.Operation != "update" && input.Operation != "delete" {
		return nil, 0, ErrInvalidTimetableInput
	}
	if input.Operation == "create" || input.Operation == "update" {
		if input.SectionID <= 0 || input.SubjectID <= 0 || input.TeacherPrincipalID <= 0 ||
			input.TeacherSubjectAssignmentID <= 0 || input.PeriodID <= 0 || input.DayOfWeek < 1 || input.DayOfWeek > 7 {
			return nil, 0, ErrInvalidTimetableInput
		}
		if input.Room != nil && (strings.TrimSpace(*input.Room) == "" || len(strings.TrimSpace(*input.Room)) > 80) {
			return nil, 0, ErrInvalidTimetableInput
		}
	}
	if (input.Operation == "update" || input.Operation == "delete") && input.EntryID <= 0 {
		return nil, 0, ErrInvalidTimetableInput
	}
	if err := timetableAuthorize(ctx, r.db, actorID, schoolID, "timetable.manage"); err != nil { return nil, 0, err }
	tx, err := r.db.Begin(ctx)
	if err != nil { return nil, 0, fmt.Errorf("begin workspace allocation mutation: %w", err) }
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockAcademicScheduleWrite(ctx, tx, schoolID); err != nil { return nil, 0, err }
	var allocation json.RawMessage
	var revision int64
	err = tx.QueryRow(ctx, `
		SELECT allocation,content_revision
		  FROM public.mutate_timetable_published_edit_workspace_allocation(
		    $1,$2,$3::uuid,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13
		  )
	`, actorID, schoolID, strings.TrimSpace(workspaceID), expectedRevision,
		input.Operation, workspaceNullablePositiveID(input.EntryID),
		workspaceNullablePositiveID(input.SectionID), workspaceNullablePositiveID(input.SubjectID),
		workspaceNullablePositiveID(input.TeacherPrincipalID), workspaceNullablePositiveID(input.TeacherSubjectAssignmentID),
		workspaceNullablePositiveID(input.PeriodID), workspaceNullablePositiveInt(input.DayOfWeek),
		workspaceNullableNonEmptyStringPtr(input.Room),
	).Scan(&allocation, &revision)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "22P02","23514": return nil,0,ErrInvalidTimetableInput
			case "42501": return nil,0,ErrTimetableAccessDenied
			case "P0002": return nil,0,ErrTimetableNotFound
			case "40001": return nil,0,ErrTimetableConflict
			case "55000": return nil,0,fmt.Errorf("%w: %s",ErrTimetableRevisionBlocked,pgErr.Message)
			case "23503": return nil,0,fmt.Errorf("%w: %s",ErrTimetablePeriodInUse,pgErr.Message)
			case "23505": return nil,0,fmt.Errorf("%w: timetable slot or teacher is already allocated",ErrTimetableConflict)
			}
		}
		return nil,0,fmt.Errorf("mutate Published edit workspace allocation: %w",timetableWriteError(err))
	}
	if err := tx.Commit(ctx); err != nil { return nil,0,fmt.Errorf("commit workspace allocation mutation: %w",err) }
	return allocation,revision,nil
}

func workspaceNullableNonEmptyStringPtr(value *string) any {
	if value == nil { return nil }
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" { return nil }
	return trimmed
}

type TimetablePublishedEditWorkspaceImpact struct {
	VersionName string `json:"version_name"`
	StartDate string `json:"start_date"`
	EndDate string `json:"end_date"`
	EffectiveFrom string `json:"effective_from"`
	EffectiveUntilExclusive string `json:"effective_until_exclusive"`
	AffectedDates []string `json:"affected_dates"`
	AffectedSections []int64 `json:"affected_sections"`
	AffectedTeachers []int64 `json:"affected_teachers"`
	AffectedRooms []string `json:"affected_rooms"`
	Conflicts []TimetablePublicationDateConflict `json:"conflicts"`
	Blockers []TimetablePublicationOperationalBlocker `json:"blockers"`
	Warnings []string `json:"warnings"`
	CanApply bool `json:"can_apply"`
	Readiness TimetableVersionReadiness `json:"readiness"`
}

type TimetablePublishedEditWorkspaceApplyInput struct {
	ExpectedRevision int64
	EffectiveFrom string
	Reason string
}

type TimetablePublishedEditWorkspaceApplyResult struct {
	State string `json:"state"`
	SuccessorPublicationID int64 `json:"successor_publication_id"`
	EffectiveDate string `json:"effective_date"`
}

func (r *AcademicRepository) LoadPublishedEditWorkspaceImpact(ctx context.Context, actorID, schoolID int64, workspaceID string, expectedRevision int64, effectiveFrom string) (*TimetablePublishedEditWorkspaceImpact,error) {
	if r==nil||r.db==nil||actorID<=0||schoolID<=0||strings.TrimSpace(workspaceID)==""||expectedRevision<=0{return nil,ErrInvalidTimetableInput}
	if _,err:=parseTimetablePublicationDate(effectiveFrom);err!=nil{return nil,ErrInvalidTimetableInput}
	snapshot,err:=r.ReadTimetablePublishedEditWorkspace(ctx,actorID,schoolID,workspaceID);if err!=nil{return nil,err}
	var workspace struct {
		AcademicYearID int64 `json:"academic_year_id"`
		SourceVersionID int64 `json:"source_version_id"`
		SourcePublicationID int64 `json:"source_publication_id"`
		ContentRevision int64 `json:"content_revision"`
		Version struct{Name string `json:"name"`;StartDate string `json:"start_date"`;EndDate string `json:"end_date"`} `json:"version"`
	}
	if err:=json.Unmarshal(snapshot.Payload,&workspace);err!=nil{return nil,fmt.Errorf("decode Published edit workspace snapshot: %w",err)}
	if workspace.ContentRevision!=expectedRevision{return nil,ErrTimetableConflict}
	var childVersionID int64
	if err:=r.db.QueryRow(ctx,`SELECT child_version_id FROM public.open_timetable_published_edit_workspace($1,$2,$3,$4)`,actorID,schoolID,workspace.AcademicYearID,workspace.SourceVersionID).Scan(&childVersionID);err!=nil{return nil,fmt.Errorf("resolve staged timetable for preview: %w",timetableWriteError(err))}
	impact,err:=r.LoadTimetablePublicationReplacementImpact(ctx,actorID,schoolID,workspace.AcademicYearID,childVersionID,workspace.SourceVersionID,workspace.SourcePublicationID,TimetablePublicationImpactInput{EffectiveFrom:effectiveFrom,Reason:"Published timetable edit preview"})
	if err!=nil{return nil,err}
	return &TimetablePublishedEditWorkspaceImpact{VersionName:workspace.Version.Name,StartDate:workspace.Version.StartDate,EndDate:workspace.Version.EndDate,EffectiveFrom:impact.EffectiveFrom,EffectiveUntilExclusive:impact.EffectiveUntilExclusive,AffectedDates:impact.AffectedDates,AffectedSections:impact.AffectedSections,AffectedTeachers:impact.AffectedTeachers,AffectedRooms:impact.AffectedRooms,Conflicts:impact.Conflicts,Blockers:impact.Blockers,Warnings:impact.Warnings,CanApply:impact.CanPublish,Readiness:impact.Readiness},nil
}

func (r *AcademicRepository) ApplyPublishedEditWorkspace(ctx context.Context, actorID, schoolID int64, workspaceID string, input TimetablePublishedEditWorkspaceApplyInput) (*TimetablePublishedEditWorkspaceApplyResult,error) {
	if r==nil||actorID<=0||schoolID<=0||strings.TrimSpace(workspaceID)==""||input.ExpectedRevision<=0{return nil,ErrInvalidTimetableInput}
	if _,err:=parseTimetablePublicationDate(input.EffectiveFrom);err!=nil{return nil,ErrInvalidTimetableInput}
	reason,err:=normalizeTimetablePublicationReason(input.Reason);if err!=nil{return nil,ErrInvalidTimetableInput}
	if r.publicationDB==nil||r.publicationKeyID==""||len(r.publicationSigningKey)!=timetablePublicationAssertionKeyMinBytes{return nil,ErrTimetablePublisherUnavailable}
	timezone,_,calendarErr:=attendanceCalendarSnapshot(ctx,time.Now().UTC());if calendarErr!=nil{return nil,calendarErr}
	tx,err:=r.publicationDB.Begin(ctx);if err!=nil{return nil,fmt.Errorf("begin Published edit workspace Apply: %w",err)}
	defer func(){_=tx.Rollback(ctx)}()
	if err:=timetableAuthorize(ctx,tx,actorID,schoolID,"timetable.manage");err!=nil{return nil,err}
	if err:=lockSchoolScheduleWriteAndVerifyTimezone(ctx,tx,schoolID,timezone);err!=nil{return nil,err}
	var payload json.RawMessage
	if err:=tx.QueryRow(ctx,`SELECT snapshot FROM public.read_timetable_published_edit_workspace($1,$2,$3::uuid)`,actorID,schoolID,strings.TrimSpace(workspaceID)).Scan(&payload);err!=nil{
		if errors.Is(err,pgx.ErrNoRows){
			existing:=&TimetablePublishedEditWorkspaceApplyResult{}
			if resultErr:=tx.QueryRow(ctx,`SELECT workspace_state,successor_publication_id,to_char(effective_date,'YYYY-MM-DD') FROM public.read_timetable_published_edit_workspace_apply_result($1,$2,$3::uuid,$4)`,actorID,schoolID,strings.TrimSpace(workspaceID),input.ExpectedRevision).Scan(&existing.State,&existing.SuccessorPublicationID,&existing.EffectiveDate);resultErr==nil{
				if commitErr:=tx.Commit(ctx);commitErr!=nil{return nil,fmt.Errorf("commit idempotent Published edit workspace Apply result: %w",commitErr)}
				return existing,nil
			}else if errors.Is(resultErr,pgx.ErrNoRows){return nil,ErrTimetableNotFound}else{return nil,fmt.Errorf("read completed workspace Apply result: %w",resultErr)}
		}
		return nil,fmt.Errorf("read workspace for Apply: %w",err)
	}
	var workspace struct{AcademicYearID int64 `json:"academic_year_id"`;SourceVersionID int64 `json:"source_version_id"`;SourcePublicationID int64 `json:"source_publication_id"`;SourceLifecycleHeadEventID int64 `json:"source_lifecycle_head_event_id"`;ContentRevision int64 `json:"content_revision"`}
	if err:=json.Unmarshal(payload,&workspace);err!=nil{return nil,fmt.Errorf("decode workspace for Apply: %w",err)}
	if workspace.ContentRevision!=input.ExpectedRevision{return nil,ErrTimetableConflict}
	var childVersionID,sourcePublicationID,sourceHeadID,revision int64
	if err:=tx.QueryRow(ctx,`SELECT child_version_id,source_publication_id,source_lifecycle_head_event_id,content_revision FROM public.open_timetable_published_edit_workspace($1,$2,$3,$4)`,actorID,schoolID,workspace.AcademicYearID,workspace.SourceVersionID).Scan(&childVersionID,&sourcePublicationID,&sourceHeadID,&revision);err!=nil{return nil,fmt.Errorf("resolve workspace child for Apply: %w",timetableWriteError(err))}
	if sourcePublicationID!=workspace.SourcePublicationID||sourceHeadID!=workspace.SourceLifecycleHeadEventID||revision!=input.ExpectedRevision{return nil,ErrTimetableConflict}
	applyCtx:=withTimetablePublishedEditApplyContext(ctx,workspaceID,schoolID,workspace.AcademicYearID,childVersionID)
	txRepository:=NewAcademicRepository(tx)
	impact,err:=txRepository.LoadTimetablePublicationReplacementImpact(applyCtx,actorID,schoolID,workspace.AcademicYearID,childVersionID,workspace.SourceVersionID,workspace.SourcePublicationID,TimetablePublicationImpactInput{EffectiveFrom:input.EffectiveFrom,Reason:reason})
	if err!=nil{return nil,err};if !impact.CanPublish{return nil,ErrTimetablePublicationBlocked}
	withdrawalEventID,err:=r.withdrawTimetablePublicationForWorkspaceApplyInTxAtDate(applyCtx,tx,actorID,schoolID,workspace.SourceVersionID,strings.TrimSpace(workspaceID),input.ExpectedRevision,sourceHeadID,"Published timetable replaced through its edit workspace.",input.EffectiveFrom);if err!=nil{return nil,err}
	publication,err:=r.publishTimetableVersionInTx(applyCtx,tx,actorID,schoolID,childVersionID,PublishTimetableVersionInput{EffectiveFrom:input.EffectiveFrom,Reason:reason});if err!=nil{return nil,err}
	result:=&TimetablePublishedEditWorkspaceApplyResult{State:"applied",SuccessorPublicationID:publication.ID,EffectiveDate:publication.EffectiveFrom}
	var closedState string;var closedAt time.Time
	if err:=tx.QueryRow(applyCtx,`SELECT workspace_state,closed_at FROM public.complete_timetable_published_edit_workspace_apply($1,$2,$3::uuid,$4,$5,$6,$7::date)`,actorID,schoolID,strings.TrimSpace(workspaceID),input.ExpectedRevision,withdrawalEventID,publication.ID,input.EffectiveFrom).Scan(&closedState,&closedAt);err!=nil{return nil,fmt.Errorf("complete Published edit workspace Apply: %w",timetableWriteError(err))}
	result.State=closedState
	if err:=tx.Commit(ctx);err!=nil{return nil,fmt.Errorf("commit Published edit workspace Apply: %w",err)}
	return result,nil
}
