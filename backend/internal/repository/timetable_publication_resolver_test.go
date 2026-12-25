package repository

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func publication(id, versionID int64, scope string, sectionID *int64, dayScope string, mask, priority int, effective string) TimetablePublication {
	return TimetablePublication{
		ID: id, SchoolID: 1, AcademicYearID: 7, ScopeType: scope,
		SectionID: sectionID, DayScopeType: dayScope, WeekdayMask: mask,
		Priority: priority, TimetableVersionID: versionID, EffectiveFrom: effective, EndDate: "2027-03-31",
	}
}

func supersede(current *TimetablePublication, predecessorID int64) {
	current.SupersedesPublicationID = &predecessorID
	current.GlobalPredecessorPublicationID = &predecessorID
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

func TestResolveTimetablePublicationForDateRejectsSectionOverrides(t *testing.T) {
	section := int64(22)
	override := publication(2, 12, "section_override", &section, "all_week", 127, 0, "2026-04-01")
	if _, err := ResolveTimetablePublicationForDate([]TimetablePublication{override}, 1, 7, section, "2026-04-06", "2026-04-01", "2027-04-01"); err == nil {
		t.Fatal("expected section override to be rejected by the school-wide resolver")
	}
}

func TestResolveTimetablePublicationForDateRejectsSelectedWeekdayPublications(t *testing.T) {
	selectedWeekdays := publication(2, 12, "school_default", nil, "selected_weekdays", 1<<0, 0, "2026-04-01")
	if _, err := ResolveTimetablePublicationForDate([]TimetablePublication{selectedWeekdays}, 1, 7, 22, "2026-04-06", "2026-04-01", "2027-04-01"); err == nil {
		t.Fatal("expected selected-weekday publication to be rejected by the school-wide resolver")
	}
}

func TestResolveTimetablePublicationForDateUsesGlobalChronologicalOrder(t *testing.T) {
	first := publication(1, 11, "school_default", nil, "all_week", 127, 1000, "2026-04-01")
	next := publication(2, 12, "school_default", nil, "all_week", 127, -1000, "2026-08-01")
	supersede(&next, first.ID)
	got, err := ResolveTimetablePublicationForDate([]TimetablePublication{first, next}, 1, 7, 22, "2026-08-03", "2026-04-01", "2027-04-01")
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.ID != next.ID {
		t.Fatalf("selected publication = %+v, want latest global publication %d", got, next.ID)
	}
}

func TestResolveTimetablePublicationForDateTransitionsAcrossAcademicYears(t *testing.T) {
	first:=publication(101,1101,"school_default",nil,"all_week",127,0,"2026-04-01")
	first.AcademicYearID=7
	first.EndDate="2027-03-31"
	next:=publication(102,1102,"school_default",nil,"all_week",127,0,"2027-04-01")
	next.AcademicYearID=8
	next.EndDate="2028-03-31"
	supersede(&next,first.ID)

	selected,err:=ResolveTimetablePublicationForDate([]TimetablePublication{first,next},1,8,900,"2027-04-01","2027-04-01","2028-04-01")
	if err!=nil { t.Fatal(err) }
	if selected==nil || selected.ID!=next.ID { t.Fatalf("next academic year resolved %+v, want global successor %d",selected,next.ID) }

	oldYear,err:=ResolveTimetablePublicationForDate([]TimetablePublication{first,next},1,7,800,"2027-03-31","2026-04-01","2027-04-01")
	if err!=nil { t.Fatal(err) }
	if oldYear==nil || oldYear.ID!=first.ID { t.Fatalf("previous academic year resolved %+v, want publication %d",oldYear,first.ID) }

	until,err:=TimetablePublicationEffectiveUntilExclusive([]TimetablePublication{first,next},first,"2027-04-01")
	if err!=nil { t.Fatal(err) }
	if until!="2027-04-01" { t.Fatalf("previous publication exclusive end=%s, want cross-year successor date 2027-04-01",until) }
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

func TestPrepareTimetablePublicationAppendCreatesRootAndSuccessorPlans(t *testing.T) {
	candidate := TimetablePublicationCandidate{
		VersionID: 11, SchoolID: 1, AcademicYearID: 7,
		ScopeType: "school_default", DayScopeType: "all_week", WeekdayMask: 127,
		Priority: 0, VersionStatus: "draft", IsReady: true,
		EffectiveFrom: "2026-04-01", EndDate: "2027-03-31", Reason: "  Initial schedule  ",
	}
	root, err := PrepareTimetablePublicationAppend(nil, nil, candidate, "2026-04-01", "2027-04-01")
	if err != nil {
		t.Fatal(err)
	}
	if root.Publication.SupersedesPublicationID != nil || root.Publication.TimetableVersionID != 11 {
		t.Fatalf("root append plan = %+v", root)
	}
	if root.EffectiveUntilExclusive != "2027-04-01" || root.Reason != "Initial schedule" {
		t.Fatalf("root interval/reason = %+v", root)
	}

	previous := publication(4, 10, "school_default", nil, "all_week", 127, 0, "2026-04-01")
	previous.EndDate = "2026-08-31"
	candidate.VersionID = 11
	candidate.EffectiveFrom = "2026-09-01"
	next, err := PrepareTimetablePublicationAppend([]TimetablePublication{previous}, lifecyclePublishedEventsForLedger([]TimetablePublication{previous}), candidate, "2026-04-01", "2027-04-01")
	if err != nil {
		t.Fatal(err)
	}
	if next.Publication.SupersedesPublicationID == nil || *next.Publication.SupersedesPublicationID != previous.ID {
		t.Fatalf("successor append predecessor = %+v, want %d", next.Publication.SupersedesPublicationID, previous.ID)
	}
}

func TestPrepareTimetablePublicationAppendUsesInclusivePublishedDateWindows(t *testing.T) {
	previous := publication(1, 10, "school_default", nil, "all_week", 127, 0, "2026-04-01")
	previous.EndDate = "2026-08-31"
	publishedEvent := TimetablePublicationLifecycleEvent{
		ID: 1, SchoolID: 1, EventType: "published", PublicationID: previous.ID,
		EffectiveSchoolDate: previous.EffectiveFrom,
	}
	candidate := TimetablePublicationCandidate{
		VersionID: 11, SchoolID: 1, AcademicYearID: 7,
		ScopeType: "school_default", DayScopeType: "all_week", WeekdayMask: 127,
		VersionStatus: "draft", IsReady: true, EffectiveFrom: "2026-08-31",
		EndDate: "2027-03-31", Reason: "Replacement timetable",
	}

	if _, err := PrepareTimetablePublicationAppend(
		[]TimetablePublication{previous}, []TimetablePublicationLifecycleEvent{publishedEvent},
		candidate, "2026-04-01", "2027-04-01",
	); err == nil {
		t.Fatal("same-day inclusive End Date overlap was accepted")
	} else {
		var overlap *TimetablePublicationOverlapError
		if !errors.As(err, &overlap) {
			t.Fatalf("overlap error type=%T (%v); want structured overlap error", err, err)
		}
		if overlap.PublicationID != previous.ID || overlap.TimetableVersionID != previous.TimetableVersionID ||
			overlap.EffectiveFrom != "2026-08-31" || overlap.ConflictingStartDate != "2026-04-01" ||
			overlap.ConflictingEndDate != "2026-08-31" || !errors.Is(err, ErrTimetablePublicationConflict) {
			t.Fatalf("structured overlap details=%+v; want publication/date details and conflict sentinel", overlap)
		}
		if !strings.Contains(err.Error(), "2026-08-31") {
			t.Fatalf("overlap message omits inclusive conflicting date: %v", err)
		}
	}

	candidate.EffectiveFrom = "2026-09-01"
	if _, err := PrepareTimetablePublicationAppend(
		[]TimetablePublication{previous}, []TimetablePublicationLifecycleEvent{publishedEvent},
		candidate, "2026-04-01", "2027-04-01",
	); err != nil {
		t.Fatalf("day after inclusive End Date should be publishable: %v", err)
	}
}

func TestPrepareTimetablePublicationAppendRejectsInvalidCandidateAndChain(t *testing.T) {
	base := TimetablePublicationCandidate{
		VersionID: 11, SchoolID: 1, AcademicYearID: 7,
		ScopeType: "school_default", DayScopeType: "all_week", WeekdayMask: 127,
		VersionStatus: "draft", IsReady: true, EffectiveFrom: "2026-08-01", EndDate: "2027-03-31", Reason: "Valid reason",
	}
	existing := publication(4, 10, "school_default", nil, "all_week", 127, 0, "2026-08-01")
	next := publication(5, 9, "school_default", nil, "all_week", 127, 0, "2026-09-01")
	supersede(&next, 99)
	tests := []struct {
		name string
		candidate TimetablePublicationCandidate
		ledger []TimetablePublication
	}{
		{name: "published version", candidate: func() TimetablePublicationCandidate { v:=base; v.VersionStatus="published"; return v }()},
		{name: "not ready", candidate: func() TimetablePublicationCandidate { v:=base; v.IsReady=false; return v }()},
		{name: "blank reason", candidate: func() TimetablePublicationCandidate { v:=base; v.Reason="  "; return v }()},
		{name: "date not after tip", candidate: base, ledger: []TimetablePublication{existing}},
		{name: "version already published", candidate: func() TimetablePublicationCandidate { v:=base; v.VersionID=10; return v }(), ledger: []TimetablePublication{existing}},
		{name: "broken chain", candidate: base, ledger: []TimetablePublication{existing,next}},
		{name: "outside academic year", candidate: func() TimetablePublicationCandidate { v:=base; v.EffectiveFrom="2027-04-01"; return v }()},
		{name: "year-zero effective date", candidate: func() TimetablePublicationCandidate { v:=base; v.EffectiveFrom="0000-12-31"; return v }()},
	}
	for _, tt := range tests {
		t.Run(tt.name,func(t *testing.T){
			if _,err:=PrepareTimetablePublicationAppend(tt.ledger,lifecyclePublishedEventsForLedger(tt.ledger),tt.candidate,"2026-04-01","2027-04-01");err==nil{
				t.Fatal("expected append plan validation error")
			}
		})
	}
}

func TestPrepareTimetablePublicationAppendDistinguishesAlreadyPublishedVersion(t *testing.T) {
	candidate := TimetablePublicationCandidate{
		VersionID: 9, SchoolID: 1, AcademicYearID: 7,
		ScopeType: "school_default", DayScopeType: "all_week", WeekdayMask: 127,
		VersionStatus: "published", IsReady: true,
		EffectiveFrom: "2027-02-01", EndDate: "2027-03-31", Reason: "Retry publication",
	}
	_, err := PrepareTimetablePublicationAppend(nil, nil, candidate, "2026-04-01", "2027-04-01")
	if !errors.Is(err, ErrTimetablePublicationVersionAlreadyPublished) {
		t.Fatalf("published version error = %v; want ErrTimetablePublicationVersionAlreadyPublished", err)
	}
	if errors.Is(err, ErrTimetablePublicationConflict) {
		t.Fatalf("already-published status must not be reported as a stale publication-chain conflict: %v", err)
	}
}

func TestTimetablePublicationAffectedDatesUsesHalfOpenWeekdayScope(t *testing.T) {
	dates, err := TimetablePublicationAffectedDates("2026-04-06", "2026-04-10", "selected_weekdays", 5)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"2026-04-06", "2026-04-08"}
	if !reflect.DeepEqual(dates, want) {
		t.Fatalf("affected dates=%v, want %v", dates, want)
	}

	allDays, err := TimetablePublicationAffectedDates("2026-04-06", "2026-04-09", "all_week", 127)
	if err != nil {
		t.Fatal(err)
	}
	wantAll := []string{"2026-04-06", "2026-04-07", "2026-04-08"}
	if !reflect.DeepEqual(allDays, wantAll) {
		t.Fatalf("all-week dates=%v, want %v", allDays, wantAll)
	}
}

func TestTimetablePublicationAffectedDatesRejectsInvalidIntervalsAndMasks(t *testing.T) {
	tests := []struct {
		name string
		start string
		end string
		scope string
		mask int
	}{
		{name: "empty interval", start: "2026-04-06", end: "2026-04-06", scope: "all_week", mask: 127},
		{name: "reversed interval", start: "2026-04-07", end: "2026-04-06", scope: "all_week", mask: 127},
		{name: "invalid all-week mask", start: "2026-04-06", end: "2026-04-07", scope: "all_week", mask: 1},
		{name: "invalid selected mask", start: "2026-04-06", end: "2026-04-07", scope: "selected_weekdays", mask: 127},
		{name: "unknown scope", start: "2026-04-06", end: "2026-04-07", scope: "weekday", mask: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := TimetablePublicationAffectedDates(tt.start, tt.end, tt.scope, tt.mask); err == nil {
				t.Fatal("expected affected-date validation error")
			}
		})
	}
}

