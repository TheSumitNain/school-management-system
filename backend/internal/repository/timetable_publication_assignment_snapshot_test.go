package repository

import "testing"

func TestInspectTimetablePublicationAssignmentAllocation(t *testing.T) {
	projection, err := decodeTimetablePublicationContentProjection(projectionFixture())
	if err != nil { t.Fatal(err) }
	allocation := projection.Allocations[0]
	day, found, matches, err := inspectTimetablePublicationAssignmentAllocation(allocation, 51, 61, 91, 81)
	if err != nil || !found || !matches || day != 1 {
		t.Fatalf("matching snapshot allocation = day %d, found %v, matches %v, err %v", day, found, matches, err)
	}
	_, found, matches, err = inspectTimetablePublicationAssignmentAllocation(allocation, 51, 61, 92, 81)
	if err != nil || !found || matches {
		t.Fatalf("mismatched assignment = found %v, matches %v, err %v", found, matches, err)
	}
	_, found, matches, err = inspectTimetablePublicationAssignmentAllocation(allocation, 52, 61, 91, 81)
	if err != nil || found || matches {
		t.Fatalf("different entry ID = found %v, matches %v, err %v", found, matches, err)
	}
}
