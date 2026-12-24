package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrTimetableAccessDenied = errors.New("timetable operation is not authorized")
	ErrTimetableNotFound = errors.New("timetable record not found")
	ErrTimetableConflict = errors.New("timetable slot conflicts with an existing entry")
	ErrTimetableSubstitutionConflict = errors.New("cancel current or future dated substitutions before changing this recurring class")
	ErrTimetableHistoryProtected = errors.New("this timetable class has substitution history and cannot be removed")
	ErrTimetablePublishedVersionImmutable = errors.New("publish a revised timetable before changing an assignment linked to its published schedule")
	ErrTimetablePeriodInUse = errors.New("a period referenced by timetable data cannot be removed or changed into a break")
	ErrTimetablePeriodBoundary = errors.New("there is no period in that direction")
	ErrTimetableTeacherConflict = errors.New("teacher is already scheduled in this period")
	ErrTimetableSectionConflict = errors.New("section already has a class in this period")
	ErrInvalidTimetableInput = errors.New("invalid timetable input")
	ErrTimetablePublicationBlocked = errors.New("timetable publication is blocked by conflicts or unresolved dependencies")
	ErrTimetablePublicationScheduleConflict = errors.New("another timetable version is already scheduled for this publication scope and effective date")
	ErrTimetablePublicationConflict = errors.New("timetable publication chain changed; reload the impact preview")
	ErrTimetablePublicationAuthorization = errors.New("timetable publication authorization assertion was rejected")
	ErrTimetableVersionHasDependents = errors.New("delete newer timetable revisions before deleting this source version")
	ErrTimetableVersionPublicationNotLatest = errors.New("this timetable is currently published; publish another timetable before removing it")
	ErrTimetableVersionPublicationProcessing = errors.New("a publication worker is processing this timetable; wait for it to finish before deleting")
	ErrTimetableRevisionBlocked = errors.New("inactive timetable revision could not be created safely")
)

type TimetablePeriod struct {
	ID int64 `json:"id"`
	SchoolID int64 `json:"school_id"`
	AcademicYearID int64 `json:"academic_year_id"`
	PeriodNumber int `json:"period_number"`
	Name string `json:"name"`
	StartsAt string `json:"starts_at"`
	EndsAt string `json:"ends_at"`
	IsBreak bool `json:"is_break"`
	TimingSetID *int64 `json:"timing_set_id,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type TimetableEntry struct {
	ID int64 `json:"id"`
	SchoolID int64 `json:"school_id"`
	AcademicYearID int64 `json:"academic_year_id"`
	SectionID int64 `json:"section_id"`
	SectionName string `json:"section_name"`
	ClassName string `json:"class_name"`
	SubjectID int64 `json:"subject_id"`
	SubjectName string `json:"subject_name"`
	TeacherPrincipalID int64 `json:"teacher_principal_id"`
	TeacherUsername string `json:"teacher_username"`
	TeacherSubjectAssignmentID int64 `json:"teacher_subject_assignment_id"`
	PeriodID int64 `json:"period_id"`
	PeriodNumber int `json:"period_number"`
	PeriodName string `json:"period_name"`
	StartsAt string `json:"starts_at"`
	EndsAt string `json:"ends_at"`
	DayOfWeek int `json:"day_of_week"`
	Room *string `json:"room,omitempty"`
	HasSubstitutionHistory bool `json:"has_substitution_history"`
	CreatedByPrincipalID int64 `json:"created_by_principal_id"`
	UpdatedByPrincipalID int64 `json:"updated_by_principal_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	TimetableVersionID *int64 `json:"timetable_version_id,omitempty"`
	publicationEpisodeID int64
}

var ErrTimetableAutoPublishOverlap = errors.New("auto-publish timetable date range overlaps another timetable")
var ErrTimetablePublicationScheduleInvalid = errors.New("timetable auto-publish schedule does not match its configured lifecycle")
var ErrTimetableScopeUnsupported = errors.New("only school-wide all-week timetable versions are supported")

func timetableWriteError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		if strings.Contains(strings.ToLower(pgErr.Message), "timetable version configuration is not ready") {
			return ErrTimetablePublicationBlocked
		}
		if pgErr.Code == "55000" && strings.Contains(strings.ToLower(pgErr.Message), "published timetable content is immutable") {
			return ErrTimetablePublishedVersionImmutable
		}
		message := strings.ToLower(pgErr.Message)
		if strings.Contains(message, "timetable publication schedule is not cancellable") {
			return ErrTimetablePublicationScheduleNotCancellable
		}
		if pgErr.Code == "55000" && strings.Contains(message, "auto-publish schedule") {
			return ErrTimetablePublicationScheduleNotCancellable
		}
		if pgErr.Code == "23514" {
			message := strings.ToLower(pgErr.Message)
			if strings.Contains(message, "only school default + all week timetable versions are supported") {
				return ErrTimetableScopeUnsupported
			}
			if strings.Contains(message, "auto-publish is off") ||
				strings.Contains(message, "only a school-wide all week timetable") ||
				strings.Contains(message, "auto-publish schedule date must equal") {
				return ErrTimetablePublicationScheduleInvalid
			}
			if strings.Contains(message, "cancel current or future dated substitutions") {
				return ErrTimetableSubstitutionConflict
			}
			if strings.Contains(message, "timetable entry has substitution history") {
				return ErrTimetableHistoryProtected
			}
		}
		switch pgErr.Code {
		case "23505":
			switch pgErr.ConstraintName {
			case "ux_timetable_entries_teacher_slot":
				return ErrTimetableTeacherConflict
			case "ux_timetable_entries_section_slot":
				return ErrTimetableSectionConflict
			case "ux_timetable_publication_schedule_scope_effective_date",
				"ux_timetable_publication_schedule_school_effective_date":
				return ErrTimetablePublicationScheduleConflict
			default:
				return ErrTimetableConflict
			}
		case "23P01":
			if strings.Contains(strings.ToLower(pgErr.Message), "auto-publish date range conflicts") {
				return fmt.Errorf("%w: %s", ErrTimetableAutoPublishOverlap, pgErr.Message)
			}
			return ErrTimetableConflict
		case "23503", "23514", "22001", "22007", "P0001":
			return ErrInvalidTimetableInput
		}
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrTimetableNotFound
	}
	return err
}

func timetableAuthorize(ctx context.Context, db repositoryDB, actorID, schoolID int64, permission string) error {
	if err := authorizeAcademic(ctx, db, actorID, schoolID, permission); err != nil {
		if errors.Is(err, ErrAcademicAccessDenied) { return ErrTimetableAccessDenied }
		return err
	}
	return nil
}

func (r *AcademicRepository) GetCurrentTimetableYear(ctx context.Context, actorID, schoolID int64) (*AcademicYear, error) {
	if r == nil || r.db == nil { return nil, ErrTimetableAccessDenied }
	if err := timetableAuthorize(ctx, r.db, actorID, schoolID, "timetable.read"); err != nil { return nil, err }
	var year AcademicYear
	err := r.db.QueryRow(ctx, `SELECT id,school_id,name,starts_on,ends_on,status,is_current,created_at,updated_at
		FROM academic_years WHERE school_id=$1 AND is_current=TRUE AND status='active'`, schoolID).Scan(
		&year.ID,&year.SchoolID,&year.Name,&year.StartsOn,&year.EndsOn,&year.Status,&year.IsCurrent,&year.CreatedAt,&year.UpdatedAt)
	if err != nil { return nil, timetableWriteError(err) }
	return &year,nil
}

func (r *AcademicRepository) ListTimetablePeriods(ctx context.Context, actorID, schoolID, yearID int64) ([]TimetablePeriod, error) {
	if r == nil || r.db == nil || yearID <= 0 {
		return nil, ErrInvalidTimetableInput
	}
	if err := timetableAuthorize(ctx, r.db, actorID, schoolID, "timetable.read"); err != nil {
		return nil, err
	}
	rows, err := r.db.Query(ctx, `SELECT id,school_id,academic_year_id,period_number,name,
		to_char(starts_at,'HH24:MI'),to_char(ends_at,'HH24:MI'),is_break,created_at,updated_at
		FROM timetable_periods WHERE school_id=$1 AND academic_year_id=$2 AND timing_set_id IS NULL
		ORDER BY period_number,id`, schoolID, yearID)
	if err != nil { return nil, fmt.Errorf("list timetable periods: %w", err) }
	defer rows.Close()
	items := make([]TimetablePeriod, 0)
	for rows.Next() {
		var v TimetablePeriod
		if err := rows.Scan(&v.ID,&v.SchoolID,&v.AcademicYearID,&v.PeriodNumber,&v.Name,&v.StartsAt,&v.EndsAt,&v.IsBreak,&v.CreatedAt,&v.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan timetable period: %w", err)
		}
		items = append(items, v)
	}
	if err := rows.Err(); err != nil { return nil, fmt.Errorf("iterate timetable periods: %w", err) }
	return items, nil
}

func lockTimetablePeriodSet(ctx context.Context, tx pgx.Tx, schoolID, yearID int64) error {
	// Serialize period-set mutations within one tenant and academic year.
	// This protects the temporary number used by atomic swaps from another
	// concurrent reorder or a manual period create/update.
	lockKey := fmt.Sprintf("timetable-periods:%d:%d", schoolID, yearID)
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, lockKey); err != nil {
		return fmt.Errorf("lock timetable period set: %w", err)
	}
	return nil
}

