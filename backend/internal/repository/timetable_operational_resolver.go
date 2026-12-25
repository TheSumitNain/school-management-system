package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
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

	// Read only the stable academic-year scope first. A published entry's
	// mutable child row is not trusted for its historical allocation tuple.
	var item operationalTimetableEntryReference
	var currentVersionID *int64
	err = queryer.QueryRow(ctx, `
		SELECT te.id,te.academic_year_id,te.section_id,te.subject_id,
		       te.teacher_principal_id,te.teacher_subject_assignment_id,
		       te.period_id,te.day_of_week,te.room,te.timetable_version_id
		FROM public.timetable_entries te
		WHERE te.id=$1 AND te.school_id=$2
	`, timetableEntryID, schoolID).Scan(
		&item.ID, &item.AcademicYearID, &item.SectionID, &item.SubjectID,
		&item.TeacherPrincipalID, &item.TeacherSubjectAssignmentID,
		&item.PeriodID, &item.DayOfWeek, &item.Room, &currentVersionID,
	)
	if err != nil { return nil, timetableWriteError(err) }

	var yearStart, yearEndExclusive string
	if err := queryer.QueryRow(ctx, `
		SELECT to_char(starts_on,'YYYY-MM-DD'),to_char(ends_on + 1,'YYYY-MM-DD')
		FROM public.academic_years WHERE id=$1 AND school_id=$2
	`, item.AcademicYearID, schoolID).Scan(&yearStart, &yearEndExclusive); err != nil {
		return nil, timetableWriteError(err)
	}
	var resolverSectionID int64
	if err := queryer.QueryRow(ctx, `
		SELECT section_id FROM public.list_timetable_sections_for_scope($1,$2) ORDER BY section_id LIMIT 1
	`, schoolID, item.AcademicYearID).Scan(&resolverSectionID); err != nil {
		return nil, timetableWriteError(err)
	}
	publications, events, err := loadTimetablePublicationLifecycleSnapshot(ctx, queryer, schoolID)
	if err != nil { return nil, err }
	selected, err := ResolveTimetablePublicationForDateFromLifecycle(
		publications, events, schoolID, item.AcademicYearID, resolverSectionID,
		schoolLocalDate, yearStart, yearEndExclusive,
	)
	if err != nil { return nil, err }

	isoWeekday := (int(parsedDate.Weekday())+6)%7 + 1
	if selected != nil {
		snapshot, loadErr := loadTimetablePublicationContentSnapshot(ctx, queryer, schoolID, selected.ID)
		if loadErr != nil { return nil, fmt.Errorf("load substitution target publication snapshot: %w", loadErr) }
		projection, decodeErr := decodeTimetablePublicationContentProjection(*snapshot)
		if decodeErr != nil { return nil, fmt.Errorf("decode substitution target publication snapshot: %w", decodeErr) }
		for _, allocation := range projection.Allocations {
			if allocation.ID != timetableEntryID { continue }
			var detail timetableSnapshotAllocationDetail
			if err := json.Unmarshal(allocation.Raw, &detail); err != nil {
				return nil, fmt.Errorf("decode substitution target allocation snapshot: %w", err)
			}
			if detail.Entry.DayOfWeek != isoWeekday { return nil, ErrTimetableNotFound }
			versionID := snapshot.TimetableVersionID
			return &operationalTimetableEntryReference{
				ID: detail.Entry.ID, AcademicYearID: detail.Entry.AcademicYearID,
				SectionID: detail.Entry.SectionID, SubjectID: detail.Entry.SubjectID,
				TeacherPrincipalID: detail.Entry.TeacherPrincipalID,
				TeacherSubjectAssignmentID: detail.Entry.TeacherSubjectAssignmentID,
				PeriodID: detail.Entry.PeriodID, DayOfWeek: detail.Entry.DayOfWeek,
				Room: detail.Entry.Room, TimetableVersionID: &versionID,
			}, nil
		}
		return nil, ErrTimetableNotFound
	}

	hasPublishedEpisode, err := timetableLifecycleHasPublishedEpisodeOnOrBefore(events, schoolID, schoolLocalDate)
	if err != nil { return nil, err }
	if hasPublishedEpisode || currentVersionID != nil || item.DayOfWeek != isoWeekday {
		return nil, ErrTimetableNotFound
	}
	item.TimetableVersionID = nil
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

