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
	IsCurrentPublication bool `json:"is_currently_published"`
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
}

func scanTimetableVersionRaw(row interface{ Scan(...any) error }) (*TimetableVersion, error) {
	var item TimetableVersion
	err := row.Scan(
		&item.ID, &item.SchoolID, &item.AcademicYearID, &item.ScopeType, &item.SectionID,
		&item.DayScopeType, &item.WeekdayMask, &item.Priority, &item.Name, &item.RevisionNumber,
		&item.Status, &item.LegacyCompatibility, &item.SourceVersionID, &item.CreatedByPrincipalID,
		&item.UpdatedByPrincipalID, &item.CreatedAt, &item.UpdatedAt,
		&item.StartDate, &item.EndDate, &item.AutoPublish,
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
	)
	if err != nil { return nil, timetableWriteError(err) }
	return &item, nil
}

func scanTimetableVersionList(row interface{ Scan(...any) error }) (*TimetableVersion,error) {
 var item TimetableVersion
 err:=row.Scan(&item.ID,&item.SchoolID,&item.AcademicYearID,&item.ScopeType,&item.SectionID,&item.DayScopeType,
 &item.WeekdayMask,&item.Priority,&item.Name,&item.RevisionNumber,&item.Status,&item.LegacyCompatibility,
 &item.SourceVersionID,&item.CreatedByPrincipalID,&item.UpdatedByPrincipalID,&item.CreatedAt,&item.UpdatedAt,
 &item.StartDate,&item.EndDate,&item.AutoPublish,&item.IsCurrentPublication)
 if err!=nil{return nil,timetableWriteError(err)};return &item,nil
}

const timetableVersionColumns = `
	id, school_id, academic_year_id, scope_type, section_id, day_scope_type,
	weekday_mask, priority, name, revision_number, status, legacy_compatibility,
	source_version_id, created_by_principal_id, updated_by_principal_id, created_at, updated_at,
	to_char(start_date, 'YYYY-MM-DD'), to_char(end_date, 'YYYY-MM-DD'), auto_publish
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
	rows, err := r.db.Query(ctx, `SELECT `+timetableVersionColumns+`, is_currently_published FROM public.list_timetable_versions_with_state($1,$2)`, schoolID, yearID)
	if err != nil { return nil, fmt.Errorf("list timetable versions: %w", err) }
	defer rows.Close()
	items := make([]TimetableVersion, 0)
	for rows.Next() {
		item, err := scanTimetableVersionList(rows)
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
			SELECT EXISTS(SELECT 1 FROM public.sections
			 WHERE id=$1 AND school_id=$2 AND academic_year_id=$3)`,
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
		if !impact.CanPublish { return nil, ErrTimetablePublicationBlocked }
	}

	if err := tx.Commit(ctx); err != nil { return nil, fmt.Errorf("commit timetable version create: %w", err) }
	return item, nil
}