func TestPrepareTimetablePublicationAppendUsesCanonicalReasonByteContract(t *testing.T) {
	candidate := TimetablePublicationCandidate{
		VersionID: 11, SchoolID: 1, AcademicYearID: 7,
		ScopeType: "school_default", DayScopeType: "all_week", WeekdayMask: 127,
		VersionStatus: "draft", IsReady: true, EffectiveFrom: "2026-04-01", EndDate: "2027-03-31",
		Reason: strings.Repeat("é", 250),
	}
	plan, err := PrepareTimetablePublicationAppend(nil, nil, candidate, "2026-04-01", "2027-04-01")
	if err != nil {
		t.Fatalf("500 UTF-8 bytes should be accepted: %v", err)
	}
	if plan.Reason != candidate.Reason {
		t.Fatalf("plan reason changed unexpectedly: got %q want %q", plan.Reason, candidate.Reason)
	}
	candidate.Reason = strings.Repeat("é", 251)
	if _, err := PrepareTimetablePublicationAppend(nil, nil, candidate, "2026-04-01", "2027-04-01"); err == nil {
		t.Fatal("502 UTF-8 bytes should be rejected")
	}

	candidate.Reason = "  \u00a0  "
	plan, err = PrepareTimetablePublicationAppend(nil, nil, candidate, "2026-04-01", "2027-04-01")
	if err != nil {
		t.Fatalf("non-ASCII whitespace must be preserved under PostgreSQL btrim parity: %v", err)
	}
	if plan.Reason != "\u00a0" {
		t.Fatalf("plan reason = %q, want preserved non-ASCII whitespace", plan.Reason)
	}
}

