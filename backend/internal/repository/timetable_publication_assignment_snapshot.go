package repository

import (
	"encoding/json"
	"fmt"
)

func inspectTimetablePublicationAssignmentAllocation(
	allocation TimetablePublicationAllocationSnapshot,
	entryID, sectionID, assignmentID, teacherID int64,
) (dayOfWeek int, foundEntry, matchesAssignment bool, err error) {
	if allocation.ID != entryID {
		return 0, false, false, nil
	}
	var detail timetableSnapshotAllocationDetail
	if err := json.Unmarshal(allocation.Raw, &detail); err != nil {
		return 0, true, false, fmt.Errorf("decode publication allocation %d: %w", entryID, err)
	}
	matches := detail.Entry.ID == entryID &&
		detail.Entry.SectionID == sectionID &&
		detail.Entry.TeacherSubjectAssignmentID == assignmentID &&
		detail.Entry.TeacherPrincipalID == teacherID
	return detail.Entry.DayOfWeek, true, matches, nil
}
