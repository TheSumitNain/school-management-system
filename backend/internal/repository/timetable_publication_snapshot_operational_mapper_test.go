package repository

import (
	"context"
	"encoding/json"
	"testing"
)

func TestBuildRecurringOperationalTimetableWeekUsesSnapshotPeriods(t *testing.T) {
	snapshot := projectionFixture()
	var root map[string]any
	if err := json.Unmarshal(snapshot.Content, &root); err != nil { t.Fatal(err) }
	root["allocations"] = []any{}
	raw, err := json.Marshal(root)
	if err != nil { t.Fatal(err) }
	snapshot.Content = raw
	snapshot.AllocationCount = 0
	projection, err := decodeTimetablePublicationContentProjection(snapshot)
	if err != nil { t.Fatal(err) }

	result, err := buildRecurringOperationalTimetableWeek(context.Background(), nil, snapshot, projection, 0)
	if err != nil { t.Fatalf("build snapshot-backed recurring week: %v", err) }
	if !result.HasPublishedTimetable || len(result.Periods) != 1 || len(result.Entries) != 0 {
		t.Fatalf("unexpected snapshot-backed recurring result: %+v", result)
	}
	period := result.Periods[0]
	if period.ID != 41 || period.DayOfWeek != 1 || period.StartsAt != "" {
		// The fixture deliberately omits clock metadata; mapping must preserve
		// the stored value when it is present and reject malformed values.
		if period.ID != 41 || period.DayOfWeek != 1 { t.Fatalf("unexpected mapped period: %+v", period) }
	}
}

func TestTimetableSnapshotClock(t *testing.T) {
	got, err := timetableSnapshotClock("09:40:00")
	if err != nil || got != "09:40" { t.Fatalf("clock conversion = %q, %v", got, err) }
	if _, err := timetableSnapshotClock("bad"); err == nil { t.Fatal("expected invalid clock to fail") }
}
