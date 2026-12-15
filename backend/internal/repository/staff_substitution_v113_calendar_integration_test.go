package repository

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestStaffSubstitutionTimetableHistoryGuardUsesSchoolTimezoneV113PostgresIntegration(t *testing.T) {
	_, pool, userID := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	var schoolID int64
	if err := pool.QueryRow(ctx, `SELECT school_id FROM users WHERE id=$1`, userID).Scan(&schoolID); err != nil {
		t.Fatalf("load integration school: %v", err)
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

	// These IANA zones straddle the UTC date boundary in opposite directions.
	// The same instant must therefore resolve to different school-local dates.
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
}
