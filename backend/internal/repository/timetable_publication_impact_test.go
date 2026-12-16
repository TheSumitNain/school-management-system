package repository

import (
	"testing"
)

func TestFindTimetablePublicationScheduleConflictsByAffectedDate(t *testing.T) {
	entries := []TimetableEntry{
		{ID: 10, DayOfWeek: 1, TeacherPrincipalID: 7, SectionID: 100, StartsAt: "09:00", EndsAt: "09:40"},
		{ID: 11, DayOfWeek: 1, TeacherPrincipalID: 7, SectionID: 101, StartsAt: "09:20", EndsAt: "10:00"},
		{ID: 12, DayOfWeek: 3, TeacherPrincipalID: 8, SectionID: 102, StartsAt: "09:00", EndsAt: "09:40"},
		{ID: 13, DayOfWeek: 7, TeacherPrincipalID: 9, SectionID: 103, StartsAt: "09:00", EndsAt: "09:40"},
	}
	got, err := FindTimetablePublicationScheduleConflicts(entries, []string{
		"2026-12-20", // Sunday
		"2026-12-16", // Wednesday
		"2026-12-14", // Monday
	})
	if err != nil {
		t.Fatalf("FindTimetablePublicationScheduleConflicts returned error: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d dated conflicts, want 1: %+v", len(got), got)
	}
	if got[0].Date != "2026-12-14" || got[0].Conflict.FirstEntryID != 10 || got[0].Conflict.SecondEntryID != 11 {
		t.Fatalf("unexpected dated conflict: %+v", got[0])
	}
}

func TestFindTimetablePublicationScheduleConflictsAllowsAdjacentAllocations(t *testing.T) {
	entries := []TimetableEntry{
		{ID: 1, DayOfWeek: 1, TeacherPrincipalID: 7, SectionID: 100, StartsAt: "09:00", EndsAt: "09:40"},
		{ID: 2, DayOfWeek: 1, TeacherPrincipalID: 7, SectionID: 100, StartsAt: "09:40", EndsAt: "10:20"},
	}
	got, err := FindTimetablePublicationScheduleConflicts(entries, []string{"2026-12-14"})
	if err != nil {
		t.Fatalf("FindTimetablePublicationScheduleConflicts returned error: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("got conflicts for adjacent half-open intervals: %+v", got)
	}
}

func TestFindTimetablePublicationScheduleConflictsRejectsInvalidDatesAndWeekdays(t *testing.T) {
	tests := []struct {
		name  string
		entries []TimetableEntry
		dates []string
	}{
		{name: "invalid date", dates: []string{"2026-02-30"}},
		{name: "non canonical date", dates: []string{"2026-2-3"}},
		{name: "year-zero date", dates: []string{"0000-12-31"}},
		{name: "duplicate date", dates: []string{"2026-12-14", "2026-12-14"}},
		{name: "invalid weekday", entries: []TimetableEntry{{ID: 3, DayOfWeek: 0}}, dates: []string{"2026-12-14"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := FindTimetablePublicationScheduleConflicts(tt.entries, tt.dates); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestFindTimetablePublicationScheduleConflictsPropagatesInvalidAllocation(t *testing.T) {
	entries := []TimetableEntry{
		{ID: 1, DayOfWeek: 1, TeacherPrincipalID: 7, SectionID: 100, StartsAt: "09:00", EndsAt: "09:40"},
		{ID: 2, DayOfWeek: 1, TeacherPrincipalID: 7, SectionID: 100, StartsAt: "09:30", EndsAt: "09:20"},
	}
	if _, err := FindTimetablePublicationScheduleConflicts(entries, []string{"2026-12-14"}); err == nil {
		t.Fatal("expected invalid allocation interval to fail closed")
	}
}

func TestFindTimetablePublicationScheduleConflictsValidatesSingleAllocation(t *testing.T) {
	entries := []TimetableEntry{
		{ID: 99, DayOfWeek: 1, TeacherPrincipalID: 7, SectionID: 100, StartsAt: "09:40", EndsAt: "09:00"},
	}
	if _, err := FindTimetablePublicationScheduleConflicts(entries, []string{"2026-12-14"}); err == nil {
		t.Fatal("expected a malformed single allocation to fail closed")
	}
}
