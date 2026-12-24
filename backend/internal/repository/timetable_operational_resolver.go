package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

type operationalTimetableEntryReference struct {
	ID                       int64
	AcademicYearID           int64
	SectionID                int64
	SubjectID                int64
	TeacherPrincipalID       int64
	TeacherSubjectAssignmentID int64
	PeriodID                 int64
	DayOfWeek                int
	Room                     *string
	TimetableVersionID       *int64
}

func timetableEntryVersionIsOperational(entryVersionID *int64, selected *TimetablePublication) bool {
	if selected == nil {
		return entryVersionID == nil
	}
	return entryVersionID != nil && *entryVersionID == selected.TimetableVersionID
}

// resolveOperationalTimetableEntryReference resolves one recurring entry for
// an explicit school-local date. A legacy row is operational only when no
// publication is selected for that section/date; a version-owned row is
// operational only when its exact version wins the immutable publication
// ledger for that date. Draft and superseded rows are never operational.
func resolveOperationalTimetableEntryReference(
	ctx context.Context,
	queryer timetablePublicationQueryer,
	schoolID, timetableEntryID int64,
	schoolLocalDate string,
) (*operationalTimetableEntryReference, error) {
	if queryer == nil || schoolID <= 0 || timetableEntryID <= 0 {
		return nil, ErrInvalidTimetableInput
	}
	parsedDate, err := time.Parse("2006-01-02", schoolLocalDate)
	if err != nil || parsedDate.Format("2006-01-02") != schoolLocalDate {
		return nil, ErrInvalidTimetableInput
	}

	var item operationalTimetableEntryReference
	var versionID *int64
	err = queryer.QueryRow(ctx, `
		SELECT te.id,te.academic_year_id,te.section_id,te.subject_id,
		       te.teacher_principal_id,te.teacher_subject_assignment_id,
		       te.period_id,te.day_of_week,te.room,te.timetable_version_id
		FROM public.timetable_entries te
		WHERE te.id=$1 AND te.school_id=$2
	`, timetableEntryID, schoolID).Scan(
		&item.ID, &item.AcademicYearID, &item.SectionID, &item.SubjectID,
		&item.TeacherPrincipalID, &item.TeacherSubjectAssignmentID,
		&item.PeriodID, &item.DayOfWeek, &item.Room, &versionID,
	)
	if err != nil {
		return nil, timetableWriteError(err)
	}
	item.TimetableVersionID = versionID

	isoWeekday := (int(parsedDate.Weekday())+6)%7 + 1
	if item.DayOfWeek != isoWeekday {
		return nil, ErrTimetableNotFound
	}
	// Use the same owner-controlled, fail-closed SQL resolver as the V127
	// substitution guard. The restricted runtime deliberately has no direct
	// SELECT access to sections or the full publication ledger.
	var operational bool
	if err := queryer.QueryRow(ctx, `
		SELECT public.v135_timetable_entry_is_operational_on_date($1,$2,$3::date)
	`, schoolID, timetableEntryID, schoolLocalDate).Scan(&operational); err != nil {
		return nil, fmt.Errorf("resolve operational timetable entry date: %w", err)
	}
	if !operational {
		return nil, ErrTimetableNotFound
	}
	return &item, nil
}

var _ timetablePublicationQueryer = (pgx.Tx)(nil)


type OperationalTimetablePeriod struct {
	TimetablePeriod
	TimetableVersionID *int64 `json:"timetable_version_id,omitempty"`
	DayOfWeek int `json:"day_of_week"`
	EffectiveDate string `json:"effective_date,omitempty"`
}

type OperationalTimetableEntry struct {
	TimetableEntry
	EffectiveDate string `json:"effective_date,omitempty"`
}

type OperationalTimetableWeek struct {
	WeekStart string `json:"week_start,omitempty"`
	Periods []OperationalTimetablePeriod `json:"periods"`
	Entries []OperationalTimetableEntry `json:"entries"`
	HasPublishedTimetable bool `json:"has_published_timetable"`
}

type operationalTimetableSelection struct {
	sectionID int64
	operationalDate string
	versionID int64 // zero means the legacy baseline is still operational
	isoWeekday int32
}

