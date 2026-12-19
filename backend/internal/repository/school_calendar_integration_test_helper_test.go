package repository

import (
	"context"
	"testing"
	"time"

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

func integrationSchoolCalendarDateAt(t *testing.T, ctx context.Context, instant time.Time) (time.Time, string) {
	t.Helper()
	calendar, err := schooltime.CalendarFromContext(ctx)
	if err != nil {
		t.Fatalf("load school calendar from integration context: %v", err)
	}
	dateValue, err := calendar.TodayDateAt(instant)
	if err != nil {
		t.Fatalf("derive school-local integration date: %v", err)
	}
	date, err := time.Parse("2006-01-02", dateValue)
	if err != nil {
		t.Fatalf("parse school-local integration date %q: %v", dateValue, err)
	}
	return date, dateValue
}
