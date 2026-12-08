package repository

import (
    "errors"
    "testing"

    "github.com/jackc/pgx/v5/pgconn"
)

func TestStaffAttendanceWriteErrorClassifiesDatabaseValidation(t *testing.T) {
    tests := []struct {
        name string
        code string
        want error
    }{
        {name: "duplicate attendance", code: "23505", want: ErrStaffAttendanceConflict},
        {name: "invalid staff reference", code: "23503", want: ErrStaffAttendanceNotFound},
        {name: "future school date constraint", code: "23514", want: ErrStaffAttendanceFutureDate},
        {name: "remark exceeds database limit", code: "22001", want: ErrStaffAttendanceRemarkTooLong},
        {name: "invalid date representation", code: "22007", want: ErrInvalidStaffAttendance},
        {name: "school timezone school missing", code: "PZ001", want: ErrSchoolTimezoneSchoolNotFound},
        {name: "school timezone unresolved", code: "PZ002", want: ErrSchoolTimezoneNotConfigured},
        {name: "school timezone identifier invalid", code: "PZ003", want: ErrSchoolTimezoneInvalid},
        {name: "school local date instant invalid", code: "PZ004", want: ErrInvalidStaffAttendance},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := staffAttendanceWriteError(&pgconn.PgError{Code: tt.code})
            if !errors.Is(got, tt.want) {
                t.Fatalf("staffAttendanceWriteError(%s)=%v; want %v", tt.code, got, tt.want)
            }
        })
    }
}
