package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// lockSchoolScheduleWrite serializes schedule-affecting writes within one
// school. Call it after lockAndVerifySchoolTimezone and before taking any
// schedule, staff, assignment, leave, substitution, or timetable row lock.
// The transaction-scoped lock is released automatically on commit/rollback.
func lockSchoolScheduleWrite(ctx context.Context, tx pgx.Tx, schoolID int64) error {
	if tx == nil || schoolID <= 0 {
		return fmt.Errorf("invalid school schedule write lock scope")
	}
	if _, err := tx.Exec(ctx,
		`SELECT pg_advisory_xact_lock(hashtextextended('school-schedule-write:' || $1::bigint::text, 0))`,
		schoolID,
	); err != nil {
		return fmt.Errorf("lock school schedule writes: %w", err)
	}
	return nil
}


// lockSchoolScheduleWriteAndVerifyTimezone applies the global lock order for
// schedule-affecting writes: school advisory mutex first, timezone row lock
// second. Non-schedule writes may continue to use lockAndVerifySchoolTimezone
// alone when they do not need the school schedule mutex.
func lockSchoolScheduleWriteAndVerifyTimezone(ctx context.Context, tx pgx.Tx, schoolID int64, expectedTimezone string) error {
	if err:=lockSchoolScheduleWrite(ctx,tx,schoolID);err!=nil {
		return err
	}
	return lockAndVerifySchoolTimezone(ctx,tx,schoolID,expectedTimezone)
}