func TestPrepareTimetablePublicationAppendRejectsSectionOverride(t *testing.T) {
	sectionID := int64(22)
	candidate := TimetablePublicationCandidate{
		VersionID: 11, SchoolID: 1, AcademicYearID: 7,
		ScopeType: "section_override", SectionID: &sectionID,
		DayScopeType: "all_week", WeekdayMask: 127,
		VersionStatus: "draft", IsReady: true, EffectiveFrom: "2026-04-01",
		EndDate: "2027-03-31", Reason: "Override",
	}
	if _, err := PrepareTimetablePublicationAppend(nil, nil, candidate, "2026-04-01", "2027-04-01"); err == nil {
		t.Fatal("expected section override publication to be rejected")
	}
}

func TestResolveTimetablePublicationForDateRejectsDuplicateGlobalEffectiveDates(t *testing.T) {
	first := publication(10, 20, "school_default", nil, "all_week", 127, 5, "2026-04-01")
	second := publication(11, 21, "school_default", nil, "all_week", 127, 5, "2026-04-01")
	if _, err := ResolveTimetablePublicationForDate(
		[]TimetablePublication{first, second}, 1, 7, 22,
		"2026-04-06", "2026-04-01", "2027-04-01",
	); err == nil {
		t.Fatal("expected duplicate school-wide effective dates to fail closed")
	}
}

