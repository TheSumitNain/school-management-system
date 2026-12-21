package repository

import "testing"

func TestEffectiveTimetableEntriesForPublicationDateUsesResolvedVersionPerSection(t *testing.T) {
	defaultVersion := int64(10)
	overrideVersion := int64(20)
	entries := []TimetableEntry{
		{ID: 1, SectionID: 100, DayOfWeek: 1, TimetableVersionID: &defaultVersion},
		{ID: 2, SectionID: 100, DayOfWeek: 1, TimetableVersionID: &overrideVersion},
		{ID: 3, SectionID: 101, DayOfWeek: 1, TimetableVersionID: &defaultVersion},
		{ID: 4, SectionID: 101, DayOfWeek: 2, TimetableVersionID: &defaultVersion},
		{ID: 5, SectionID: 102, DayOfWeek: 1, TimetableVersionID: nil},
	}
	got, err := effectiveTimetableEntriesForPublicationDate(entries, map[int64]int64{
		100: overrideVersion,
		101: defaultVersion,
	}, "2026-12-14") // Monday
	if err != nil {
		t.Fatalf("filter effective publication entries: %v", err)
	}
	if len(got) != 2 || got[0].ID != 2 || got[1].ID != 3 {
		t.Fatalf("effective entry IDs = %+v, want [2 3]", got)
	}
}

func TestEffectiveTimetableEntriesForPublicationDateRejectsInvalidDate(t *testing.T) {
	for _, date := range []string{"2026-02-30", "0000-12-31", "2026-2-03"} {
		t.Run(date, func(t *testing.T) {
			if _, err := effectiveTimetableEntriesForPublicationDate(nil, map[int64]int64{}, date); err == nil {
				t.Fatal("expected invalid PostgreSQL DATE representation to be rejected")
			}
		})
	}
}

func TestEffectiveTimetableEntriesForPublicationDateDoesNotRestoreLegacyAfterExpiry(t *testing.T) {
	version := int64(10)
	entries := []TimetableEntry{
		{ID: 1, SectionID: 100, DayOfWeek: 1, TimetableVersionID: &version},
		{ID: 2, SectionID: 100, DayOfWeek: 1, TimetableVersionID: nil},
	}
	got, err := effectiveTimetableEntriesForPublicationDate(entries, map[int64]int64{100: -1}, "2026-12-14")
	if err != nil { t.Fatal(err) }
	if len(got) != 0 { t.Fatalf("expired timetable must select no entries, got %+v", got) }
}