const operationalTimetableEntryColumns = \`te.id,te.school_id,te.academic_year_id,te.section_id,s.section_name,s.class_name,
\tte.subject_id,sub.name,te.teacher_principal_id,u.username,te.teacher_subject_assignment_id,
\tte.period_id,p.period_number,p.name,to_char(p.starts_at,'HH24:MI'),to_char(p.ends_at,'HH24:MI'),
\tte.day_of_week,te.room,
\tEXISTS(SELECT 1 FROM public.staff_substitutions ss WHERE ss.timetable_entry_id=te.id AND ss.school_id=te.school_id),
\tte.created_by_principal_id,te.updated_by_principal_id,te.created_at,te.updated_at\`

type OperationalTimetableSummary struct {
	PublicationID int64 `json:"publication_id"`
	TimetableVersionID int64 `json:"timetable_version_id"`
	Name string `json:"name"`
	EffectiveFrom string `json:"effective_from"`
	StartDate string `json:"start_date"`
	EndDate string `json:"end_date"`
	SchoolStartAt *string `json:"school_start_at,omitempty"`
	SchoolEndAt *string `json:"school_end_at,omitempty"`
}

type OperationalTimetableWeek struct {
	WeekStart string `json:"week_start,omitempty"`
	Periods []OperationalTimetablePeriod `json:"periods"`
	Entries []OperationalTimetableEntry `json:"entries"`
	HasPublishedTimetable bool `json:"has_published_timetable"`
	Timetable *OperationalTimetableSummary `json:"timetable,omitempty"`
}

type operationalTimetableSelection struct {
	sectionID int64
	operationalDate string
	versionID int64 // zero means legacy baseline; -1 means an intentional no-timetable gap
	publicationID int64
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
		SELECT EXISTS (SELECT 1 FROM public.academic_years WHERE id=$1 AND school_id=$2)
	`, academicYearID, schoolID).Scan(&academicYearExists); err != nil {
		return nil, fmt.Errorf("verify recurring timetable academic year: %w", err)
	}
	if !academicYearExists {
		return nil, ErrTimetableNotFound
	}
	resolverSectionID := sectionFilter
	if resolverSectionID == 0 {
		if err := queryer.QueryRow(ctx, `
			SELECT COALESCE((SELECT section_id FROM public.list_timetable_sections_for_scope($1,$2) ORDER BY section_id LIMIT 1),0)
		`, schoolID, academicYearID).Scan(&resolverSectionID); err != nil {
			return nil, fmt.Errorf("select recurring timetable resolver section: %w", err)
		}
		if resolverSectionID == 0 { return result, nil }
	} else {
		var sectionExists bool
		if err := queryer.QueryRow(ctx, `
			SELECT public.resolve_timetable_section_scope($2,$3,$1)>0
		`, resolverSectionID, schoolID, academicYearID).Scan(&sectionExists); err != nil {
			return nil, fmt.Errorf("verify recurring timetable section: %w", err)
		}
		if !sectionExists { return nil, ErrTimetableNotFound }
	}
	_, schoolToday, calendarErr := attendanceCalendarSnapshot(ctx, time.Now().UTC())
	if calendarErr != nil { return nil, calendarErr }
	yearStart, yearEndExclusive, publications, events, err := loadTimetablePublicationSnapshot(
		ctx, queryer, schoolID, academicYearID, resolverSectionID,
	)
	if err != nil { return nil, err }
	if schoolToday < yearStart || schoolToday >= yearEndExclusive { return result, nil }
	selected, err := ResolveTimetablePublicationForDateFromLifecycle(
		publications, events, schoolID, academicYearID, resolverSectionID,
		schoolToday, yearStart, yearEndExclusive,
	)
	if err != nil { return nil, err }
	if selected == nil { return result, nil }
	snapshot, err := loadTimetablePublicationContentSnapshot(ctx, queryer, schoolID, selected.ID)
	if err != nil {
		return nil, fmt.Errorf("load recurring timetable publication content: %w", err)
	}
	projection, err := decodeTimetablePublicationContentProjection(*snapshot)
	if err != nil {
		return nil, fmt.Errorf("decode recurring timetable publication content: %w", err)
	}
	result.HasPublishedTimetable = true
	return buildRecurringOperationalTimetableWeek(ctx, queryer, *snapshot, projection, sectionFilter)
}