func TestTimetablePublicationAffectedDatesRejectsPostgreSQLYearZeroAndNonCanonicalDates(t *testing.T) {
	tests := []struct {
		name, start, end string
	}{
		{name: "year-zero start", start: "0000-12-31", end: "0001-01-02"},
		{name: "year-zero end", start: "0001-01-01", end: "0000-12-31"},
		{name: "non-canonical start", start: "0001-1-01", end: "0001-01-02"},
		{name: "non-canonical end", start: "0001-01-01", end: "0001-1-02"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := TimetablePublicationAffectedDates(tt.start, tt.end, "all_week", 127); err == nil {
				t.Fatal("expected PostgreSQL DATE domain validation error")
			}
		})
	}
}

func TestPublicationDateHelpersRejectYearZeroAndNonCanonicalDates(t *testing.T) {
	base := publication(1, 11, "school_default", nil, "all_week", 127, 0, "2026-04-01")
	for _, date := range []string{"0000-12-31", "2026-4-01"} {
		t.Run("resolver "+date, func(t *testing.T) {
			if _, err := ResolveTimetablePublicationForDate([]TimetablePublication{base}, 1, 7, 22, date, "2026-04-01", "2027-04-01"); err == nil {
				t.Fatal("expected invalid canonical date error")
			}
		})
	}
	for _, date := range []string{"0000-12-31", "2026-4-01"} {
		t.Run("effective-until "+date, func(t *testing.T) {
			if _, err := TimetablePublicationEffectiveUntilExclusive([]TimetablePublication{base}, base, date); err == nil {
				t.Fatal("expected invalid academic-year end")
			}
		})
	}
	invalidLedger := publication(2, 12, "school_default", nil, "all_week", 127, 0, "0000-12-31")
	candidate := TimetablePublicationCandidate{
		VersionID: 13, SchoolID: 1, AcademicYearID: 7,
		ScopeType: "school_default", DayScopeType: "all_week", WeekdayMask: 127,
		VersionStatus: "draft", IsReady: true, EffectiveFrom: "2026-08-01", EndDate: "2027-03-31", Reason: "Valid",
	}
	if _, err := PrepareTimetablePublicationAppend([]TimetablePublication{invalidLedger}, lifecyclePublishedEventsForLedger([]TimetablePublication{invalidLedger}), candidate, "2026-04-01", "2027-04-01"); err == nil {
		t.Fatal("expected invalid existing ledger date to be rejected")
	}
}

