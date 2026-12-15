package repository

import (
	"reflect"
	"testing"
)

func timetableConflictEntry(id, sectionID, teacherID int64, start, end string, room *string) TimetableEntry {
	return TimetableEntry{ID:id, SectionID:sectionID, TeacherPrincipalID:teacherID, StartsAt:start, EndsAt:end, Room:room}
}

func TestFindTimetableAllocationConflictsUsesHalfOpenIntervals(t *testing.T) {
	entries := []TimetableEntry{
		timetableConflictEntry(1, 10, 100, "09:00", "09:40", nil),
		timetableConflictEntry(2, 11, 101, "09:40", "10:20", nil),
	}
	got, err := findTimetableAllocationConflicts(entries)
	if err != nil { t.Fatal(err) }
	if len(got) != 0 { t.Fatalf("adjacent periods produced conflicts: %+v", got) }
}

func TestFindTimetableAllocationConflictsDetectsSharedResources(t *testing.T) {
	roomA, roomB := "  Science   Lab ", "science lab"
	entries := []TimetableEntry{
		timetableConflictEntry(9, 10, 100, "09:00", "09:50", &roomA),
		timetableConflictEntry(3, 11, 101, "09:20", "10:00", &roomB),
		timetableConflictEntry(7, 10, 102, "09:10", "09:30", nil),
		timetableConflictEntry(8, 12, 100, "09:15", "09:35", nil),
	}
	got, err := findTimetableAllocationConflicts(entries)
	if err != nil { t.Fatal(err) }
	want := []TimetableScheduleConflict{
		{FirstEntryID:3,SecondEntryID:9,StartsAt:"09:20",EndsAt:"09:50",ResourceTypes:[]string{"room"}},
		{FirstEntryID:7,SecondEntryID:9,StartsAt:"09:10",EndsAt:"09:30",ResourceTypes:[]string{"section"}},
		{FirstEntryID:8,SecondEntryID:9,StartsAt:"09:15",EndsAt:"09:35",ResourceTypes:[]string{"teacher"}},
	}
	if !reflect.DeepEqual(got,want) { t.Fatalf("conflicts = %+v, want %+v",got,want) }
}

func TestFindTimetableAllocationConflictsIgnoresBlankRooms(t *testing.T) {
	blankA, blankB := "   ", "\t"
	entries := []TimetableEntry{
		timetableConflictEntry(1, 10, 100, "09:00", "09:30", &blankA),
		timetableConflictEntry(2, 11, 101, "09:10", "09:40", &blankB),
	}
	got, err := findTimetableAllocationConflicts(entries)
	if err != nil { t.Fatal(err) }
	if len(got) != 0 { t.Fatalf("blank rooms claimed a shared resource: %+v",got) }
}

func TestFindTimetableAllocationConflictsRejectsInvalidIntervals(t *testing.T) {
	tests := []TimetableEntry{
		timetableConflictEntry(1,10,100,"09:40","09:00",nil),
		timetableConflictEntry(2,10,100,"09:00","09:00",nil),
		timetableConflictEntry(3,10,100,"bad","09:30",nil),
	}
	for _, entry := range tests {
		if _, err := findTimetableAllocationConflicts([]TimetableEntry{entry}); err == nil {
			t.Errorf("entry %d with %q-%q was accepted",entry.ID,entry.StartsAt,entry.EndsAt)
		}
	}
}