// listOperationalTimetableWeek resolves every section/day independently for
// the requested school-local week. Published rows come from the exact
// publication episode's immutable content snapshot; legacy NULL-version rows
// are considered only before the first publication episode. Withdrawal/expiry
// gaps remain empty and never fall back to the legacy baseline.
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
	if err != nil || parsedWeekOf.Format("2006-01-02") != weekOf { return nil, ErrInvalidTimetableInput }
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
		SELECT section_id FROM public.list_timetable_sections_for_scope($1,$2)
		WHERE $3=0 OR section_id=$3
		ORDER BY section_id
	`, schoolID, academicYearID, sectionFilter)
	if err != nil { return nil, fmt.Errorf("list operational timetable sections: %w", err) }
	sectionIDs := make([]int64, 0)
	for sectionRows.Next() {
		var sectionID int64
		if err := sectionRows.Scan(&sectionID); err != nil { sectionRows.Close(); return nil, fmt.Errorf("scan operational timetable section: %w", err) }
		sectionIDs = append(sectionIDs, sectionID)
	}
	if err := sectionRows.Err(); err != nil { sectionRows.Close(); return nil, fmt.Errorf("iterate operational timetable sections: %w", err) }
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
			versionID, publicationID := int64(0), int64(0)
			hasPublishedEpisode, episodeErr := timetableLifecycleHasPublishedEpisodeOnOrBefore(events, schoolID, dateText)
			if episodeErr != nil { return nil, episodeErr }
			if hasPublishedEpisode { versionID = -1 } // genuine withdrawal/expiry gap: no legacy fallback
			if selected != nil {
				versionID = selected.TimetableVersionID
				publicationID = selected.ID
				result.HasPublishedTimetable = true
			}
			selections = append(selections, operationalTimetableSelection{
				sectionID: sectionID, operationalDate: dateText, versionID: versionID,
				publicationID: publicationID, isoWeekday: isoWeekday,
			})
		}
	}
	if len(selections) == 0 { return result, nil }

	// Load each selected immutable episode once. Version-owned operational facts
	// are never reconstructed by joining mutable timetable child rows.
	snapshotWeeks := make(map[int64]*OperationalTimetableWeek)
	summarySet, summaryConflict := false, false
	for _, selection := range selections {
		if selection.publicationID == 0 { continue }
		if _, loaded := snapshotWeeks[selection.publicationID]; loaded { continue }
		snapshot, loadErr := loadTimetablePublicationContentSnapshot(ctx, queryer, schoolID, selection.publicationID)
		if loadErr != nil { return nil, fmt.Errorf("load operational timetable publication %d: %w", selection.publicationID, loadErr) }
		projection, decodeErr := decodeTimetablePublicationContentProjection(*snapshot)
		if decodeErr != nil { return nil, fmt.Errorf("decode operational timetable publication %d: %w", selection.publicationID, decodeErr) }
		week, mapErr := buildRecurringOperationalTimetableWeek(ctx, queryer, *snapshot, projection, 0)
		if mapErr != nil { return nil, fmt.Errorf("map operational timetable publication %d: %w", selection.publicationID, mapErr) }
		if !summarySet {
			summary, summaryErr := decodeTimetablePublicationVersionSummary(*snapshot)
			if summaryErr != nil { return nil, fmt.Errorf("decode operational timetable publication %d summary: %w", selection.publicationID, summaryErr) }
			result.Timetable = summary
			summarySet = true
		} else if result.Timetable != nil && result.Timetable.PublicationID != selection.publicationID {
			result.Timetable = nil
			summaryConflict = true
		}
		snapshotWeeks[selection.publicationID] = week
	}

	type periodSelectionKey struct { publicationID int64; periodID int64; day int; date string }
	seenSnapshotPeriods := make(map[periodSelectionKey]struct{})
	for _, selection := range selections {
		if selection.publicationID == 0 { continue }
		week := snapshotWeeks[selection.publicationID]
		for _, period := range week.Periods {
			if period.DayOfWeek != int(selection.isoWeekday) { continue }
			key := periodSelectionKey{selection.publicationID, period.ID, period.DayOfWeek, selection.operationalDate}
			if _, exists := seenSnapshotPeriods[key]; exists { continue }
			seenSnapshotPeriods[key] = struct{}{}
			period.EffectiveDate = selection.operationalDate
			result.Periods = append(result.Periods, period)
		}
		for _, entry := range week.Entries {
			if entry.SectionID != selection.sectionID || entry.DayOfWeek != int(selection.isoWeekday) { continue }
			entry.EffectiveDate = selection.operationalDate
			result.Entries = append(result.Entries, entry)
		}
	}

	// The legacy baseline is still valid only before the first published
	// episode. Load only NULL-version rows here; positive version IDs are served
	// exclusively by the immutable episode snapshots above.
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
		       p.is_break,p.timing_set_id,NULL::bigint,sel.iso_weekday,
		       sel.operational_date,p.created_at,p.updated_at
		FROM selected sel
		JOIN public.timetable_periods p
		  ON p.school_id=$5 AND p.academic_year_id=$6 AND p.timing_set_id IS NULL
		WHERE sel.version_id=0
		ORDER BY sel.iso_weekday,p.period_number,p.id
	`, sectionIDsArg, versionIDsArg, weekdaysArg, datesArg, schoolID, academicYearID)
	if err != nil { return nil, fmt.Errorf("list legacy operational timetable periods: %w", err) }
	for periodRows.Next() {
		var item OperationalTimetablePeriod
		if err := periodRows.Scan(&item.ID,&item.SchoolID,&item.AcademicYearID,&item.PeriodNumber,&item.Name,
			&item.StartsAt,&item.EndsAt,&item.IsBreak,&item.TimingSetID,&item.TimetableVersionID,
			&item.DayOfWeek,&item.EffectiveDate,&item.CreatedAt,&item.UpdatedAt); err != nil {
			periodRows.Close()
			return nil, fmt.Errorf("scan legacy operational timetable period: %w", err)
		}
		result.Periods = append(result.Periods, item)
	}
	if err := periodRows.Err(); err != nil { periodRows.Close(); return nil, fmt.Errorf("iterate legacy operational timetable periods: %w", err) }
	periodRows.Close()

	entryRows, err := queryer.Query(ctx, `
		WITH selected AS (
			SELECT * FROM unnest($1::bigint[],$2::text[],$3::bigint[],$4::integer[])
			 AS sel(section_id,operational_date,version_id,iso_weekday)
		)
		SELECT `+operationalTimetableEntryColumns+`,
		       te.timetable_version_id,to_char(sel.operational_date::date,'YYYY-MM-DD')
		FROM selected sel
		JOIN public.timetable_entries te
		  ON te.school_id=$5 AND te.academic_year_id=$6 AND te.section_id=sel.section_id
		 AND te.day_of_week=sel.iso_weekday AND te.timetable_version_id IS NULL
		JOIN public.list_timetable_sections_for_scope($5,$6) s ON s.section_id=te.section_id
		JOIN public.subjects sub ON sub.id=te.subject_id AND sub.school_id=te.school_id
		JOIN public.users u ON u.principal_id=te.teacher_principal_id AND u.school_id=te.school_id
		JOIN public.timetable_periods p ON p.id=te.period_id AND p.school_id=te.school_id AND p.academic_year_id=te.academic_year_id
		WHERE sel.version_id=0
		ORDER BY sel.operational_date::date,p.period_number,s.display_order,s.section_name
	`, sectionIDsArg, datesArg, versionIDsArg, weekdaysArg, schoolID, academicYearID)
	if err != nil { return nil, fmt.Errorf("list legacy operational timetable entries: %w", err) }
	for entryRows.Next() {
		var item OperationalTimetableEntry
		if err := entryRows.Scan(&item.ID,&item.SchoolID,&item.AcademicYearID,&item.SectionID,&item.SectionName,&item.ClassName,
			&item.SubjectID,&item.SubjectName,&item.TeacherPrincipalID,&item.TeacherUsername,&item.TeacherSubjectAssignmentID,
			&item.PeriodID,&item.PeriodNumber,&item.PeriodName,&item.StartsAt,&item.EndsAt,&item.DayOfWeek,&item.Room,
			&item.HasSubstitutionHistory,&item.CreatedByPrincipalID,&item.UpdatedByPrincipalID,&item.CreatedAt,&item.UpdatedAt,
			&item.TimetableVersionID,&item.EffectiveDate); err != nil {
			entryRows.Close()
			return nil, fmt.Errorf("scan legacy operational timetable entry: %w", err)
		}
		result.Entries = append(result.Entries, item)
	}
	if err := entryRows.Err(); err != nil { entryRows.Close(); return nil, fmt.Errorf("iterate legacy operational timetable entries: %w", err) }
	entryRows.Close()
	sort.SliceStable(result.Periods, func(i, j int) bool {
		a, b := result.Periods[i], result.Periods[j]
		if a.EffectiveDate != b.EffectiveDate { return a.EffectiveDate < b.EffectiveDate }
		if a.DayOfWeek != b.DayOfWeek { return a.DayOfWeek < b.DayOfWeek }
		if a.PeriodNumber != b.PeriodNumber { return a.PeriodNumber < b.PeriodNumber }
		return a.ID < b.ID
	})
	sort.SliceStable(result.Entries, func(i, j int) bool {
		a, b := result.Entries[i], result.Entries[j]
		if a.EffectiveDate != b.EffectiveDate { return a.EffectiveDate < b.EffectiveDate }
		if a.PeriodNumber != b.PeriodNumber { return a.PeriodNumber < b.PeriodNumber }
		if a.SectionName != b.SectionName { return a.SectionName < b.SectionName }
		return a.ID < b.ID
	})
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
	if _, callerOwnsTransaction := r.db.(pgx.Tx); !callerOwnsTransaction {
		if _, err := tx.Exec(ctx, "SET TRANSACTION ISOLATION LEVEL REPEATABLE READ READ ONLY"); err != nil {
			return nil, fmt.Errorf("set operational timetable snapshot isolation: %w", err)
		}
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
	// Weekly Timetable shows the recurring pattern of the publication effective
	// today. It must not keep showing a future or expired publication episode.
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
// selected for each school-local day in the requested week. Published facts come
// from immutable episode snapshots; legacy rows remain visible only before the
// first publication episode, never in a withdrawal/expiry gap.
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
	if _, callerOwnsTransaction := r.db.(pgx.Tx); !callerOwnsTransaction {
		if _, err := tx.Exec(ctx, "SET TRANSACTION ISOLATION LEVEL REPEATABLE READ READ ONLY"); err != nil {
			return nil, fmt.Errorf("set operational workload snapshot isolation: %w", err)
		}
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
