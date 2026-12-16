package repository

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

func waitForPublicationLockWait(t *testing.T, ctx context.Context, observer interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, queryPattern string, minimum int) []string {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for {
		var waitingQueries []string
		if err := observer.QueryRow(ctx, `
			SELECT COALESCE(array_agg(COALESCE(query, '<unknown>')), ARRAY[]::text[])
			FROM pg_catalog.pg_stat_activity
			WHERE datname=current_database()
			  AND pid<>pg_backend_pid()
			  AND wait_event_type='Lock'
			  AND ($1 = '' OR query ILIKE $1)
		`, queryPattern).Scan(&waitingQueries); err != nil {
			t.Fatalf("inspect PostgreSQL lock wait for %q: %v", queryPattern, err)
		}
		if len(waitingQueries) >= minimum {
			return waitingQueries
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %d PostgreSQL lock waiter(s) matching %q; observed %d queries=%q", minimum, queryPattern, len(waitingQueries), waitingQueries)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
func waitForPublicationLockWaitOrResult(t *testing.T, ctx context.Context, observer interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, queryPattern, waitEvent string, minimum int, result <-chan error) []string {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for {
		var waitingQueries []string
		if err := observer.QueryRow(ctx, `
			SELECT COALESCE(array_agg(COALESCE(query, '<unknown>')), ARRAY[]::text[])
			FROM pg_catalog.pg_stat_activity
			WHERE datname=current_database()
			  AND pid<>pg_backend_pid()
			  AND wait_event_type='Lock'
			  AND ($1 = '' OR query ILIKE $1)
			  AND ($2 = '' OR wait_event = $2)
		`, queryPattern, waitEvent).Scan(&waitingQueries); err != nil {
			t.Fatalf("inspect PostgreSQL lock wait for %q: %v", queryPattern, err)
		}
		if len(waitingQueries) >= minimum {
			return waitingQueries
		}
		select {
		case publishErr := <-result:
			t.Fatalf("operation exited before entering the expected PostgreSQL lock wait: %v", publishErr)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %d PostgreSQL lock waiter(s) matching %q; observed %d queries=%q", minimum, queryPattern, len(waitingQueries), waitingQueries)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func waitForPublicationLockWaitBlockedBy(t *testing.T, ctx context.Context, observer interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, queryPattern, waitEvent string, blockerPID int32, result <-chan error) []string {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for {
		var waitingQueries []string
		if err := observer.QueryRow(ctx, `
			SELECT COALESCE(array_agg(COALESCE(a.query, '<unknown>')), ARRAY[]::text[])
			FROM pg_catalog.pg_stat_activity a
			WHERE a.datname=current_database()
			  AND a.pid<>pg_backend_pid()
			  AND a.wait_event_type='Lock'
			  AND ($1 = '' OR a.query ILIKE $1)
			  AND ($2 = '' OR a.wait_event = $2)
			  AND $3 = ANY(pg_catalog.pg_blocking_pids(a.pid))
		`, queryPattern, waitEvent, blockerPID).Scan(&waitingQueries); err != nil {
			t.Fatalf("inspect PostgreSQL lock wait blocked by pid %d: %v", blockerPID, err)
		}
		if len(waitingQueries) > 0 {
			return waitingQueries
		}
		select {
		case operationErr := <-result:
			t.Fatalf("operation exited before waiting behind PostgreSQL blocker pid %d: %v", blockerPID, operationErr)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for PostgreSQL lock waiter blocked by pid %d matching %q; observed queries=%q", blockerPID, queryPattern, waitingQueries)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func waitForBackendLockWaitChainedThrough(t *testing.T, ctx context.Context, observer interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, waiterPID, upstreamBlockerPID int32, result <-chan error) []string {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for {
		var waitingQueries []string
		if err := observer.QueryRow(ctx, `
			SELECT COALESCE(array_agg(COALESCE(a.query, '<unknown>')), ARRAY[]::text[])
			FROM pg_catalog.pg_stat_activity a
			WHERE a.datname=current_database()
			  AND a.pid=$1
			  AND a.wait_event_type='Lock'
			  AND EXISTS (
				SELECT 1
				FROM unnest(pg_catalog.pg_blocking_pids(a.pid)) AS downstream_blocker(pid)
				WHERE $2 = ANY(pg_catalog.pg_blocking_pids(downstream_blocker.pid))
			  )
		`, waiterPID, upstreamBlockerPID).Scan(&waitingQueries); err != nil {
			t.Fatalf("inspect PostgreSQL lock-wait chain for waiter pid %d via blocker pid %d: %v", waiterPID, upstreamBlockerPID, err)
		}
		if len(waitingQueries) > 0 {
			return waitingQueries
		}
		select {
		case operationErr := <-result:
			t.Fatalf("timezone barrier waiter pid %d exited before joining the lock-wait chain: %v", waiterPID, operationErr)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for PostgreSQL lock waiter pid %d to queue behind a backend blocked by pid %d; observed queries=%q", waiterPID, upstreamBlockerPID, waitingQueries)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func waitForSchoolScheduleMutexWaiters(t *testing.T, ctx context.Context, observer interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, schoolID int64, minimum int) []string {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for {
		var waiting int
		var queries []string
		err := observer.QueryRow(ctx, `
			SELECT count(*), COALESCE(array_agg(COALESCE(a.query, '<unknown>')), ARRAY[]::text[])
			FROM pg_catalog.pg_locks l
			LEFT JOIN pg_catalog.pg_stat_activity a ON a.pid=l.pid
			WHERE l.locktype='advisory' AND NOT l.granted AND l.objsubid=1
			  AND l.classid=((hashtextextended('school-schedule-write:' || $1::bigint::text,0) >> 32) & 4294967295)::oid
			  AND l.objid=(hashtextextended('school-schedule-write:' || $1::bigint::text,0) & 4294967295)::oid
		`, schoolID).Scan(&waiting, &queries)
		if err != nil {
			t.Fatalf("inspect school schedule mutex waiters for school %d: %v", schoolID, err)
		}
		if waiting >= minimum {
			return queries
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %d school schedule mutex waiter(s); observed %d queries=%q", minimum, waiting, queries)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
