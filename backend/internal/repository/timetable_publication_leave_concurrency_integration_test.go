package repository

import (
	"context"
	"fmt"
	"testing"
	"time"
)

// Publication and leave approval must serialize on the same school schedule
// mutex. Both operations are allowed to commit: leave is a dated staff
// attendance decision, not a timetable-assignment revocation or a detached
// operational cover record.
func TestTimetablePublicationAndStaffLeaveApprovalShareSchoolScheduleMutexPostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	ctx, cancel := context.WithTimeout(context.WithoutCancel(fixture.ctx), 60*time.Second)
	defer cancel()

	const effectiveFrom = "2027-01-04" // Monday, inside the fixture Academic Year.
	leave := fixture.request(t, fixture.staffPrincipalID, effectiveFrom, effectiveFrom)

	repo := NewAcademicRepository(fixture.pool)
	version, err := repo.CreateTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		AcademicYearID: fixture.academicYearID,
		ScopeType:      "school_default",
		DayScopeType:   "selected_weekdays",
		WeekdayMask:    1,
		Priority:       0,
		Name:           "Publication concurrent with approved leave " + fmt.Sprint(time.Now().UnixNano()),
	})
	if err != nil {
		t.Fatalf("create empty publication candidate: %v", err)
	}
	set, err := repo.CreateTimetableTimingSet(ctx, fixture.adminPrincipalID, fixture.schoolID, fixture.academicYearID, version.ID, "Leave race clock", 1)
	if err != nil {
		t.Fatalf("create publication timing set: %v", err)
	}
	if _, err := repo.SetTimetableVersionWeekday(ctx, fixture.adminPrincipalID, fixture.schoolID, fixture.academicYearID, version.ID, 1, "working", &set.ID); err != nil {
		t.Fatalf("set publication Monday as working: %v", err)
	}
	if _, err := repo.SaveTimetableTimingSetPeriod(ctx, fixture.adminPrincipalID, fixture.schoolID, 0, fixture.academicYearID, version.ID, set.ID, 1, "Leave race period", "09:00", "09:40", false); err != nil {
		t.Fatalf("create publication period: %v", err)
	}

	// Hold the exact school-wide mutex used by both repository write paths.
	var mutexKey int64
	if err := fixture.pool.QueryRow(ctx,
		"SELECT hashtextextended('school-schedule-write:' || $1::bigint::text,0)",
		fixture.schoolID,
	).Scan(&mutexKey); err != nil {
		t.Fatalf("compute school schedule mutex key: %v", err)
	}
	barrier, err := fixture.pool.Acquire(ctx)
	if err != nil {
		t.Fatalf("acquire school schedule mutex barrier connection: %v", err)
	}
	defer barrier.Release()
	if _, err := barrier.Exec(ctx, "SELECT pg_advisory_lock($1)", mutexKey); err != nil {
		t.Fatalf("hold school schedule mutex: %v", err)
	}
	barrierHeld := true
	defer func() {
		if barrierHeld {
			_, _ = barrier.Exec(context.Background(), "SELECT pg_advisory_unlock($1)", mutexKey)
		}
	}()

	type outcome struct {
		name string
		err  error
	}
	results := make(chan outcome, 2)
	go func() {
		results <- outcome{name: "leave approval", err: fixture.repo.Decide(ctx, fixture.adminPrincipalID, fixture.schoolID, leave.ID, true, nil)}
	}()
	go func() {
		_, publishErr := repo.PublishTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, version.ID, PublishTimetableVersionInput{
			EffectiveFrom: effectiveFrom,
			Reason:        "Publication/leave serialization integration test",
		})
		results <- outcome{name: "timetable publication", err: publishErr}
	}()

	waitForSchoolScheduleMutexWaiters(t, ctx, fixture.pool, fixture.schoolID, 2)
	if _, err := barrier.Exec(ctx, "SELECT pg_advisory_unlock($1)", mutexKey); err != nil {
		t.Fatalf("release school schedule mutex: %v", err)
	}
	barrierHeld = false

	for i := 0; i < 2; i++ {
		select {
		case got := <-results:
			if got.err != nil {
				t.Fatalf("%s failed after serialized lock release: %v", got.name, got.err)
			}
		case <-ctx.Done():
			t.Fatalf("timed out collecting publication/leave outcomes: %v", ctx.Err())
		}
	}

	var leaveStatus, versionStatus string
	if err := fixture.pool.QueryRow(ctx, "SELECT status FROM public.staff_leave_requests WHERE id=$1 AND school_id=$2", leave.ID, fixture.schoolID).Scan(&leaveStatus); err != nil {
		t.Fatalf("verify final leave status: %v", err)
	}
	if leaveStatus != "approved" {
		t.Fatalf("leave status=%q, want approved", leaveStatus)
	}
	if err := fixture.pool.QueryRow(ctx, "SELECT status FROM public.timetable_versions WHERE id=$1 AND school_id=$2", version.ID, fixture.schoolID).Scan(&versionStatus); err != nil {
		t.Fatalf("verify final timetable version status: %v", err)
	}
	if versionStatus != "published" {
		t.Fatalf("timetable version status=%q, want published", versionStatus)
	}
}