func (r *AcademicRepository) SaveTimetablePeriod(ctx context.Context, actorID, schoolID, id, yearID int64, number int, name, startsAt, endsAt string, isBreak bool) (*TimetablePeriod, error) {
	if r == nil || r.db == nil { return nil, ErrTimetableAccessDenied }

	tx, err := r.db.Begin(ctx)
	if err != nil { return nil, fmt.Errorf("begin timetable period save: %w", err) }
	defer func() { _ = tx.Rollback(ctx) }()
	if err := timetableAuthorize(ctx, tx, actorID, schoolID, "timetable.manage"); err != nil { return nil, err }
	timezone, today, calendarErr := attendanceCalendarSnapshot(ctx, time.Now().UTC())
	if calendarErr != nil { return nil, calendarErr }
	if err := lockSchoolScheduleWriteAndVerifyTimezone(ctx, tx, schoolID, timezone); err != nil { return nil, err }
	if err := lockTimetablePeriodSet(ctx, tx, schoolID, yearID); err != nil { return nil, err }
	name = strings.TrimSpace(name)
	if yearID <= 0 || number <= 0 || name == "" || len([]rune(name)) > 80 { return nil, ErrInvalidTimetableInput }
	if id != 0 {
		// Match substitution creation's entry-first lock order. This prevents
		// a period edit and a concurrent substitution insert from deadlocking.
		lockedEntries, lockErr := tx.Query(ctx, `SELECT id FROM timetable_entries
			WHERE school_id=$1 AND academic_year_id=$2 AND period_id=$3
			ORDER BY id FOR UPDATE`, schoolID, yearID, id)
		if lockErr != nil {
			return nil, fmt.Errorf("lock timetable entries before period timing change: %w", lockErr)
		}
		for lockedEntries.Next() {
			var lockedEntryID int64
			if scanErr := lockedEntries.Scan(&lockedEntryID); scanErr != nil {
				lockedEntries.Close()
				return nil, fmt.Errorf("scan timetable entry lock: %w", scanErr)
			}
		}
		if lockErr = lockedEntries.Err(); lockErr != nil {
			lockedEntries.Close()
			return nil, fmt.Errorf("iterate timetable entry locks: %w", lockErr)
		}
		lockedEntries.Close()
		var oldName, oldStartsAt, oldEndsAt string
		var oldPeriodNumber int
		var oldIsBreak bool
		err = tx.QueryRow(ctx, `SELECT period_number,name,to_char(starts_at,'HH24:MI'),to_char(ends_at,'HH24:MI'),is_break
			FROM timetable_periods
			WHERE id=$1 AND school_id=$2 AND academic_year_id=$3 AND timing_set_id IS NULL
			FOR UPDATE`, id, schoolID, yearID).Scan(&oldPeriodNumber, &oldName, &oldStartsAt, &oldEndsAt, &oldIsBreak)
		if err != nil {
			return nil, timetableWriteError(err)
		}
		if !oldIsBreak && isBreak {
			var hasEntries bool
			if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM timetable_entries WHERE school_id=$1 AND academic_year_id=$2 AND period_id=$3 AND timetable_version_id IS NULL)`, schoolID, yearID, id).Scan(&hasEntries); err != nil {
				return nil, fmt.Errorf("check scheduled classes before converting period to break: %w", err)
			}
			if hasEntries { return nil, ErrTimetablePeriodInUse }
		}
		if oldPeriodNumber != number || oldName != name || oldStartsAt != startsAt || oldEndsAt != endsAt || oldIsBreak != isBreak {
			var hasActiveSubstitution bool
			err = tx.QueryRow(ctx, `SELECT EXISTS(
				SELECT 1
				FROM staff_substitutions ss
				JOIN timetable_entries te ON te.id=ss.timetable_entry_id AND te.school_id=ss.school_id
				WHERE ss.school_id=$1 AND te.academic_year_id=$2 AND te.period_id=$3
				  AND ss.status='active'
				  AND ss.cover_date >= $4::date
			)`, schoolID, yearID, id, today).Scan(&hasActiveSubstitution)
			if err != nil {
				return nil, fmt.Errorf("check active substitutions before period timing change: %w", err)
			}
			if hasActiveSubstitution {
				return nil, ErrTimetableSubstitutionConflict
			}
		}
	}
	var v TimetablePeriod
	if id == 0 {
		err = tx.QueryRow(ctx, `INSERT INTO timetable_periods
			(school_id,academic_year_id,period_number,name,starts_at,ends_at,is_break)
			VALUES($1,$2,$3,$4,$5::time,$6::time,$7)
			RETURNING id,school_id,academic_year_id,period_number,name,to_char(starts_at,'HH24:MI'),to_char(ends_at,'HH24:MI'),is_break,created_at,updated_at`,
			schoolID,yearID,number,name,startsAt,endsAt,isBreak).Scan(&v.ID,&v.SchoolID,&v.AcademicYearID,&v.PeriodNumber,&v.Name,&v.StartsAt,&v.EndsAt,&v.IsBreak,&v.CreatedAt,&v.UpdatedAt)
	} else {
		err = tx.QueryRow(ctx, `UPDATE timetable_periods SET period_number=$4,name=$5,starts_at=$6::time,ends_at=$7::time,is_break=$8,updated_at=NOW()
			WHERE id=$1 AND school_id=$2 AND academic_year_id=$3 AND timing_set_id IS NULL
			RETURNING id,school_id,academic_year_id,period_number,name,to_char(starts_at,'HH24:MI'),to_char(ends_at,'HH24:MI'),is_break,created_at,updated_at`,
			id,schoolID,yearID,number,name,startsAt,endsAt,isBreak).Scan(&v.ID,&v.SchoolID,&v.AcademicYearID,&v.PeriodNumber,&v.Name,&v.StartsAt,&v.EndsAt,&v.IsBreak,&v.CreatedAt,&v.UpdatedAt)
	}
	if err != nil { return nil, timetableWriteError(err) }
	action := "school.timetable.period.created"
	if id != 0 { action = "school.timetable.period.updated" }
	if _, err := tx.Exec(ctx, `INSERT INTO audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
		VALUES($1,$2,$3,'timetable_period',$4,'success',jsonb_build_object('academic_year_id',$5::bigint,'period_number',$6::integer))`,
		actorID,schoolID,action,fmt.Sprint(v.ID),yearID,number); err != nil { return nil, fmt.Errorf("audit timetable period: %w", err) }
	if err := tx.Commit(ctx); err != nil { return nil, fmt.Errorf("commit timetable period: %w", err) }
	return &v, nil
}


// ListTimetableVersionPeriods returns only periods owned by timing sets in the requested version.
func (r *AcademicRepository) ListTimetableVersionPeriods(ctx context.Context,actorID,schoolID,yearID,versionID int64)([]TimetablePeriod,error){
 if r==nil||r.db==nil||actorID<=0||schoolID<=0||yearID<=0||versionID<=0{return nil,ErrInvalidTimetableInput}
 if err:=timetableAuthorize(ctx,r.db,actorID,schoolID,"timetable.read");err!=nil{return nil,err}
 var exists bool
 if err:=r.db.QueryRow(ctx,"SELECT EXISTS(SELECT 1 FROM public.timetable_versions WHERE id=$1 AND school_id=$2 AND academic_year_id=$3)",versionID,schoolID,yearID).Scan(&exists);err!=nil{return nil,fmt.Errorf("verify timetable period version: %w",err)}
 if !exists{return nil,ErrTimetableNotFound}
 rows,err:=r.db.Query(ctx,`SELECT p.id,p.school_id,p.academic_year_id,p.period_number,p.name,
  to_char(p.starts_at,'HH24:MI'),to_char(p.ends_at,'HH24:MI'),p.is_break,p.timing_set_id,p.created_at,p.updated_at
  FROM public.timetable_periods p
  JOIN public.timetable_timing_sets ts ON ts.id=p.timing_set_id AND ts.school_id=p.school_id
   AND ts.academic_year_id=p.academic_year_id
  WHERE p.school_id=$1 AND p.academic_year_id=$2 AND ts.timetable_version_id=$3
  ORDER BY ts.sort_order,ts.id,p.period_number,p.id`,schoolID,yearID,versionID)
 if err!=nil{return nil,fmt.Errorf("list timetable version periods: %w",err)}
 defer rows.Close()
 items:=make([]TimetablePeriod,0)
 for rows.Next(){var v TimetablePeriod;if err:=rows.Scan(&v.ID,&v.SchoolID,&v.AcademicYearID,&v.PeriodNumber,&v.Name,&v.StartsAt,&v.EndsAt,&v.IsBreak,&v.TimingSetID,&v.CreatedAt,&v.UpdatedAt);err!=nil{return nil,fmt.Errorf("scan timetable version period: %w",err)};items=append(items,v)}
 if err:=rows.Err();err!=nil{return nil,fmt.Errorf("iterate timetable version periods: %w",err)}
 return items,nil
}

// SaveTimetableTimingSetPeriod creates or edits a period inside one draft version timing set.
func (r *AcademicRepository) SaveTimetableTimingSetPeriod(ctx context.Context,actorID,schoolID,id,yearID,versionID,timingSetID int64,number int,name,startsAt,endsAt string,isBreak bool)(*TimetablePeriod,error){
 if r==nil||r.db==nil{return nil,ErrTimetableAccessDenied}
 if actorID<=0||schoolID<=0||yearID<=0||versionID<=0||timingSetID<=0||number<=0{return nil,ErrInvalidTimetableInput}
 name=strings.TrimSpace(name);if name==""||len([]rune(name))>80{return nil,ErrInvalidTimetableInput}
 tx,err:=r.db.Begin(ctx);if err!=nil{return nil,fmt.Errorf("begin version timing-set period save: %w",err)}
 defer func(){_=tx.Rollback(ctx)}()
 if err:=timetableAuthorize(ctx,tx,actorID,schoolID,"timetable.manage");err!=nil{return nil,err}
 timezone,today,calendarErr:=attendanceCalendarSnapshot(ctx,time.Now().UTC());if calendarErr!=nil{return nil,calendarErr}
 if err:=lockSchoolScheduleWriteAndVerifyTimezone(ctx,tx,schoolID,timezone);err!=nil{return nil,err}
 if err:=lockTimetablePeriodSet(ctx,tx,schoolID,yearID);err!=nil{return nil,err}
 var lockedVersionID int64
 if err:=tx.QueryRow(ctx,`SELECT v.id FROM public.timetable_versions v
  JOIN public.timetable_timing_sets ts ON ts.timetable_version_id=v.id AND ts.school_id=v.school_id AND ts.academic_year_id=v.academic_year_id
  WHERE v.id=$1 AND v.school_id=$2 AND v.academic_year_id=$3 AND v.status='draft' AND ts.id=$4
  FOR UPDATE OF v,ts`,versionID,schoolID,yearID,timingSetID).Scan(&lockedVersionID);err!=nil{return nil,timetableWriteError(err)}
 if id!=0{
  lockedEntries,lockErr:=tx.Query(ctx,"SELECT id FROM public.timetable_entries WHERE school_id=$1 AND academic_year_id=$2 AND period_id=$3 ORDER BY id FOR UPDATE",schoolID,yearID,id)
  if lockErr!=nil{return nil,fmt.Errorf("lock entries before version period edit: %w",lockErr)}
  for lockedEntries.Next(){var entryID int64;if scanErr:=lockedEntries.Scan(&entryID);scanErr!=nil{lockedEntries.Close();return nil,fmt.Errorf("scan version period entry lock: %w",scanErr)}}
  if lockErr=lockedEntries.Err();lockErr!=nil{lockedEntries.Close();return nil,fmt.Errorf("iterate version period entry locks: %w",lockErr)}
  lockedEntries.Close()
  var oldNumber int;var oldName,oldStart,oldEnd string;var oldBreak bool
  err=tx.QueryRow(ctx,`SELECT period_number,name,to_char(starts_at,'HH24:MI'),to_char(ends_at,'HH24:MI'),is_break
   FROM public.timetable_periods WHERE id=$1 AND school_id=$2 AND academic_year_id=$3 AND timing_set_id=$4 FOR UPDATE`,
   id,schoolID,yearID,timingSetID).Scan(&oldNumber,&oldName,&oldStart,&oldEnd,&oldBreak)
  if err!=nil{return nil,timetableWriteError(err)}
  if !oldBreak&&isBreak{
   var hasEntries bool
   if err=tx.QueryRow(ctx,"SELECT EXISTS(SELECT 1 FROM public.timetable_entries WHERE school_id=$1 AND academic_year_id=$2 AND period_id=$3)",schoolID,yearID,id).Scan(&hasEntries);err!=nil{return nil,fmt.Errorf("check version period allocations before break conversion: %w",err)}
   if hasEntries{return nil,ErrTimetablePeriodInUse}
  }
  if oldNumber!=number||oldName!=name||oldStart!=startsAt||oldEnd!=endsAt||oldBreak!=isBreak{
   var active bool
   err=tx.QueryRow(ctx,`SELECT EXISTS(SELECT 1 FROM public.staff_substitutions ss
    JOIN public.timetable_entries te ON te.id=ss.timetable_entry_id AND te.school_id=ss.school_id
    WHERE ss.school_id=$1 AND te.academic_year_id=$2 AND te.period_id=$3 AND ss.status='active' AND ss.cover_date >= $4::date)`,
    schoolID,yearID,id,today).Scan(&active)
   if err!=nil{return nil,fmt.Errorf("check active substitutions before version period edit: %w",err)}
   if active{return nil,ErrTimetableSubstitutionConflict}
  }
 }
 var item TimetablePeriod
 if id==0{
  err=tx.QueryRow(ctx,`INSERT INTO public.timetable_periods(school_id,academic_year_id,period_number,name,starts_at,ends_at,is_break,timing_set_id)
   VALUES($1,$2,$3,$4,$5::time,$6::time,$7,$8)
   RETURNING id,school_id,academic_year_id,period_number,name,to_char(starts_at,'HH24:MI'),to_char(ends_at,'HH24:MI'),is_break,timing_set_id,created_at,updated_at`,
   schoolID,yearID,number,name,startsAt,endsAt,isBreak,timingSetID).Scan(&item.ID,&item.SchoolID,&item.AcademicYearID,&item.PeriodNumber,&item.Name,&item.StartsAt,&item.EndsAt,&item.IsBreak,&item.TimingSetID,&item.CreatedAt,&item.UpdatedAt)
 }else{
  err=tx.QueryRow(ctx,`UPDATE public.timetable_periods SET period_number=$5,name=$6,starts_at=$7::time,ends_at=$8::time,is_break=$9,updated_at=statement_timestamp()
   WHERE id=$1 AND school_id=$2 AND academic_year_id=$3 AND timing_set_id=$4
   RETURNING id,school_id,academic_year_id,period_number,name,to_char(starts_at,'HH24:MI'),to_char(ends_at,'HH24:MI'),is_break,timing_set_id,created_at,updated_at`,
   id,schoolID,yearID,timingSetID,number,name,startsAt,endsAt,isBreak).Scan(&item.ID,&item.SchoolID,&item.AcademicYearID,&item.PeriodNumber,&item.Name,&item.StartsAt,&item.EndsAt,&item.IsBreak,&item.TimingSetID,&item.CreatedAt,&item.UpdatedAt)
 }
 if err!=nil{return nil,timetableWriteError(err)}
 action:="school.timetable.timing_set_period.created";if id!=0{action="school.timetable.timing_set_period.updated"}
 if _,err=tx.Exec(ctx,`INSERT INTO public.audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
  VALUES($1,$2,$3,'timetable_period',$4,'success',jsonb_build_object('academic_year_id',$5::bigint,'version_id',$6::bigint,'timing_set_id',$7::bigint,'period_number',$8::integer))`,
  actorID,schoolID,action,fmt.Sprint(item.ID),yearID,versionID,timingSetID,number);err!=nil{return nil,fmt.Errorf("audit version timing-set period: %w",err)}
 if err=tx.Commit(ctx);err!=nil{return nil,fmt.Errorf("commit version timing-set period: %w",err)}
 return &item,nil
}


// DeleteTimetableTimingSetPeriod removes an unused period from a draft version only.
func (r *AcademicRepository) DeleteTimetableTimingSetPeriod(ctx context.Context, actorID, schoolID, yearID, versionID, timingSetID, periodID int64) error {
	if r == nil || r.db == nil { return ErrTimetableAccessDenied }
	if actorID <= 0 || schoolID <= 0 || yearID <= 0 || versionID <= 0 || timingSetID <= 0 || periodID <= 0 { return ErrInvalidTimetableInput }
	tx, err := r.db.Begin(ctx)
	if err != nil { return fmt.Errorf("begin version period deletion: %w", err) }
	defer func() { _ = tx.Rollback(ctx) }()
	if err := timetableAuthorize(ctx, tx, actorID, schoolID, "timetable.manage"); err != nil { return err }
	timezone, _, calendarErr := attendanceCalendarSnapshot(ctx, time.Now().UTC())
	if calendarErr != nil { return calendarErr }
	if err := lockSchoolScheduleWriteAndVerifyTimezone(ctx, tx, schoolID, timezone); err != nil { return err }
	if err := lockTimetablePeriodSet(ctx, tx, schoolID, yearID); err != nil { return err }

	var lockedVersionID int64
	err = tx.QueryRow(ctx, `SELECT v.id
		FROM public.timetable_versions v
		JOIN public.timetable_timing_sets ts ON ts.timetable_version_id=v.id
		 AND ts.school_id=v.school_id AND ts.academic_year_id=v.academic_year_id
		WHERE v.id=$1 AND v.school_id=$2 AND v.academic_year_id=$3
		 AND v.status='draft' AND ts.id=$4
		FOR UPDATE OF v, ts`, versionID, schoolID, yearID, timingSetID).Scan(&lockedVersionID)
	if err != nil { return timetableWriteError(err) }

	var lockedPeriodID int64
	err = tx.QueryRow(ctx, `SELECT id FROM public.timetable_periods
		WHERE id=$1 AND school_id=$2 AND academic_year_id=$3 AND timing_set_id=$4
		FOR UPDATE`, periodID, schoolID, yearID, timingSetID).Scan(&lockedPeriodID)
	if err != nil { return timetableWriteError(err) }

	var inUse bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS(
		SELECT 1 FROM public.timetable_entries
		WHERE school_id=$1 AND academic_year_id=$2 AND period_id=$3
	)`, schoolID, yearID, periodID).Scan(&inUse); err != nil {
		return fmt.Errorf("check timetable period dependencies: %w", err)
	}
	if inUse { return ErrTimetablePeriodInUse }

	tag, err := tx.Exec(ctx, `DELETE FROM public.timetable_periods
		WHERE id=$1 AND school_id=$2 AND academic_year_id=$3 AND timing_set_id=$4`,
		periodID, schoolID, yearID, timingSetID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" { return ErrTimetablePeriodInUse }
		return timetableWriteError(err)
	}
	if tag.RowsAffected() == 0 { return ErrTimetableNotFound }
	if _, err = tx.Exec(ctx, `INSERT INTO public.audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
		VALUES($1,$2,'school.timetable.timing_set_period.deleted','timetable_period',$3,'success',
		jsonb_build_object('academic_year_id',$4::bigint,'version_id',$5::bigint,'timing_set_id',$6::bigint))`,
		actorID, schoolID, fmt.Sprint(periodID), yearID, versionID, timingSetID); err != nil {
		return fmt.Errorf("audit version period deletion: %w", err)
	}
	if err = tx.Commit(ctx); err != nil { return fmt.Errorf("commit version period deletion: %w", err) }
	return nil
}

