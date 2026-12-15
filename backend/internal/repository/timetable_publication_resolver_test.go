package repository

import "testing"

func publication(id, versionID int64, scope string, sectionID *int64, dayScope string, mask, priority int, effective string) TimetablePublication {
	return TimetablePublication{
		ID: id, SchoolID: 1, AcademicYearID: 7, ScopeType: scope,
		SectionID: sectionID, DayScopeType: dayScope, WeekdayMask: mask,
		Priority: priority, TimetableVersionID: versionID, EffectiveFrom: effective,
	}
}

func supersede(current *TimetablePublication, predecessorID int64) {
	current.SupersedesPublicationID = &predecessorID
}

func TestResolveTimetablePublicationForDateUsesLatestWithinEachChain(t *testing.T) {
	old := publication(1, 11, "school_default", nil, "all_week", 127, 0, "2026-04-01")
	next := publication(2, 12, "school_default", nil, "all_week", 127, 0, "2026-08-01")
	supersede(&next, old.ID)
	got, err := ResolveTimetablePublicationForDate([]TimetablePublication{old, next}, 1, 7, 22, "2026-08-03", "2026-04-01", "2027-04-01")
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.ID != 2 {
		t.Fatalf("selected publication = %+v, want id 2", got)
	}
}

func TestResolveTimetablePublicationForDatePrefersOverrideRegardlessOfDefaultPriority(t *testing.T) {
	section := int64(22)
	defaultPub := publication(1, 11, "school_default", nil, "all_week", 127, 1000, "2026-04-01")
	override := publication(2, 12, "section_override", &section, "selected_weekdays", 1<<0, -1000, "2026-04-01")
	got, err := ResolveTimetablePublicationForDate([]TimetablePublication{defaultPub, override}, 1, 7, section, "2026-04-06", "2026-04-01", "2027-04-01")
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.ID != 2 {
		t.Fatalf("selected publication = %+v, want section override id 2", got)
	}
}

func TestResolveTimetablePublicationForDateFallsBackToDefaultOutsideOverrideWeekday(t *testing.T) {
	section := int64(22)
	defaultPub := publication(1, 11, "school_default", nil, "all_week", 127, 0, "2026-04-01")
	override := publication(2, 12, "section_override", &section, "selected_weekdays", 1<<0, 100, "2026-04-01")
	got, err := ResolveTimetablePublicationForDate([]TimetablePublication{defaultPub, override}, 1, 7, section, "2026-04-07", "2026-04-01", "2027-04-01")
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.ID != 1 {
		t.Fatalf("selected publication = %+v, want default id 1", got)
	}
}

func TestResolveTimetablePublicationForDateUsesPriorityThenEffectiveDate(t *testing.T) {
	monday := publication(1, 11, "school_default", nil, "selected_weekdays", 1<<0, 5, "2026-04-01")
	higherPriority := publication(2, 12, "school_default", nil, "all_week", 127, 10, "2026-04-01")
	got, err := ResolveTimetablePublicationForDate([]TimetablePublication{monday, higherPriority}, 1, 7, 22, "2026-04-06", "2026-04-01", "2027-04-01")
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.ID != 2 {
		t.Fatalf("selected publication = %+v, want priority winner id 2", got)
	}
}

func TestResolveTimetablePublicationForDateRejectsOutsideYearAndInvalidLineage(t *testing.T) {
	base := publication(1, 11, "school_default", nil, "all_week", 127, 0, "2026-04-01")
	next := publication(2, 12, "school_default", nil, "all_week", 127, 0, "2026-08-01")
	supersede(&next, 99)
	tests := []struct {
		name string
		date string
		pubs []TimetablePublication
	}{
		{name: "before year", date: "2026-03-31", pubs: []TimetablePublication{base}},
		{name: "exclusive year end", date: "2027-04-01", pubs: []TimetablePublication{base}},
		{name: "broken predecessor", date: "2026-08-03", pubs: []TimetablePublication{base, next}},
		{name: "duplicate chain date", date: "2026-04-06", pubs: []TimetablePublication{base, publication(2, 12, "school_default", nil, "all_week", 127, 0, "2026-04-01")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := ResolveTimetablePublicationForDate(tt.pubs, 1, 7, 22, tt.date, "2026-04-01", "2027-04-01"); err == nil {
				t.Fatal("expected resolver error")
			}
		})
	}
}

func TestTimetablePublicationEffectiveUntilExclusiveUsesSuccessorOrYearEnd(t *testing.T) {
	current := publication(1, 11, "school_default", nil, "all_week", 127, 0, "2026-04-01")
	next := publication(2, 12, "school_default", nil, "all_week", 127, 0, "2026-09-01")
	supersede(&next, current.ID)

	until, err := TimetablePublicationEffectiveUntilExclusive([]TimetablePublication{current, next}, current, "2027-04-01")
	if err != nil {
		t.Fatal(err)
	}
	if until != "2026-09-01" {
		t.Fatalf("effective_until_exclusive=%s, want 2026-09-01", until)
	}

	until, err = TimetablePublicationEffectiveUntilExclusive([]TimetablePublication{current}, current, "2027-04-01")
	if err != nil {
		t.Fatal(err)
	}
	if until != "2027-04-01" {
		t.Fatalf("effective_until_exclusive=%s, want academic-year end", until)
	}
}

func TestTimetablePublicationEffectiveUntilExclusiveRejectsForksAndWrongScope(t *testing.T) {
	current := publication(1, 11, "school_default", nil, "all_week", 127, 0, "2026-04-01")
	first := publication(2, 12, "school_default", nil, "all_week", 127, 0, "2026-08-01")
	second := publication(3, 13, "school_default", nil, "all_week", 127, 0, "2026-09-01")
	supersede(&first, current.ID)
	supersede(&second, current.ID)
	if _, err := TimetablePublicationEffectiveUntilExclusive([]TimetablePublication{current, first, second}, current, "2027-04-01"); err == nil {
		t.Fatal("expected multiple-successor error")
	}

	section := int64(22)
	wrongScope := publication(4, 14, "section_override", &section, "all_week", 127, 0, "2026-10-01")
	supersede(&wrongScope, current.ID)
	if _, err := TimetablePublicationEffectiveUntilExclusive([]TimetablePublication{current, wrongScope}, current, "2027-04-01"); err == nil {
		t.Fatal("expected wrong-scope successor error")
	}
}
