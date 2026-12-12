package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestSchoolLocalDatePostgresIntegration(t *testing.T) {
	_, pool, userID := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	var schoolID int64
	if err := pool.QueryRow(ctx, `SELECT school_id FROM users WHERE id=$1`, userID).Scan(&schoolID); err != nil {
		t.Fatalf("load integration school: %v", err)
	}

	var originalTimezone *string
	if err := pool.QueryRow(ctx, `SELECT timezone FROM schools WHERE id=$1`, schoolID).Scan(&originalTimezone); err != nil {
		t.Fatalf("read original timezone: %v", err)
	}
	defer func() {
		_, _ = pool.Exec(context.Background(), `UPDATE schools SET timezone=$2 WHERE id=$1`, schoolID, originalTimezone)
	}()

	instant := time.Date(2026, time.December, 8, 21, 0, 0, 0, time.UTC)
	cases := []struct {
		timezone string
		want     string
	}{
		{timezone: "Asia/Kolkata", want: "2026-12-09"},
		{timezone: "Asia/Dubai", want: "2026-12-09"},
		{timezone: "Europe/London", want: "2026-12-08"},
		{timezone: "America/Los_Angeles", want: "2026-12-08"},
	}
	for _, tc := range cases {
		t.Run(tc.timezone, func(t *testing.T) {
			if _, err := pool.Exec(ctx, `UPDATE schools SET timezone=$2 WHERE id=$1`, schoolID, tc.timezone); err != nil {
				t.Fatalf("configure school timezone %q: %v", tc.timezone, err)
			}
			var got string
			if err := pool.QueryRow(ctx, `SELECT public.school_local_date($1,$2::timestamptz)::text`, schoolID, instant).Scan(&got); err != nil {
				t.Fatalf("resolve school-local date in %q: %v", tc.timezone, err)
			}
			if got != tc.want {
				t.Fatalf("school-local date in %q = %q, want %q", tc.timezone, got, tc.want)
			}
		})
	}

	if _, err := pool.Exec(ctx, `UPDATE schools SET timezone=NULL WHERE id=$1`, schoolID); err != nil {
		t.Fatalf("clear school timezone: %v", err)
	}
	_, err := pool.Exec(ctx, `SELECT public.school_local_date($1,$2::timestamptz)`, schoolID, instant)
	assertSchoolLocalDateSQLState(t, err, "PZ002")

	if _, err := pool.Exec(ctx, `UPDATE schools SET timezone='Mars/Olympus' WHERE id=$1`, schoolID); err != nil {
		t.Fatalf("set invalid school timezone fixture: %v", err)
	}
	_, err = pool.Exec(ctx, `SELECT public.school_local_date($1,$2::timestamptz)`, schoolID, instant)
	assertSchoolLocalDateSQLState(t, err, "PZ003")

	_, err = pool.Exec(ctx, `SELECT public.school_local_date($1,$2::timestamptz)`, int64(9_999_999_999), instant)
	assertSchoolLocalDateSQLState(t, err, "PZ001")

	_, err = pool.Exec(ctx, `SELECT public.school_local_date($1,NULL::timestamptz)`, schoolID)
	assertSchoolLocalDateSQLState(t, err, "PZ004")
}

func assertSchoolLocalDateSQLState(t *testing.T, err error, want string) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != want {
		t.Fatalf("SQL error = %v, want SQLSTATE %s", err, want)
	}
}