// ReorderTimetablePeriod atomically swaps a period with its adjacent neighbour.
func (r *AcademicRepository) ReorderTimetablePeriod(ctx context.Context, actorID, schoolID, yearID, periodID int64, direction string) ([]TimetablePeriod, error) {
	if r == nil || r.db == nil { return nil, ErrTimetableAccessDenied }
	if yearID <= 0 || periodID <= 0 || (direction != "up" && direction != "down") { return nil, ErrInvalidTimetableInput }

	tx, err := r.db.Begin(ctx)
	if err != nil { return nil, fmt.Errorf("begin timetable period reorder: %w", err) }
	defer func() { _ = tx.Rollback(ctx) }()
	if err := timetableAuthorize(ctx, tx, actorID, schoolID, "timetable.manage"); err != nil { return nil, err }
	timezone, today, calendarErr := attendanceCalendarSnapshot(ctx, time.Now().UTC())
	if calendarErr != nil { return nil, calendarErr }
	if err := lockSchoolScheduleWriteAndVerifyTimezone(ctx, tx, schoolID, timezone); err != nil { return nil, err }
	if err := lockTimetablePeriodSet(ctx, tx, schoolID, yearID); err != nil { return nil, err }

	// Lock recurring entries first, in the same order as period edits and
	// substitution creation, then lock the period rows in a stable order.
	var targetNumber int
	if err = tx.QueryRow(ctx, `SELECT period_number FROM timetable_periods WHERE id=$1 AND school_id=$2 AND academic_year_id=$3 AND timing_set_id IS NULL`, periodID, schoolID, yearID).Scan(&targetNumber); err != nil {
		return nil, timetableWriteError(err)
	}
	var neighbourID int64
	var neighbourNumber int
	operator, order := "<", "DESC"
	if direction == "down" { operator, order = ">", "ASC" }
	query := fmt.Sprintf(`SELECT id,period_number FROM timetable_periods
		WHERE school_id=$1 AND academic_year_id=$2 AND timing_set_id IS NULL AND period_number %s $3
		ORDER BY period_number %s,id %s LIMIT 1`, operator, order, order)
	if err = tx.QueryRow(ctx, query, schoolID, yearID, targetNumber).Scan(&neighbourID, &neighbourNumber); err != nil {
		if errors.Is(err, pgx.ErrNoRows) { return nil, ErrTimetablePeriodBoundary }
		return nil, fmt.Errorf("find adjacent timetable period: %w", err)
	}

	lockedEntries, lockErr := tx.Query(ctx, `SELECT id FROM timetable_entries
		WHERE school_id=$1 AND academic_year_id=$2 AND period_id=ANY($3::bigint[]) AND timetable_version_id IS NULL
		ORDER BY id FOR UPDATE`, schoolID, yearID, []int64{periodID, neighbourID})
	if lockErr != nil { return nil, fmt.Errorf("lock timetable entries before period reorder: %w", lockErr) }
	for lockedEntries.Next() {
		var entryID int64
		if scanErr := lockedEntries.Scan(&entryID); scanErr != nil { lockedEntries.Close(); return nil, fmt.Errorf("scan timetable entry lock: %w", scanErr) }
	}
	if lockErr = lockedEntries.Err(); lockErr != nil { lockedEntries.Close(); return nil, fmt.Errorf("iterate timetable entry locks: %w", lockErr) }
	lockedEntries.Close()

	rows, err := tx.Query(ctx, `SELECT id,period_number FROM timetable_periods
		WHERE school_id=$1 AND academic_year_id=$2 AND id=ANY($3::bigint[]) AND timing_set_id IS NULL
		ORDER BY id FOR UPDATE`, schoolID, yearID, []int64{periodID, neighbourID})
	if err != nil { return nil, fmt.Errorf("lock timetable periods: %w", err) }
	locked := map[int64]int{}
	for rows.Next() { var id int64; var number int; if err := rows.Scan(&id,&number); err != nil { rows.Close(); return nil, err }; locked[id]=number }
	if err := rows.Err(); err != nil { rows.Close(); return nil, err }
	rows.Close()
	if len(locked) != 2 || locked[periodID] != targetNumber || locked[neighbourID] != neighbourNumber { return nil, ErrTimetableConflict }

	var hasActiveSubstitution bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS(
		SELECT 1 FROM staff_substitutions ss
		JOIN timetable_entries te ON te.id=ss.timetable_entry_id AND te.school_id=ss.school_id
		WHERE ss.school_id=$1 AND te.academic_year_id=$2 AND te.period_id=ANY($3::bigint[])
		  AND ss.status='active'
		  AND ss.cover_date >= $4::date
	)`, schoolID, yearID, []int64{periodID,neighbourID}, today).Scan(&hasActiveSubstitution); err != nil {
		return nil, fmt.Errorf("check active substitutions before period reorder: %w", err)
	}
	if hasActiveSubstitution { return nil, ErrTimetableSubstitutionConflict }

	var temporaryNumber int
	if err = tx.QueryRow(ctx, `SELECT COALESCE(MAX(period_number),0)+1 FROM timetable_periods WHERE school_id=$1 AND academic_year_id=$2 AND timing_set_id IS NULL`, schoolID, yearID).Scan(&temporaryNumber); err != nil {
		return nil, fmt.Errorf("allocate temporary period number: %w", err)
	}
	if _, err = tx.Exec(ctx, `UPDATE timetable_periods SET period_number=$4,updated_at=NOW() WHERE id=$1 AND school_id=$2 AND academic_year_id=$3 AND timing_set_id IS NULL AND timing_set_id IS NULL`, periodID,schoolID,yearID,temporaryNumber); err != nil { return nil, timetableWriteError(err) }
	if _, err = tx.Exec(ctx, `UPDATE timetable_periods SET period_number=$4,updated_at=NOW() WHERE id=$1 AND school_id=$2 AND academic_year_id=$3 AND timing_set_id IS NULL`, neighbourID,schoolID,yearID,targetNumber); err != nil { return nil, timetableWriteError(err) }
	if _, err = tx.Exec(ctx, `UPDATE timetable_periods SET period_number=$4,updated_at=NOW() WHERE id=$1 AND school_id=$2 AND academic_year_id=$3 AND timing_set_id IS NULL`, periodID,schoolID,yearID,neighbourNumber); err != nil { return nil, timetableWriteError(err) }

	if _, err = tx.Exec(ctx, `INSERT INTO audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
		VALUES($1,$2,'school.timetable.period.reordered','timetable_period',$3,'success',
		jsonb_build_object('academic_year_id',$4::bigint,'swapped_with_period_id',$5::bigint,'from_period_number',$6::integer,'to_period_number',$7::integer,'direction',$8::text))`,
		actorID,schoolID,fmt.Sprint(periodID),yearID,neighbourID,targetNumber,neighbourNumber,direction); err != nil {
		return nil, fmt.Errorf("audit timetable period reorder: %w", err)
	}
	if err = tx.Commit(ctx); err != nil { return nil, fmt.Errorf("commit timetable period reorder: %w", err) }

	items, err := r.ListTimetablePeriods(ctx,actorID,schoolID,yearID)
	if err != nil { return nil, err }
	return items,nil
}


 // ReorderTimetableTimingSetPeriod atomically swaps adjacent periods inside one draft version timing set.
func (r *AcademicRepository) ReorderTimetableTimingSetPeriod(
 ctx context.Context, actorID, schoolID, yearID, versionID, timingSetID, periodID int64, direction string,
) ([]TimetablePeriod, error) {
 if r == nil || r.db == nil { return nil, ErrTimetableAccessDenied }
 if actorID <= 0 || schoolID <= 0 || yearID <= 0 || versionID <= 0 || timingSetID <= 0 || periodID <= 0 ||
  (direction != "up" && direction != "down") {
  return nil, ErrInvalidTimetableInput
 }
 tx, err := r.db.Begin(ctx)
 if err != nil { return nil, fmt.Errorf("begin version timing-set period reorder: %w", err) }
 defer func() { _ = tx.Rollback(ctx) }()
 if err := timetableAuthorize(ctx, tx, actorID, schoolID, "timetable.manage"); err != nil { return nil, err }
 timezone, today, calendarErr := attendanceCalendarSnapshot(ctx, time.Now().UTC())
 if calendarErr != nil { return nil, calendarErr }
 if err := lockSchoolScheduleWriteAndVerifyTimezone(ctx, tx, schoolID, timezone); err != nil { return nil, err }
 if err := lockTimetablePeriodSet(ctx, tx, schoolID, yearID); err != nil { return nil, err }

 // Keep the same version/timing-set lock prefix as draft period create/edit.
 var lockedVersionID int64
 if err := tx.QueryRow(ctx, `SELECT v.id
  FROM public.timetable_versions v
  JOIN public.timetable_timing_sets ts
    ON ts.timetable_version_id=v.id AND ts.school_id=v.school_id AND ts.academic_year_id=v.academic_year_id
  WHERE v.id=$1 AND v.school_id=$2 AND v.academic_year_id=$3
    AND v.status='draft' AND ts.id=$4
  FOR UPDATE OF v,ts`, versionID, schoolID, yearID, timingSetID).Scan(&lockedVersionID); err != nil {
  return nil, timetableWriteError(err)
 }

 var targetNumber int
 if err := tx.QueryRow(ctx, `SELECT period_number FROM public.timetable_periods
  WHERE id=$1 AND school_id=$2 AND academic_year_id=$3 AND timing_set_id=$4`,
  periodID, schoolID, yearID, timingSetID).Scan(&targetNumber); err != nil {
  return nil, timetableWriteError(err)
 }
 operator, order := "<", "DESC"
 if direction == "down" { operator, order = ">", "ASC" }
 query := fmt.Sprintf(`SELECT id,period_number FROM public.timetable_periods
  WHERE school_id=$1 AND academic_year_id=$2 AND timing_set_id=$3 AND period_number %s $4
  ORDER BY period_number %s,id %s LIMIT 1`, operator, order, order)
 var neighbourID int64
 var neighbourNumber int
 if err := tx.QueryRow(ctx, query, schoolID, yearID, timingSetID, targetNumber).Scan(&neighbourID, &neighbourNumber); err != nil {
  if errors.Is(err, pgx.ErrNoRows) { return nil, ErrTimetablePeriodBoundary }
  return nil, fmt.Errorf("find adjacent version timing-set period: %w", err)
 }

 // Lock dependent version entries before period rows, matching the existing
 // period-edit and substitution writer lock order.
 lockedEntries, lockErr := tx.Query(ctx, `SELECT id FROM public.timetable_entries
  WHERE school_id=$1 AND academic_year_id=$2 AND timetable_version_id=$3
    AND period_id=ANY($4::bigint[])
  ORDER BY id FOR UPDATE`, schoolID, yearID, versionID, []int64{periodID, neighbourID})
 if lockErr != nil { return nil, fmt.Errorf("lock version entries before period reorder: %w", lockErr) }
 for lockedEntries.Next() {
  var entryID int64
  if scanErr := lockedEntries.Scan(&entryID); scanErr != nil {
   lockedEntries.Close()
   return nil, fmt.Errorf("scan version entry lock: %w", scanErr)
  }
 }
 if lockErr = lockedEntries.Err(); lockErr != nil {
  lockedEntries.Close()
  return nil, fmt.Errorf("iterate version entry locks: %w", lockErr)
 }
 lockedEntries.Close()

 rows, err := tx.Query(ctx, `SELECT id,period_number FROM public.timetable_periods
  WHERE school_id=$1 AND academic_year_id=$2 AND timing_set_id=$3
    AND id=ANY($4::bigint[])
  ORDER BY id FOR UPDATE`, schoolID, yearID, timingSetID, []int64{periodID, neighbourID})
 if err != nil { return nil, fmt.Errorf("lock version timing-set periods: %w", err) }
 locked := map[int64]int{}
 for rows.Next() {
  var id int64
  var number int
  if err := rows.Scan(&id, &number); err != nil { rows.Close(); return nil, err }
  locked[id] = number
 }
 if err := rows.Err(); err != nil { rows.Close(); return nil, err }
 rows.Close()
 if len(locked) != 2 || locked[periodID] != targetNumber || locked[neighbourID] != neighbourNumber {
  return nil, ErrTimetableConflict
 }

 var hasActiveSubstitution bool
 if err := tx.QueryRow(ctx, `SELECT EXISTS(
  SELECT 1 FROM public.staff_substitutions ss
  JOIN public.timetable_entries te
    ON te.id=ss.timetable_entry_id AND te.school_id=ss.school_id
  WHERE ss.school_id=$1 AND te.academic_year_id=$2
    AND te.timetable_version_id=$3 AND te.period_id=ANY($4::bigint[])
    AND ss.status='active' AND ss.cover_date >= $5::date
 )`, schoolID, yearID, versionID, []int64{periodID, neighbourID}, today).Scan(&hasActiveSubstitution); err != nil {
  return nil, fmt.Errorf("check active substitutions before version period reorder: %w", err)
 }
 if hasActiveSubstitution { return nil, ErrTimetableSubstitutionConflict }

 var temporaryNumber int
 if err := tx.QueryRow(ctx, `SELECT COALESCE(MAX(period_number),0)+1
  FROM public.timetable_periods
  WHERE school_id=$1 AND academic_year_id=$2 AND timing_set_id=$3`,
  schoolID, yearID, timingSetID).Scan(&temporaryNumber); err != nil {
  return nil, fmt.Errorf("allocate temporary version period number: %w", err)
 }
 if _, err := tx.Exec(ctx, `UPDATE public.timetable_periods
  SET period_number=$5,updated_at=statement_timestamp()
  WHERE id=$1 AND school_id=$2 AND academic_year_id=$3 AND timing_set_id=$4`,
  periodID, schoolID, yearID, timingSetID, temporaryNumber); err != nil {
  return nil, timetableWriteError(err)
 }
 if _, err := tx.Exec(ctx, `UPDATE public.timetable_periods
  SET period_number=$5,updated_at=statement_timestamp()
  WHERE id=$1 AND school_id=$2 AND academic_year_id=$3 AND timing_set_id=$4`,
  neighbourID, schoolID, yearID, timingSetID, targetNumber); err != nil {
  return nil, timetableWriteError(err)
 }
 if _, err := tx.Exec(ctx, `UPDATE public.timetable_periods
  SET period_number=$5,updated_at=statement_timestamp()
  WHERE id=$1 AND school_id=$2 AND academic_year_id=$3 AND timing_set_id=$4`,
  periodID, schoolID, yearID, timingSetID, neighbourNumber); err != nil {
  return nil, timetableWriteError(err)
 }
 if _, err := tx.Exec(ctx, `INSERT INTO public.audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
  VALUES($1,$2,'school.timetable.timing_set_period.reordered','timetable_period',$3,'success',
   jsonb_build_object('academic_year_id',$4::bigint,'version_id',$5::bigint,'timing_set_id',$6::bigint,
    'swapped_with_period_id',$7::bigint,'from_period_number',$8::integer,'to_period_number',$9::integer,'direction',$10::text))`,
  actorID, schoolID, fmt.Sprint(periodID), yearID, versionID, timingSetID, neighbourID, targetNumber, neighbourNumber, direction); err != nil {
  return nil, fmt.Errorf("audit version timing-set period reorder: %w", err)
 }
 if err := tx.Commit(ctx); err != nil { return nil, fmt.Errorf("commit version timing-set period reorder: %w", err) }
 return r.ListTimetableVersionPeriods(ctx, actorID, schoolID, yearID, versionID)
}


const timetableEntryColumns = `te.id,te.school_id,te.academic_year_id,te.section_id,s.name,c.name,
	te.subject_id,sub.name,te.teacher_principal_id,u.username,te.teacher_subject_assignment_id,
	te.period_id,p.period_number,p.name,to_char(p.starts_at,'HH24:MI'),to_char(p.ends_at,'HH24:MI'),
	te.day_of_week,te.room,
	EXISTS(SELECT 1 FROM staff_substitutions ss WHERE ss.timetable_entry_id=te.id AND ss.school_id=te.school_id),
	te.created_by_principal_id,te.updated_by_principal_id,te.created_at,te.updated_at`


type TimetableEntryOptionsPage struct { Items []TimetableEntry; Total int }
func (r *AcademicRepository) ListTimetableEntryOptions(ctx context.Context, actorID, schoolID, yearID int64, search string, page, pageSize int, entryID int64) (TimetableEntryOptionsPage, error) {
	empty := TimetableEntryOptionsPage{Items: []TimetableEntry{}}
	search = strings.TrimSpace(search)
	if r == nil || r.db == nil || yearID <= 0 || page < 1 || page > 1000000 || pageSize < 1 || pageSize > 100 || entryID < 0 || len(search) > 100 { return empty, ErrInvalidTimetableInput }
	if err := timetableAuthorize(ctx, r.db, actorID, schoolID, "timetable.read"); err != nil { return empty, err }
	teacherOnly, err := isTeacherWithoutSchoolAdmin(ctx, r.db, actorID, schoolID)
	if err != nil { return empty, fmt.Errorf("check timetable teacher boundary: %w", err) }
	if teacherOnly { eligible, e := isActiveTeachingStaff(ctx, r.db, actorID, schoolID); if e != nil { return empty, e }; if !eligible { return empty, ErrTimetableAccessDenied } }
	pattern := "%" + search + "%"
	const joins = ` FROM timetable_entries te
		JOIN sections s ON s.id=te.section_id AND s.school_id=te.school_id AND s.academic_year_id=te.academic_year_id
		JOIN classes c ON c.id=s.class_id AND c.school_id=s.school_id
		JOIN subjects sub ON sub.id=te.subject_id AND sub.school_id=te.school_id
		JOIN users u ON u.principal_id=te.teacher_principal_id AND u.school_id=te.school_id
		JOIN timetable_periods p ON p.id=te.period_id AND p.school_id=te.school_id AND p.academic_year_id=te.academic_year_id
		WHERE te.school_id=$1 AND te.academic_year_id=$2 AND te.timetable_version_id IS NULL
		  AND ($3='' OR concat_ws(' ',c.name,s.name,sub.name,u.username,p.name) ILIKE $4)
		  AND (NOT $5 OR te.teacher_principal_id=$6)
		  AND ($7=0 OR te.id=$7)`
	var total int
	if err := r.db.QueryRow(ctx, "SELECT COUNT(*)"+joins, schoolID, yearID, search, pattern, teacherOnly, actorID, entryID).Scan(&total); err != nil { return empty, fmt.Errorf("count timetable lesson options: %w", err) }
	offset := (page - 1) * pageSize
	rows, err := r.db.Query(ctx, `SELECT `+timetableEntryColumns+joins+` ORDER BY te.day_of_week,p.period_number,s.display_order,s.name LIMIT $8 OFFSET $9`, schoolID, yearID, search, pattern, teacherOnly, actorID, entryID, pageSize, offset)
	if err != nil { return empty, fmt.Errorf("list timetable lesson options: %w", err) }
	defer rows.Close()
	items := make([]TimetableEntry, 0, pageSize)
	for rows.Next() {
		var v TimetableEntry
		if err := rows.Scan(&v.ID,&v.SchoolID,&v.AcademicYearID,&v.SectionID,&v.SectionName,&v.ClassName,&v.SubjectID,&v.SubjectName,&v.TeacherPrincipalID,&v.TeacherUsername,&v.TeacherSubjectAssignmentID,&v.PeriodID,&v.PeriodNumber,&v.PeriodName,&v.StartsAt,&v.EndsAt,&v.DayOfWeek,&v.Room,&v.HasSubstitutionHistory,&v.CreatedByPrincipalID,&v.UpdatedByPrincipalID,&v.CreatedAt,&v.UpdatedAt); err != nil { return empty, fmt.Errorf("scan timetable lesson option: %w", err) }
		items = append(items, v)
	}
	if err := rows.Err(); err != nil { return empty, fmt.Errorf("iterate timetable lesson options: %w", err) }
	return TimetableEntryOptionsPage{Items: items, Total: total}, nil
}

func (r *AcademicRepository) ListTimetableEntries(ctx context.Context, actorID, schoolID, yearID, sectionID, teacherID int64) ([]TimetableEntry, error) {
	if r == nil || r.db == nil || yearID <= 0 || sectionID < 0 || teacherID < 0 { return nil, ErrInvalidTimetableInput }
	if err := timetableAuthorize(ctx, r.db, actorID, schoolID, "timetable.read"); err != nil { return nil, err }
	teacherOnly, err := isTeacherWithoutSchoolAdmin(ctx, r.db, actorID, schoolID)
	if err != nil { return nil, fmt.Errorf("check timetable teacher boundary: %w", err) }
	if teacherOnly {
		eligible, eligibilityErr := isActiveTeachingStaff(ctx, r.db, actorID, schoolID)
		if eligibilityErr != nil { return nil, eligibilityErr }
		if !eligible { return nil, ErrTimetableAccessDenied }
	}
	rows, err := r.db.Query(ctx, `SELECT `+timetableEntryColumns+`
		FROM timetable_entries te
		JOIN sections s ON s.id=te.section_id AND s.school_id=te.school_id AND s.academic_year_id=te.academic_year_id
		JOIN classes c ON c.id=s.class_id AND c.school_id=s.school_id
		JOIN subjects sub ON sub.id=te.subject_id AND sub.school_id=te.school_id
		JOIN users u ON u.principal_id=te.teacher_principal_id AND u.school_id=te.school_id
		JOIN timetable_periods p ON p.id=te.period_id AND p.school_id=te.school_id AND p.academic_year_id=te.academic_year_id
		WHERE te.school_id=$1 AND te.academic_year_id=$2 AND te.timetable_version_id IS NULL AND ($3=0 OR te.section_id=$3)
		  AND ($4=0 OR (te.teacher_principal_id=$4 AND EXISTS (
			SELECT 1 FROM staff_profiles sp
			WHERE sp.principal_id=te.teacher_principal_id AND sp.school_id=te.school_id
			  AND sp.staff_type='teaching' AND sp.employment_status='active'
		  )))
		  AND (NOT $5 OR te.teacher_principal_id=$6)
		ORDER BY te.day_of_week,p.period_number,s.display_order,s.name`,schoolID,yearID,sectionID,teacherID,teacherOnly,actorID)
	if err != nil { return nil, fmt.Errorf("list timetable entries: %w", err) }
	defer rows.Close()
	items := make([]TimetableEntry,0)
	for rows.Next() {
		var v TimetableEntry
		if err := rows.Scan(&v.ID,&v.SchoolID,&v.AcademicYearID,&v.SectionID,&v.SectionName,&v.ClassName,
			&v.SubjectID,&v.SubjectName,&v.TeacherPrincipalID,&v.TeacherUsername,&v.TeacherSubjectAssignmentID,
			&v.PeriodID,&v.PeriodNumber,&v.PeriodName,&v.StartsAt,&v.EndsAt,&v.DayOfWeek,&v.Room,&v.HasSubstitutionHistory,
			&v.CreatedByPrincipalID,&v.UpdatedByPrincipalID,&v.CreatedAt,&v.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan timetable entry: %w", err)
		}
		items=append(items,v)
	}
	if err:=rows.Err();err!=nil{return nil,fmt.Errorf("iterate timetable entries: %w",err)}
	return items,nil
}

type TeacherWorkloadReportRow struct {
	TeacherPrincipalID int64 `json:"teacher_principal_id"`
	TeacherName string `json:"teacher_name"`
	EmployeeCode string `json:"employee_code"`
	Designation string `json:"designation"`
	EmploymentStatus string `json:"employment_status"`
	LoginStatus string `json:"login_status"`
	DayOfWeek int `json:"day_of_week"`
	ScheduledPeriods int `json:"scheduled_periods"`
	DistinctSections int `json:"distinct_sections"`
	DistinctSubjects int `json:"distinct_subjects"`
	FirstPeriod *int `json:"first_period,omitempty"`
	LastPeriod *int `json:"last_period,omitempty"`
}

func (r *AcademicRepository) ListTeacherWorkloadReport(ctx context.Context, actorID, schoolID, yearID int64) ([]TeacherWorkloadReportRow, error) {
	if r == nil || r.db == nil || yearID <= 0 {
		return nil, ErrInvalidTimetableInput
	}
	if err := timetableAuthorize(ctx, r.db, actorID, schoolID, "timetable.read"); err != nil {
		return nil, err
	}
	var yearExists bool
	if err := r.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM academic_years WHERE id=$1 AND school_id=$2)`, yearID, schoolID).Scan(&yearExists); err != nil {
		return nil, fmt.Errorf("validate workload academic year: %w", err)
	}
	if !yearExists {
		return nil, ErrTimetableNotFound
	}
	teacherOnly, err := isTeacherWithoutSchoolAdmin(ctx, r.db, actorID, schoolID)
	if err != nil {
		return nil, fmt.Errorf("check workload teacher boundary: %w", err)
	}
	if teacherOnly {
		eligible, eligibilityErr := isActiveTeachingStaff(ctx, r.db, actorID, schoolID)
		if eligibilityErr != nil { return nil, eligibilityErr }
		if !eligible { return nil, ErrTimetableAccessDenied }
	}
	_, schoolToday, calendarErr := attendanceCalendarSnapshot(ctx, time.Now().UTC())
	if calendarErr != nil { return nil, calendarErr }
	operationalWeek, err := listOperationalTimetableWeek(ctx, r.db, schoolID, yearID, 0, schoolToday)
	if err != nil {
		return nil, fmt.Errorf("load effective timetable for teacher workload report: %w", err)
	}

	staffRows, err := r.db.Query(ctx, `
		SELECT sp.principal_id,sp.full_name,COALESCE(sp.employee_code,''),COALESCE(sp.designation,''),
		       sp.employment_status,ap.status
		FROM staff_profiles sp
		JOIN users u ON u.principal_id=sp.principal_id AND u.school_id=sp.school_id
		JOIN auth_principals ap ON ap.id=sp.principal_id AND ap.principal_type='staff'
		WHERE sp.school_id=$1 AND (NOT $2 OR sp.principal_id=$3)
		ORDER BY lower(sp.full_name),sp.principal_id
	`, schoolID, teacherOnly, actorID)
	if err != nil { return nil, fmt.Errorf("list staff for effective teacher workload report: %w", err) }
	type teacherDayKey struct { teacherID int64; day int }
	type teacherDayAggregate struct {
		row TeacherWorkloadReportRow
		sections map[int64]struct{}
		subjects map[int64]struct{}
	}
	staff := make([]TeacherWorkloadReportRow, 0)
	staffByID := make(map[int64]TeacherWorkloadReportRow)
	for staffRows.Next() {
		var item TeacherWorkloadReportRow
		if err := staffRows.Scan(&item.TeacherPrincipalID,&item.TeacherName,&item.EmployeeCode,&item.Designation,&item.EmploymentStatus,&item.LoginStatus); err != nil {
			staffRows.Close()
			return nil, fmt.Errorf("scan workload staff row: %w", err)
		}
		staff = append(staff, item)
		staffByID[item.TeacherPrincipalID] = item
	}
	if err := staffRows.Err(); err != nil { staffRows.Close(); return nil, fmt.Errorf("iterate workload staff rows: %w", err) }
	staffRows.Close()

	aggregates := make(map[teacherDayKey]*teacherDayAggregate)
	for _, entry := range operationalWeek.Entries {
		if _, included := staffByID[entry.TeacherPrincipalID]; !included { continue }
		key := teacherDayKey{teacherID: entry.TeacherPrincipalID, day: entry.DayOfWeek}
		aggregate := aggregates[key]
		if aggregate == nil {
			base := staffByID[entry.TeacherPrincipalID]
			base.DayOfWeek = entry.DayOfWeek
			aggregate = &teacherDayAggregate{row: base, sections: make(map[int64]struct{}), subjects: make(map[int64]struct{})}
			aggregates[key] = aggregate
		}
		aggregate.row.ScheduledPeriods++
		aggregate.sections[entry.SectionID] = struct{}{}
		aggregate.subjects[entry.SubjectID] = struct{}{}
		if aggregate.row.FirstPeriod == nil || entry.PeriodNumber < *aggregate.row.FirstPeriod {
			value := entry.PeriodNumber
			aggregate.row.FirstPeriod = &value
		}
		if aggregate.row.LastPeriod == nil || entry.PeriodNumber > *aggregate.row.LastPeriod {
			value := entry.PeriodNumber
			aggregate.row.LastPeriod = &value
		}
	}
	result := make([]TeacherWorkloadReportRow, 0)
	for _, teacher := range staff {
		days := make([]int, 0)
		for key := range aggregates {
			if key.teacherID == teacher.TeacherPrincipalID { days = append(days, key.day) }
		}
		sort.Ints(days)
		if len(days) == 0 {
			teacher.DayOfWeek = 0
			result = append(result, teacher)
			continue
		}
		for _, day := range days {
			aggregate := aggregates[teacherDayKey{teacherID: teacher.TeacherPrincipalID, day: day}]
			aggregate.row.DistinctSections = len(aggregate.sections)
			aggregate.row.DistinctSubjects = len(aggregate.subjects)
			result = append(result, aggregate.row)
		}
	}
	return result, nil
}

