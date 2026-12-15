package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestStaffSubstitutionTimetableHistoryGuardUsesSchoolTimezoneV113PostgresIntegration(t *testing.T) {
	_, pool, userID := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	var schoolID, actorID int64
	if err := pool.QueryRow(ctx, `SELECT school_id,principal_id FROM users WHERE id=$1`, userID).Scan(&schoolID, &actorID); err != nil {
		t.Fatalf("load integration school/admin: %v", err)
	}

	var definition string
	if err := pool.QueryRow(ctx, `
		SELECT pg_get_functiondef('public.guard_v60_timetable_substitution_history()'::regprocedure)
	`).Scan(&definition); err != nil {
		t.Fatalf("read V113 timetable substitution history guard: %v", err)
	}
	for _, required := range []string{"lock_school_timezone_row", "school_local_date", "statement_timestamp()", "pg_advisory_xact_lock", "staff_substitutions"} {
		if !strings.Contains(definition, required) {
			t.Fatalf("V113 timetable guard must retain/use %q; definition: %s", required, definition)
		}
	}
	if strings.Contains(definition, "Asia/Kolkata") || strings.Contains(definition, "CURRENT_DATE") {
		t.Fatalf("V113 timetable guard must not use a fixed/session calendar date; definition: %s", definition)
	}

	var triggerCount int
	if err := pool.QueryRow(ctx, `
		SELECT count(*)
		  FROM pg_trigger
		 WHERE tgrelid='public.timetable_entries'::regclass
		   AND tgname='trg_guard_v60_timetable_substitution_update'
		   AND NOT tgisinternal
		   AND pg_get_triggerdef(oid) ILIKE '%BEFORE%'
	`).Scan(&triggerCount); err != nil {
		t.Fatalf("inspect timetable history trigger: %v", err)
	}
	if triggerCount != 1 {
		t.Fatalf("expected the existing V60 timetable history trigger to remain installed, found %d", triggerCount)
	}

	var originalTimezone *string
	if err := pool.QueryRow(ctx, `SELECT timezone FROM schools WHERE id=$1`, schoolID).Scan(&originalTimezone); err != nil {
		t.Fatalf("read integration school timezone: %v", err)
	}
	defer func() {
		_, _ = pool.Exec(context.Background(), `UPDATE schools SET timezone=$2 WHERE id=$1`, schoolID, originalTimezone)
	}()
	// Keep the same instant fixed so the timezone helper is tested across a
	// deterministic UTC date boundary, independent of the CI runner's clock.
	cases := []struct {
		timezone string
		want     string
	}{
		{"Pacific/Kiritimati", "2026-12-16"},
		{"Pacific/Pago_Pago", "2026-12-15"},
	}
	for _, tc := range cases {
		if _, err := pool.Exec(ctx, `UPDATE schools SET timezone=$2 WHERE id=$1`, schoolID, tc.timezone); err != nil {
			t.Fatalf("set test timezone %q: %v", tc.timezone, err)
		}
		var got string
		if err := pool.QueryRow(ctx, `
			SELECT public.school_local_date($1, TIMESTAMPTZ '2026-12-15 11:30:00+00')::text
		`, schoolID).Scan(&got); err != nil {
			t.Fatalf("resolve school date for %q: %v", tc.timezone, err)
		}
		if got != tc.want {
			t.Fatalf("school_local_date(%q)=%s; want %s", tc.timezone, got, tc.want)
		}
	}

	// Select a timezone whose current local date differs from IST regardless
	// of the CI runner's UTC hour. Kiritimati can be ahead of IST; Pago_Pago
	// is behind. The cover date is chosen to distinguish the school-local
	// rule from the old fixed-IST rule in either direction.
	var pagoDate, kiritimatiDate, istDate string
	if err := pool.QueryRow(ctx, `
		SELECT (statement_timestamp() AT TIME ZONE 'Pacific/Pago_Pago')::date::text,
		       (statement_timestamp() AT TIME ZONE 'Pacific/Kiritimati')::date::text,
		       (statement_timestamp() AT TIME ZONE 'Asia/Kolkata')::date::text
	`).Scan(&pagoDate, &kiritimatiDate, &istDate); err != nil {
		t.Fatalf("resolve cross-timezone boundary dates: %v", err)
	}
	schoolTimezone, schoolDate, coverDate := "Pacific/Pago_Pago", pagoDate, pagoDate
	coverIsCurrentForSchool := true
	if pagoDate == istDate {
		schoolTimezone, schoolDate, coverDate = "Pacific/Kiritimati", kiritimatiDate, istDate
		coverIsCurrentForSchool = false
	}
	if schoolDate == istDate {
		t.Fatalf("could not select a school date distinct from IST: school=%s IST=%s", schoolDate, istDate)
	}
	if _, err := pool.Exec(ctx, `UPDATE schools SET timezone=$2 WHERE id=$1`, schoolID, schoolTimezone); err != nil {
		t.Fatalf("configure boundary timezone %q: %v", schoolTimezone, err)
	}
	ctx = integrationSchoolCalendarContextForSchool(t, ctx, pool, schoolID)

	platformAdminID := ensurePlatformAdminLifecycleActor(t, pool)
	var schoolAdminRoleID, teacherRoleID int64
	if err := pool.QueryRow(ctx, `SELECT id FROM roles WHERE school_id=$1 AND principal_type='staff'
		AND scope_type='school' AND role_key='school_admin' AND is_system=TRUE`, schoolID).Scan(&schoolAdminRoleID); err != nil {
		t.Fatalf("load School Admin role: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO principal_roles(principal_id,role_id,assigned_by)
		VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, actorID, schoolAdminRoleID, platformAdminID); err != nil {
		t.Fatalf("grant integration actor School Admin role: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT id FROM roles WHERE school_id=$1 AND principal_type='staff'
		AND scope_type='school' AND role_key='teacher' AND is_system=TRUE`, schoolID).Scan(&teacherRoleID); err != nil {
		t.Fatalf("load Teacher role: %v", err)
	}

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	createTeacher := func(label string) int64 {
		t.Helper()
		var principalID int64
		if err := pool.QueryRow(ctx, `INSERT INTO users(school_id,username,password_hash,status)
			VALUES($1,$2,'integration-test-password-hash','active') RETURNING principal_id`,
			schoolID, "v113-"+label+"-"+suffix).Scan(&principalID); err != nil {
			t.Fatalf("create %s teacher account: %v", label, err)
		}
		if _, err := pool.Exec(ctx, `INSERT INTO staff_profiles
			(principal_id,school_id,employee_code,full_name,designation,mobile_number,staff_type)
			VALUES($1,$2,$3,$4,'Teacher','9876543210','teaching')`,
			principalID, schoolID, "V113-"+label+"-"+suffix, "V113 "+label); err != nil {
			t.Fatalf("create %s teacher profile: %v", label, err)
		}
		if _, err := pool.Exec(ctx, `INSERT INTO principal_roles(principal_id,role_id,assigned_by)
			VALUES($1,$2,$3)`, principalID, teacherRoleID, actorID); err != nil {
			t.Fatalf("grant Teacher role to %s: %v", label, err)
		}
		return principalID
	}
	originalID := createTeacher("original")
	substituteID := createTeacher("substitute")

	var yearID, classID, sectionA, sectionB, subjectID, periodID int64
	if err := pool.QueryRow(ctx, `INSERT INTO academic_years(school_id,name,starts_on,ends_on,status)
		VALUES($1,$2,$3::date-30,$3::date+365,'active') RETURNING id`,
		schoolID, "V113 "+suffix, coverDate).Scan(&yearID); err != nil {
		t.Fatalf("create academic year: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO classes(school_id,name) VALUES($1,$2) RETURNING id`,
		schoolID, "V113 "+suffix).Scan(&classID); err != nil {
		t.Fatalf("create class: %v", err)
	}
	for i, target := range []*int64{&sectionA, &sectionB} {
		if err := pool.QueryRow(ctx, `INSERT INTO sections(school_id,academic_year_id,class_id,name)
			VALUES($1,$2,$3,$4) RETURNING id`, schoolID, yearID, classID, fmt.Sprintf("S%d", i+1)).Scan(target); err != nil {
			t.Fatalf("create section %d: %v", i+1, err)
		}
	}
	if err := pool.QueryRow(ctx, `INSERT INTO subjects(school_id,name) VALUES($1,$2) RETURNING id`,
		schoolID, "V113 "+suffix).Scan(&subjectID); err != nil {
		t.Fatalf("create subject: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO timetable_periods(school_id,academic_year_id,period_number,name,starts_at,ends_at)
		VALUES($1,$2,1,'V113 Period',TIME '09:00',TIME '09:40') RETURNING id`, schoolID, yearID).Scan(&periodID); err != nil {
		t.Fatalf("create period: %v", err)
	}

	var originalAssignmentID, substituteAssignmentA, substituteAssignmentB int64
	assignments := []struct {
		sectionID, teacherID int64
		target               *int64
	}{
		{sectionA, originalID, &originalAssignmentID},
		{sectionA, substituteID, &substituteAssignmentA},
		{sectionB, substituteID, &substituteAssignmentB},
	}
	for _, item := range assignments {
		if err := pool.QueryRow(ctx, `INSERT INTO teacher_subject_assignments
			(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id)
			(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id,effective_from)
			VALUES($1,$2,$3,$4,$5,$6,$7::date-30) RETURNING id`,
			schoolID, yearID, item.sectionID, subjectID, item.teacherID, actorID, coverDate).Scan(item.target); err != nil {
			t.Fatalf("create subject assignment for teacher %d: %v", item.teacherID, err)
		}
	}

	var entryID int64
	weekday := 0
	// Compute weekday from the school's local date, not the CI host calendar.
	parsedSchoolDate, err := time.Parse("2006-01-02", coverDate)
	if err != nil {
		t.Fatalf("parse cover date %q: %v", coverDate, err)
	}
	weekday = int(parsedSchoolDate.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	if err := pool.QueryRow(ctx, `INSERT INTO timetable_entries
		(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,teacher_subject_assignment_id,
		 period_id,day_of_week,created_by_principal_id,updated_by_principal_id)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$9) RETURNING id`,
		schoolID, yearID, sectionA, subjectID, originalID, originalAssignmentID, periodID, weekday, actorID).Scan(&entryID); err != nil {
		t.Fatalf("create original timetable entry: %v", err)
	}

	_, createErr := NewAcademicRepository(pool).CreateStaffSubstitution(ctx, actorID, schoolID,
		entryID, originalID, substituteID, coverDate, nil, "V113 school-local-date boundary")
	if createErr != nil {
		t.Fatalf("create current school-local substitution: %v", createErr)
	}

	_, updateErr := pool.Exec(ctx, `UPDATE timetable_entries SET room='V113 changed room'
		WHERE school_id=$1 AND id=$2`, schoolID, entryID)
	_, insertErr := pool.Exec(ctx, `INSERT INTO timetable_entries
		(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,teacher_subject_assignment_id,
		 period_id,day_of_week,created_by_principal_id,updated_by_principal_id)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$9)`,
		schoolID, yearID, sectionB, subjectID, substituteID, substituteAssignmentB, periodID, weekday, actorID)

	if coverIsCurrentForSchool {
		var updatePGErr *pgconn.PgError
		if !errors.As(updateErr, &updatePGErr) || updatePGErr.Code != "23514" ||
			!strings.Contains(updatePGErr.Message, "current or future dated substitutions") {
			t.Fatalf("timetable entry update on school-local current cover error=%v; want V113 23514 guard", updateErr)
		}
		var insertPGErr *pgconn.PgError
		if !errors.As(insertErr, &insertPGErr) || insertPGErr.Code != "23505" ||
			insertPGErr.ConstraintName != "ux_staff_substitutions_substitute_period_active" {
			t.Fatalf("reusing the active substitute's current weekly slot error=%v; want V113 active-cover slot guard", insertErr)
		}
	} else {
		if updateErr != nil {
			t.Fatalf("past school-local substitution must not block a recurring timetable edit: %v", updateErr)
		}
		if insertErr != nil {
			t.Fatalf("past school-local substitution must not block reuse of the weekly slot: %v", insertErr)
		}
	}
}