func TestPrepareTimetablePublicationAppendRejectsYearZeroAcademicBoundaries(t *testing.T) {
	candidate := TimetablePublicationCandidate{
		VersionID: 11, SchoolID: 1, AcademicYearID: 7,
		ScopeType: "school_default", DayScopeType: "all_week", WeekdayMask: 127,
		VersionStatus: "draft", IsReady: true, EffectiveFrom: "0001-01-01", EndDate: "2026-12-31", Reason: "Valid reason",
	}
	tests := []struct {
		name, start, end string
	}{
		{name: "year-zero start", start: "0000-01-01", end: "0001-01-02"},
		{name: "year-zero end", start: "0001-01-01", end: "0000-12-31"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := PrepareTimetablePublicationAppend(nil, nil, candidate, tt.start, tt.end); err == nil {
				t.Fatal("expected year-zero academic boundary to be rejected")
			}
		})
	}
}


func lifecyclePublishedEventsForLedger(ledger []TimetablePublication) []TimetablePublicationLifecycleEvent {
	events := make([]TimetablePublicationLifecycleEvent, 0, len(ledger))
	var predecessor *int64
	for i, publication := range ledger {
		id := int64(i + 1)
		events = append(events, TimetablePublicationLifecycleEvent{
			ID: id, SchoolID: publication.SchoolID, EventType: "published",
			PublicationID: publication.ID, PredecessorEventID: predecessor,
			EffectiveSchoolDate: publication.EffectiveFrom,
		})
		predecessor = &id
	}
	return events
}

func TestTimetableEntryVersionIsSelectedAfterAssignmentEnd(t *testing.T) {
	sectionID := int64(22)
	defaultRoot := publication(1, 11, "school_default", nil, "all_week", 127, 0, "2026-04-01")
	defaultSuccessor := publication(2, 12, "school_default", nil, "all_week", 127, 0, "2026-04-10")
	supersede(&defaultSuccessor, defaultRoot.ID)

	tests := []struct {
		name string
		ledger []TimetablePublication
		linkedVersionID int64
		wantActive bool
		wantOccurrence string
	}{
		{name: "selected published version blocks", ledger: []TimetablePublication{defaultRoot}, linkedVersionID: 11, wantActive: true, wantOccurrence: "2026-04-13"},
		{name: "superseded version remains untouched", ledger: []TimetablePublication{defaultRoot, defaultSuccessor}, linkedVersionID: 11, wantActive: false, wantOccurrence: "2026-04-13"},
		{name: "selected successor is active", ledger: []TimetablePublication{defaultRoot, defaultSuccessor}, linkedVersionID: 12, wantActive: true, wantOccurrence: "2026-04-13"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			active, occurrence, err := timetableEntryVersionIsSelectedAfterAssignmentEnd(
				tt.ledger, lifecyclePublishedEventsForLedger(tt.ledger), 1, 7, sectionID, tt.linkedVersionID,
				"2026-04-06", "2026-04-01", "2027-04-01", 1,
			)
			if err != nil { t.Fatalf("classify next occurrence: %v", err) }
			if active != tt.wantActive || occurrence != tt.wantOccurrence {
				t.Fatalf("active=%v occurrence=%q; want active=%v occurrence=%q", active, occurrence, tt.wantActive, tt.wantOccurrence)
			}
		})
	}
}