func (r *AcademicRepository) SaveTimetableEntry(ctx context.Context, actorID, schoolID, id, yearID, sectionID, subjectID, teacherID, assignmentID, periodID int64, day int, room *string) (*TimetableEntry,error) {
	if r==nil||r.db==nil{return nil,ErrTimetableAccessDenied}

	tx,err:=r.db.Begin(ctx);if err!=nil{return nil,fmt.Errorf("begin timetable entry save: %w",err)}
	defer func(){_=tx.Rollback(ctx)}()
	if err:=timetableAuthorize(ctx,tx,actorID,schoolID,"timetable.manage");err!=nil{return nil,err}
	timezone, _, calendarErr := attendanceCalendarSnapshot(ctx, time.Now().UTC())
	if calendarErr != nil { return nil, calendarErr }
	if err := lockSchoolScheduleWriteAndVerifyTimezone(ctx, tx, schoolID, timezone); err != nil { return nil, err }
	if yearID<=0||sectionID<=0||subjectID<=0||teacherID<=0||assignmentID<=0||periodID<=0||day<1||day>7{return nil,ErrInvalidTimetableInput}
	if room!=nil { v:=strings.TrimSpace(*room);if len([]rune(v))>80{return nil,ErrInvalidTimetableInput};if v==""{room=nil}else{room=&v} }
	var v TimetableEntry
	if id==0 {
		err=tx.QueryRow(ctx,`INSERT INTO timetable_entries
			(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,teacher_subject_assignment_id,period_id,day_of_week,room,created_by_principal_id,updated_by_principal_id)
			VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$10) RETURNING id`,
			schoolID,yearID,sectionID,subjectID,teacherID,assignmentID,periodID,day,room,actorID).Scan(&v.ID)
	} else {
		err=tx.QueryRow(ctx,`UPDATE timetable_entries SET section_id=$3,subject_id=$4,teacher_principal_id=$5,teacher_subject_assignment_id=$6,period_id=$7,day_of_week=$8,room=$9,updated_by_principal_id=$10,updated_at=NOW()
			WHERE id=$1 AND school_id=$2 AND academic_year_id=$11 AND timetable_version_id IS NULL RETURNING id`,
			id,schoolID,sectionID,subjectID,teacherID,assignmentID,periodID,day,room,actorID,yearID).Scan(&v.ID)
	}
	if err!=nil{return nil,timetableWriteError(err)}
	action:="school.timetable.entry.created";if id!=0{action="school.timetable.entry.updated"}
	if _,err=tx.Exec(ctx,`INSERT INTO audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
		VALUES($1,$2,$3,'timetable_entry',$4,'success',jsonb_build_object('academic_year_id',$5::bigint,'section_id',$6::bigint,'day_of_week',$7::integer,'period_id',$8::bigint))`,
		actorID,schoolID,action,fmt.Sprint(v.ID),yearID,sectionID,day,periodID);err!=nil{return nil,fmt.Errorf("audit timetable entry: %w",err)}
	if err=tx.Commit(ctx);err!=nil{return nil,fmt.Errorf("commit timetable entry: %w",err)}
	return r.getTimetableEntry(ctx,schoolID,yearID,v.ID)
}


