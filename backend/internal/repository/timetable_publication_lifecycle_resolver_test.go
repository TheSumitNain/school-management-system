package repository

import "testing"

func TestResolveTimetablePublicationForDateWithWithdrawals(t *testing.T) {
	first := publication(1, 11, "school_default", nil, "all_week", 127, 0, "2026-04-01")
	first.EndDate = "2027-03-31"
	second := publication(2, 12, "school_default", nil, "all_week", 127, 0, "2026-08-01")
	second.EndDate = "2027-03-31"
	supersede(&second, first.ID)
	withdrawal := TimetablePublicationWithdrawal{ID: 91, PublicationID: second.ID, SchoolID: 1, EffectiveFrom: "2026-09-15"}

	tests := []struct {
		name string
		date string
		wantID int64
		wantNil bool
	}{
		{name: "before successor", date: "2026-07-31", wantID: first.ID},
		{name: "successor before withdrawal", date: "2026-09-14", wantID: second.ID},
		{name: "withdrawal effective date has no fallback", date: "2026-09-15", wantNil: true},
		{name: "after withdrawal has no fallback", date: "2026-10-01", wantNil: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := ResolveTimetablePublicationForDateWithWithdrawals(
				[]TimetablePublication{first, second}, []TimetablePublicationWithdrawal{withdrawal},
				1, 7, 22, test.date, "2026-04-01", "2027-04-01",
			)
			if err != nil { t.Fatal(err) }
			if test.wantNil {
				if got != nil { t.Fatalf("got publication %+v, want no publication", got) }
				return
			}
			if got == nil || got.ID != test.wantID {
				t.Fatalf("got %+v, want publication %d", got, test.wantID)
			}
		})
	}
}

func TestResolveLatestTimetablePublicationWithWithdrawalsNeverFallsBack(t *testing.T) {
	first := publication(1, 11, "school_default", nil, "all_week", 127, 0, "2026-04-01")
	second := publication(2, 12, "school_default", nil, "all_week", 127, 0, "2026-08-01")
	supersede(&second, first.ID)
	withdrawal := TimetablePublicationWithdrawal{ID: 91, PublicationID: second.ID, SchoolID: 1, EffectiveFrom: "2026-09-15"}

	got, err := ResolveLatestTimetablePublicationWithWithdrawals(
		[]TimetablePublication{first, second}, []TimetablePublicationWithdrawal{withdrawal}, 1, 7,
	)
	if err != nil { t.Fatal(err) }
	if got != nil { t.Fatalf("withdrawn chain tip returned %+v; must not fall back", got) }

	republished := publication(3, 12, "school_default", nil, "all_week", 127, 0, "2026-10-01")
	supersede(&republished, second.ID)
	got, err = ResolveLatestTimetablePublicationWithWithdrawals(
		[]TimetablePublication{first, second, republished}, []TimetablePublicationWithdrawal{withdrawal}, 1, 7,
	)
	if err != nil { t.Fatal(err) }
	if got == nil || got.ID != republished.ID {
		t.Fatalf("republished episode = %+v, want new publication %d", got, republished.ID)
	}
}

func TestPublicationWithdrawalValidationFailsClosed(t *testing.T) {
	base := publication(1, 11, "school_default", nil, "all_week", 127, 0, "2026-04-01")
	tests := []struct { name string; events []TimetablePublicationWithdrawal }{
		{name: "unknown publication", events: []TimetablePublicationWithdrawal{{ID: 1, PublicationID: 99, SchoolID: 1, EffectiveFrom: "2026-05-01"}}},
		{name: "wrong school", events: []TimetablePublicationWithdrawal{{ID: 1, PublicationID: 1, SchoolID: 2, EffectiveFrom: "2026-05-01"}}},
		{name: "withdrawal before publication", events: []TimetablePublicationWithdrawal{{ID: 1, PublicationID: 1, SchoolID: 1, EffectiveFrom: "2026-03-31"}}},
		{name: "duplicate withdrawal", events: []TimetablePublicationWithdrawal{{ID: 1, PublicationID: 1, SchoolID: 1, EffectiveFrom: "2026-05-01"}, {ID: 2, PublicationID: 1, SchoolID: 1, EffectiveFrom: "2026-06-01"}}},
		{name: "duplicate event identity", events: []TimetablePublicationWithdrawal{{ID: 1, PublicationID: 1, SchoolID: 1, EffectiveFrom: "2026-05-01"}, {ID: 1, PublicationID: 1, SchoolID: 1, EffectiveFrom: "2026-06-01"}}},
		{name: "invalid date", events: []TimetablePublicationWithdrawal{{ID: 1, PublicationID: 1, SchoolID: 1, EffectiveFrom: "2026-02-30"}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := ResolveTimetablePublicationForDateWithWithdrawals(
				[]TimetablePublication{base}, test.events, 1, 7, 22,
				"2026-05-01", "2026-04-01", "2027-04-01",
			); err == nil { t.Fatal("expected invalid withdrawal ledger to fail closed") }
		})
	}
}
