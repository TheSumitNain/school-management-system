package repository

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func createPublicationScopeSection(t *testing.T, ctx context.Context, fixture *staffLeaveIntegrationFixture, label string) int64 {
	t.Helper()
	suffix := fmt.Sprint(time.Now().UnixNano())
	var classID, sectionID int64
	if err := fixture.pool.QueryRow(ctx, `
		INSERT INTO public.classes(school_id,name) VALUES($1,$2) RETURNING id
	`, fixture.schoolID, label+" Class "+suffix).Scan(&classID); err != nil {
		t.Fatalf("create publication-scope class: %v", err)
	}
	if err := fixture.pool.QueryRow(ctx, `
		INSERT INTO public.sections(school_id,academic_year_id,class_id,name)
		VALUES($1,$2,$3,'A') RETURNING id
	`, fixture.schoolID, fixture.academicYearID, classID).Scan(&sectionID); err != nil {
		t.Fatalf("create publication-scope section: %v", err)
	}
	return sectionID
}

func staffLeaveRaceEffectiveDate(t *testing.T, fixture *staffLeaveIntegrationFixture) (time.Time, string) {
	t.Helper()
	var yearStart, yearEnd time.Time
	if err := fixture.pool.QueryRow(fixture.ctx,
		"SELECT starts_on, ends_on FROM public.academic_years WHERE id=$1 AND school_id=$2",
		fixture.academicYearID, fixture.schoolID,
	).Scan(&yearStart, &yearEnd); err != nil {
		t.Fatalf("load leave fixture academic-year bounds: %v", err)
	}
	location, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		t.Fatalf("load school fixture timezone: %v", err)
	}
	today := time.Now().In(location)
	yearStartLocal := time.Date(yearStart.Year(), yearStart.Month(), yearStart.Day(), 0, 0, 0, 0, location)
	yearEndLocal := time.Date(yearEnd.Year(), yearEnd.Month(), yearEnd.Day(), 0, 0, 0, 0, location)
	if today.Before(yearStartLocal) {
		today = yearStartLocal
	}
	if today.After(yearEndLocal) {
		t.Fatalf("leave fixture academic year %s..%s has expired for school-local today %s",
			yearStartLocal.Format("2006-01-02"), yearEndLocal.Format("2006-01-02"), today.Format("2006-01-02"))
	}
	daysUntilMonday := (8 - int(today.Weekday())) % 7
	if daysUntilMonday == 0 {
		daysUntilMonday = 7
	}
	nextMonday := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, location).
		AddDate(0, 0, daysUntilMonday)
	if nextMonday.After(yearEndLocal) {
		t.Fatalf("no future Monday remains inside leave fixture academic year ending %s", yearEndLocal.Format("2006-01-02"))
	}
	return time.Date(nextMonday.Year(), nextMonday.Month(), nextMonday.Day(), 0, 0, 0, 0, time.UTC),
		nextMonday.Format("2006-01-02")
}

