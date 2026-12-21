package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

var (
	// ErrSchoolTimezoneNotConfigured indicates a date-sensitive tenant operation
	// reached an unresolved school. It must never fall back to IST or DB session time.
	ErrSchoolTimezoneNotConfigured = errors.New("school timezone is not configured")
	// ErrSchoolTimezoneChanged indicates the authenticated timezone snapshot
	// became stale before the operation acquired its school-row lock.
	ErrSchoolTimezoneChanged = errors.New("school timezone changed; refresh the authenticated school context")
	// ErrSchoolTimezoneSchoolNotFound indicates the target school row no longer exists.
	ErrSchoolTimezoneSchoolNotFound = errors.New("school timezone school not found")
)

// lockAndVerifySchoolTimezone acquires the school schedule advisory mutex
// before locking the school row. This order matches the signed publication
// writer (advisory mutex, then school row FOR UPDATE) and prevents concurrent
// publishers from deadlocking while upgrading shared timezone locks.
// It serializes date-sensitive writes against Platform Admin timezone changes
// and rejects stale authenticated timezone snapshots. Keep both locks until
// the caller commits. Tenant-aware SQL triggers independently derive timezone
// from NEW.school_id and acquire the same school-row lock through the secured helper.
func lockAndVerifySchoolTimezone(ctx context.Context, tx pgx.Tx, schoolID int64, expectedTimezone string) error {
	if tx == nil || schoolID <= 0 || expectedTimezone == "" {
		return ErrSchoolTimezoneNotConfigured
	}
	if err:=lockSchoolScheduleWrite(ctx,tx,schoolID);err!=nil {
		return err
	}

	var actualTimezone *string
	err := tx.QueryRow(ctx, `
		SELECT school.timezone
		FROM public.schools AS school
		CROSS JOIN LATERAL public.lock_school_timezone_row(school.id) AS locked_school_id
		WHERE school.id = $1
	`, schoolID).Scan(&actualTimezone)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrSchoolTimezoneSchoolNotFound
	}
	if err != nil {
		return fmt.Errorf("lock school timezone: %w", err)
	}
	if actualTimezone == nil || *actualTimezone == "" {
		return ErrSchoolTimezoneNotConfigured
	}
	var validTimezone bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM pg_catalog.pg_timezone_names WHERE name = $1
		)
	`, *actualTimezone).Scan(&validTimezone); err != nil {
		return fmt.Errorf("validate locked school timezone: %w", err)
	}
	if !validTimezone {
		return ErrSchoolTimezoneInvalid
	}
	if *actualTimezone != expectedTimezone {
		return ErrSchoolTimezoneChanged
	}
	return nil
}