func (r *AcademicRepository) ListTimetableVersionEntries(ctx context.Context,actorID,schoolID,yearID,versionID int64)([]TimetableEntry,error){
 if r==nil||r.db==nil||actorID<=0||schoolID<=0||yearID<=0||versionID<=0{return nil,ErrInvalidTimetableInput}
 if err:=timetableAuthorize(ctx,r.db,actorID,schoolID,"timetable.read");err!=nil{return nil,err}
 var exists bool
 if err:=r.db.QueryRow(ctx,"SELECT EXISTS(SELECT 1 FROM public.timetable_versions WHERE id=$1 AND school_id=$2 AND academic_year_id=$3)",versionID,schoolID,yearID).Scan(&exists);err!=nil{return nil,fmt.Errorf("verify timetable entry version: %w",err)}
 if !exists{return nil,ErrTimetableNotFound}
 teacherOnly,err:=isTeacherWithoutSchoolAdmin(ctx,r.db,actorID,schoolID);if err!=nil{return nil,fmt.Errorf("check version timetable teacher boundary: %w",err)}
 if teacherOnly{eligible,e:=isActiveTeachingStaff(ctx,r.db,actorID,schoolID);if e!=nil{return nil,e};if !eligible{return nil,ErrTimetableAccessDenied}}
 rows,err:=r.db.Query(ctx,`SELECT `+timetableEntryColumns+`,te.timetable_version_id
  FROM public.timetable_entries te
  JOIN public.sections s ON s.id=te.section_id AND s.school_id=te.school_id AND s.academic_year_id=te.academic_year_id
  JOIN public.classes c ON c.id=s.class_id AND c.school_id=s.school_id
  JOIN public.subjects sub ON sub.id=te.subject_id AND sub.school_id=te.school_id
  JOIN public.users u ON u.principal_id=te.teacher_principal_id AND u.school_id=te.school_id
  JOIN public.timetable_periods p ON p.id=te.period_id AND p.school_id=te.school_id AND p.academic_year_id=te.academic_year_id
  WHERE te.school_id=$1 AND te.academic_year_id=$2 AND te.timetable_version_id=$3
    AND (NOT $4 OR te.teacher_principal_id=$5)
  ORDER BY te.day_of_week,p.period_number,s.display_order,s.name`,schoolID,yearID,versionID,teacherOnly,actorID)
 if err!=nil{return nil,fmt.Errorf("list timetable version entries: %w",err)}
 defer rows.Close()
 items:=make([]TimetableEntry,0)
 for rows.Next(){var v TimetableEntry;if err:=rows.Scan(&v.ID,&v.SchoolID,&v.AcademicYearID,&v.SectionID,&v.SectionName,&v.ClassName,&v.SubjectID,&v.SubjectName,&v.TeacherPrincipalID,&v.TeacherUsername,&v.TeacherSubjectAssignmentID,&v.PeriodID,&v.PeriodNumber,&v.PeriodName,&v.StartsAt,&v.EndsAt,&v.DayOfWeek,&v.Room,&v.HasSubstitutionHistory,&v.CreatedByPrincipalID,&v.UpdatedByPrincipalID,&v.CreatedAt,&v.UpdatedAt,&v.TimetableVersionID);err!=nil{return nil,fmt.Errorf("scan timetable version entry: %w",err)};items=append(items,v)}
 if err:=rows.Err();err!=nil{return nil,fmt.Errorf("iterate timetable version entries: %w",err)}
 return items,nil
}

