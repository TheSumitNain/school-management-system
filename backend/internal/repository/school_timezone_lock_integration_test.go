package repository

import (
	"context"
	"errors"
	"testing"
	"time"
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
