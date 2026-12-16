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
	if _, err := effectiveTimetableEntriesForPublicationDate(nil, map[int64]int64{}, "2026-02-30"); err == nil {
		t.Fatal("expected invalid date to be rejected")
	}
}