func (r *AcademicRepository) UpdateTimetableVersion(ctx context.Context, actorID, schoolID, versionID int64, input CreateTimetableVersionInput) (*TimetableVersion, error) {
	if r == nil || r.db == nil || actorID <= 0 || schoolID <= 0 || versionID <= 0 || input.AcademicYearID <= 0 {
		return nil, ErrInvalidTimetableInput
	}
	input.Name = strings.TrimSpace(input.Name)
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
	if err := lockAcademicScheduleWrite(ctx, tx, schoolID); err != nil { return nil, err }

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
		if !impact.CanPublish { return nil, ErrTimetablePublicationBlocked }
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
	if err:=r.db.QueryRow(ctx,`SELECT EXISTS(SELECT 1 FROM public.timetable_versions WHERE id=$1 AND school_id=$2 AND academic_year_id=$3)`,versionID,schoolID,yearID).Scan(&exists);err!=nil{return nil,fmt.Errorf("verify timetable version: %w",err)}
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
	if err:=r.db.QueryRow(ctx,`SELECT EXISTS(SELECT 1 FROM public.timetable_versions WHERE id=$1 AND school_id=$2 AND academic_year_id=$3)`,versionID,schoolID,yearID).Scan(&exists);err!=nil{return nil,fmt.Errorf("verify timetable version: %w",err)}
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
	item,err:=scanTimetableTimingSet(tx.QueryRow(ctx,`SELECT `+timetableTimingSetColumns+` FROM public.create_timetable_timing_set($1,$2,$3,$4,$5,$6)`,actorID,schoolID,yearID,versionID,name,sortOrder))
	if err!=nil{return nil,fmt.Errorf("create timetable timing set: %w",err)}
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
	item,err:=scanTimetableTimingSet(tx.QueryRow(ctx,"SELECT "+timetableTimingSetColumns+" FROM public.update_timetable_timing_set($1,$2,$3,$4,$5,$6,$7)",actorID,schoolID,yearID,versionID,timingSetID,name,sortOrder))
	if err!=nil{return nil,fmt.Errorf("update timetable timing set: %w",err)}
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
	items := make([]TimetableVersionWeekday, 0, 7)
	for _, update := range updates {
		item, err := scanTimetableVersionWeekday(tx.QueryRow(ctx,
			`SELECT `+timetableWeekdayColumns+` FROM public.set_timetable_version_weekday($1,$2,$3,$4,$5,$6,$7)`,
			actorID, schoolID, yearID, versionID, update.ISOWeekday, update.DayState, update.TimingSetID))
		if err != nil { return nil, fmt.Errorf("set timetable version weekday %d: %w", update.ISOWeekday, err) }
		items = append(items, *item)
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
	item,err:=scanTimetableVersionWeekday(tx.QueryRow(ctx,`SELECT `+timetableWeekdayColumns+` FROM public.set_timetable_version_weekday($1,$2,$3,$4,$5,$6,$7)`,actorID,schoolID,yearID,versionID,isoWeekday,dayState,timingSetID))
	if err!=nil{return nil,fmt.Errorf("set timetable version weekday: %w",err)}
	if err:=tx.Commit(ctx);err!=nil{return nil,fmt.Errorf("commit timetable weekday update: %w",err)}
	return item,nil
}

func (r *AcademicRepository) GetTimetableVersionReadiness(ctx context.Context,actorID,schoolID,yearID,versionID int64)(*TimetableVersionReadiness,error){
 if r==nil||r.db==nil||actorID<=0||schoolID<=0||yearID<=0||versionID<=0{return nil,ErrInvalidTimetableInput}
 if err:=timetableAuthorize(ctx,r.db,actorID,schoolID,"timetable.read");err!=nil{return nil,err}
 var exists bool
 if err:=r.db.QueryRow(ctx,"SELECT EXISTS(SELECT 1 FROM public.timetable_versions WHERE id=$1 AND school_id=$2 AND academic_year_id=$3)",versionID,schoolID,yearID).Scan(&exists);err!=nil{return nil,fmt.Errorf("verify timetable version readiness scope: %w",err)}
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

// loadTimetablePublicationLedger validates and loads the complete immutable
// ledger once so operational week reads can resolve many sections/dates from a
// single consistent publication snapshot.
func loadTimetablePublicationLedger(
	ctx context.Context,
	queryer timetablePublicationQueryer,
	schoolID, academicYearID int64,
) ([]TimetablePublication, error) {
	if queryer == nil || schoolID <= 0 || academicYearID <= 0 {
		return nil, ErrInvalidTimetableInput
	}
	var unpublishedLedgerEntry bool
	if err := queryer.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM public.timetable_publications publication
			JOIN public.timetable_versions version
			  ON version.id = publication.timetable_version_id
			 AND version.school_id = publication.school_id
			 AND version.academic_year_id = publication.academic_year_id
			WHERE publication.school_id = $1
			  AND version.status <> 'published'
		)
	`, schoolID).Scan(&unpublishedLedgerEntry); err != nil {
		return nil, fmt.Errorf("verify publication ledger version states: %w", err)
	}
	if unpublishedLedgerEntry {
		return nil, fmt.Errorf("publication ledger contains a version that is not published")
	}
	rows, err := queryer.Query(ctx, `
		SELECT publication.id, publication.school_id, publication.academic_year_id,
		       publication.scope_type, publication.section_id, publication.day_scope_type,
		       publication.weekday_mask, publication.priority, publication.timetable_version_id,
		       to_char(publication.effective_from, 'YYYY-MM-DD'),
		       COALESCE(to_char(version.end_date, 'YYYY-MM-DD'), ''),
		       publication.supersedes_publication_id, lineage.predecessor_publication_id
		FROM public.timetable_publications publication
		JOIN public.timetable_versions version
		  ON version.id = publication.timetable_version_id
		 AND version.school_id = publication.school_id
		 AND version.academic_year_id = publication.academic_year_id
		JOIN public.timetable_publication_school_lineage lineage
		  ON lineage.publication_id = publication.id AND lineage.school_id = publication.school_id
		WHERE publication.school_id = $1
		ORDER BY lineage.effective_from, lineage.publication_id
	`, schoolID)
	if err != nil {
		return nil, fmt.Errorf("list timetable publication ledger: %w", err)
	}
	defer rows.Close()
	publications := make([]TimetablePublication, 0)
	for rows.Next() {
		var item TimetablePublication
		if err := rows.Scan(
			&item.ID, &item.SchoolID, &item.AcademicYearID, &item.ScopeType,
			&item.SectionID, &item.DayScopeType, &item.WeekdayMask, &item.Priority,
			&item.TimetableVersionID, &item.EffectiveFrom, &item.EndDate, &item.SupersedesPublicationID, &item.GlobalPredecessorPublicationID,
		); err != nil {
			return nil, fmt.Errorf("scan timetable publication ledger: %w", err)
		}
		publications = append(publications, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate timetable publication ledger: %w", err)
	}
	return publications, nil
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

// loadTimetablePublicationSnapshot reads the academic-year bounds, validates
// the section and every publication version state, then loads the complete
// append-only ledger. The caller owns the transaction/authorization boundary.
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
		SELECT EXISTS (
			SELECT 1 FROM public.sections
			WHERE id = $1 AND school_id = $2 AND academic_year_id = $3
		)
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

// ResolvePublishedTimetableForDate loads and resolves the complete immutable
// publication ledger for one school/year and school-local calendar date.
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
// section and school-local date, using the same immutable publication ledger
// resolver as assignment lifecycle checks. A repeatable-read, read-only
// transaction keeps the selected publication and its version-owned entries in
// one database snapshot while a concurrent publication may append a successor.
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
	if isoWeekday == 0 {
		isoWeekday = 7
	}
	rows, err := tx.Query(ctx, `SELECT `+timetableEntryColumns+`,te.timetable_version_id
		FROM public.timetable_entries te
		JOIN public.sections s ON s.id=te.section_id AND s.school_id=te.school_id AND s.academic_year_id=te.academic_year_id
		JOIN public.classes c ON c.id=s.class_id AND c.school_id=s.school_id
		JOIN public.subjects sub ON sub.id=te.subject_id AND sub.school_id=te.school_id
		JOIN public.users u ON u.principal_id=te.teacher_principal_id AND u.school_id=te.school_id
		JOIN public.timetable_periods p ON p.id=te.period_id AND p.school_id=te.school_id AND p.academic_year_id=te.academic_year_id
		WHERE te.school_id=$1 AND te.academic_year_id=$2 AND te.section_id=$3
		  AND te.timetable_version_id=$4 AND te.day_of_week=$5
		  AND (NOT $6 OR te.teacher_principal_id=$7)
		ORDER BY p.period_number,te.id`,
		schoolID, academicYearID, sectionID, publication.TimetableVersionID, isoWeekday, teacherOnly, actorID)
	if err != nil {
		return nil, fmt.Errorf("list resolved timetable entries: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var item TimetableEntry
		if err := rows.Scan(
			&item.ID, &item.SchoolID, &item.AcademicYearID, &item.SectionID, &item.SectionName, &item.ClassName,
			&item.SubjectID, &item.SubjectName, &item.TeacherPrincipalID, &item.TeacherUsername,
			&item.TeacherSubjectAssignmentID, &item.PeriodID, &item.PeriodNumber, &item.PeriodName,
			&item.StartsAt, &item.EndsAt, &item.DayOfWeek, &item.Room, &item.HasSubstitutionHistory,
			&item.CreatedByPrincipalID, &item.UpdatedByPrincipalID, &item.CreatedAt, &item.UpdatedAt,
			&item.TimetableVersionID,
		); err != nil {
			return nil, fmt.Errorf("scan resolved timetable entry: %w", err)
		}
		items = append(items, item)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate resolved timetable entries: %w", err)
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

// DeleteTimetableVersion permanently deletes drafts and archives superseded publications.
func (r *AcademicRepository) DeleteTimetableVersion(ctx context.Context, actorID, schoolID, versionID int64) error {
	if r == nil || r.db == nil || actorID <= 0 || schoolID <= 0 || versionID <= 0 {
		return ErrInvalidTimetableInput
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin timetable version deletion: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := timetableAuthorize(ctx, tx, actorID, schoolID, "timetable.manage"); err != nil {
		return err
	}
	// Match the database deletion function's school-wide write mutex before
	// reading status, so a concurrent publication cannot change the audit action.
	if _, err := tx.Exec(ctx, `
		SELECT pg_catalog.pg_advisory_xact_lock(
			pg_catalog.hashtextextended('school-schedule-write:' || ($1::BIGINT)::TEXT, 0)
		)`, schoolID); err != nil {
		return fmt.Errorf("lock school timetable writes before deletion: %w", err)
	}
	var deleted bool
	if err := tx.QueryRow(ctx,
		`SELECT public.delete_school_timetable_version_with_audit($1, $2, $3)`,
		actorID, schoolID, versionID,
	).Scan(&deleted); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			message := strings.ToLower(pgErr.Message)
			switch {
			case strings.Contains(message, "currently published timetable cannot be removed"):
				return ErrTimetableVersionPublicationNotLatest
			case strings.Contains(message, "publication worker is processing"):
				return ErrTimetableVersionPublicationProcessing
			case strings.Contains(message, "publication history"), strings.Contains(message, "publication lineage"):
				return ErrTimetablePublicationConflict
			}
		}
		return fmt.Errorf("delete timetable version: %w", timetableWriteError(err))
	}
	if !deleted {
		return ErrTimetableNotFound
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit timetable version deletion: %w", err)
	}
	return nil
}