func (r *AcademicRepository) SaveTimetableVersionEntry(ctx context.Context,actorID,schoolID,id,yearID,versionID,sectionID,assignmentID,periodID int64,day int,room *string)(*TimetableEntry,error){
 if r==nil||r.db==nil{return nil,ErrTimetableAccessDenied}
 if actorID<=0||schoolID<=0||yearID<=0||versionID<=0||sectionID<=0||assignmentID<=0||periodID<=0||day<1||day>7{return nil,ErrInvalidTimetableInput}
 if room!=nil{v:=strings.TrimSpace(*room);if len([]rune(v))>80{return nil,ErrInvalidTimetableInput};if v==""{room=nil}else{room=&v}}
 tx,err:=r.db.Begin(ctx);if err!=nil{return nil,fmt.Errorf("begin version timetable entry save: %w",err)}
 defer func(){_=tx.Rollback(ctx)}()
 if err:=timetableAuthorize(ctx,tx,actorID,schoolID,"timetable.manage");err!=nil{return nil,err}
 timezone,_,calendarErr:=attendanceCalendarSnapshot(ctx,time.Now().UTC());if calendarErr!=nil{return nil,calendarErr}
 if err:=lockSchoolScheduleWriteAndVerifyTimezone(ctx,tx,schoolID,timezone);err!=nil{return nil,err}
 var lockedVersionID int64
 if err:=tx.QueryRow(ctx,"SELECT id FROM public.timetable_versions WHERE id=$1 AND school_id=$2 AND academic_year_id=$3 AND status='draft' FOR UPDATE",versionID,schoolID,yearID).Scan(&lockedVersionID);err!=nil{return nil,timetableWriteError(err)}
 var subjectID,teacherID int64
 if err:=tx.QueryRow(ctx,"SELECT subject_id,teacher_principal_id FROM public.teacher_subject_assignments WHERE id=$1 AND school_id=$2 AND academic_year_id=$3 AND section_id=$4 AND revoked_at IS NULL FOR SHARE",assignmentID,schoolID,yearID,sectionID).Scan(&subjectID,&teacherID);err!=nil{return nil,timetableWriteError(err)}
 if id!=0{
  var lockedEntryID int64
  if err:=tx.QueryRow(ctx,"SELECT id FROM public.timetable_entries WHERE id=$1 AND school_id=$2 AND academic_year_id=$3 AND timetable_version_id=$4 FOR UPDATE",id,schoolID,yearID,versionID).Scan(&lockedEntryID);err!=nil{return nil,timetableWriteError(err)}
 }
 var entryID int64
 if id==0{
  err=tx.QueryRow(ctx,`INSERT INTO public.timetable_entries(school_id,academic_year_id,timetable_version_id,section_id,subject_id,teacher_principal_id,teacher_subject_assignment_id,period_id,day_of_week,room,created_by_principal_id,updated_by_principal_id)
   VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$11) RETURNING id`,schoolID,yearID,versionID,sectionID,subjectID,teacherID,assignmentID,periodID,day,room,actorID).Scan(&entryID)
 }else{
  err=tx.QueryRow(ctx,`UPDATE public.timetable_entries SET section_id=$4,subject_id=$5,teacher_principal_id=$6,teacher_subject_assignment_id=$7,period_id=$8,day_of_week=$9,room=$10,updated_by_principal_id=$11,updated_at=statement_timestamp()
   WHERE id=$1 AND school_id=$2 AND academic_year_id=$3 AND timetable_version_id=$12 RETURNING id`,id,schoolID,yearID,sectionID,subjectID,teacherID,assignmentID,periodID,day,room,actorID,versionID).Scan(&entryID)
 }
 if err!=nil{return nil,timetableWriteError(err)}
 action:="school.timetable.version_entry.created";if id!=0{action="school.timetable.version_entry.updated"}
 if _,err=tx.Exec(ctx,`INSERT INTO public.audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
  VALUES($1,$2,$3,'timetable_entry',$4,'success',jsonb_build_object('academic_year_id',$5::bigint,'version_id',$6::bigint,'section_id',$7::bigint,'day_of_week',$8::integer,'period_id',$9::bigint,'assignment_id',$10::bigint))`,
  actorID,schoolID,action,fmt.Sprint(entryID),yearID,versionID,sectionID,day,periodID,assignmentID);err!=nil{return nil,fmt.Errorf("audit timetable version entry: %w",err)}
 if err=tx.Commit(ctx);err!=nil{return nil,fmt.Errorf("commit timetable version entry: %w",err)}
 item,err:=r.getTimetableEntry(ctx,schoolID,yearID,entryID);if err!=nil{return nil,err}
 item.TimetableVersionID=&versionID
 return item,nil
}

