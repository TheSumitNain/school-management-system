package repository

import "testing"

func publicationRepublishCandidate(versionID int64, effectiveFrom, endDate string) TimetablePublicationCandidate {
	return TimetablePublicationCandidate{
		VersionID: versionID, SchoolID: 1, AcademicYearID: 7,
		VersionStatus: "draft", IsReady: true, ScopeType: "school_default",
		DayScopeType: "all_week", WeekdayMask: 127, EffectiveFrom: effectiveFrom,
		EndDate: endDate, Reason: "republish after withdrawal",
	}
}

func publicationRepublishFixture(versionID int64, effectiveFrom, endDate string) (TimetablePublication, []TimetablePublicationLifecycleEvent) {
	publication := TimetablePublication{
		ID: 101, SchoolID: 1, AcademicYearID: 7, TimetableVersionID: versionID,
		ScopeType: "school_default", DayScopeType: "all_week", WeekdayMask: 127,
		EffectiveFrom: effectiveFrom, EndDate: endDate,
	}
	publishedEventID := int64(201)
	events := []TimetablePublicationLifecycleEvent{
		{ID: publishedEventID, SchoolID: 1, EventType: "published", PublicationID: publication.ID, EffectiveSchoolDate: effectiveFrom},
		{ID: 202, SchoolID: 1, EventType: "withdrawn", PublicationID: publication.ID,
			PredecessorEventID: &publishedEventID, EffectiveSchoolDate: effectiveFrom},
	}
	return publication, events
}

func TestPrepareTimetablePublicationAppendAllowsSameVersionRepublishAfterSameDayWithdrawal(t *testing.T) {
	previous, events := publicationRepublishFixture(10, "2026-12-24", "2026-12-31")
	plan, err := PrepareTimetablePublicationAppend(
		[]TimetablePublication{previous}, events,
		publicationRepublishCandidate(10, "2026-12-24", "2026-12-31"),
		"2026-01-01", "2027-01-01",
	)
	if err != nil { t.Fatalf("same-version same-day republish rejected: %v", err) }
	if plan == nil || plan.Publication.GlobalPredecessorPublicationID == nil ||
		*plan.Publication.GlobalPredecessorPublicationID != previous.ID ||
		plan.Publication.SupersedesPublicationID == nil ||
		*plan.Publication.SupersedesPublicationID != previous.ID {
		t.Fatalf("republish plan does not append to the withdrawn episode: %+v", plan)
	}
}

func TestPrepareTimetablePublicationAppendRejectsRepublishWithoutWithdrawal(t *testing.T) {
	previous, events := publicationRepublishFixture(10, "2026-12-24", "2026-12-31")
	events = events[:1]
	_, err := PrepareTimetablePublicationAppend(
		[]TimetablePublication{previous}, events,
		publicationRepublishCandidate(10, "2026-12-24", "2026-12-31"),
		"2026-01-01", "2027-01-01",
	)
	if err == nil { t.Fatal("republish without a withdrawal event was accepted") }
}

func TestPrepareTimetablePublicationAppendRejectsRepublishWhileLaterPublicationIsActive(t *testing.T) {
	first, firstEvents := publicationRepublishFixture(10, "2026-12-20", "2026-12-31")
	firstEvents[1].EffectiveSchoolDate = "2026-12-24"
	secondPredecessor := int64(first.ID)
	second := TimetablePublication{
		ID: 102, SchoolID: 1, AcademicYearID: 7, TimetableVersionID: 20,
		ScopeType: "school_default", DayScopeType: "all_week", WeekdayMask: 127,
		EffectiveFrom: "2026-12-25", EndDate: "2026-12-31",
		GlobalPredecessorPublicationID: &secondPredecessor,
	}
	secondPublishedID := int64(203)
	events := append(firstEvents, TimetablePublicationLifecycleEvent{
		ID: secondPublishedID, SchoolID: 1, EventType: "published", PublicationID: second.ID,
		PredecessorEventID: &firstEvents[1].ID, EffectiveSchoolDate: second.EffectiveFrom,
	})
	_, err := PrepareTimetablePublicationAppend(
		[]TimetablePublication{first, second}, events,
		publicationRepublishCandidate(10, "2026-12-26", "2026-12-31"),
		"2026-01-01", "2027-01-01",
	)
	if err == nil { t.Fatal("republish while a later publication window is still active was accepted") }
}

func TestPrepareTimetablePublicationAppendRejectsSameDaySuccessorWithoutWithdrawal(t *testing.T) {
	previous, events := publicationRepublishFixture(20, "2026-12-24", "2026-12-31")
	events = events[:1]
	_, err := PrepareTimetablePublicationAppend(
		[]TimetablePublication{previous}, events,
		publicationRepublishCandidate(30, "2026-12-24", "2026-12-31"),
		"2026-01-01", "2027-01-01",
	)
	if err == nil { t.Fatal("same-day successor overlapped an active publication") }
}

func TestPrepareTimetablePublicationAppendAllowsWithdrawnNonTipVersionAfterLaterWindowEnds(t *testing.T) {
	first, firstEvents := publicationRepublishFixture(10, "2026-12-20", "2026-12-31")
	firstEvents[1].EffectiveSchoolDate = "2026-12-24"
	secondPredecessor := int64(first.ID)
	second := TimetablePublication{
		ID: 102, SchoolID: 1, AcademicYearID: 7, TimetableVersionID: 20,
		ScopeType: "school_default", DayScopeType: "all_week", WeekdayMask: 127,
		EffectiveFrom: "2026-12-25", EndDate: "2026-12-25",
		GlobalPredecessorPublicationID: &secondPredecessor,
	}
	secondPublishedID := int64(203)
	secondEvents := []TimetablePublicationLifecycleEvent{
		{ID: secondPublishedID, SchoolID: 1, EventType: "published", PublicationID: second.ID,
			PredecessorEventID: &firstEvents[1].ID, EffectiveSchoolDate: second.EffectiveFrom},
		{ID: 204, SchoolID: 1, EventType: "withdrawn", PublicationID: second.ID,
			PredecessorEventID: &secondPublishedID, EffectiveSchoolDate: second.EffectiveFrom},
	}
	events := append(firstEvents, secondEvents...)
	plan, err := PrepareTimetablePublicationAppend(
		[]TimetablePublication{first, second}, events,
		publicationRepublishCandidate(10, "2026-12-26", "2026-12-31"),
		"2026-01-01", "2027-01-01",
	)
	if err != nil { t.Fatalf("withdrawn non-tip version should republish after later window ends: %v", err) }
	if plan.Publication.GlobalPredecessorPublicationID == nil ||
		*plan.Publication.GlobalPredecessorPublicationID != second.ID {
		t.Fatalf("new episode should append after the current global tip: %+v", plan.Publication)
	}
}
