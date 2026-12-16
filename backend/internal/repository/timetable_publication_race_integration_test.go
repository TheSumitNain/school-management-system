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
			SELECT COALESCE(array_agg(query), ARRAY[]::text[])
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
