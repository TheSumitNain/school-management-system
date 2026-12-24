package repository

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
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


func waitForPublicationLockChainCount(t *testing.T, ctx context.Context, pool *pgxpool.Pool, writerStarted <-chan struct{}, acquireBaseline, emptyAcquireBaseline int64, upstreamBlockerPID int32, minimum int, result <-chan error) []string {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	// Use a fresh pool query for each pg_stat_activity sample. The version
	// barrier transaction is intentionally long-lived and can retain a stale
	// PostgreSQL statistics snapshot, hiding the writer that joins the lock chain.
	for {
		var waitingCount int
		var waitingQueries []string
		err := pool.QueryRow(ctx, `
			WITH RECURSIVE lock_chain(waiter_pid, blocker_pid, depth, path) AS (
				SELECT a.pid, blocker.pid, 1, ARRAY[a.pid, blocker.pid]
				FROM pg_catalog.pg_stat_activity a
				CROSS JOIN LATERAL unnest(pg_catalog.pg_blocking_pids(a.pid)) AS blocker(pid)
				WHERE a.datname=current_database()
				  AND a.pid<>pg_backend_pid()
				  AND a.wait_event_type='Lock'
				UNION ALL
				SELECT chain.waiter_pid, next_blocker.pid, chain.depth+1, chain.path || next_blocker.pid
				FROM lock_chain chain
				CROSS JOIN LATERAL unnest(pg_catalog.pg_blocking_pids(chain.blocker_pid)) AS next_blocker(pid)
				WHERE chain.depth < 8
				  AND NOT next_blocker.pid = ANY(chain.path)
			)
			SELECT count(DISTINCT a.pid), COALESCE(array_agg(DISTINCT format(
                'pid=%s state=%s wait=%s/%s blockers=%s locks=%s query=%s',
                a.pid, a.state, a.wait_event_type, a.wait_event,
                pg_catalog.pg_blocking_pids(a.pid),
                (
                  SELECT string_agg(format('%s:%s:%s:%s:%s:%s:%s:%s',
                    l.locktype, l.mode, l.granted, COALESCE(l.relation::regclass::text, '-'),
                    COALESCE(l.page::text, '-'), COALESCE(l.tuple::text, '-'),
                    COALESCE(l.transactionid::text, '-'),
                    COALESCE(l.classid::text || '/' || l.objid::text, '-')), ',')
                  FROM pg_catalog.pg_locks l WHERE l.pid=a.pid AND NOT l.granted
                ),
                left(a.query, 300)
              )), ARRAY[]::text[])
			FROM pg_catalog.pg_stat_activity a
			WHERE a.datname=current_database()
			  AND a.pid<>pg_backend_pid()
			  AND a.wait_event_type='Lock'
			  AND EXISTS (
				SELECT 1 FROM lock_chain chain
				WHERE chain.waiter_pid=a.pid AND chain.blocker_pid=$1
			  )
		`, upstreamBlockerPID).Scan(&waitingCount, &waitingQueries)
		if err != nil {
			t.Fatalf("inspect PostgreSQL lock-wait chains reaching blocker pid %d: %v", upstreamBlockerPID, err)
		}
		if waitingCount >= minimum {
			return waitingQueries
		}
		select {
		case operationErr := <-result:
			t.Fatalf("schedule writer exited before joining the PostgreSQL lock-wait chain: %v", operationErr)
		default:
		}
		if time.Now().After(deadline) {
			var allActivity []string
			if activityErr := pool.QueryRow(ctx, `
				SELECT COALESCE(array_agg(format(
					'pid=%s app=%s backend=%s state=%s wait=%s/%s blockers=%s granted_locks=%s pending_locks=%s pending=%s query=%s',
					a.pid, left(a.application_name, 40), a.backend_type, a.state,
					a.wait_event_type, a.wait_event, pg_catalog.pg_blocking_pids(a.pid),
					locks.granted_count, locks.pending_count,
					COALESCE(locks.pending_summary, '-'), left(a.query, 180)
				) ORDER BY a.pid), ARRAY[]::text[])
				FROM pg_catalog.pg_stat_activity a
				LEFT JOIN LATERAL (
					SELECT
						count(*) FILTER (WHERE l.granted) AS granted_count,
						count(*) FILTER (WHERE NOT l.granted) AS pending_count,
						string_agg(format('%s:%s:%s', l.locktype, l.mode, COALESCE(l.relation::regclass::text, '-')), ',')
							FILTER (WHERE NOT l.granted) AS pending_summary
					FROM pg_catalog.pg_locks l WHERE l.pid=a.pid
				) locks ON TRUE
				WHERE a.datname=current_database() AND a.pid<>pg_backend_pid()
			`).Scan(&allActivity); activityErr != nil {
				allActivity = []string{fmt.Sprintf("unable to inspect all PostgreSQL sessions: %v", activityErr)}
			}
			writerStartObserved := false
			select {
			case <-writerStarted:
				writerStartObserved = true
			default:
			}
			poolStats := pool.Stat()
			poolDiagnostic := fmt.Sprintf(
				"writer_call_started=%t total=%d acquired=%d idle=%d max=%d acquire_count_delta=%d empty_acquire_count_delta=%d empty_acquire_wait=%s canceled_acquire_count=%d",
				writerStartObserved, poolStats.TotalConns(), poolStats.AcquiredConns(), poolStats.IdleConns(),
				poolStats.MaxConns(), poolStats.AcquireCount()-acquireBaseline, poolStats.EmptyAcquireCount()-emptyAcquireBaseline,
				poolStats.EmptyAcquireWaitTime(), poolStats.CanceledAcquireCount(),
			)
			// The PostgreSQL snapshot can show an acquired connection sitting
			// idle while the writer goroutine is blocked in client-side code.
			// Capture stacks only on failure to distinguish that case from a
			// database lock wait without changing the production lock protocol.
			goroutineStacks := make([]byte, 64*1024)
			stackBytes := runtime.Stack(goroutineStacks, true)
			t.Fatalf("timed out waiting for %d PostgreSQL lock-wait chains reaching blocker pid %d; observed %d chain queries=%q; writer pool=%s; all sessions=%q; goroutine stacks=%s",
				minimum, upstreamBlockerPID, waitingCount, waitingQueries, poolDiagnostic, allActivity, goroutineStacks[:stackBytes])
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


func waitForBackendPIDBlockedBy(t *testing.T, ctx context.Context, observer interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, blockerPID int32, result <-chan error) int32 {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for {
		var waiterPID int32
		err := observer.QueryRow(ctx, `
			SELECT a.pid
			FROM pg_catalog.pg_stat_activity a
			WHERE a.datname=current_database()
			  AND a.pid<>pg_backend_pid()
			  AND a.wait_event_type='Lock'
			  AND $1 = ANY(pg_catalog.pg_blocking_pids(a.pid))
			ORDER BY a.query_start
			LIMIT 1
		`, blockerPID).Scan(&waiterPID)
		if err == nil {
			return waiterPID
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("inspect PostgreSQL waiter blocked by backend pid %d: %v", blockerPID, err)
		}
		select {
		case operationErr := <-result:
			t.Fatalf("operation exited before joining lock wait behind backend pid %d: %v", blockerPID, operationErr)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for PostgreSQL backend blocked by pid %d", blockerPID)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
