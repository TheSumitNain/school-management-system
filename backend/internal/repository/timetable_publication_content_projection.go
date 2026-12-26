package repository

import (
	"encoding/json"
	"fmt"
)

// TimetablePublicationContentProjection exposes typed episode collections
// while retaining each captured row losslessly for forward-compatible fields.
type TimetablePublicationContentProjection struct {
	Weekdays []TimetablePublicationWeekdaySnapshot
	TimingSets []TimetablePublicationTimingSetSnapshot
	Periods []TimetablePublicationPeriodSnapshot
	Allocations []TimetablePublicationAllocationSnapshot
}

type TimetablePublicationWeekdaySnapshot struct {
	ISOWeekday int
	DayState string
	TimingSetID *int64
	Raw json.RawMessage
}

type TimetablePublicationTimingSetSnapshot struct {
	ID int64
	Raw json.RawMessage
}

type TimetablePublicationPeriodSnapshot struct {
	ID int64
	TimingSetID int64
	PeriodNumber int
	IsBreak bool
	Raw json.RawMessage
}

type TimetablePublicationAllocationSnapshot struct {
	ID int64
	SectionID int64
	SubjectID int64
	TeacherPrincipalID int64
	TeacherSubjectAssignmentID int64
	PeriodID int64
	DayOfWeek int
	Raw json.RawMessage
}

type timetableSnapshotPeriodRow struct {
	ID int64 `json:"id"`
	TimingSetID int64 `json:"timing_set_id"`
	PeriodNumber int `json:"period_number"`
	IsBreak bool `json:"is_break"`
}

type timetableSnapshotAllocationRow struct {
	Entry struct {
		ID int64 `json:"id"`
		SchoolID int64 `json:"school_id"`
		AcademicYearID int64 `json:"academic_year_id"`
		SectionID int64 `json:"section_id"`
		SubjectID int64 `json:"subject_id"`
		TeacherPrincipalID int64 `json:"teacher_principal_id"`
		TeacherSubjectAssignmentID int64 `json:"teacher_subject_assignment_id"`
		PeriodID int64 `json:"period_id"`
		DayOfWeek int `json:"day_of_week"`
		TimetableVersionID int64 `json:"timetable_version_id"`
	} `json:"entry"`
	Period struct {
		ID int64 `json:"id"`
		SchoolID int64 `json:"school_id"`
		AcademicYearID int64 `json:"academic_year_id"`
		TimingSetID int64 `json:"timing_set_id"`
		IsBreak bool `json:"is_break"`
	} `json:"period"`
	Section struct {
		ID int64 `json:"id"`
		SchoolID int64 `json:"school_id"`
		AcademicYearID int64 `json:"academic_year_id"`
		ClassID int64 `json:"class_id"`
	} `json:"section"`
	Class struct {
		ID int64 `json:"id"`
		SchoolID int64 `json:"school_id"`
	} `json:"class"`
	Subject struct { ID int64 `json:"id"`; SchoolID int64 `json:"school_id"` } `json:"subject"`
	Teacher struct { PrincipalID int64 `json:"principal_id"`; SchoolID int64 `json:"school_id"` } `json:"teacher"`
	Assignment struct {
		ID int64 `json:"id"`
		SchoolID int64 `json:"school_id"`
		AcademicYearID int64 `json:"academic_year_id"`
		TeacherPrincipalID int64 `json:"teacher_principal_id"`
		SubjectID int64 `json:"subject_id"`
		SectionID int64 `json:"section_id"`
	} `json:"teacher_subject_assignment"`
}

