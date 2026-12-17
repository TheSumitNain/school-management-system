package repository

import (
    "context"
    "errors"
    "testing"
    "time"

    "school-management-system/internal/schooltime"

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


func TestStaffAttendanceTodayUsesAuthenticatedSchoolCalendar(t *testing.T) {
    instant := time.Date(2026, 12, 9, 1, 0, 0, 0, time.UTC)
    tests := []struct {
        timezone string
        want string
    }{
        {timezone: "Asia/Kolkata", want: "2026-12-09"},
        {timezone: "Asia/Dubai", want: "2026-12-09"},
        {timezone: "Europe/London", want: "2026-12-09"},
        {timezone: "America/Los_Angeles", want: "2026-12-08"},
    }
    for _, tt := range tests {
        t.Run(tt.timezone, func(t *testing.T) {
            calendar, err := schooltime.NewCalendar(tt.timezone)
            if err != nil { t.Fatalf("create calendar: %v", err) }
            ctx, err := schooltime.WithCalendar(context.Background(), calendar)
            if err != nil { t.Fatalf("attach calendar: %v", err) }
            got, err := staffAttendanceToday(ctx, instant)
            if err != nil { t.Fatalf("staffAttendanceToday: %v", err) }
            if got != tt.want { t.Fatalf("staffAttendanceToday(%s)=%s; want %s", tt.timezone, got, tt.want) }
        })
    }
}

func TestStaffAttendanceTodayRejectsMissingAuthenticatedCalendar(t *testing.T) {
    _, err := staffAttendanceToday(context.Background(), time.Date(2026, 12, 9, 1, 0, 0, 0, time.UTC))
    if !errors.Is(err, ErrSchoolTimezoneNotConfigured) {
        t.Fatalf("staffAttendanceToday without calendar error=%v; want ErrSchoolTimezoneNotConfigured", err)
    }
}
