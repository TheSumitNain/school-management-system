package repository

import (
    "context"
    "errors"
    "strings"
    "testing"
    "time"

    "school-management-system/internal/schooltime"

    "github.com/jackc/pgx/v5/pgconn"
)

func TestStaffAttendanceDateTriggerUsesSchoolTimezonePostgresIntegration(t *testing.T) {
    _, pool, userID := newPostgresIntegrationRepository(t)
    ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
    defer cancel()

    var schoolID int64
    if err := pool.QueryRow(ctx, `SELECT school_id FROM public.users WHERE id=$1`, userID).Scan(&schoolID); err != nil {
        t.Fatalf("load integration school: %v", err)
    }

    var originalTimezone *string
    if err := pool.QueryRow(ctx, `SELECT timezone FROM public.schools WHERE id=$1`, schoolID).Scan(&originalTimezone); err != nil {
        t.Fatalf("read original school timezone: %v", err)
    }
    defer func() {
        _, _ = pool.Exec(context.Background(), `UPDATE public.schools SET timezone=$2 WHERE id=$1`, schoolID, originalTimezone)
    }()

    var definition string
    if err := pool.QueryRow(ctx, `
        SELECT pg_get_functiondef('public.validate_staff_attendance_date()'::regprocedure)
    `).Scan(&definition); err != nil {
        t.Fatalf("read staff attendance trigger definition: %v", err)
    }
    for _, required := range []string{"school_local_date", "lock_school_timezone_row", "NEW.school_id", "statement_timestamp()", "effective_end_date"} {
        if !strings.Contains(definition, required) {
            t.Errorf("staff attendance trigger definition missing %q", required)
        }
    }
    if strings.Contains(definition, "Asia/Kolkata") {
        t.Fatal("staff attendance trigger still contains a fixed Asia/Kolkata timezone")
    }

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
            if _, err := pool.Exec(ctx, `UPDATE public.schools SET timezone=$2 WHERE id=$1`, schoolID, tt.timezone); err != nil {
                t.Fatalf("set test school timezone: %v", err)
            }
            var got string
            if err := pool.QueryRow(ctx, `
                SELECT public.school_local_date($1, $2::timestamptz)::text
            `, schoolID, instant).Scan(&got); err != nil {
                t.Fatalf("resolve school-local date: %v", err)
            }
            if got != tt.want {
                t.Fatalf("school_local_date(%s, %s)=%s; want %s", tt.timezone, instant.Format(time.RFC3339), got, tt.want)
            }
        })
    }
}

func TestSchoolTimezoneMigrationPreflightRejectsUnresolvedSchoolPostgresIntegration(t *testing.T) {
    _, pool, userID := newPostgresIntegrationRepository(t)
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    var schoolID int64
    if err := pool.QueryRow(ctx, `SELECT school_id FROM public.users WHERE id=$1`, userID).Scan(&schoolID); err != nil {
        t.Fatalf("load integration school: %v", err)
    }
    tx, err := pool.Begin(ctx)
    if err != nil {
        t.Fatalf("begin unresolved-timezone preflight transaction: %v", err)
    }
    defer func() { _ = tx.Rollback(ctx) }()
    if _, err := tx.Exec(ctx, `UPDATE public.schools SET timezone=NULL WHERE id=$1`, schoolID); err != nil {
        t.Fatalf("make school timezone unresolved: %v", err)
    }
    _, err = tx.Exec(ctx, `
        DO $$
        BEGIN
            IF EXISTS (
                SELECT 1 FROM public.schools
                 WHERE timezone IS NULL
                    OR timezone = ''
                    OR timezone <> BTRIM(timezone)
                    OR NOT EXISTS (
                        SELECT 1 FROM pg_catalog.pg_timezone_names zone
                         WHERE zone.name = schools.timezone
                    )
            ) THEN
                RAISE EXCEPTION 'V97 requires reconciled school timezones' USING ERRCODE='PZ002';
            END IF;
        END;
        $$
    `)
    if err == nil {
        t.Fatal("V97 preflight condition accepted an unresolved school")
    }
    var pgErr *pgconn.PgError
    if !errors.As(err, &pgErr) || pgErr.Code != "PZ002" {
        t.Fatalf("V97 preflight error=%v; want SQLSTATE PZ002", err)
    }
}


func TestStaffAttendanceTriggerRejectsDateFutureInTenantTimezonePostgresIntegration(t *testing.T) {
    f := newStaffAttendanceIntegrationFixture(t)
    calendar, err := schooltime.NewCalendar("Pacific/Kiritimati")
    if err != nil {
        t.Fatalf("create UTC+14 calendar: %v", err)
    }
    ctx, err := schooltime.WithCalendar(f.ctx, calendar)
    if err != nil {
        t.Fatalf("attach UTC+14 calendar: %v", err)
    }
    f.ctx = ctx
    if _, err := f.pool.Exec(ctx, `UPDATE public.schools SET timezone='Pacific/Kiritimati' WHERE id=$1`, f.schoolID); err != nil {
        t.Fatalf("set tenant timezone to UTC+14: %v", err)
    }

    today, err := calendar.TodayDateAt(time.Now().UTC())
    if err != nil {
        t.Fatalf("resolve tenant-local today: %v", err)
    }
    day, err := time.Parse("2006-01-02", today)
    if err != nil {
        t.Fatalf("parse tenant-local attendance date: %v", err)
    }
    record, err := f.repo.Mark(ctx, f.actorID, f.schoolID, f.staffIDs[0], day, "present", nil)
    if err != nil {
        t.Fatalf("mark tenant-local current date before timezone change: %v", err)
    }
    if record == nil || record.ID == nil {
        t.Fatal("attendance mark did not return a persisted record ID")
    }

    // UTC-12 is at least one calendar day behind UTC+14 for every instant.
    // The already-valid UTC+14 date must therefore become a future date.
    if _, err := f.pool.Exec(ctx, `UPDATE public.schools SET timezone='Etc/GMT+12' WHERE id=$1`, f.schoolID); err != nil {
        t.Fatalf("change tenant timezone to UTC-12: %v", err)
    }
    _, err = f.pool.Exec(ctx, `
        UPDATE public.staff_attendance_records
           SET attendance_date=attendance_date,
               remarks='trigger timezone boundary probe'
         WHERE id=$1 AND school_id=$2
    `, *record.ID, f.schoolID)
    var pgErr *pgconn.PgError
    if !errors.As(err, &pgErr) || pgErr.Code != "23514" {
        t.Fatalf("update after timezone change error=%v; want future-date check violation 23514", err)
    }
}
