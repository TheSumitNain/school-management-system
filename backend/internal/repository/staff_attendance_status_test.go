package repository

import "testing"

func TestStaffAttendanceWriteStatusesExcludeLate(t *testing.T) {
    cases := []struct {
        status string
        want   bool
    }{
        {status: "present", want: true},
        {status: "absent", want: true},
        {status: "half_day", want: true},
        {status: "late", want: false},
        {status: "leave", want: false},
        {status: "holiday", want: false},
    }
    for _, tc := range cases {
        if got := validStaffAttendanceWriteStatus(tc.status); got != tc.want {
            t.Errorf("validStaffAttendanceWriteStatus(%q)=%v want %v", tc.status, got, tc.want)
        }
    }
}

func TestLegacyLateStatusRemainsReadableForHistoricalRecords(t *testing.T) {
    if !validStaffAttendanceStatus("late") {
        t.Fatal("historical late status must remain available to read/filter existing records")
    }
}