// listRecurringPublishedTimetableWeek returns one immutable published
// version's complete recurring weekly pattern. It deliberately has no
// calendar-date/week input and never falls back to legacy NULL-version rows.
func listRecurringPublishedTimetableWeek(
	ctx context.Context,
	queryer timetablePublicationQueryer,
	schoolID, academicYearID, sectionFilter int64,
) (*OperationalTimetableWeek, error) {
	if queryer == nil || schoolID <= 0 || academicYearID <= 0 || sectionFilter < 0 {
		return nil, ErrInvalidTimetableInput
	}
	result := &OperationalTimetableWeek{
		Periods: make([]OperationalTimetablePeriod, 0),
		Entries: make([]OperationalTimetableEntry, 0),
	}
	var academicYearExists bool
	if err := queryer.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM public.academic_years
			WHERE id=$1 AND school_id=$2
		)
	`, academicYearID, schoolID).Scan(&academicYearExists); err != nil {
		return nil, fmt.Errorf("verify recurring timetable academic year: %w", err)
	}
	if !academicYearExists {
		return nil, ErrTimetableNotFound
	}
	var sectionExists bool
	if sectionFilter > 0 {
		if err := queryer.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM public.sections
				WHERE id=$1 AND school_id=$2 AND academic_year_id=$3
			)
		`, sectionFilter, schoolID, academicYearID).Scan(&sectionExists); err != nil {
			return nil, fmt.Errorf("verify recurring timetable section: %w", err)
		}
		if !sectionExists {
			return nil, ErrTimetableNotFound
		}
	}
	publications, events, err := loadTimetablePublicationLifecycleSnapshot(ctx, queryer, schoolID)
	if err != nil {
		return nil, err
	}
	selected, err := ResolveLatestTimetablePublicationFromLifecycle(publications, events, schoolID, academicYearID)
	if err != nil {
		return nil, err
	}
	if selected == nil {
		return result, nil
	}
	result.HasPublishedTimetable = true

	periodRows, err := queryer.Query(ctx, `
		SELECT DISTINCT p.id,p.school_id,p.academic_year_id,p.period_number,p.name,
		       to_char(p.starts_at,'HH24:MI'),to_char(p.ends_at,'HH24:MI'),
		       p.is_break,p.timing_set_id,$3::bigint,vwd.iso_weekday,
		       ''::text,p.created_at,p.updated_at
		FROM public.timetable_version_weekdays vwd
		JOIN public.timetable_timing_sets ts
		  ON ts.id=vwd.timing_set_id AND ts.school_id=vwd.school_id
		 AND ts.academic_year_id=vwd.academic_year_id
		 AND ts.timetable_version_id=vwd.timetable_version_id
		JOIN public.timetable_periods p
		  ON p.timing_set_id=ts.id AND p.school_id=ts.school_id
		 AND p.academic_year_id=ts.academic_year_id
		WHERE vwd.school_id=$1 AND vwd.academic_year_id=$2
		  AND vwd.timetable_version_id=$3 AND vwd.day_state='working'
		ORDER BY vwd.iso_weekday,p.period_number,p.id
	`, schoolID, academicYearID, selected.TimetableVersionID)
	if err != nil {
		return nil, fmt.Errorf("list recurring published timetable periods: %w", err)
	}
	for periodRows.Next() {
		var item OperationalTimetablePeriod
		if err := periodRows.Scan(
			&item.ID,&item.SchoolID,&item.AcademicYearID,&item.PeriodNumber,&item.Name,
			&item.StartsAt,&item.EndsAt,&item.IsBreak,&item.TimingSetID,&item.TimetableVersionID,
			&item.DayOfWeek,&item.EffectiveDate,&item.CreatedAt,&item.UpdatedAt,
		); err != nil {
			periodRows.Close()
			return nil, fmt.Errorf("scan recurring published timetable period: %w", err)
		}
		result.Periods = append(result.Periods, item)
	}
	if err := periodRows.Err(); err != nil {
		periodRows.Close()
		return nil, fmt.Errorf("iterate recurring published timetable periods: %w", err)
	}
	periodRows.Close()

	entryRows, err := queryer.Query(ctx, `
		SELECT `+timetableEntryColumns+`,
		       te.timetable_version_id,''::text
		FROM public.timetable_entries te
		JOIN public.sections s ON s.id=te.section_id AND s.school_id=te.school_id AND s.academic_year_id=te.academic_year_id
		JOIN public.classes c ON c.id=s.class_id AND c.school_id=s.school_id
		JOIN public.subjects sub ON sub.id=te.subject_id AND sub.school_id=te.school_id
		JOIN public.users u ON u.principal_id=te.teacher_principal_id AND u.school_id=te.school_id
		JOIN public.timetable_periods p ON p.id=te.period_id AND p.school_id=te.school_id AND p.academic_year_id=te.academic_year_id
		WHERE te.school_id=$1 AND te.academic_year_id=$2
		  AND te.timetable_version_id=$3 AND ($4=0 OR te.section_id=$4)
		ORDER BY te.day_of_week,p.period_number,s.display_order,s.name
	`, schoolID, academicYearID, selected.TimetableVersionID, sectionFilter)
	if err != nil {
		return nil, fmt.Errorf("list recurring published timetable entries: %w", err)
	}
	for entryRows.Next() {
		var item OperationalTimetableEntry
		if err := entryRows.Scan(
			&item.ID,&item.SchoolID,&item.AcademicYearID,&item.SectionID,&item.SectionName,&item.ClassName,
			&item.SubjectID,&item.SubjectName,&item.TeacherPrincipalID,&item.TeacherUsername,&item.TeacherSubjectAssignmentID,
			&item.PeriodID,&item.PeriodNumber,&item.PeriodName,&item.StartsAt,&item.EndsAt,&item.DayOfWeek,&item.Room,
			&item.HasSubstitutionHistory,&item.CreatedByPrincipalID,&item.UpdatedByPrincipalID,&item.CreatedAt,&item.UpdatedAt,
			&item.TimetableVersionID,&item.EffectiveDate,
		); err != nil {
			entryRows.Close()
			return nil, fmt.Errorf("scan recurring published timetable entry: %w", err)
		}
		result.Entries = append(result.Entries, item)
	}
	if err := entryRows.Err(); err != nil {
		entryRows.Close()
		return nil, fmt.Errorf("iterate recurring published timetable entries: %w", err)
	}
	entryRows.Close()
	return result, nil
}

