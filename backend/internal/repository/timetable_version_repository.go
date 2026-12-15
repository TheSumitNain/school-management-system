package repository

import (
	"context"
	"fmt"
	"strings"
	"time"
)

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
}

type CreateTimetableVersionInput struct {
	AcademicYearID int64 `json:"academic_year_id"`
	ScopeType string `json:"scope_type"`
	SectionID *int64 `json:"section_id"`
	DayScopeType string `json:"day_scope_type"`
	WeekdayMask int `json:"weekday_mask"`
	Priority int `json:"priority"`
	Name string `json:"name"`
}

func scanTimetableVersion(row interface{ Scan(...any) error }) (*TimetableVersion, error) {
	var item TimetableVersion
	err := row.Scan(
		&item.ID, &item.SchoolID, &item.AcademicYearID, &item.ScopeType, &item.SectionID,
		&item.DayScopeType, &item.WeekdayMask, &item.Priority, &item.Name, &item.RevisionNumber,
		&item.Status, &item.LegacyCompatibility, &item.SourceVersionID, &item.CreatedByPrincipalID,
		&item.UpdatedByPrincipalID, &item.CreatedAt, &item.UpdatedAt,
	)
	if err != nil { return nil, timetableWriteError(err) }
	return &item, nil
}

const timetableVersionColumns = `
	id, school_id, academic_year_id, scope_type, section_id, day_scope_type,
	weekday_mask, priority, name, revision_number, status, legacy_compatibility,
	source_version_id, created_by_principal_id, updated_by_principal_id, created_at, updated_at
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
	rows, err := r.db.Query(ctx, `SELECT `+timetableVersionColumns+`
		FROM public.timetable_versions
		WHERE school_id=$1 AND academic_year_id=$2
		ORDER BY scope_type, COALESCE(section_id,0), priority DESC, day_scope_type, weekday_mask, revision_number DESC, id DESC`,
		schoolID, yearID)
	if err != nil { return nil, fmt.Errorf("list timetable versions: %w", err) }
	defer rows.Close()
	items := make([]TimetableVersion, 0)
	for rows.Next() {
		item, err := scanTimetableVersion(rows)
		if err != nil { return nil, fmt.Errorf("scan timetable version: %w", err) }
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
	if len(input.Name) == 0 || len(input.Name) > 120 { return nil, ErrInvalidTimetableInput }
	switch input.ScopeType {
	case "school_default":
		if input.SectionID != nil { return nil, ErrInvalidTimetableInput }
	case "section_override":
		if input.SectionID == nil || *input.SectionID <= 0 { return nil, ErrInvalidTimetableInput }
	default:
		return nil, ErrInvalidTimetableInput
	}
	switch input.DayScopeType {
	case "all_week":
		if input.WeekdayMask != 127 { return nil, ErrInvalidTimetableInput }
	case "selected_weekdays":
		if input.WeekdayMask < 1 || input.WeekdayMask > 126 { return nil, ErrInvalidTimetableInput }
	default:
		return nil, ErrInvalidTimetableInput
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
			SELECT EXISTS(SELECT 1 FROM public.sections
			 WHERE id=$1 AND school_id=$2 AND academic_year_id=$3)`,
			*input.SectionID, schoolID, input.AcademicYearID).Scan(&sectionExists); err != nil {
			return nil, fmt.Errorf("verify timetable version section: %w", err)
		}
		if !sectionExists { return nil, ErrTimetableNotFound }
	}

	var revision int
	if err := tx.QueryRow(ctx, `
		SELECT COALESCE(MAX(revision_number),0)+1
		FROM public.timetable_versions
		WHERE school_id=$1 AND academic_year_id=$2 AND scope_type=$3
		  AND scope_key=COALESCE($4::bigint,0)
		  AND day_scope_type=$5 AND weekday_mask=$6`,
		schoolID, input.AcademicYearID, input.ScopeType, input.SectionID,
		input.DayScopeType, input.WeekdayMask).Scan(&revision); err != nil {
		return nil, fmt.Errorf("allocate timetable version revision: %w", err)
	}

	item, err := scanTimetableVersion(tx.QueryRow(ctx, `
		INSERT INTO public.timetable_versions
			(school_id,academic_year_id,scope_type,section_id,day_scope_type,weekday_mask,
			 priority,name,revision_number,status,created_by_principal_id,updated_by_principal_id)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,'draft',$10,$10)
		RETURNING `+timetableVersionColumns,
		schoolID, input.AcademicYearID, input.ScopeType, input.SectionID, input.DayScopeType,
		input.WeekdayMask, input.Priority, input.Name, revision, actorID))
	if err != nil { return nil, fmt.Errorf("create timetable version: %w", err) }

	if _, err := tx.Exec(ctx, `
		INSERT INTO public.audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
		VALUES($1,$2,'school.timetable.version.created','timetable_version',$3,'success',
		       jsonb_build_object('name',$4::text,'scope_type',$5::text,'section_id',$6::bigint,
		                          'day_scope_type',$7::text,'weekday_mask',$8::integer,'revision_number',$9::integer))`,
		actorID, schoolID, fmt.Sprint(item.ID), input.Name, input.ScopeType, input.SectionID,
		input.DayScopeType, input.WeekdayMask, revision); err != nil {
		return nil, fmt.Errorf("audit timetable version creation: %w", err)
	}
	if err := tx.Commit(ctx); err != nil { return nil, fmt.Errorf("commit timetable version create: %w", err) }
	return item, nil
}