func TestTimetableEntryVersionIsSelectedAfterAssignmentEndFailsClosed(t *testing.T) {
	root := publication(1, 11, "school_default", nil, "all_week", 127, 0, "2026-04-01")
	broken := publication(2, 12, "school_default", nil, "all_week", 127, 0, "2026-08-01")
	supersede(&broken, 99)
	brokenEvents := []TimetablePublicationLifecycleEvent{
		lifecycleEvent(1, 1, "published", root.ID, nil, root.EffectiveFrom),
		lifecycleEvent(2, 1, "published", broken.ID, nil, broken.EffectiveFrom),
	}
	if _, _, err := timetableEntryVersionIsSelectedAfterAssignmentEnd(
		[]TimetablePublication{root, broken}, brokenEvents, 1, 7, 22, 11,
		"2026-04-06", "2026-04-01", "2027-04-01", 1,
	); err == nil {
		t.Fatal("malformed publication lineage must fail closed")
	}

	active, occurrence, err := timetableEntryVersionIsSelectedAfterAssignmentEnd(
		[]TimetablePublication{root}, lifecyclePublishedEventsForLedger([]TimetablePublication{root}), 1, 7, 22, 11,
		"2027-03-29", "2026-04-01", "2027-04-01", 1,
	)
	if err != nil { t.Fatalf("out-of-year occurrence: %v", err) }
	if active || occurrence != "" { t.Fatalf("out-of-year classification active=%v occurrence=%q; want false and empty", active, occurrence) }
}

func TestNextTimetableEntryOccurrenceAfterUsesStrictlyFutureISOWeekday(t *testing.T) {
	tests := []struct {
		name string
		end string
		weekday int
		yearEnd string
		want string
		inYear bool
	}{
		{name: "same weekday advances seven days", end: "2026-04-06", weekday: 1, yearEnd: "2027-04-01", want: "2026-04-13", inYear: true},
		{name: "next weekday", end: "2026-04-06", weekday: 2, yearEnd: "2027-04-01", want: "2026-04-07", inYear: true},
		{name: "month boundary", end: "2026-04-30", weekday: 5, yearEnd: "2027-04-01", want: "2026-05-01", inYear: true},
		{name: "year boundary", end: "2026-12-31", weekday: 5, yearEnd: "2027-04-01", want: "2027-01-01", inYear: true},
		{name: "last in-year occurrence", end: "2027-03-28", weekday: 1, yearEnd: "2027-04-01", want: "2027-03-29", inYear: true},
		{name: "leap day occurrence", end: "2028-02-28", weekday: 2, yearEnd: "2028-04-01", want: "2028-02-29", inYear: true},
		{name: "academic-year exclusive end", end: "2027-03-29", weekday: 1, yearEnd: "2027-04-01", inYear: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, inYear, err := nextTimetableEntryOccurrenceAfter(tt.end, tt.yearEnd, tt.weekday)
			if err != nil { t.Fatalf("next occurrence: %v", err) }
			if inYear != tt.inYear { t.Fatalf("inYear=%v, want %v (date=%s)", inYear, tt.inYear, got) }
			if got != tt.want { t.Fatalf("occurrence=%q, want %q", got, tt.want) }
		})
	}
}

