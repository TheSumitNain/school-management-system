package repository

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// The integration suite applies every migration to a disposable PostgreSQL
// database. This verifies that V20's schema and enforcement objects are present.
func TestAttendanceV20SchemaPostgresIntegration(t *testing.T) {
	_, pool, _ := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var ready bool
	err := pool.QueryRow(ctx, `
		SELECT to_regclass('public.attendance_records') IS NOT NULL
		   AND to_regclass('public.ux_attendance_records_enrollment_date') IS NOT NULL
		   AND EXISTS (SELECT 1 FROM pg_trigger WHERE tgname='trg_validate_v20_attendance_record' AND NOT tgisinternal)
		   AND EXISTS (SELECT 1 FROM pg_proc WHERE proname='validate_v20_attendance_record')
	`).Scan(&ready)
	if err != nil { t.Fatalf("inspect V20 attendance schema: %v", err) }
	if !ready { t.Fatal("V20 attendance schema, unique index, or validation trigger is missing") }
}


func TestAttendanceUsesTenantSchoolCalendarPostgresIntegration(t *testing.T) {
	_, pool, _ := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var definition string
	if err := pool.QueryRow(ctx, `
		SELECT pg_get_functiondef('public.validate_v20_attendance_record()'::regprocedure)
	`).Scan(&definition); err != nil {
		t.Fatalf("load attendance validation function: %v", err)
	}
	if !strings.Contains(definition, "school_local_date") || !strings.Contains(definition, "NEW.school_id") {
		t.Fatal("attendance database trigger must validate future dates using the affected school's configured calendar")
	}
	if strings.Contains(definition, "Asia/Kolkata") {
		t.Fatal("attendance database trigger must not hardcode the legacy IST timezone")
	}
	if strings.Contains(definition, "NEW.attendance_date > CURRENT_DATE") {
		t.Fatal("attendance database trigger must not use the PostgreSQL session CURRENT_DATE")
	}
}



func TestStudentAttendanceAcademicYearDateBoundariesPostgresIntegration(t *testing.T) {
	_, pool, userID := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var schoolID int64
	if err := pool.QueryRow(ctx, `SELECT school_id FROM users WHERE id=$1`, userID).Scan(&schoolID); err != nil {
		t.Fatalf("load integration school: %v", err)
	}
	var yearID int64
	if err := pool.QueryRow(ctx, `
		INSERT INTO academic_years(school_id,name,starts_on,ends_on,status,is_current)
		VALUES($1,$2,public.school_local_date($1,statement_timestamp())-10,public.school_local_date($1,statement_timestamp())+10,'active',FALSE)
		RETURNING id
	`, schoolID, t.Name()).Scan(&yearID); err != nil {
		t.Fatalf("create attendance academic year: %v", err)
	}
	var startsOn, endsOn, today, future time.Time
	if err := pool.QueryRow(ctx, `
		SELECT starts_on,ends_on,public.school_local_date($1,statement_timestamp()),public.school_local_date($1,statement_timestamp())+1
		FROM academic_years WHERE school_id=$1 AND id=$2
	`, schoolID, yearID).Scan(&startsOn,&endsOn,&today,&future); err != nil {
		t.Fatalf("load attendance academic-year boundaries: %v", err)
	}

	for _, day := range []time.Time{startsOn, today} {
		if err := validateAttendanceAcademicYearDate(ctx, pool, schoolID, yearID, day, today.Format("2006-01-02"), false); err != nil {
			t.Errorf("date %s should be eligible within academic year: %v", day.Format("2006-01-02"), err)
		}
	}
	// The academic-year end is in the future in this fixture. It is inside
	// the year boundary, but the independent future-date rule must still reject it.
	if err := validateAttendanceAcademicYearDate(ctx, pool, schoolID, yearID, endsOn, today.Format("2006-01-02"), false); !errors.Is(err, ErrAttendanceFutureDate) {
		t.Errorf("future academic-year end date error = %v; want ErrAttendanceFutureDate", err)
	}
	for _, day := range []time.Time{startsOn.AddDate(0,0,-1), endsOn.AddDate(0,0,1)} {
		if err := validateAttendanceAcademicYearDate(ctx, pool, schoolID, yearID, day, today.Format("2006-01-02"), false); !errors.Is(err, ErrAttendanceDateOutsideAcademicYear) {
			t.Errorf("date %s error = %v; want ErrAttendanceDateOutsideAcademicYear", day.Format("2006-01-02"), err)
		}
	}
	if err := validateAttendanceAcademicYearDate(ctx, pool, schoolID, yearID, future, today.Format("2006-01-02"), false); !errors.Is(err, ErrAttendanceFutureDate) {
		t.Errorf("future date error = %v; want ErrAttendanceFutureDate", err)
	}
}

func TestAdminIdleTimeoutV21SchemaPostgresIntegration(t *testing.T) {
	_, pool, _ := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var ready bool
	err := pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM information_schema.columns
			WHERE table_schema='public' AND table_name='refresh_sessions'
			  AND column_name='last_activity_at' AND is_nullable='NO'
		) AND to_regclass('public.ix_refresh_sessions_active_family_activity') IS NOT NULL
	`).Scan(&ready)
	if err != nil { t.Fatalf("inspect V21 admin idle-timeout schema: %v", err) }
	if !ready { t.Fatal("V21 refresh-session activity column or index is missing") }
}
