package repository

import (
	"context"
	"fmt"
	"testing"
	"time"
)

// TestStaffLeaveApprovalDoesNotLockPeriodsFromNonOverlappingAcademicYearsPostgresIntegration
// holds a real V60-compatible slot key for a period in a different academic year.
// Approval must not wait for that unrelated key after V94 scopes expansion to
// academic years overlapping the leave interval.
func TestStaffLeaveApprovalDoesNotLockPeriodsFromNonOverlappingAcademicYearsPostgresIntegration(t *testing.T) {
	f := newStaffLeaveIntegrationFixture(t)
	ctx, cancel := context.WithTimeout(f.ctx, 20*time.Second)
	defer cancel()
	ctx = integrationSchoolCalendarContextForSchool(t, ctx, f.pool, f.schoolID)

	schoolToday, _ := integrationSchoolCalendarDateAt(t, ctx, time.Now())
	leaveDate := schoolToday.AddDate(0, 0, 30).Format("2006-01-02")
	if _, err := f.pool.Exec(ctx, `UPDATE academic_years
		SET starts_on=$2::date-30,ends_on=$2::date+30
		WHERE id=$1 AND school_id=$3`, f.academicYearID, leaveDate, f.schoolID); err != nil {
		t.Fatalf("align leave academic year with future request: %v", err)
	}
	leave := f.request(t, f.staffPrincipalID, leaveDate, leaveDate)

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	var unrelatedYearID, unrelatedPeriodID int64
	if err := f.pool.QueryRow(ctx, `INSERT INTO academic_years
		(school_id,name,starts_on,ends_on,status,is_current)
		VALUES($1,$2,$3::date+365,$3::date+730,'planned',FALSE) RETURNING id`,
		f.schoolID, "Unrelated Lock Scope "+suffix, leaveDate).Scan(&unrelatedYearID); err != nil {
		t.Fatalf("create non-overlapping academic year: %v", err)
	}
	if err := f.pool.QueryRow(ctx, `INSERT INTO timetable_periods
		(school_id,academic_year_id,period_number,name,starts_at,ends_at)
		VALUES($1,$2,1,'Unrelated Year Period',TIME '09:00',TIME '09:40')
		RETURNING id`, f.schoolID, unrelatedYearID).Scan(&unrelatedPeriodID); err != nil {
		t.Fatalf("create unrelated academic-year period: %v", err)
	}

	weekday := int(time.Monday)
	parsed, err := time.Parse("2006-01-02", leaveDate)
	if err != nil {
		t.Fatalf("parse leave date: %v", err)
	}
	weekday = int(parsed.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	lockText := fmt.Sprintf("%d:%d:%d:%d", f.schoolID, f.staffPrincipalID, weekday, unrelatedPeriodID)
	var lockKey int64
	if err := f.pool.QueryRow(ctx, `SELECT hashtextextended($1,0)`, lockText).Scan(&lockKey); err != nil {
		t.Fatalf("compute unrelated academic-year slot key: %v", err)
	}

	barrierConn, err := f.pool.Acquire(ctx)
	if err != nil {
		t.Fatalf("acquire unrelated slot barrier connection: %v", err)
	}
	defer barrierConn.Release()
	if _, err := barrierConn.Exec(ctx, `SELECT pg_advisory_lock($1)`, lockKey); err != nil {
		t.Fatalf("hold unrelated academic-year slot key: %v", err)
	}
	barrierHeld := true
	defer func() {
		if barrierHeld {
			_, _ = barrierConn.Exec(context.Background(), `SELECT pg_advisory_unlock($1)`, lockKey)
		}
	}()

	result := make(chan error, 1)
	go func() {
		result <- f.repo.Decide(ctx, f.adminPrincipalID, f.schoolID, leave.ID, true, nil)
	}()

	select {
	case decideErr := <-result:
		if decideErr != nil {
			t.Fatalf("approve leave while unrelated academic-year slot is held: %v", decideErr)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("leave approval blocked on a timetable period from a non-overlapping academic year")
	}

	if _, err := barrierConn.Exec(ctx, `SELECT pg_advisory_unlock($1)`, lockKey); err != nil {
		t.Fatalf("release unrelated academic-year slot key: %v", err)
	}
	barrierHeld = false
}