func TestNextTimetableEntryOccurrenceAfterRejectsInvalidDatesAndWeekdays(t *testing.T) {
	tests := []struct { name, end, yearEnd string; weekday int }{
		{name: "invalid weekday low", end: "2026-04-06", yearEnd: "2027-04-01", weekday: 0},
		{name: "invalid weekday high", end: "2026-04-06", yearEnd: "2027-04-01", weekday: 8},
		{name: "invalid assignment date", end: "2026-02-30", yearEnd: "2027-04-01", weekday: 1},
		{name: "invalid year end", end: "2026-04-06", yearEnd: "2027-02-30", weekday: 1},
		{name: "assignment end at exclusive year end", end: "2027-04-01", yearEnd: "2027-04-01", weekday: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, _, err := nextTimetableEntryOccurrenceAfter(tt.end, tt.yearEnd, tt.weekday); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}


func TestResolveTimetablePublicationForDateDoesNotFallbackAfterConfiguredExpiry(t *testing.T) {
	current := publication(1, 11, "school_default", nil, "all_week", 127, 0, "2026-04-01")
	current.EndDate = "2026-06-30"
	got, err := ResolveTimetablePublicationForDate(
		[]TimetablePublication{current}, 1, 7, 22,
		"2026-07-01", "2026-04-01", "2027-04-01",
	)
	if err != nil { t.Fatal(err) }
	if got != nil { t.Fatalf("expired school-wide timetable must not fall back: %+v", got) }
}

func TestTimetablePublicationEffectiveUntilExclusiveHonorsInclusiveEndDate(t *testing.T) {
	current := publication(1, 11, "school_default", nil, "all_week", 127, 0, "2026-04-01")
	current.EndDate = "2026-06-30"
	until, err := TimetablePublicationEffectiveUntilExclusive([]TimetablePublication{current}, current, "2027-04-01")
	if err != nil { t.Fatal(err) }
	if until != "2026-07-01" { t.Fatalf("effective end=%s, want day after inclusive End Date", until) }

	next := publication(2, 12, "school_default", nil, "all_week", 127, 0, "2026-06-15")
	supersede(&next, current.ID)
	until, err = TimetablePublicationEffectiveUntilExclusive([]TimetablePublication{current, next}, current, "2027-04-01")
	if err != nil { t.Fatal(err) }
	if until != "2026-06-15" { t.Fatalf("successor should end the interval earlier, got %s", until) }
}

func TestResolveTimetablePublicationForDateTreatsUnconfiguredEndDateAsInactive(t *testing.T) {
	current := publication(1, 11, "school_default", nil, "all_week", 127, 0, "2026-04-01")
	current.EndDate = ""
	got, err := ResolveTimetablePublicationForDate([]TimetablePublication{current}, 1, 7, 22, "2026-04-06", "2026-04-01", "2027-04-01")
	if err != nil { t.Fatal(err) }
	if got != nil { t.Fatalf("date-unconfigured publication must not be active: %+v", got) }
	exists, err := timetablePublicationExistsForDate([]TimetablePublication{current}, 1, 7, 22, "2026-04-06")
	if err != nil { t.Fatal(err) }
	if !exists { t.Fatal("expected resolver to distinguish an expired/unconfigured publication from no publication") }
}


func TestPrepareTimetablePublicationAppendRejectsNonSchoolWideScopes(t *testing.T) {
	base := TimetablePublicationCandidate{
		VersionID: 901, SchoolID: 1, AcademicYearID: 7,
		ScopeType: "school_default", DayScopeType: "all_week", WeekdayMask: 127,
		VersionStatus: "draft", IsReady: true,
		EffectiveFrom: "2026-08-01", EndDate: "2027-03-31", Reason: "School-wide timetable",
	}
	sectionID := int64(22)
	tests := []struct {
		name string
		mutate func(*TimetablePublicationCandidate)
	}{
		{
			name: "section override",
			mutate: func(candidate *TimetablePublicationCandidate) {
				candidate.ScopeType = "section_override"
				candidate.SectionID = &sectionID
			},
		},
		{
			name: "selected weekdays",
			mutate: func(candidate *TimetablePublicationCandidate) {
				candidate.DayScopeType = "selected_weekdays"
				candidate.WeekdayMask = 1
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			candidate := base
			test.mutate(&candidate)
			if _, err := PrepareTimetablePublicationAppend(nil, nil, candidate, "2026-04-01", "2027-04-01"); err == nil {
				t.Fatal("non-school-wide publication scope must be rejected")
			}
		})
	}
}

func TestResolveTimetablePublicationForDateUsesGlobalLineageAcrossAcademicYears(t *testing.T) {
	first := publication(1, 11, "school_default", nil, "all_week", 127, 0, "2026-04-01")
	first.EndDate = "2027-03-31"
	second := publication(2, 22, "school_default", nil, "all_week", 127, 0, "2027-04-01")
	second.AcademicYearID = 8
	second.EndDate = "2028-03-31"
	second.GlobalPredecessorPublicationID = &first.ID

	for _, sectionID := range []int64{10, 20, 30} {
		got, err := ResolveTimetablePublicationForDate(
			[]TimetablePublication{first, second}, 1, 8, sectionID,
			"2027-04-02", "2027-04-01", "2028-04-01",
		)
		if err != nil {
			t.Fatal(err)
		}
		if got == nil || got.ID != second.ID {
			t.Fatalf("section %d resolved %+v, want global publication %d", sectionID, got, second.ID)
		}
	}
}

func TestResolveTimetablePublicationForDateDoesNotRestoreExpiredPriorAcademicYear(t *testing.T) {
	first := publication(1, 11, "school_default", nil, "all_week", 127, 0, "2026-04-01")
	first.EndDate = "2027-03-31"
	got, err := ResolveTimetablePublicationForDate(
		[]TimetablePublication{first}, 1, 8, 10,
		"2027-04-02", "2027-04-01", "2028-04-01",
	)
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Fatalf("expired prior-year publication restored: %+v", got)
	}
}

func TestPrepareTimetablePublicationAppendUsesGlobalPredecessorAcrossAcademicYears(t *testing.T) {
	previous := publication(41, 51, "school_default", nil, "all_week", 127, 0, "2026-04-01")
	previous.EndDate = "2027-03-31"
	candidate := TimetablePublicationCandidate{
		VersionID: 52, SchoolID: 1, AcademicYearID: 8,
		ScopeType: "school_default", DayScopeType: "all_week", WeekdayMask: 127,
		VersionStatus: "draft", IsReady: true,
		EffectiveFrom: "2027-04-01", EndDate: "2028-03-31", Reason: "New academic year",
	}
	plan, err := PrepareTimetablePublicationAppend(
		[]TimetablePublication{previous}, lifecyclePublishedEventsForLedger([]TimetablePublication{previous}), candidate, "2027-04-01", "2028-04-01",
	)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Publication.GlobalPredecessorPublicationID == nil ||
		*plan.Publication.GlobalPredecessorPublicationID != previous.ID {
		t.Fatalf("global predecessor=%v, want %d", plan.Publication.GlobalPredecessorPublicationID, previous.ID)
	}
	if plan.Publication.SupersedesPublicationID != nil {
		t.Fatalf("new academic-year publication must not point its legacy FK across years: %+v", plan.Publication.SupersedesPublicationID)
	}
}


func TestResolveLatestTimetablePublication(t *testing.T) {
	first := TimetablePublication{
		ID: 10, SchoolID: 1, AcademicYearID: 7, ScopeType: "school_default",
		DayScopeType: "all_week", WeekdayMask: 127, TimetableVersionID: 100,
		EffectiveFrom: "2026-07-01", EndDate: "2026-12-31",
	}
	firstID := first.ID
	second := TimetablePublication{
		ID: 11, SchoolID: 1, AcademicYearID: 7, ScopeType: "school_default",
		DayScopeType: "all_week", WeekdayMask: 127, TimetableVersionID: 101,
		EffectiveFrom: "2027-01-01", EndDate: "2027-06-30",
		GlobalPredecessorPublicationID: &firstID,
	}
	nextYearID := second.ID
	nextYear := TimetablePublication{
		ID: 12, SchoolID: 1, AcademicYearID: 8, ScopeType: "school_default",
		DayScopeType: "all_week", WeekdayMask: 127, TimetableVersionID: 102,
		EffectiveFrom: "2027-07-01", EndDate: "2028-06-30",
		GlobalPredecessorPublicationID: &nextYearID,
	}

	t.Run("selects latest published version regardless of its effective calendar date", func(t *testing.T) {
		got, err := ResolveLatestTimetablePublication([]TimetablePublication{first, second}, 1, 7)
		if err != nil {
			t.Fatalf("ResolveLatestTimetablePublication() error = %v", err)
		}
		if got == nil || got.ID != second.ID || got.TimetableVersionID != second.TimetableVersionID {
			t.Fatalf("ResolveLatestTimetablePublication() = %#v, want publication %d", got, second.ID)
		}
	})
	t.Run("does not fall back to an older academic year after the global chain advances", func(t *testing.T) {
		got, err := ResolveLatestTimetablePublication([]TimetablePublication{first, second, nextYear}, 1, 7)
		if err != nil {
			t.Fatalf("ResolveLatestTimetablePublication() error = %v", err)
		}
		if got != nil {
			t.Fatalf("ResolveLatestTimetablePublication() = %#v, want nil", got)
		}
	})
	t.Run("returns nil when no publication exists", func(t *testing.T) {
		got, err := ResolveLatestTimetablePublication(nil, 1, 7)
		if err != nil || got != nil {
			t.Fatalf("ResolveLatestTimetablePublication() = (%#v, %v), want (nil, nil)", got, err)
		}
	})
	t.Run("rejects a broken publication lineage", func(t *testing.T) {
		broken := second
		broken.GlobalPredecessorPublicationID = nil
		if _, err := ResolveLatestTimetablePublication([]TimetablePublication{first, broken}, 1, 7); err == nil {
			t.Fatal("ResolveLatestTimetablePublication() error = nil, want lineage error")
		}
	})
}
