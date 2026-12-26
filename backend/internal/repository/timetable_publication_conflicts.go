package repository

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// TimetableScheduleConflict describes a pair of allocations whose half-open
// clock intervals overlap and claim at least one shared schedule resource.
// Callers pass only entries from the single version selected for one date;
// date/scope resolution and operational-record checks remain separate.
type TimetableScheduleConflict struct {
	FirstEntryID  int64    `json:"first_entry_id"`
	SecondEntryID int64    `json:"second_entry_id"`
	StartsAt      string   `json:"starts_at"`
	EndsAt        string   `json:"ends_at"`
	ResourceTypes []string `json:"resource_types"`
}

type timetableAllocationInterval struct {
	entry TimetableEntry
	start time.Time
	end   time.Time
}

func normalizeTimetableRoom(room *string) string {
	if room == nil {
		return ""
	}
	return strings.ToLower(strings.Join(strings.Fields(*room), " "))
}

// findTimetableAllocationConflicts checks a single already-resolved date's
// allocations. Intervals are half-open [start,end), so adjacent periods do
// not conflict. Room normalization is comparison-only; stored labels are
// never changed.
func findTimetableAllocationConflicts(entries []TimetableEntry) ([]TimetableScheduleConflict, error) {
	intervals := make([]timetableAllocationInterval, 0, len(entries))
	for _, entry := range entries {
		start, err := time.Parse("15:04", entry.StartsAt)
		if err != nil {
			return nil, fmt.Errorf("timetable entry %d has invalid start time %q: %w", entry.ID, entry.StartsAt, err)
		}
		end, err := time.Parse("15:04", entry.EndsAt)
		if err != nil {
			return nil, fmt.Errorf("timetable entry %d has invalid end time %q: %w", entry.ID, entry.EndsAt, err)
		}
		if !end.After(start) {
			return nil, fmt.Errorf("timetable entry %d has a non-positive clock interval", entry.ID)
		}
		intervals = append(intervals, timetableAllocationInterval{entry: entry, start: start, end: end})
	}

	sort.Slice(intervals, func(i, j int) bool {
		if intervals[i].start.Equal(intervals[j].start) {
			return intervals[i].entry.ID < intervals[j].entry.ID
		}
		return intervals[i].start.Before(intervals[j].start)
	})

	conflicts := make([]TimetableScheduleConflict, 0)
	for i := 0; i < len(intervals); i++ {
		left := intervals[i]
		for j := i + 1; j < len(intervals); j++ {
			right := intervals[j]
			// Half-open intervals that only touch at a boundary are valid.
			if !right.start.Before(left.end) {
				break
			}
			overlapStart := left.start
			if right.start.After(overlapStart) {
				overlapStart = right.start
			}
			overlapEnd := left.end
			if right.end.Before(overlapEnd) {
				overlapEnd = right.end
			}
			if !overlapStart.Before(overlapEnd) {
				continue
			}

			resources := make([]string, 0, 3)
			if left.entry.TeacherPrincipalID > 0 &&
				left.entry.TeacherPrincipalID == right.entry.TeacherPrincipalID {
				resources = append(resources, "teacher")
			}
			if left.entry.SectionID > 0 && left.entry.SectionID == right.entry.SectionID {
				resources = append(resources, "section")
			}
			leftRoom, rightRoom := normalizeTimetableRoom(left.entry.Room), normalizeTimetableRoom(right.entry.Room)
			if leftRoom != "" && leftRoom == rightRoom {
				resources = append(resources, "room")
			}
			if len(resources) == 0 {
				continue
			}
			firstID, secondID := left.entry.ID, right.entry.ID
			if firstID > secondID {
				firstID, secondID = secondID, firstID
			}
			conflicts = append(conflicts, TimetableScheduleConflict{
				FirstEntryID: firstID, SecondEntryID: secondID,
				StartsAt: overlapStart.Format("15:04"), EndsAt: overlapEnd.Format("15:04"),
				ResourceTypes: resources,
			})
		}
	}

	sort.Slice(conflicts, func(i, j int) bool {
		if conflicts[i].FirstEntryID == conflicts[j].FirstEntryID {
			return conflicts[i].SecondEntryID < conflicts[j].SecondEntryID
		}
		return conflicts[i].FirstEntryID < conflicts[j].FirstEntryID
	})
	return conflicts, nil
}
