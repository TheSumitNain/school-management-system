package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

type timetableSnapshotPeriodDetail struct {
	ID int64 `json:"id"`
	SchoolID int64 `json:"school_id"`
	AcademicYearID int64 `json:"academic_year_id"`
	PeriodNumber int `json:"period_number"`
	Name string `json:"name"`
	StartsAt string `json:"starts_at"`
	EndsAt string `json:"ends_at"`
	IsBreak bool `json:"is_break"`
	TimingSetID int64 `json:"timing_set_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type timetableSnapshotEntryDetail struct {
	ID int64 `json:"id"`
	SchoolID int64 `json:"school_id"`
	AcademicYearID int64 `json:"academic_year_id"`
	SectionID int64 `json:"section_id"`
	SubjectID int64 `json:"subject_id"`
	TeacherPrincipalID int64 `json:"teacher_principal_id"`
	TeacherSubjectAssignmentID int64 `json:"teacher_subject_assignment_id"`
	PeriodID int64 `json:"period_id"`
	DayOfWeek int `json:"day_of_week"`
	Room *string `json:"room"`
	CreatedByPrincipalID int64 `json:"created_by_principal_id"`
	UpdatedByPrincipalID int64 `json:"updated_by_principal_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type timetableSnapshotNamedRow struct {
	ID int64 `json:"id"`
	SchoolID int64 `json:"school_id"`
	AcademicYearID int64 `json:"academic_year_id"`
	Name string `json:"name"`
	DisplayOrder int `json:"display_order"`
}

type timetableSnapshotTeacherRow struct {
	PrincipalID int64 `json:"principal_id"`
	SchoolID int64 `json:"school_id"`
	Username string `json:"username"`
}

type timetableSnapshotAllocationDetail struct {
	Entry timetableSnapshotEntryDetail `json:"entry"`
	Period timetableSnapshotPeriodDetail `json:"period"`
	Teacher timetableSnapshotTeacherRow `json:"teacher"`
	Subject timetableSnapshotNamedRow `json:"subject"`
	Section timetableSnapshotNamedRow `json:"section"`
	Class timetableSnapshotNamedRow `json:"class"`
}

func timetableSnapshotClock(value string) (string, error) {
	value = strings.TrimSpace(value)
	switch len(value) {
	case 5:
		if _, err := time.Parse("15:04", value); err != nil {
			return "", fmt.Errorf("snapshot period has invalid clock value")
		}
		return value, nil
	case 8:
		if _, err := time.Parse("15:04:05", value); err != nil {
			return "", fmt.Errorf("snapshot period has invalid clock value")
		}
		return value[:5], nil
	default:
		return "", fmt.Errorf("snapshot period has invalid clock value")
	}
}

