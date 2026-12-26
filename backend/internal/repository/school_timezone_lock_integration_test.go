package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestLockAndVerifySchoolTimezonePostgresIntegration(t *testing.T) {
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

	if _, err := pool.Exec(ctx, `UPDATE schools SET timezone='Asia/Kolkata' WHERE id=$1`, schoolID); err != nil {
		t.Fatalf("configure integration timezone: %v", err)
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin matching timezone transaction: %v", err)
	}
	if err := lockAndVerifySchoolTimezone(ctx, tx, schoolID, "Asia/Kolkata"); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatalf("matching timezone snapshot should acquire school FOR SHARE lock: %v", err)
	}

	// A Platform Admin timezone update takes FOR UPDATE. It must not pass an
	// in-flight date-sensitive operation holding the shared school-row lock.
	updateTx, err := pool.Begin(ctx)
	if err != nil {
		_ = tx.Rollback(ctx)
		t.Fatalf("begin concurrent timezone update transaction: %v", err)
	}
	var lockedSchoolID int64
	lockErr := updateTx.QueryRow(ctx, `
		SELECT id FROM public.schools WHERE id=$1 FOR UPDATE NOWAIT
	`, schoolID).Scan(&lockedSchoolID)
	_ = updateTx.Rollback(ctx)
	var pgErr *pgconn.PgError
	if !errors.As(lockErr, &pgErr) || pgErr.Code != "55P03" {
		_ = tx.Rollback(ctx)
		t.Fatalf("concurrent timezone update should be blocked by shared lock, error=%v", lockErr)
	}

	if err := tx.Rollback(ctx); err != nil {
		t.Fatalf("release matching timezone transaction: %v", err)
	}

	tx, err = pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin stale timezone transaction: %v", err)
	}
	err = lockAndVerifySchoolTimezone(ctx, tx, schoolID, "Asia/Dubai")
	_ = tx.Rollback(ctx)
	if !errors.Is(err, ErrSchoolTimezoneChanged) {
		t.Fatalf("stale timezone error=%v, want ErrSchoolTimezoneChanged", err)
	}

	if _, err := pool.Exec(ctx, `UPDATE schools SET timezone=NULL WHERE id=$1`, schoolID); err != nil {
		t.Fatalf("make timezone unresolved: %v", err)
	}
	tx, err = pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin unresolved timezone transaction: %v", err)
	}
	err = lockAndVerifySchoolTimezone(ctx, tx, schoolID, "Asia/Kolkata")
	_ = tx.Rollback(ctx)
	if !errors.Is(err, ErrSchoolTimezoneNotConfigured) {
		t.Fatalf("unresolved timezone error=%v, want ErrSchoolTimezoneNotConfigured", err)
	}

	if _, err := pool.Exec(ctx, `UPDATE schools SET timezone='Mars/Olympus' WHERE id=$1`, schoolID); err != nil {
		t.Fatalf("set invalid timezone fixture: %v", err)
	}
	tx, err = pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin invalid timezone transaction: %v", err)
	}
	err = lockAndVerifySchoolTimezone(ctx, tx, schoolID, "Mars/Olympus")
	_ = tx.Rollback(ctx)
	if !errors.Is(err, ErrSchoolTimezoneInvalid) {
		t.Fatalf("invalid timezone error=%v, want ErrSchoolTimezoneInvalid", err)
	}

	tx, err = pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin missing school transaction: %v", err)
	}
	err = lockAndVerifySchoolTimezone(ctx, tx, 9_999_999_999, "Asia/Kolkata")
	_ = tx.Rollback(ctx)
	if !errors.Is(err, ErrSchoolTimezoneSchoolNotFound) {
		t.Fatalf("missing school error=%v, want ErrSchoolTimezoneSchoolNotFound", err)
	}
}
