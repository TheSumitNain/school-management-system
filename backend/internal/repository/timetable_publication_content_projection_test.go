package repository

import (
	"encoding/json"
	"testing"
)

func projectionFixture() TimetablePublicationContentSnapshot {
	content := map[string]any{
		"schema_version": 1,
		"publication": map[string]any{"id": 91, "school_id": 4, "academic_year_id": 8, "timetable_version_id": 12, "effective_from": "2027-01-01"},
		"configured_window": map[string]any{"start_date": "2027-01-01", "end_date": "2027-03-31"},
		"version": map[string]any{"id": 12, "school_id": 4, "academic_year_id": 8},
		"weekdays": []any{
			map[string]any{"iso_weekday": 1, "day_state": "working", "timing_set_id": 31},
			map[string]any{"iso_weekday": 2, "day_state": "non_working", "timing_set_id": nil},
			map[string]any{"iso_weekday": 3, "day_state": "non_working", "timing_set_id": nil},
			map[string]any{"iso_weekday": 4, "day_state": "non_working", "timing_set_id": nil},
			map[string]any{"iso_weekday": 5, "day_state": "non_working", "timing_set_id": nil},
			map[string]any{"iso_weekday": 6, "day_state": "non_working", "timing_set_id": nil},
			map[string]any{"iso_weekday": 7, "day_state": "non_working", "timing_set_id": nil},
		},
		"timing_sets": []any{map[string]any{"id": 31}},
		"periods": []any{map[string]any{"id": 41, "timing_set_id": 31, "period_number": 1, "is_break": false}},
		"allocations": []any{map[string]any{
			"entry": map[string]any{"id": 51, "school_id": 4, "academic_year_id": 8, "section_id": 61, "subject_id": 71, "teacher_principal_id": 81, "teacher_subject_assignment_id": 91, "period_id": 41, "day_of_week": 1, "timetable_version_id": 12},
			"period": map[string]any{"id": 41, "school_id": 4, "academic_year_id": 8, "timing_set_id": 31, "is_break": false},
			"section": map[string]any{"id": 61, "school_id": 4, "academic_year_id": 8, "class_id": 101},
			"class": map[string]any{"id": 101, "school_id": 4},
			"subject": map[string]any{"id": 71, "school_id": 4},
			"teacher": map[string]any{"principal_id": 81, "school_id": 4},
			"teacher_subject_assignment": map[string]any{"id": 91, "school_id": 4, "academic_year_id": 8, "teacher_principal_id": 81, "subject_id": 71, "section_id": 61},
		}},
	}
	raw, _ := json.Marshal(content)
	return TimetablePublicationContentSnapshot{
		PublicationID: 91, SchoolID: 4, AcademicYearID: 8, TimetableVersionID: 12,
		Content: raw, SHA256: make([]byte, 32), WeekdayCount: 7, TimingSetCount: 1, PeriodCount: 1, AllocationCount: 1,
	}
}

func TestDecodeTimetablePublicationContentProjection(t *testing.T) {
	projection, err := decodeTimetablePublicationContentProjection(projectionFixture())
	if err != nil { t.Fatalf("decode valid projection: %v", err) }
	if len(projection.Weekdays) != 7 || len(projection.TimingSets) != 1 || len(projection.Periods) != 1 || len(projection.Allocations) != 1 {
		t.Fatalf("unexpected projection sizes: %+v", projection)
	}
	if projection.Allocations[0].PeriodID != 41 || projection.Allocations[0].TeacherPrincipalID != 81 {
		t.Fatalf("unexpected allocation projection: %+v", projection.Allocations[0])
	}
	if projection.Weekdays[6].DayState != "off" || string(projection.Weekdays[6].Raw) == "" {
		t.Fatalf("non-working Sunday was not normalized while preserving its source row: %+v", projection.Weekdays[6])
	}
}

func TestDecodeTimetablePublicationContentProjectionRejectsBrokenReferences(t *testing.T) {
	tests := []struct { name string; mutate func(map[string]any) }{
		{name: "allocation period mismatch", mutate: func(root map[string]any) {
			rows := root["allocations"].([]any); allocation := rows[0].(map[string]any); allocation["period"] = map[string]any{"id": 999, "school_id": 4, "academic_year_id": 8, "timing_set_id": 31, "is_break": false}
		}},
		{name: "class identity mismatch", mutate: func(root map[string]any) {
			rows := root["allocations"].([]any); allocation := rows[0].(map[string]any); allocation["class"] = map[string]any{"id": 999, "school_id": 4}
		}},
		{name: "working weekday without teaching period", mutate: func(root map[string]any) {
			rows := root["periods"].([]any); rows[0].(map[string]any)["is_break"] = true
		}},
		{name: "duplicate weekday", mutate: func(root map[string]any) {
			rows := root["weekdays"].([]any); rows[1].(map[string]any)["iso_weekday"] = 1
		}},
	}
	for _, test := range tests { t.Run(test.name, func(t *testing.T) {
		snapshot := projectionFixture()
		var root map[string]any
		if err := json.Unmarshal(snapshot.Content, &root); err != nil { t.Fatal(err) }
		test.mutate(root)
		snapshot.Content, _ = json.Marshal(root)
		if _, err := decodeTimetablePublicationContentProjection(snapshot); err == nil { t.Fatal("expected malformed projection to be rejected") }
	}) }
}
