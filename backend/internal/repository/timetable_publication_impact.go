package repository

import (
	"fmt"
	"sort"
	"time"
)

// TimetablePublicationDateConflict associates an allocation conflict with the
// exact school-local date on which the recurring weekday schedule applies.
type TimetablePublicationDateConflict struct {
	Date     string                    `json:"date"`
	Conflict TimetableScheduleConflict `json:"conflict"`
}

// FindTimetablePublicationScheduleConflicts evaluates one candidate version's
// recurring allocations over the exact school-local dates produced by
// TimetablePublicationAffectedDates. The entries must all belong to the
// candidate version and its immutable scope. This function deliberately does
// not merge other published scopes or inspect assignments, leave, covers, or
// uncovered decisions; those checks belong to the publication impact loader.
func FindTimetablePublicationScheduleConflicts(
	entries []TimetableEntry,
	affectedDates []string,
) ([]TimetablePublicationDateConflict, error) {
	byWeekday := make(map[int][]TimetableEntry, 7)
	for _, entry := range entries {
		if entry.DayOfWeek < 1 || entry.DayOfWeek > 7 {
			return nil, fmt.Errorf("timetable entry %d has invalid ISO weekday %d", entry.ID, entry.DayOfWeek)
		}
		byWeekday[entry.DayOfWeek] = append(byWeekday[entry.DayOfWeek], entry)
	}

	dates := append([]string(nil), affectedDates...)
	sort.Strings(dates)
	for i, date := range dates {
		parsed, err := time.Parse("2006-01-02", date)
		if err != nil || parsed.Format("2006-01-02") != date {
			return nil, fmt.Errorf("invalid affected school-local date %q", date)
		}
		if i > 0 && dates[i-1] == date {
			return nil, fmt.Errorf("duplicate affected school-local date %q", date)
		}
	}

	conflicts := make([]TimetablePublicationDateConflict, 0)
	for _, date := range dates {
		parsed, _ := time.Parse("2006-01-02", date)
		weekday := int(parsed.Weekday())
		if weekday == 0 {
			weekday = 7
		}
		allocations := byWeekday[weekday]
		if len(allocations) == 0 {
			continue
		}
		dayConflicts, err := findTimetableAllocationConflicts(allocations)
		if err != nil {
			return nil, fmt.Errorf("evaluate timetable allocations for %s: %w", date, err)
		}
		for _, conflict := range dayConflicts {
			conflicts = append(conflicts, TimetablePublicationDateConflict{
				Date: date, Conflict: conflict,
			})
		}
	}
	return conflicts, nil
}