func (r *AcademicRepository) DeleteTimetableVersionEntry(ctx context.Context,actorID,schoolID,yearID,versionID,entryID int64)error{
 if r==nil||r.db==nil{return ErrTimetableAccessDenied}
 if actorID<=0||schoolID<=0||yearID<=0||versionID<=0||entryID<=0{return ErrInvalidTimetableInput}
 tx,err:=r.db.Begin(ctx);if err!=nil{return fmt.Errorf("begin timetable version entry deletion: %w",err)}
 defer func(){_=tx.Rollback(ctx)}()
 if err:=timetableAuthorize(ctx,tx,actorID,schoolID,"timetable.manage");err!=nil{return err}
 timezone,_,calendarErr:=attendanceCalendarSnapshot(ctx,time.Now().UTC());if calendarErr!=nil{return calendarErr}
 if err:=lockSchoolScheduleWriteAndVerifyTimezone(ctx,tx,schoolID,timezone);err!=nil{return err}
 var lockedVersionID int64
 if err:=tx.QueryRow(ctx,"SELECT id FROM public.timetable_versions WHERE id=$1 AND school_id=$2 AND academic_year_id=$3 AND status='draft' FOR UPDATE",versionID,schoolID,yearID).Scan(&lockedVersionID);err!=nil{return timetableWriteError(err)}
 tag,err:=tx.Exec(ctx,"DELETE FROM public.timetable_entries WHERE id=$1 AND school_id=$2 AND academic_year_id=$3 AND timetable_version_id=$4",entryID,schoolID,yearID,versionID)
 if err!=nil{return timetableWriteError(err)}
 if tag.RowsAffected()==0{return ErrTimetableNotFound}
 if _,err=tx.Exec(ctx,`INSERT INTO public.audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
  VALUES($1,$2,'school.timetable.version_entry.deleted','timetable_entry',$3,'success',jsonb_build_object('academic_year_id',$4::bigint,'version_id',$5::bigint))`,actorID,schoolID,fmt.Sprint(entryID),yearID,versionID);err!=nil{return fmt.Errorf("audit timetable version entry deletion: %w",err)}
 if err=tx.Commit(ctx);err!=nil{return fmt.Errorf("commit timetable version entry deletion: %w",err)}
 return nil
}