// listOperationalTimetableWeek resolves every section/day independently for
// the requested school-local week, then loads only the selected version's
// periods and entries. If no publication is selected for a section/day, the
// legacy NULL-version baseline remains operational; draft/superseded rows are
// never mixed into the result.
func listOperationalTimetableWeek(
	ctx context.Context,
	queryer timetablePublicationQueryer,
	schoolID, academicYearID, sectionFilter int64,
	weekOf string,
) (*OperationalTimetableWeek, error) {
	if queryer == nil || schoolID <= 0 || academicYearID <= 0 || sectionFilter < 0 {
		return nil, ErrInvalidTimetableInput
	}
	if weekOf == "" {
		_, today, err := attendanceCalendarSnapshot(ctx, time.Now().UTC())
		if err != nil { return nil, err }
		weekOf = today
	}
	parsedWeekOf, err := time.Parse("2006-01-02", weekOf)
	if err != nil || parsedWeekOf.Format("2006-01-02") != weekOf {
		return nil, ErrInvalidTimetableInput
	}
	weekStart := parsedWeekOf.AddDate(0, 0, -((int(parsedWeekOf.Weekday())+6)%7))
	result := &OperationalTimetableWeek{
		WeekStart: weekStart.Format("2006-01-02"),
		Periods: make([]OperationalTimetablePeriod, 0),
		Entries: make([]OperationalTimetableEntry, 0),
	}

	var yearStartText, yearEndExclusiveText string
	if err := queryer.QueryRow(ctx, `
		SELECT to_char(starts_on,'YYYY-MM-DD'),to_char(ends_on + 1,'YYYY-MM-DD')
		FROM public.academic_years WHERE id=$1 AND school_id=$2
	`, academicYearID, schoolID).Scan(&yearStartText, &yearEndExclusiveText); err != nil {
		return nil, timetableWriteError(err)
	}
	yearStart, err := time.Parse("2006-01-02", yearStartText)
	if err != nil { return nil, fmt.Errorf("parse timetable academic-year start: %w", err) }
	yearEndExclusive, err := time.Parse("2006-01-02", yearEndExclusiveText)
	if err != nil { return nil, fmt.Errorf("parse timetable academic-year end: %w", err) }

	sectionRows, err := queryer.Query(ctx, `
		SELECT id FROM public.sections
		WHERE school_id=$1 AND academic_year_id=$2 AND ($3=0 OR id=$3)
		ORDER BY id
	`, schoolID, academicYearID, sectionFilter)
	if err != nil { return nil, fmt.Errorf("list operational timetable sections: %w", err) }
	sectionIDs := make([]int64, 0)
	for sectionRows.Next() {
		var sectionID int64
		if err := sectionRows.Scan(&sectionID); err != nil {
			sectionRows.Close()
			return nil, fmt.Errorf("scan operational timetable section: %w", err)
		}
		sectionIDs = append(sectionIDs, sectionID)
	}
	if err := sectionRows.Err(); err != nil {
		sectionRows.Close()
		return nil, fmt.Errorf("iterate operational timetable sections: %w", err)
	}
	sectionRows.Close()
	if sectionFilter > 0 && len(sectionIDs) == 0 { return nil, ErrTimetableNotFound }

	publications, events, err := loadTimetablePublicationLifecycleSnapshot(ctx, queryer, schoolID)
	if err != nil { return nil, err }
	selections := make([]operationalTimetableSelection, 0, len(sectionIDs)*7)
	for _, sectionID := range sectionIDs {
		for dayOffset := 0; dayOffset < 7; dayOffset++ {
			operationalDate := weekStart.AddDate(0, 0, dayOffset)
			if operationalDate.Before(yearStart) || !operationalDate.Before(yearEndExclusive) { continue }
			dateText := operationalDate.Format("2006-01-02")
			isoWeekday := int32((int(operationalDate.Weekday())+6)%7 + 1)
			selected, err := ResolveTimetablePublicationForDateFromLifecycle(
				publications, events, schoolID, academicYearID, sectionID,
				dateText, yearStartText, yearEndExclusiveText,
			)
			if err != nil { return nil, err }
			versionID := int64(0)
			hasPublishedEpisode, episodeErr := timetableLifecycleHasPublishedEpisodeOnOrBefore(events, schoolID, dateText)
			if episodeErr != nil { return nil, episodeErr }
			if hasPublishedEpisode {
				// A published episode existed by this date, so nil means a real
				// expiry/withdrawal gap. Never restore the legacy baseline.
				versionID = -1
			}
			if selected != nil {
				versionID = selected.TimetableVersionID
				result.HasPublishedTimetable = true
			}
			selections = append(selections, operationalTimetableSelection{
				sectionID: sectionID, operationalDate: dateText, versionID: versionID, isoWeekday: isoWeekday,
			})
		}
	}
	if len(selections) == 0 { return result, nil }

	sectionIDsArg := make([]int64, 0, len(selections))
	versionIDsArg := make([]int64, 0, len(selections))
	weekdaysArg := make([]int32, 0, len(selections))
	datesArg := make([]string, 0, len(selections))
	for _, selection := range selections {
		sectionIDsArg = append(sectionIDsArg, selection.sectionID)
		versionIDsArg = append(versionIDsArg, selection.versionID)
		weekdaysArg = append(weekdaysArg, selection.isoWeekday)
		datesArg = append(datesArg, selection.operationalDate)
	}

	periodRows, err := queryer.Query(ctx, `
		WITH selected AS (
			SELECT * FROM unnest($1::bigint[],$2::bigint[],$3::integer[],$4::text[])
			 AS sel(section_id,version_id,iso_weekday,operational_date)
		)
		SELECT DISTINCT p.id,p.school_id,p.academic_year_id,p.period_number,p.name,
		       to_char(p.starts_at,'HH24:MI'),to_char(p.ends_at,'HH24:MI'),
		       p.is_break,p.timing_set_id,NULLIF(sel.version_id,0),sel.iso_weekday,
		       sel.operational_date,p.created_at,p.updated_at
		FROM selected sel
		JOIN LATERAL (
			SELECT tp.* FROM public.timetable_periods tp
			WHERE sel.version_id=0 AND tp.school_id=$5 AND tp.academic_year_id=$6
			  AND tp.timing_set_id IS NULL
			UNION ALL
			SELECT tp.* FROM public.timetable_version_weekdays vwd
			JOIN public.timetable_timing_sets ts
			  ON ts.id=vwd.timing_set_id AND ts.school_id=vwd.school_id
			 AND ts.academic_year_id=vwd.academic_year_id
			 AND ts.timetable_version_id=vwd.timetable_version_id
			JOIN public.timetable_periods tp
			  ON tp.timing_set_id=ts.id AND tp.school_id=ts.school_id
			 AND tp.academic_year_id=ts.academic_year_id
			WHERE sel.version_id<>0 AND vwd.school_id=$5 AND vwd.academic_year_id=$6
			  AND vwd.timetable_version_id=sel.version_id
			  AND vwd.iso_weekday=sel.iso_weekday AND vwd.day_state='working'
		) p ON TRUE
		ORDER BY p.period_number,p.id
	`, sectionIDsArg, versionIDsArg, weekdaysArg, datesArg, schoolID, academicYearID)
	if err != nil { return nil, fmt.Errorf("list operational timetable periods: %w", err) }
	for periodRows.Next() {
		var item OperationalTimetablePeriod
		if err := periodRows.Scan(
			&item.ID,&item.SchoolID,&item.AcademicYearID,&item.PeriodNumber,&item.Name,
			&item.StartsAt,&item.EndsAt,&item.IsBreak,&item.TimingSetID,&item.TimetableVersionID,
			&item.DayOfWeek,&item.EffectiveDate,&item.CreatedAt,&item.UpdatedAt,
		); err != nil {
			periodRows.Close()
			return nil, fmt.Errorf("scan operational timetable period: %w", err)
		}
		result.Periods = append(result.Periods, item)
	}
	if err := periodRows.Err(); err != nil {
		periodRows.Close()
		return nil, fmt.Errorf("iterate operational timetable periods: %w", err)
	}
	periodRows.Close()

	entryRows, err := queryer.Query(ctx, `
		WITH selected AS (
			SELECT * FROM unnest($1::bigint[],$2::text[],$3::bigint[],$4::integer[])
			 AS sel(section_id,operational_date,version_id,iso_weekday)
		)
		SELECT `+timetableEntryColumns+`,
		       te.timetable_version_id,to_char(sel.operational_date::date,'YYYY-MM-DD')
		FROM selected sel
		JOIN public.timetable_entries te
		  ON te.school_id=$5 AND te.academic_year_id=$6 AND te.section_id=sel.section_id
		 AND te.day_of_week=sel.iso_weekday
		 AND ((sel.version_id=0 AND te.timetable_version_id IS NULL)
		      OR (sel.version_id<>0 AND te.timetable_version_id=sel.version_id))
		JOIN public.sections s ON s.id=te.section_id AND s.school_id=te.school_id AND s.academic_year_id=te.academic_year_id
		JOIN public.classes c ON c.id=s.class_id AND c.school_id=s.school_id
		JOIN public.subjects sub ON sub.id=te.subject_id AND sub.school_id=te.school_id
		JOIN public.users u ON u.principal_id=te.teacher_principal_id AND u.school_id=te.school_id
		JOIN public.timetable_periods p ON p.id=te.period_id AND p.school_id=te.school_id AND p.academic_year_id=te.academic_year_id
		ORDER BY sel.operational_date::date,p.period_number,s.display_order,s.name
	`, sectionIDsArg, datesArg, versionIDsArg, weekdaysArg, schoolID, academicYearID)
	if err != nil { return nil, fmt.Errorf("list operational timetable entries: %w", err) }
	for entryRows.Next() {
		var item OperationalTimetableEntry
		if err := entryRows.Scan(
			&item.ID,&item.SchoolID,&item.AcademicYearID,&item.SectionID,&item.SectionName,&item.ClassName,
			&item.SubjectID,&item.SubjectName,&item.TeacherPrincipalID,&item.TeacherUsername,&item.TeacherSubjectAssignmentID,
			&item.PeriodID,&item.PeriodNumber,&item.PeriodName,&item.StartsAt,&item.EndsAt,&item.DayOfWeek,&item.Room,
			&item.HasSubstitutionHistory,&item.CreatedByPrincipalID,&item.UpdatedByPrincipalID,&item.CreatedAt,&item.UpdatedAt,
			&item.TimetableVersionID,&item.EffectiveDate,
		); err != nil {
			entryRows.Close()
			return nil, fmt.Errorf("scan operational timetable entry: %w", err)
		}
		result.Entries = append(result.Entries, item)
	}
	if err := entryRows.Err(); err != nil {
		entryRows.Close()
		return nil, fmt.Errorf("iterate operational timetable entries: %w", err)
	}
	entryRows.Close()
	return result, nil
}