func buildRecurringOperationalTimetableWeek(
	ctx context.Context,
	queryer timetablePublicationQueryer,
	snapshot TimetablePublicationContentSnapshot,
	projection *TimetablePublicationContentProjection,
	sectionFilter int64,
) (*OperationalTimetableWeek, error) {
	if projection == nil {
		return nil, fmt.Errorf("publication snapshot projection is missing")
	}
	result := &OperationalTimetableWeek{
		Periods: make([]OperationalTimetablePeriod, 0),
		Entries: make([]OperationalTimetableEntry, 0),
		HasPublishedTimetable: true,
	}
	versionID := snapshot.TimetableVersionID
	versionIDPointer := &versionID

	weekdayByTimingSet := make(map[int64][]int)
	for _, weekday := range projection.Weekdays {
		if weekday.DayState == "working" && weekday.TimingSetID != nil {
			weekdayByTimingSet[*weekday.TimingSetID] = append(weekdayByTimingSet[*weekday.TimingSetID], weekday.ISOWeekday)
		}
	}
	periodByID := make(map[int64]timetableSnapshotPeriodDetail, len(projection.Periods))
	for _, projected := range projection.Periods {
		var detail timetableSnapshotPeriodDetail
		if err := json.Unmarshal(projected.Raw, &detail); err != nil {
			return nil, fmt.Errorf("decode publication period %d: %w", projected.ID, err)
		}
		if detail.ID != projected.ID || detail.SchoolID != snapshot.SchoolID ||
			detail.AcademicYearID != snapshot.AcademicYearID || detail.TimingSetID != projected.TimingSetID {
			return nil, fmt.Errorf("publication period %d has inconsistent snapshot metadata", projected.ID)
		}
		startsAt, err := timetableSnapshotClock(detail.StartsAt)
		if err != nil { return nil, err }
		endsAt, err := timetableSnapshotClock(detail.EndsAt)
		if err != nil { return nil, err }
		detail.StartsAt, detail.EndsAt = startsAt, endsAt
		periodByID[detail.ID] = detail
		for _, day := range weekdayByTimingSet[detail.TimingSetID] {
			timingSetID := detail.TimingSetID
			result.Periods = append(result.Periods, OperationalTimetablePeriod{
				TimetablePeriod: TimetablePeriod{
					ID: detail.ID, SchoolID: detail.SchoolID, AcademicYearID: detail.AcademicYearID,
					PeriodNumber: detail.PeriodNumber, Name: detail.Name, StartsAt: detail.StartsAt,
					EndsAt: detail.EndsAt, IsBreak: detail.IsBreak, TimingSetID: &timingSetID,
					CreatedAt: detail.CreatedAt, UpdatedAt: detail.UpdatedAt,
				},
				TimetableVersionID: versionIDPointer, DayOfWeek: day,
			})
		}
	}
	sort.SliceStable(result.Periods, func(i, j int) bool {
		if result.Periods[i].DayOfWeek != result.Periods[j].DayOfWeek { return result.Periods[i].DayOfWeek < result.Periods[j].DayOfWeek }
		if result.Periods[i].PeriodNumber != result.Periods[j].PeriodNumber { return result.Periods[i].PeriodNumber < result.Periods[j].PeriodNumber }
		return result.Periods[i].ID < result.Periods[j].ID
	})

	entryIDs := make([]int64, 0, len(projection.Allocations))
	displayOrderByEntryID := make(map[int64]int, len(projection.Allocations))
	for _, allocation := range projection.Allocations {
		var detail timetableSnapshotAllocationDetail
		if err := json.Unmarshal(allocation.Raw, &detail); err != nil {
			return nil, fmt.Errorf("decode publication allocation %d: %w", allocation.ID, err)
		}
		e := detail.Entry
		if e.ID != allocation.ID || e.SchoolID != snapshot.SchoolID ||
			e.AcademicYearID != snapshot.AcademicYearID || e.PeriodID != allocation.PeriodID {
			return nil, fmt.Errorf("publication allocation %d has inconsistent snapshot metadata", allocation.ID)
		}
		period, ok := periodByID[e.PeriodID]
		if !ok { return nil, fmt.Errorf("publication allocation %d references missing period", e.ID) }
		if sectionFilter > 0 && e.SectionID != sectionFilter { continue }
		item := OperationalTimetableEntry{
			TimetableEntry: TimetableEntry{
				ID: e.ID, SchoolID: e.SchoolID, AcademicYearID: e.AcademicYearID,
				SectionID: e.SectionID, SectionName: detail.Section.Name, ClassName: detail.Class.Name,
				SubjectID: e.SubjectID, SubjectName: detail.Subject.Name,
				TeacherPrincipalID: e.TeacherPrincipalID, TeacherUsername: detail.Teacher.Username,
				TeacherSubjectAssignmentID: e.TeacherSubjectAssignmentID,
				PeriodID: e.PeriodID, PeriodNumber: period.PeriodNumber, PeriodName: period.Name,
				StartsAt: period.StartsAt, EndsAt: period.EndsAt, DayOfWeek: e.DayOfWeek,
				Room: e.Room, CreatedByPrincipalID: e.CreatedByPrincipalID,
				UpdatedByPrincipalID: e.UpdatedByPrincipalID, CreatedAt: e.CreatedAt,
				UpdatedAt: e.UpdatedAt, TimetableVersionID: versionIDPointer,
			},
		}
		result.Entries = append(result.Entries, item)
		entryIDs = append(entryIDs, e.ID)
		displayOrderByEntryID[e.ID] = detail.Section.DisplayOrder
	}
	if len(entryIDs) > 0 {
		rows, err := queryer.Query(ctx, `
			SELECT DISTINCT timetable_entry_id
			FROM public.staff_substitutions
			WHERE school_id=$1 AND timetable_entry_id=ANY($2::bigint[])
		`, snapshot.SchoolID, entryIDs)
		if err != nil { return nil, fmt.Errorf("load publication substitution indicators: %w", err) }
		hasHistory := make(map[int64]struct{}, len(entryIDs))
		for rows.Next() {
			var entryID int64
			if err := rows.Scan(&entryID); err != nil { rows.Close(); return nil, fmt.Errorf("scan publication substitution indicator: %w", err) }
			hasHistory[entryID] = struct{}{}
		}
		if err := rows.Err(); err != nil { rows.Close(); return nil, fmt.Errorf("iterate publication substitution indicators: %w", err) }
		rows.Close()
		for i := range result.Entries {
			if _, exists := hasHistory[result.Entries[i].ID]; exists {
				result.Entries[i].HasSubstitutionHistory = true
			}
		}
	}
	sort.SliceStable(result.Entries, func(i, j int) bool {
		a, b := result.Entries[i], result.Entries[j]
		if a.DayOfWeek != b.DayOfWeek { return a.DayOfWeek < b.DayOfWeek }
		if a.PeriodNumber != b.PeriodNumber { return a.PeriodNumber < b.PeriodNumber }
		if displayOrderByEntryID[a.ID] != displayOrderByEntryID[b.ID] { return displayOrderByEntryID[a.ID] < displayOrderByEntryID[b.ID] }
		if a.SectionName != b.SectionName { return a.SectionName < b.SectionName }
		return a.ID < b.ID
	})
	return result, nil
}