// Publication and leave approval must serialize on the same school schedule
// mutex. Both operations are allowed to commit: leave is a dated staff
// attendance decision, not a timetable-assignment revocation or a detached
// operational cover record.
func TestTimetablePublicationAndStaffLeaveApprovalShareSchoolScheduleMutexPostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	ctx, cancel := context.WithTimeout(context.WithoutCancel(fixture.ctx), 60*time.Second)
	defer cancel()

	_, effectiveFrom := staffLeaveRaceEffectiveDate(t, fixture)
	leave := fixture.request(t, fixture.staffPrincipalID, effectiveFrom, effectiveFrom)
	createPublicationScopeSection(t, ctx, fixture, "Leave approval publication race")

	repo := newTimetablePublicationIntegrationRepository(t, fixture.ctx, fixture.pool)
	version, err := repo.CreateTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID: fixture.academicYearID,
		ScopeType:      "school_default",
		DayScopeType:   "all_week",
		WeekdayMask:    127,
		Priority:       0,
		Name:           "Publication concurrent with approved leave " + fmt.Sprint(time.Now().UnixNano()),
		StartDate:      &effectiveFrom,
		EndDate:        &effectiveFrom,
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
	for day:=2;day<=7;day++ {
		if _,err:=repo.SetTimetableVersionWeekday(ctx,fixture.adminPrincipalID,fixture.schoolID,fixture.academicYearID,version.ID,day,"non_working",nil);err!=nil {
			t.Fatalf("set publication weekday %d non-working: %v",day,err)
		}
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


// Assignment revocation and publication are also serialized on the same
// school-wide mutex. With no timetable row linked to the assignment, both
// independent lifecycle operations are valid and must commit.
func TestTimetablePublicationAndTeacherAssignmentRevocationShareSchoolScheduleMutexPostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	ctx, cancel := context.WithTimeout(context.WithoutCancel(fixture.ctx), 60*time.Second)
	defer cancel()

	effectiveDate, effectiveFrom := staffLeaveRaceEffectiveDate(t, fixture)
	var teacherRoleID int64
	if err := fixture.pool.QueryRow(ctx, `SELECT id FROM public.roles
		WHERE school_id=$1 AND principal_type='staff' AND scope_type='school'
		  AND role_key='teacher' AND is_system=TRUE`, fixture.schoolID).Scan(&teacherRoleID); err != nil {
		t.Fatalf("load Teacher role: %v", err)
	}
	if _, err := fixture.pool.Exec(ctx, `UPDATE public.staff_profiles SET staff_type='teaching'
		WHERE principal_id=$1 AND school_id=$2`, fixture.staffPrincipalID, fixture.schoolID); err != nil {
		t.Fatalf("classify assignment teacher as Teaching staff: %v", err)
	}
	if _, err := fixture.pool.Exec(ctx, `INSERT INTO public.principal_roles(principal_id,role_id,assigned_by)
		VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, fixture.staffPrincipalID, teacherRoleID, fixture.adminPrincipalID); err != nil {
		t.Fatalf("assign Teacher role: %v", err)
	}

	suffix := fmt.Sprint(time.Now().UnixNano())
	var classID, sectionID, subjectID int64
	if err := fixture.pool.QueryRow(ctx, `INSERT INTO public.classes(school_id,name)
		VALUES($1,$2) RETURNING id`, fixture.schoolID, "Publication Assignment Race "+suffix).Scan(&classID); err != nil {
		t.Fatalf("create assignment race class: %v", err)
	}
	if err := fixture.pool.QueryRow(ctx, `INSERT INTO public.sections(school_id,academic_year_id,class_id,name)
		VALUES($1,$2,$3,'A') RETURNING id`, fixture.schoolID, fixture.academicYearID, classID).Scan(&sectionID); err != nil {
		t.Fatalf("create assignment race section: %v", err)
	}
	if err := fixture.pool.QueryRow(ctx, `INSERT INTO public.subjects(school_id,name)
		VALUES($1,$2) RETURNING id`, fixture.schoolID, "Publication Assignment Race "+suffix).Scan(&subjectID); err != nil {
		t.Fatalf("create assignment race subject: %v", err)
	}
	assignment, err := NewAcademicRepository(fixture.pool).CreateTeacherSubjectAssignmentWithDates(
		ctx, fixture.adminPrincipalID, fixture.schoolID, fixture.academicYearID,
		sectionID, subjectID, fixture.staffPrincipalID, effectiveDate, nil,
	)
	if err != nil {
		t.Fatalf("create teacher-subject assignment: %v", err)
	}

	repo := newTimetablePublicationIntegrationRepository(t, fixture.ctx, fixture.pool)
	version, err := repo.CreateTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID: fixture.academicYearID, ScopeType: "school_default",
		DayScopeType: "all_week", WeekdayMask: 127, Priority: 0,
		Name: "Publication concurrent with assignment revocation " + suffix,
		StartDate: &effectiveFrom,
		EndDate: &effectiveFrom,
	})
	if err != nil {
		t.Fatalf("create empty publication candidate: %v", err)
	}
	set, err := repo.CreateTimetableTimingSet(ctx, fixture.adminPrincipalID, fixture.schoolID, fixture.academicYearID, version.ID, "Assignment race clock", 1)
	if err != nil {
		t.Fatalf("create publication timing set: %v", err)
	}
	if _, err := repo.SetTimetableVersionWeekday(ctx, fixture.adminPrincipalID, fixture.schoolID, fixture.academicYearID, version.ID, 1, "working", &set.ID); err != nil {
		t.Fatalf("set publication Monday as working: %v", err)
	}
	for day:=2;day<=7;day++ {
		if _,err:=repo.SetTimetableVersionWeekday(ctx,fixture.adminPrincipalID,fixture.schoolID,fixture.academicYearID,version.ID,day,"non_working",nil);err!=nil {
			t.Fatalf("set publication weekday %d non-working: %v",day,err)
		}
	}
	if _, err := repo.SaveTimetableTimingSetPeriod(ctx, fixture.adminPrincipalID, fixture.schoolID, 0, fixture.academicYearID, version.ID, set.ID, 1, "Assignment race period", "09:00", "09:40", false); err != nil {
		t.Fatalf("create publication period: %v", err)
	}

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
		results <- outcome{name: "teacher assignment revocation", err: repo.RevokeTeacherSubjectAssignment(ctx, fixture.adminPrincipalID, fixture.schoolID, assignment.ID)}
	}()
	go func() {
		_, publishErr := repo.PublishTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, version.ID, PublishTimetableVersionInput{
			EffectiveFrom: effectiveFrom,
			Reason:        "Publication/assignment serialization integration test",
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
			t.Fatalf("timed out collecting publication/assignment outcomes: %v", ctx.Err())
		}
	}

	var revokedAt *time.Time
	if err := fixture.pool.QueryRow(ctx, "SELECT revoked_at FROM public.teacher_subject_assignments WHERE id=$1 AND school_id=$2", assignment.ID, fixture.schoolID).Scan(&revokedAt); err != nil {
		t.Fatalf("verify assignment revocation: %v", err)
	}
	if revokedAt == nil {
		t.Fatal("teacher assignment remains active after successful revocation")
	}
	var versionStatus string
	if err := fixture.pool.QueryRow(ctx, "SELECT status FROM public.timetable_versions WHERE id=$1 AND school_id=$2", version.ID, fixture.schoolID).Scan(&versionStatus); err != nil {
		t.Fatalf("verify final timetable version status: %v", err)
	}
	if versionStatus != "published" {
		t.Fatalf("timetable version status=%q, want published", versionStatus)
	}
}

// Assignment end and publication are also serialized on the same
// school-wide mutex. With no timetable row linked to the assignment, both
// independent lifecycle operations are valid and must commit.
func TestTimetablePublicationAndTeacherAssignmentEndShareSchoolScheduleMutexPostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	ctx, cancel := context.WithTimeout(context.WithoutCancel(fixture.ctx), 60*time.Second)
	defer cancel()

	effectiveDate, effectiveFrom := staffLeaveRaceEffectiveDate(t, fixture)
	var teacherRoleID int64
	if err := fixture.pool.QueryRow(ctx, `SELECT id FROM public.roles
		WHERE school_id=$1 AND principal_type='staff' AND scope_type='school'
		  AND role_key='teacher' AND is_system=TRUE`, fixture.schoolID).Scan(&teacherRoleID); err != nil {
		t.Fatalf("load Teacher role: %v", err)
	}
	if _, err := fixture.pool.Exec(ctx, `UPDATE public.staff_profiles SET staff_type='teaching'
		WHERE principal_id=$1 AND school_id=$2`, fixture.staffPrincipalID, fixture.schoolID); err != nil {
		t.Fatalf("classify assignment teacher as Teaching staff: %v", err)
	}
	if _, err := fixture.pool.Exec(ctx, `INSERT INTO public.principal_roles(principal_id,role_id,assigned_by)
		VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, fixture.staffPrincipalID, teacherRoleID, fixture.adminPrincipalID); err != nil {
		t.Fatalf("assign Teacher role: %v", err)
	}

	suffix := fmt.Sprint(time.Now().UnixNano())
	var classID, sectionID, subjectID int64
	if err := fixture.pool.QueryRow(ctx, `INSERT INTO public.classes(school_id,name)
		VALUES($1,$2) RETURNING id`, fixture.schoolID, "Publication Assignment Race "+suffix).Scan(&classID); err != nil {
		t.Fatalf("create assignment race class: %v", err)
	}
	if err := fixture.pool.QueryRow(ctx, `INSERT INTO public.sections(school_id,academic_year_id,class_id,name)
		VALUES($1,$2,$3,'A') RETURNING id`, fixture.schoolID, fixture.academicYearID, classID).Scan(&sectionID); err != nil {
		t.Fatalf("create assignment race section: %v", err)
	}
	if err := fixture.pool.QueryRow(ctx, `INSERT INTO public.subjects(school_id,name)
		VALUES($1,$2) RETURNING id`, fixture.schoolID, "Publication Assignment Race "+suffix).Scan(&subjectID); err != nil {
		t.Fatalf("create assignment race subject: %v", err)
	}
	assignment, err := NewAcademicRepository(fixture.pool).CreateTeacherSubjectAssignmentWithDates(
		ctx, fixture.adminPrincipalID, fixture.schoolID, fixture.academicYearID,
		sectionID, subjectID, fixture.staffPrincipalID, effectiveDate, nil,
	)
	if err != nil {
		t.Fatalf("create teacher-subject assignment: %v", err)
	}

	repo := newTimetablePublicationIntegrationRepository(t, fixture.ctx, fixture.pool)
	version, err := repo.CreateTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID: fixture.academicYearID, ScopeType: "school_default",
		DayScopeType: "all_week", WeekdayMask: 127, Priority: 0,
		Name: "Publication concurrent with assignment end " + suffix,
		StartDate: &effectiveFrom,
		EndDate: &effectiveFrom,
	})
	if err != nil {
		t.Fatalf("create empty publication candidate: %v", err)
	}
	set, err := repo.CreateTimetableTimingSet(ctx, fixture.adminPrincipalID, fixture.schoolID, fixture.academicYearID, version.ID, "Assignment race clock", 1)
	if err != nil {
		t.Fatalf("create publication timing set: %v", err)
	}
	if _, err := repo.SetTimetableVersionWeekday(ctx, fixture.adminPrincipalID, fixture.schoolID, fixture.academicYearID, version.ID, 1, "working", &set.ID); err != nil {
		t.Fatalf("set publication Monday as working: %v", err)
	}
	for day:=2;day<=7;day++ {
		if _,err:=repo.SetTimetableVersionWeekday(ctx,fixture.adminPrincipalID,fixture.schoolID,fixture.academicYearID,version.ID,day,"non_working",nil);err!=nil {
			t.Fatalf("set publication weekday %d non-working: %v",day,err)
		}
	}
	if _, err := repo.SaveTimetableTimingSetPeriod(ctx, fixture.adminPrincipalID, fixture.schoolID, 0, fixture.academicYearID, version.ID, set.ID, 1, "Assignment race period", "09:00", "09:40", false); err != nil {
		t.Fatalf("create publication period: %v", err)
	}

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
		results <- outcome{name: "teacher assignment end", err: repo.EndTeacherSubjectAssignment(ctx, fixture.adminPrincipalID, fixture.schoolID, assignment.ID, effectiveDate)}
	}()
	go func() {
		_, publishErr := repo.PublishTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, version.ID, PublishTimetableVersionInput{
			EffectiveFrom: effectiveFrom,
			Reason:        "Publication/assignment serialization integration test",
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
			t.Fatalf("timed out collecting publication/assignment outcomes: %v", ctx.Err())
		}
	}

	var effectiveTo *time.Time
	if err := fixture.pool.QueryRow(ctx, "SELECT effective_to FROM public.teacher_subject_assignments WHERE id=$1 AND school_id=$2", assignment.ID, fixture.schoolID).Scan(&effectiveTo); err != nil {
		t.Fatalf("verify assignment end: %v", err)
	}
	if effectiveTo == nil || effectiveTo.Format("2006-01-02") != effectiveFrom {
		t.Fatalf("teacher assignment effective_to=%v, want %s", effectiveTo, effectiveFrom)
	}
	var versionStatus string
	if err := fixture.pool.QueryRow(ctx, "SELECT status FROM public.timetable_versions WHERE id=$1 AND school_id=$2", version.ID, fixture.schoolID).Scan(&versionStatus); err != nil {
		t.Fatalf("verify final timetable version status: %v", err)
	}
	if versionStatus != "published" {
		t.Fatalf("timetable version status=%q, want published", versionStatus)
	}
}


