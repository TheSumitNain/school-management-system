package repository

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"school-management-system/internal/schooltime"
)

func integrationSchoolCalendarContextForSchool(t *testing.T, ctx context.Context, pool *pgxpool.Pool, schoolID int64) context.Context {
	t.Helper()
	var timezone string
	if err := pool.QueryRow(ctx, `SELECT timezone FROM schools WHERE id=$1`, schoolID).Scan(&timezone); err != nil {
		t.Fatalf("load integration school timezone: %v", err)
	}
	calendar, err := schooltime.NewCalendar(timezone)
	if err != nil {
		t.Fatalf("create integration school calendar: %v", err)
	}
	operationCtx, err := schooltime.WithCalendar(ctx, calendar)
	if err != nil {
		t.Fatalf("attach integration school calendar: %v", err)
	}
	return operationCtx
}