func decodeTimetablePublicationContentProjection(snapshot TimetablePublicationContentSnapshot) (*TimetablePublicationContentProjection, error) {
	if err := validateTimetablePublicationContentSnapshot(snapshot); err != nil {
		return nil, err
	}
	var shape timetablePublicationContentShape
	if err := json.Unmarshal(snapshot.Content, &shape); err != nil {
		return nil, fmt.Errorf("decode publication snapshot projection: %w", err)
	}
	result := &TimetablePublicationContentProjection{
		Weekdays: make([]TimetablePublicationWeekdaySnapshot, 0, len(shape.Weekdays)),
		TimingSets: make([]TimetablePublicationTimingSetSnapshot, 0, len(shape.TimingSets)),
		Periods: make([]TimetablePublicationPeriodSnapshot, 0, len(shape.Periods)),
		Allocations: make([]TimetablePublicationAllocationSnapshot, 0, len(shape.Allocations)),
	}
	weekdaySeen := make(map[int]struct{}, 7)
	for index, raw := range shape.Weekdays {
		var row struct {
			ISOWeekday int `json:"iso_weekday"`
			DayState string `json:"day_state"`
			TimingSetID *int64 `json:"timing_set_id"`
		}
		decodeErr := json.Unmarshal(raw, &row)
		if decodeErr != nil || row.ISOWeekday < 1 || row.ISOWeekday > 7 || (row.DayState != "working" && row.DayState != "non_working") {
			return nil, fmt.Errorf("publication snapshot contains an invalid weekday at index %d (iso_weekday=%d day_state=%q raw=%s decode_error=%v)", index, row.ISOWeekday, row.DayState, string(raw), decodeErr)
		}
		if _, exists := weekdaySeen[row.ISOWeekday]; exists { return nil, fmt.Errorf("publication snapshot contains duplicate weekday %d", row.ISOWeekday) }
		weekdaySeen[row.ISOWeekday] = struct{}{}
		// The persisted domain value is "non_working"; the operational projection
		// uses "off" internally. Preserve the original immutable JSON in Raw.
		projectedDayState := row.DayState
		if projectedDayState == "non_working" {
			projectedDayState = "off"
		}
		result.Weekdays = append(result.Weekdays, TimetablePublicationWeekdaySnapshot{ISOWeekday: row.ISOWeekday, DayState: projectedDayState, TimingSetID: row.TimingSetID, Raw: raw})
	}
	timingSetIDs := make(map[int64]struct{}, len(shape.TimingSets))
	for _, raw := range shape.TimingSets {
		var row struct { ID int64 `json:"id"` }
		if err := json.Unmarshal(raw, &row); err != nil || row.ID <= 0 { return nil, fmt.Errorf("publication snapshot contains an invalid timing set") }
		if _, exists := timingSetIDs[row.ID]; exists { return nil, fmt.Errorf("publication snapshot contains duplicate timing set %d", row.ID) }
		timingSetIDs[row.ID] = struct{}{}
		result.TimingSets = append(result.TimingSets, TimetablePublicationTimingSetSnapshot{ID: row.ID, Raw: raw})
	}
	periodIDs := make(map[int64]struct{}, len(shape.Periods))
	periodTimingSets := make(map[int64]int64, len(shape.Periods))
	teachingPeriodsBySet := make(map[int64]int, len(shape.TimingSets))
	for _, raw := range shape.Periods {
		var row timetableSnapshotPeriodRow
		if err := json.Unmarshal(raw, &row); err != nil || row.ID <= 0 || row.TimingSetID <= 0 || row.PeriodNumber <= 0 { return nil, fmt.Errorf("publication snapshot contains an invalid period") }
		if _, exists := timingSetIDs[row.TimingSetID]; !exists { return nil, fmt.Errorf("publication period %d references missing timing set", row.ID) }
		if _, exists := periodIDs[row.ID]; exists { return nil, fmt.Errorf("publication snapshot contains duplicate period %d", row.ID) }
		periodIDs[row.ID] = struct{}{}
		periodTimingSets[row.ID] = row.TimingSetID
		if !row.IsBreak { teachingPeriodsBySet[row.TimingSetID]++ }
		result.Periods = append(result.Periods, TimetablePublicationPeriodSnapshot{ID: row.ID, TimingSetID: row.TimingSetID, PeriodNumber: row.PeriodNumber, IsBreak: row.IsBreak, Raw: raw})
	}
	for _, raw := range shape.Allocations {
		var row timetableSnapshotAllocationRow
		if err := json.Unmarshal(raw, &row); err != nil { return nil, fmt.Errorf("decode publication allocation: %w", err) }
		e := row.Entry
		if e.ID <= 0 || e.SchoolID != snapshot.SchoolID || e.AcademicYearID != snapshot.AcademicYearID || e.TimetableVersionID != snapshot.TimetableVersionID ||
			e.SectionID <= 0 || e.SubjectID <= 0 || e.TeacherPrincipalID <= 0 || e.TeacherSubjectAssignmentID <= 0 || e.PeriodID <= 0 || e.DayOfWeek < 1 || e.DayOfWeek > 7 {
			return nil, fmt.Errorf("publication allocation has invalid scope or identity")
		}
		if row.Period.ID != e.PeriodID || row.Period.SchoolID != snapshot.SchoolID || row.Period.AcademicYearID != snapshot.AcademicYearID || row.Period.IsBreak {
			return nil, fmt.Errorf("publication allocation %d has invalid period snapshot", e.ID)
		}
		if _, exists := timingSetIDs[row.Period.TimingSetID]; !exists { return nil, fmt.Errorf("publication allocation %d references missing timing set", e.ID) }
		if _, exists := periodIDs[e.PeriodID]; !exists || periodTimingSets[e.PeriodID] != row.Period.TimingSetID { return nil, fmt.Errorf("publication allocation %d references missing or mismatched period", e.ID) }
		if row.Section.ID != e.SectionID || row.Section.SchoolID != snapshot.SchoolID || row.Section.AcademicYearID != snapshot.AcademicYearID ||
			row.Class.ID != row.Section.ClassID || row.Class.SchoolID != snapshot.SchoolID ||
			row.Subject.ID != e.SubjectID || row.Subject.SchoolID != snapshot.SchoolID ||
			row.Teacher.PrincipalID != e.TeacherPrincipalID || row.Teacher.SchoolID != snapshot.SchoolID ||
			row.Assignment.ID != e.TeacherSubjectAssignmentID || row.Assignment.SchoolID != snapshot.SchoolID ||
			row.Assignment.AcademicYearID != snapshot.AcademicYearID || row.Assignment.TeacherPrincipalID != e.TeacherPrincipalID ||
			row.Assignment.SubjectID != e.SubjectID || row.Assignment.SectionID != e.SectionID {
			return nil, fmt.Errorf("publication allocation %d has inconsistent related-row snapshots", e.ID)
		}
		result.Allocations = append(result.Allocations, TimetablePublicationAllocationSnapshot{
			ID:e.ID, SectionID:e.SectionID, SubjectID:e.SubjectID, TeacherPrincipalID:e.TeacherPrincipalID,
			TeacherSubjectAssignmentID:e.TeacherSubjectAssignmentID, PeriodID:e.PeriodID, DayOfWeek:e.DayOfWeek, Raw:raw,
		})
	}
	for _, weekday := range result.Weekdays {
		if weekday.DayState == "working" {
			if weekday.TimingSetID == nil { return nil, fmt.Errorf("working weekday %d has no timing set", weekday.ISOWeekday) }
			if _, exists := timingSetIDs[*weekday.TimingSetID]; !exists { return nil, fmt.Errorf("working weekday %d references missing timing set", weekday.ISOWeekday) }
			if teachingPeriodsBySet[*weekday.TimingSetID] == 0 { return nil, fmt.Errorf("working weekday %d has no teaching period in its timing set", weekday.ISOWeekday) }
		}
	}
	return result, nil
}