// Both lock-queue orders are exercised independently so the serialization
// guarantee does not depend on goroutine scheduling.
func TestTimetablePublicationAndTeacherAssignmentEndResolutionShareSchoolScheduleMutexPostgresIntegration(t *testing.T) {
	runTimetablePublicationAssignmentResolutionRace(t, false)
}

func TestTimetablePublicationFirstAndTeacherAssignmentEndResolutionShareSchoolScheduleMutexPostgresIntegration(t *testing.T) {
	runTimetablePublicationAssignmentResolutionRace(t, true)
}

func runTimetablePublicationAssignmentResolutionRace(t *testing.T, publisherFirst bool) {
	fixture := newStaffLeaveIntegrationFixture(t)
	ctx, cancel := context.WithTimeout(context.WithoutCancel(fixture.ctx), 60*time.Second)
	defer cancel()

	_, schoolToday, err := attendanceCalendarSnapshot(ctx, time.Now().UTC())
	if err != nil {
		t.Fatalf("resolve school-local today: %v", err)
	}
	today, err := time.Parse("2006-01-02", schoolToday)
	if err != nil {
		t.Fatalf("parse school-local today: %v", err)
	}
	effectiveFrom := today.AddDate(0, 0, (8-int(today.Weekday())+7)%7)
	if effectiveFrom.Equal(today) {
		effectiveFrom = effectiveFrom.AddDate(0, 0, 7)
	}
	effectiveFromText := effectiveFrom.Format("2006-01-02")

	// The shared staff-leave fixture's academic year starts in 2027, while
	// linked-entry assignment resolution requires an end date of school-local
	// today. Use a dedicated year spanning today so both constraints are valid.
	var academicYearID int64
	if err := fixture.pool.QueryRow(ctx, `INSERT INTO public.academic_years
		(school_id,name,starts_on,ends_on,status,is_current)
		VALUES($1,$2,$3::date-30,$3::date+365,'active',FALSE) RETURNING id`,
		fixture.schoolID, "Publication Resolution Current AY "+fmt.Sprint(time.Now().UnixNano()), schoolToday,
	).Scan(&academicYearID); err != nil {
		t.Fatalf("create current academic-year fixture: %v", err)
	}

	var teacherRoleID int64
	if err := fixture.pool.QueryRow(ctx, `SELECT id FROM public.roles
		WHERE school_id=$1 AND principal_type='staff' AND scope_type='school'
		  AND role_key='teacher' AND is_system=TRUE`, fixture.schoolID).Scan(&teacherRoleID); err != nil {
		t.Fatalf("load Teacher role: %v", err)
	}
	if _, err := fixture.pool.Exec(ctx, `UPDATE public.staff_profiles SET staff_type='teaching'
		WHERE principal_id=$1 AND school_id=$2`, fixture.staffPrincipalID, fixture.schoolID); err != nil {
		t.Fatalf("classify assignment teacher as Teaching staff: %v", err)
	}
	if _, err := fixture.pool.Exec(ctx, `INSERT INTO public.principal_roles(principal_id,role_id,assigned_by)
		VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, fixture.staffPrincipalID, teacherRoleID, fixture.adminPrincipalID); err != nil {
		t.Fatalf("assign Teacher role: %v", err)
	}

	suffix := fmt.Sprint(time.Now().UnixNano())
	var replacementTeacherID int64
	if err := fixture.pool.QueryRow(ctx, `INSERT INTO public.users(school_id,username,password_hash,status)
		VALUES($1,$2,'integration-password-hash','active') RETURNING principal_id`,
		fixture.schoolID, "prr-"+suffix,
	).Scan(&replacementTeacherID); err != nil {
		t.Fatalf("create replacement teacher account: %v", err)
	}
	if _, err := fixture.pool.Exec(ctx, `INSERT INTO public.staff_profiles
		(principal_id,school_id,employee_code,full_name,designation,mobile_number,staff_type)
		VALUES($1,$2,$3,$4,'Teacher','9876543210','teaching')`,
		replacementTeacherID, fixture.schoolID, "PRR-"+suffix, "Publication Resolution Replacement "+suffix,
	); err != nil {
		t.Fatalf("create replacement teacher profile: %v", err)
	}
	if _, err := fixture.pool.Exec(ctx, `INSERT INTO public.principal_roles(principal_id,role_id,assigned_by)
		VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, replacementTeacherID, teacherRoleID, fixture.adminPrincipalID); err != nil {
		t.Fatalf("assign Teacher role to replacement: %v", err)
	}

	var classID, sectionID, subjectID, periodID int64
	if err := fixture.pool.QueryRow(ctx, `INSERT INTO public.classes(school_id,name)
		VALUES($1,$2) RETURNING id`, fixture.schoolID, "Publication Resolution Race "+suffix).Scan(&classID); err != nil {
		t.Fatalf("create race class: %v", err)
	}
	if err := fixture.pool.QueryRow(ctx, `INSERT INTO public.sections(school_id,academic_year_id,class_id,name)
		VALUES($1,$2,$3,'A') RETURNING id`, fixture.schoolID, academicYearID, classID).Scan(&sectionID); err != nil {
		t.Fatalf("create race section: %v", err)
	}
	if err := fixture.pool.QueryRow(ctx, `INSERT INTO public.subjects(school_id,name)
		VALUES($1,$2) RETURNING id`, fixture.schoolID, "Publication Resolution Race "+suffix).Scan(&subjectID); err != nil {
		t.Fatalf("create race subject: %v", err)
	}
	if err := fixture.pool.QueryRow(ctx, `INSERT INTO public.timetable_periods
		(school_id,academic_year_id,period_number,name,starts_at,ends_at)
		VALUES($1,$2,1,'Publication Resolution Race Period',TIME '09:00',TIME '09:40')
		RETURNING id`, fixture.schoolID, academicYearID).Scan(&periodID); err != nil {
		t.Fatalf("create operational timetable period: %v", err)
	}
	assignment, err := NewAcademicRepository(fixture.pool).CreateTeacherSubjectAssignmentWithDates(
		ctx, fixture.adminPrincipalID, fixture.schoolID, academicYearID,
		sectionID, subjectID, fixture.staffPrincipalID, today, nil,
	)
	if err != nil {
		t.Fatalf("create teacher-subject assignment: %v", err)
	}

	replacementAssignment, err := NewAcademicRepository(fixture.pool).CreateTeacherSubjectAssignmentWithDates(
		ctx, fixture.adminPrincipalID, fixture.schoolID, academicYearID,
		sectionID, subjectID, replacementTeacherID, today, nil,
	)
	if err != nil {
		t.Fatalf("create replacement teacher-subject assignment: %v", err)
	}
	var entryID int64
	if err := fixture.pool.QueryRow(ctx, `INSERT INTO public.timetable_entries
		(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,
		 teacher_subject_assignment_id,period_id,day_of_week,created_by_principal_id,updated_by_principal_id)
		VALUES($1,$2,$3,$4,$5,$6,$7,1,$8,$8) RETURNING id`,
		fixture.schoolID, academicYearID, sectionID, subjectID,
		fixture.staffPrincipalID, assignment.ID, periodID, fixture.adminPrincipalID,
	).Scan(&entryID); err != nil {
		t.Fatalf("create linked operational timetable entry: %v", err)
	}

	repo := newTimetablePublicationIntegrationRepository(t, fixture.ctx, fixture.pool)
	version, err := repo.CreateTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID: academicYearID, ScopeType: "school_default",
		DayScopeType: "all_week", WeekdayMask: 127, Priority: 0,
		Name: "Publication concurrent with assignment resolution " + suffix,
		StartDate: &effectiveFromText,
		EndDate: &effectiveFromText,
	})
	if err != nil {
		t.Fatalf("create empty publication candidate: %v", err)
	}
	set, err := repo.CreateTimetableTimingSet(ctx, fixture.adminPrincipalID, fixture.schoolID, academicYearID, version.ID, "Resolution race clock", 1)
	if err != nil {
		t.Fatalf("create publication timing set: %v", err)
	}
	if _, err := repo.SetTimetableVersionWeekday(ctx, fixture.adminPrincipalID, fixture.schoolID, academicYearID, version.ID, 1, "working", &set.ID); err != nil {
		t.Fatalf("set publication Monday as working: %v", err)
	}
	for day:=2;day<=7;day++ {
		if _,err:=repo.SetTimetableVersionWeekday(ctx,fixture.adminPrincipalID,fixture.schoolID,academicYearID,version.ID,day,"non_working",nil);err!=nil {
			t.Fatalf("set publication weekday %d non-working: %v",day,err)
		}
	}
	if _, err := repo.SaveTimetableTimingSetPeriod(ctx, fixture.adminPrincipalID, fixture.schoolID, 0, academicYearID, version.ID, set.ID, 1, "Resolution race period", "09:00", "09:40", false); err != nil {
		t.Fatalf("create publication period: %v", err)
	}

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
		err error
	}
	results := make(chan outcome, 2)
	startAssignmentEnd := func() {
		go func() {
			_, endErr := repo.EndTeacherSubjectAssignmentWithResolutions(
				ctx, fixture.adminPrincipalID, fixture.schoolID, assignment.ID, today,
				[]TeacherAssignmentTimetableResolution{{TimetableEntryID: entryID, ReplacementAssignmentID: &replacementAssignment.ID}},
			)
			results <- outcome{name: "assignment end with replacement", err: endErr}
		}()
	}
	startPublication := func() {
		go func() {
			_, publishErr := repo.PublishTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, version.ID, PublishTimetableVersionInput{
				EffectiveFrom: effectiveFromText,
				Reason: "Publication/assignment-resolution serialization integration test",
			})
			results <- outcome{name: "timetable publication", err: publishErr}
		}()
	}
	// Wait for the designated first writer before starting its competitor.
	if publisherFirst {
		startPublication()
		waitForSchoolScheduleMutexWaiters(t, ctx, fixture.pool, fixture.schoolID, 1)
		startAssignmentEnd()
	} else {
		startAssignmentEnd()
		waitForSchoolScheduleMutexWaiters(t, ctx, fixture.pool, fixture.schoolID, 1)
		startPublication()
	}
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
			t.Fatalf("timed out collecting publication/assignment-resolution outcomes: %v", ctx.Err())
		}
	}

	var remainingEntries int
	var resolvedTeacherID, resolvedAssignmentID int64
	if err := fixture.pool.QueryRow(ctx, `SELECT count(*),COALESCE(max(teacher_principal_id),0),COALESCE(max(teacher_subject_assignment_id),0)
		FROM public.timetable_entries WHERE id=$1 AND school_id=$2`, entryID, fixture.schoolID).
		Scan(&remainingEntries, &resolvedTeacherID, &resolvedAssignmentID); err != nil {
		t.Fatalf("verify replacement timetable entry: %v", err)
	}
	var effectiveTo *time.Time
	if err := fixture.pool.QueryRow(ctx, `SELECT effective_to FROM public.teacher_subject_assignments
		WHERE id=$1 AND school_id=$2`, assignment.ID, fixture.schoolID).Scan(&effectiveTo); err != nil {
		t.Fatalf("verify ended assignment: %v", err)
	}
	var versionStatus string
	if err := fixture.pool.QueryRow(ctx, `SELECT status FROM public.timetable_versions
		WHERE id=$1 AND school_id=$2`, version.ID, fixture.schoolID).Scan(&versionStatus); err != nil {
		t.Fatalf("verify published version: %v", err)
	}
	if remainingEntries != 1 || resolvedTeacherID != replacementTeacherID ||
		resolvedAssignmentID != replacementAssignment.ID || effectiveTo == nil ||
		effectiveTo.Format("2006-01-02") != schoolToday || versionStatus != "published" {
		t.Fatalf("final state entries=%d teacher=%d assignment=%d effective_to=%v version_status=%q; want 1, %d, %d, %s, published",
			remainingEntries, resolvedTeacherID, resolvedAssignmentID, effectiveTo, versionStatus,
			replacementTeacherID, replacementAssignment.ID, schoolToday)
	}
}


