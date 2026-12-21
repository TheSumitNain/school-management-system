package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// lockSchoolScheduleWrite serializes schedule-affecting writes within one
// school. Acquire it before lockAndVerifySchoolTimezone or any school-row,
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
