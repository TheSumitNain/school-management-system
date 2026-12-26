package repository

import "testing"

func TestTimetableEntryVersionIsOperational(t *testing.T) {
	published := &TimetablePublication{TimetableVersionID: 41}
	otherPublished := &TimetablePublication{TimetableVersionID: 42}
	draftVersionID := int64(43)
	activeVersionID := int64(41)
	supersededVersionID := int64(40)

	tests := []struct {
		name string
		entryVersionID *int64
		selected *TimetablePublication
		want bool
	}{
		{name: "legacy fallback when no publication is selected", entryVersionID: nil, selected: nil, want: true},
		{name: "versioned draft is not operational without a publication", entryVersionID: &draftVersionID, selected: nil, want: false},
		{name: "legacy row is replaced when a publication is selected", entryVersionID: nil, selected: published, want: false},
		{name: "selected published version is operational", entryVersionID: &activeVersionID, selected: published, want: true},
		{name: "superseded published version is not operational", entryVersionID: &supersededVersionID, selected: published, want: false},
		{name: "another selected version replaces this row", entryVersionID: &activeVersionID, selected: otherPublished, want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := timetableEntryVersionIsOperational(test.entryVersionID, test.selected); got != test.want {
				t.Fatalf("timetableEntryVersionIsOperational() = %v, want %v", got, test.want)
			}
		})
	}
}