// Approved leave cancellation and publication must serialize on the same
// school-wide mutex. Cancelling future leave is an independent operational
// change and must not make an otherwise valid empty timetable publication fail.
func TestTimetablePublicationAndApprovedStaffLeaveCancellationShareSchoolScheduleMutexPostgresIntegration(t *testing.T) {
	runTimetablePublicationLeaveCancellationRace(t, false)
}

func TestTimetablePublicationFirstAndApprovedStaffLeaveCancellationShareSchoolScheduleMutexPostgresIntegration(t *testing.T) {
	runTimetablePublicationLeaveCancellationRace(t, true)
}

func runTimetablePublicationLeaveCancellationRace(t *testing.T, publisherFirst bool) {
	fixture := newStaffLeaveIntegrationFixture(t)
	ctx, cancel := context.WithTimeout(context.WithoutCancel(fixture.ctx), 60*time.Second)
	defer cancel()

	_, effectiveFrom := staffLeaveRaceEffectiveDate(t, fixture)
	leave := fixture.request(t, fixture.staffPrincipalID, effectiveFrom, effectiveFrom)
	createPublicationScopeSection(t, ctx, fixture, "Leave cancellation publication race")
	if err := fixture.repo.Decide(ctx, fixture.adminPrincipalID, fixture.schoolID, leave.ID, true, nil); err != nil {
		t.Fatalf("approve leave before cancellation race: %v", err)
	}
	// Prove approval created the projection that cancellation is expected to remove;
	// otherwise the post-cancellation zero-row assertion could pass vacuously.
	var initialLeaveProjections int
	if err := fixture.pool.QueryRow(ctx, "SELECT count(*) FROM public.staff_attendance_records WHERE school_id=$1 AND leave_request_id=$2", fixture.schoolID, leave.ID).Scan(&initialLeaveProjections); err != nil {
		t.Fatalf("count approved leave attendance projections before cancellation: %v", err)
	}
	if initialLeaveProjections != 1 {
		t.Fatalf("approved future one-day leave has %d attendance projection(s), want exactly 1 before cancellation", initialLeaveProjections)
	}

	repo := newTimetablePublicationIntegrationRepository(t, fixture.ctx, fixture.pool)
	version, err := repo.CreateTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID: fixture.academicYearID,
		ScopeType:      "school_default",
		DayScopeType:   "all_week",
		WeekdayMask:    127,
		Priority:       0,
		Name:           "Publication concurrent with approved leave cancellation " + fmt.Sprint(time.Now().UnixNano()),
		StartDate:      &effectiveFrom,
		EndDate:        &effectiveFrom,
	})
	if err != nil {
		t.Fatalf("create empty publication candidate: %v", err)
	}
	set, err := repo.CreateTimetableTimingSet(ctx, fixture.adminPrincipalID, fixture.schoolID, fixture.academicYearID, version.ID, "Leave cancellation race clock", 1)
	if err != nil {
		t.Fatalf("create publication timing set: %v", err)
	}
	if _, err := repo.SetTimetableVersionWeekday(ctx, fixture.adminPrincipalID, fixture.schoolID, fixture.academicYearID, version.ID, 1, "working", &set.ID); err != nil {
		t.Fatalf("set publication Monday as working: %v", err)
	}
	for day:=2;day<=7;day++ {
		if _,err:=repo.SetTimetableVersionWeekday(ctx,fixture.adminPrincipalID,fixture.schoolID,fixture.academicYearID,version.ID,day,"non_working",nil);err!=nil {
			t.Fatalf("set publication weekday %d non-working: %v",day,err)
		}
	}
	if _, err := repo.SaveTimetableTimingSetPeriod(ctx, fixture.adminPrincipalID, fixture.schoolID, 0, fixture.academicYearID, version.ID, set.ID, 1, "Leave cancellation race period", "09:00", "09:40", false); err != nil {
		t.Fatalf("create publication period: %v", err)
	}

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
	startCancellation := func() {
		go func() {
			results <- outcome{name: "approved leave cancellation", err: fixture.repo.Cancel(ctx, fixture.adminPrincipalID, fixture.schoolID, leave.ID, "Publication/leave cancellation serialization integration test")}
		}()
	}
	startPublication := func() {
		go func() {
			_, publishErr := repo.PublishTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, version.ID, PublishTimetableVersionInput{
				EffectiveFrom: effectiveFrom,
				Reason:        "Publication/leave cancellation serialization integration test",
			})
			results <- outcome{name: "timetable publication", err: publishErr}
		}()
	}
	// Exercise both queue orders without relying on goroutine scheduling.
	if publisherFirst {
		startPublication()
		waitForSchoolScheduleMutexWaiters(t, ctx, fixture.pool, fixture.schoolID, 1)
		startCancellation()
	} else {
		startCancellation()
		waitForSchoolScheduleMutexWaiters(t, ctx, fixture.pool, fixture.schoolID, 1)
		startPublication()
	}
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
			t.Fatalf("timed out collecting publication/leave-cancellation outcomes: %v", ctx.Err())
		}
	}

	var leaveStatus string
	var cancelledStart *time.Time
	if err := fixture.pool.QueryRow(ctx, "SELECT status,cancelled_start_date FROM public.staff_leave_requests WHERE id=$1 AND school_id=$2", leave.ID, fixture.schoolID).Scan(&leaveStatus, &cancelledStart); err != nil {
		t.Fatalf("verify final leave cancellation: %v", err)
	}
	if leaveStatus != "cancelled" || cancelledStart == nil || cancelledStart.Format("2006-01-02") != effectiveFrom {
		t.Fatalf("leave status=%q cancelled_start=%v; want cancelled starting %s", leaveStatus, cancelledStart, effectiveFrom)
	}
	var remainingLeaveProjections int
	if err := fixture.pool.QueryRow(ctx, "SELECT count(*) FROM public.staff_attendance_records WHERE school_id=$1 AND leave_request_id=$2", fixture.schoolID, leave.ID).Scan(&remainingLeaveProjections); err != nil {
		t.Fatalf("verify cancelled leave attendance projections: %v", err)
	}
	if remainingLeaveProjections != 0 {
		t.Fatalf("cancelled leave retains %d attendance projection(s); want none", remainingLeaveProjections)
	}
	var cancellationAuditCount, projectionAuditCount int
	if err := fixture.pool.QueryRow(ctx, `SELECT count(*) FROM public.audit_events
		WHERE school_id=$1 AND actor_principal_id=$2 AND action='staff.leave.cancelled' AND resource_id=$3`,
		fixture.schoolID, fixture.adminPrincipalID, fmt.Sprint(leave.ID)).Scan(&cancellationAuditCount); err != nil {
		t.Fatalf("verify leave cancellation audit: %v", err)
	}
	if cancellationAuditCount != 1 {
		t.Fatalf("leave cancellation audit count=%d, want exactly 1", cancellationAuditCount)
	}
	if err := fixture.pool.QueryRow(ctx, `SELECT count(*) FROM public.audit_events
		WHERE school_id=$1 AND actor_principal_id=$2
		  AND action='school.staff_attendance.leave_projection_cancelled'`,
		fixture.schoolID, fixture.adminPrincipalID).Scan(&projectionAuditCount); err != nil {
		t.Fatalf("verify leave projection cancellation audit: %v", err)
	}
	if projectionAuditCount != 1 {
		t.Fatalf("leave projection cancellation audit count=%d, want exactly 1", projectionAuditCount)
	}
	var versionStatus string
	if err := fixture.pool.QueryRow(ctx, "SELECT status FROM public.timetable_versions WHERE id=$1 AND school_id=$2", version.ID, fixture.schoolID).Scan(&versionStatus); err != nil {
		t.Fatalf("verify final timetable version status: %v", err)
	}
	if versionStatus != "published" {
		t.Fatalf("timetable version status=%q, want published", versionStatus)
	}
}