// ListOperationalTimetableWeek is a read-only recurring weekly view for
// the school admin/teacher timetable. Calendar dates are intentionally ignored;
// date-effective resolution remains isolated to date-scoped consumers.
func (r *AcademicRepository) ListOperationalTimetableWeek(
	ctx context.Context,
	actorID, schoolID, academicYearID, sectionID int64,
	_ string,
) (*OperationalTimetableWeek, error) {
	if r == nil || r.db == nil || actorID <= 0 || schoolID <= 0 || academicYearID <= 0 || sectionID < 0 {
		return nil, ErrInvalidTimetableInput
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin operational timetable week read: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, "SET TRANSACTION ISOLATION LEVEL REPEATABLE READ READ ONLY"); err != nil {
		return nil, fmt.Errorf("set operational timetable snapshot isolation: %w", err)
	}
	if err := timetableAuthorize(ctx, tx, actorID, schoolID, "timetable.read"); err != nil {
		return nil, err
	}
	teacherOnly, err := isTeacherWithoutSchoolAdmin(ctx, tx, actorID, schoolID)
	if err != nil {
		return nil, fmt.Errorf("check operational timetable teacher boundary: %w", err)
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
	// Weekly Timetable is a recurring pattern view, independent of calendar dates.
	// Keep the date-effective resolver below for workload reporting and other
	// explicitly date-scoped operational consumers.
	result, err := listRecurringPublishedTimetableWeek(ctx, tx, schoolID, academicYearID, sectionID)
	if err != nil {
		return nil, err
	}
	if teacherOnly {
		filtered := result.Entries[:0]
		for _, item := range result.Entries {
			if item.TeacherPrincipalID == actorID {
				filtered = append(filtered, item)
			}
		}
		result.Entries = filtered
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit operational timetable week read: %w", err)
	}
	return result, nil
}

// ListOperationalTeacherWorkloadReport aggregates only the effective timetable
// selected for each school-local day in the requested week. Draft and
// superseded version rows are excluded by the shared operational resolver;
// legacy rows remain visible only on days without a selected publication.
func (r *AcademicRepository) ListOperationalTeacherWorkloadReport(
	ctx context.Context,
	actorID, schoolID, academicYearID int64,
	weekOf string,
) ([]TeacherWorkloadReportRow, error) {
	if r == nil || r.db == nil || actorID <= 0 || schoolID <= 0 || academicYearID <= 0 {
		return nil, ErrInvalidTimetableInput
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin operational teacher workload read: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, "SET TRANSACTION ISOLATION LEVEL REPEATABLE READ READ ONLY"); err != nil {
		return nil, fmt.Errorf("set operational workload snapshot isolation: %w", err)
	}
	if err := timetableAuthorize(ctx, tx, actorID, schoolID, "timetable.read"); err != nil {
		return nil, err
	}
	teacherOnly, err := isTeacherWithoutSchoolAdmin(ctx, tx, actorID, schoolID)
	if err != nil {
		return nil, fmt.Errorf("check operational workload teacher boundary: %w", err)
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
	week, err := listOperationalTimetableWeek(ctx, tx, schoolID, academicYearID, 0, weekOf)
	if err != nil {
		return nil, err
	}

	type staffSummary struct {
		principalID int64
		name string
		employeeCode string
		designation string
		employmentStatus string
		loginStatus string
	}
	staffRows, err := tx.Query(ctx, `
		SELECT sp.principal_id,sp.full_name,sp.employee_code,COALESCE(sp.designation,''),sp.employment_status,ap.status
		FROM public.staff_profiles sp
		JOIN public.users u ON u.principal_id=sp.principal_id AND u.school_id=sp.school_id
		JOIN public.auth_principals ap ON ap.id=sp.principal_id AND ap.principal_type='staff'
		WHERE sp.school_id=$1 AND (NOT $2 OR sp.principal_id=$3)
		ORDER BY lower(sp.full_name),sp.principal_id
	`, schoolID, teacherOnly, actorID)
	if err != nil {
		return nil, fmt.Errorf("list staff for operational workload report: %w", err)
	}
	staff := make([]staffSummary, 0)
	staffByID := make(map[int64]staffSummary)
	for staffRows.Next() {
		var item staffSummary
		if err := staffRows.Scan(&item.principalID, &item.name, &item.employeeCode, &item.designation, &item.employmentStatus, &item.loginStatus); err != nil {
			staffRows.Close()
			return nil, fmt.Errorf("scan operational workload staff: %w", err)
		}
		staff = append(staff, item)
		staffByID[item.principalID] = item
	}
	if err := staffRows.Err(); err != nil {
		staffRows.Close()
		return nil, fmt.Errorf("iterate operational workload staff: %w", err)
	}
	staffRows.Close()

	type workloadKey struct { teacherID int64; weekday int }
	type workloadAccumulator struct {
		row TeacherWorkloadReportRow
		sections map[int64]struct{}
		subjects map[int64]struct{}
	}
	accumulators := make(map[workloadKey]*workloadAccumulator)
	for _, entry := range week.Entries {
		if teacherOnly && entry.TeacherPrincipalID != actorID {
			continue
		}
		person, exists := staffByID[entry.TeacherPrincipalID]
		if !exists {
			return nil, fmt.Errorf("operational timetable teacher %d has no same-school staff profile", entry.TeacherPrincipalID)
		}
		key := workloadKey{teacherID: entry.TeacherPrincipalID, weekday: entry.DayOfWeek}
		acc := accumulators[key]
		if acc == nil {
			acc = &workloadAccumulator{
				row: TeacherWorkloadReportRow{
					TeacherPrincipalID: person.principalID, TeacherName: person.name,
					EmployeeCode: person.employeeCode, Designation: person.designation,
					EmploymentStatus: person.employmentStatus, LoginStatus: person.loginStatus,
					DayOfWeek: entry.DayOfWeek,
				},
				sections: make(map[int64]struct{}), subjects: make(map[int64]struct{}),
			}
			accumulators[key] = acc
		}
		acc.row.ScheduledPeriods++
		acc.sections[entry.SectionID] = struct{}{}
		acc.subjects[entry.SubjectID] = struct{}{}
		if acc.row.FirstPeriod == nil || entry.PeriodNumber < *acc.row.FirstPeriod {
			n := entry.PeriodNumber
			acc.row.FirstPeriod = &n
		}
		if acc.row.LastPeriod == nil || entry.PeriodNumber > *acc.row.LastPeriod {
			n := entry.PeriodNumber
			acc.row.LastPeriod = &n
		}
	}
	result := make([]TeacherWorkloadReportRow, 0, len(staff))
	for _, person := range staff {
		hasWorkload := false
		for weekday := 1; weekday <= 7; weekday++ {
			acc := accumulators[workloadKey{teacherID: person.principalID, weekday: weekday}]
			if acc == nil {
				continue
			}
			acc.row.DistinctSections = len(acc.sections)
			acc.row.DistinctSubjects = len(acc.subjects)
			result = append(result, acc.row)
			hasWorkload = true
		}
		if !hasWorkload {
			result = append(result, TeacherWorkloadReportRow{
				TeacherPrincipalID: person.principalID, TeacherName: person.name,
				EmployeeCode: person.employeeCode, Designation: person.designation,
				EmploymentStatus: person.employmentStatus, LoginStatus: person.loginStatus,
				DayOfWeek: 0,
			})
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit operational teacher workload read: %w", err)
	}
	return result, nil
}
