package repository

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// TestSchoolScheduleWriteMutexSerializesTransactionsPostgresIntegration proves
// the shared per-school transaction mutex blocks a second schedule writer
// until the first writer commits. It observes PostgreSQL's actual advisory-lock
// wait state rather than inferring contention from a sleep-only race.
func TestSchoolScheduleWriteMutexSerializesTransactionsPostgresIntegration(t *testing.T) {
	_, pool, actorUserID := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var schoolID int64
	if err := pool.QueryRow(ctx, `SELECT school_id FROM users WHERE id=$1`, actorUserID).Scan(&schoolID); err != nil {
		t.Fatalf("load integration school: %v", err)
	}

	first, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin first schedule writer: %v", err)
	}
	defer func() { _ = first.Rollback(ctx) }()
	if err := lockSchoolScheduleWrite(ctx, first, schoolID); err != nil {
		t.Fatalf("first writer acquire school mutex: %v", err)
	}

	second, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin second schedule writer: %v", err)
	}
	defer func() { _ = second.Rollback(ctx) }()
	var secondPID int32
	if err := second.QueryRow(ctx, `SELECT pg_backend_pid()`).Scan(&secondPID); err != nil {
		t.Fatalf("read second writer backend PID: %v", err)
	}

	acquired := make(chan error, 1)
	go func() {
		acquired <- lockSchoolScheduleWrite(ctx, second, schoolID)
	}()

	deadline := time.Now().Add(5 * time.Second)
	waitObserved := false
	for time.Now().Before(deadline) {
		var waiting bool
		if err := pool.QueryRow(ctx, `SELECT EXISTS (
			SELECT 1 FROM pg_stat_activity
			WHERE pid=$1 AND wait_event_type='Lock' AND wait_event='advisory'
		)`, secondPID).Scan(&waiting); err != nil {
			t.Fatalf("inspect PostgreSQL advisory wait: %v", err)
		}
		if waiting {
			waitObserved = true
			break
		}
		select {
		case err := <-acquired:
			t.Fatalf("second writer unexpectedly acquired school mutex before first commit: %v", err)
		default:
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !waitObserved {
		t.Fatal("second writer did not enter PostgreSQL advisory-lock wait state")
	}

	if err := first.Commit(ctx); err != nil {
		t.Fatalf("commit first schedule writer: %v", err)
	}
	select {
	case err := <-acquired:
		if err != nil {
			t.Fatalf("second writer acquire after first commit: %v", err)
		}
	case <-ctx.Done():
		t.Fatal("second writer did not acquire school mutex after first commit")
	}
	if err := second.Commit(ctx); err != nil {
		t.Fatalf("commit second schedule writer: %v", err)
	}
}


// countSchoolScheduleWriteMutexWaiters observes transactions queued on the
// outer per-school writer mutex. Concurrency tests should assert this wait
// edge after the common prefix was introduced, rather than expecting every
// operation to reach its legacy inner row/slot lock simultaneously.
func countSchoolScheduleWriteMutexWaiters(ctx context.Context, pool *pgxpool.Pool, schoolID int64) (int, error) {
	var waiting int
	err := pool.QueryRow(ctx, `SELECT count(*)
		FROM pg_locks
		WHERE locktype='advisory' AND NOT granted AND objsubid=1
		  AND classid=((hashtextextended('school-schedule-write:' || $1::bigint::text,0) >> 32) & 4294967295)::oid
		  AND objid=(hashtextextended('school-schedule-write:' || $1::bigint::text,0) & 4294967295)::oid`,
		schoolID,
	).Scan(&waiting)
	return waiting, err
}