func (r *AcademicRepository) DeleteTimetableEntry(ctx context.Context,actorID,schoolID,yearID,id int64)error{
	if r==nil||r.db==nil{return ErrTimetableAccessDenied}
	tx,err:=r.db.Begin(ctx);if err!=nil{return fmt.Errorf("begin timetable entry deletion: %w",err)}
	defer func(){_=tx.Rollback(ctx)}()
	if err:=timetableAuthorize(ctx,tx,actorID,schoolID,"timetable.manage");err!=nil{return err}
	timezone, _, calendarErr := attendanceCalendarSnapshot(ctx, time.Now().UTC())
	if calendarErr != nil { return calendarErr }
	if err := lockSchoolScheduleWriteAndVerifyTimezone(ctx, tx, schoolID, timezone); err != nil { return err }
	tag,err:=tx.Exec(ctx,`DELETE FROM timetable_entries WHERE id=$1 AND school_id=$2 AND academic_year_id=$3 AND timetable_version_id IS NULL`,id,schoolID,yearID)
	if err!=nil{return fmt.Errorf("delete timetable entry: %w",timetableWriteError(err))}
	if tag.RowsAffected()==0{return ErrTimetableNotFound}
	if _,err=tx.Exec(ctx,`INSERT INTO audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome)
		VALUES($1,$2,'school.timetable.entry.deleted','timetable_entry',$3,'success')`,actorID,schoolID,fmt.Sprint(id));err!=nil{return fmt.Errorf("audit timetable entry deletion: %w",err)}
	if err=tx.Commit(ctx);err!=nil{return fmt.Errorf("commit timetable entry deletion: %w",err)}
	return nil
}

func (r *AcademicRepository) getTimetableEntry(ctx context.Context,schoolID,yearID,id int64)(*TimetableEntry,error){
	var v TimetableEntry
	err:=r.db.QueryRow(ctx,`SELECT `+timetableEntryColumns+`
		FROM timetable_entries te
		JOIN sections s ON s.id=te.section_id AND s.school_id=te.school_id AND s.academic_year_id=te.academic_year_id
		JOIN classes c ON c.id=s.class_id AND c.school_id=s.school_id
		JOIN subjects sub ON sub.id=te.subject_id AND sub.school_id=te.school_id
		JOIN users u ON u.principal_id=te.teacher_principal_id AND u.school_id=te.school_id
		JOIN timetable_periods p ON p.id=te.period_id AND p.school_id=te.school_id AND p.academic_year_id=te.academic_year_id
		WHERE te.school_id=$1 AND te.academic_year_id=$2 AND te.id=$3`,schoolID,yearID,id).Scan(
		&v.ID,&v.SchoolID,&v.AcademicYearID,&v.SectionID,&v.SectionName,&v.ClassName,&v.SubjectID,&v.SubjectName,
		&v.TeacherPrincipalID,&v.TeacherUsername,&v.TeacherSubjectAssignmentID,&v.PeriodID,&v.PeriodNumber,&v.PeriodName,
		&v.StartsAt,&v.EndsAt,&v.DayOfWeek,&v.Room,&v.HasSubstitutionHistory,&v.CreatedByPrincipalID,&v.UpdatedByPrincipalID,&v.CreatedAt,&v.UpdatedAt)
	if err!=nil{return nil,timetableWriteError(err)}
	return &v,nil
}
