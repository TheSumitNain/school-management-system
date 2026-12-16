package repository

import (
	"fmt"
	"testing"
	"time"
)

func TestTimetablePublicationImpactAndAtomicPublishPostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	ctx := fixture.ctx
	_, schoolToday, err := attendanceCalendarSnapshot(ctx, time.Now().UTC())
	if err != nil {
		t.Fatalf("resolve school-local today: %v", err)
	}
	today, err := time.Parse("2006-01-02", schoolToday)
	if err != nil {
		t.Fatalf("parse school-local today: %v", err)
	}
	daysUntilMonday := (8 - int(today.Weekday())) % 7
	if daysUntilMonday == 0 {
		daysUntilMonday = 7
	}
	effectiveFrom := today.AddDate(0, 0, daysUntilMonday).Format("2006-01-02")

	var academicYearID int64
	if err := fixture.pool.QueryRow(ctx, `
		INSERT INTO public.academic_years(school_id,name,starts_on,ends_on,status)
		VALUES($1,'Publication impact active year', $2::date - 30, $2::date + 335,'active')
		RETURNING id`, fixture.schoolID, schoolToday).Scan(&academicYearID); err != nil {
		t.Fatalf("create active publication impact academic year: %v", err)
	}

	tx, err := fixture.pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin publication impact fixture: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	suffix := fmt.Sprint(time.Now().UnixNano())
	var classID, sectionID, subjectID, teacherID, assignmentID, teacherRoleID int64
	if err := tx.QueryRow(ctx, "INSERT INTO public.classes(school_id,name) VALUES($1,$2) RETURNING id", fixture.schoolID, "Impact Class "+suffix).Scan(&classID); err != nil {
		t.Fatalf("create impact class: %v", err)
	}
	if err := tx.QueryRow(ctx, "INSERT INTO public.sections(school_id,academic_year_id,class_id,name) VALUES($1,$2,$3,'A') RETURNING id", fixture.schoolID, academicYearID, classID).Scan(&sectionID); err != nil {
		t.Fatalf("create impact section: %v", err)
	}
	if err := tx.QueryRow(ctx, "INSERT INTO public.subjects(school_id,name) VALUES($1,$2) RETURNING id", fixture.schoolID, "Impact Subject "+suffix).Scan(&subjectID); err != nil {
		t.Fatalf("create impact subject: %v", err)
	}
	if err := tx.QueryRow(ctx, "INSERT INTO public.users(school_id,username,password_hash,status) VALUES($1,$2,'integration-password-hash','active') RETURNING principal_id", fixture.schoolID, "impact-"+suffix).Scan(&teacherID); err != nil {
		t.Fatalf("create impact teacher user: %v", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO public.staff_profiles
		(principal_id,school_id,employee_code,full_name,designation,mobile_number,staff_type,employment_status)
		VALUES($1,$2,$3,'Impact Teacher','Teacher','9876543291','teaching','active')`,
		teacherID, fixture.schoolID, "IM-"+suffix); err != nil {
		t.Fatalf("create impact teacher profile: %v", err)
	}
	if err := tx.QueryRow(ctx, `SELECT id FROM public.roles
		WHERE school_id=$1 AND principal_type='staff' AND scope_type='school'
		  AND role_key='teacher' AND is_system=TRUE`, fixture.schoolID).Scan(&teacherRoleID); err != nil {
		t.Fatalf("load impact teacher role: %v", err)
	}
	if _, err := tx.Exec(ctx, "INSERT INTO public.principal_roles(principal_id,role_id,assigned_by) VALUES($1,$2,$3)", teacherID, teacherRoleID, fixture.adminPrincipalID); err != nil {
		t.Fatalf("assign impact teacher role: %v", err)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO public.teacher_subject_assignments
		(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id,effective_from)
		VALUES($1,$2,$3,$4,$5,$6,$7::date) RETURNING id`,
		fixture.schoolID, academicYearID, sectionID, subjectID, teacherID, fixture.adminPrincipalID, schoolToday).Scan(&assignmentID); err != nil {
		t.Fatalf("create impact teacher assignment: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit publication impact fixture: %v", err)
	}

	repo := NewAcademicRepository(fixture.pool)
	version, err := repo.CreateTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		AcademicYearID: academicYearID, ScopeType: "school_default",
		DayScopeType: "selected_weekdays", WeekdayMask: 1, Priority: 0, Name: "Impact Monday",
	})
	if err != nil {
		t.Fatalf("create impact timetable version: %v", err)
	}
	set, err := repo.CreateTimetableTimingSet(ctx, fixture.adminPrincipalID, fixture.schoolID, academicYearID, version.ID, "Impact clock", 1)
	if err != nil {
		t.Fatalf("create impact timing set: %v", err)
	}
	if _, err := repo.SetTimetableVersionWeekday(ctx, fixture.adminPrincipalID, fixture.schoolID, academicYearID, version.ID, 1, "working", &set.ID); err != nil {
		t.Fatalf("set impact Monday working: %v", err)
	}
	period, err := repo.SaveTimetableTimingSetPeriod(ctx, fixture.adminPrincipalID, fixture.schoolID, 0, academicYearID, version.ID, set.ID, 1, "Impact Period", "09:00", "09:40", false)
	if err != nil {
		t.Fatalf("create impact period: %v", err)
	}
	if _, err := repo.SaveTimetableVersionEntry(ctx, fixture.adminPrincipalID, fixture.schoolID, 0, academicYearID, version.ID, sectionID, assignmentID, period.ID, 1, nil); err != nil {
		t.Fatalf("create impact timetable entry: %v", err)
	}

	snapshot, err := repo.LoadTimetablePublicationImpact(ctx, fixture.adminPrincipalID, fixture.schoolID, academicYearID, version.ID, TimetablePublicationImpactInput{
		EffectiveFrom: effectiveFrom, Reason: "Initial timetable publication impact integration",
	})
	if err != nil {
		t.Fatalf("load timetable publication impact: %v", err)
	}
	if len(snapshot.AffectedDates) == 0 || len(snapshot.Selections) != len(snapshot.AffectedDates) {
		t.Fatalf("unexpected affected dates/selections: dates=%d selections=%d", len(snapshot.AffectedDates), len(snapshot.Selections))
	}
	if len(snapshot.Entries) != 1 || len(snapshot.Conflicts) != 0 || len(snapshot.Blockers) != 0 {
		t.Fatalf("unexpected impact snapshot: entries=%d conflicts=%+v blockers=%+v", len(snapshot.Entries), snapshot.Conflicts, snapshot.Blockers)
	}
	if snapshot.Plan.Publication.TimetableVersionID != version.ID || snapshot.Plan.Publication.EffectiveFrom != effectiveFrom {
		t.Fatalf("unexpected hypothetical publication plan: %+v", snapshot.Plan.Publication)
	}
	var publicationCount int
	if err := fixture.pool.QueryRow(ctx, "SELECT count(*) FROM public.timetable_publications WHERE school_id=$1 AND academic_year_id=$2", fixture.schoolID, academicYearID).Scan(&publicationCount); err != nil {
		t.Fatalf("verify read-only impact left publication ledger unchanged: %v", err)
	}
	if publicationCount != 0 {
		t.Fatalf("impact loader wrote %d publication ledger rows; want read-only behavior", publicationCount)
	}

	published, err := repo.PublishTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, academicYearID, version.ID, PublishTimetableVersionInput{
		EffectiveFrom: effectiveFrom, Reason: "Initial timetable publication atomic integration",
	})
	if err != nil {
		t.Fatalf("atomically publish timetable version: %v", err)
	}
	if published.TimetableVersionID != version.ID || published.EffectiveFrom != effectiveFrom {
		t.Fatalf("unexpected published ledger row: %+v", published)
	}
	var status string
	if err := fixture.pool.QueryRow(ctx, "SELECT status FROM public.timetable_versions WHERE id=$1 AND school_id=$2", version.ID, fixture.schoolID).Scan(&status); err != nil {
		t.Fatalf("read published timetable version status: %v", err)
	}
	if status != "published" {
		t.Fatalf("version status=%q, want published", status)
	}
	if err := fixture.pool.QueryRow(ctx, `SELECT count(*) FROM public.audit_events
		WHERE school_id=$1 AND actor_principal_id=$2
		  AND action='school.timetable.version.published'
		  AND resource_type='timetable_publication' AND resource_id=$3`,
		fixture.schoolID, fixture.adminPrincipalID, fmt.Sprint(published.ID)).Scan(&publicationCount); err != nil {
		t.Fatalf("verify atomic publication audit event: %v", err)
	}
	if publicationCount != 1 {
		t.Fatalf("publication audit rows=%d, want exactly 1", publicationCount)
	}
}
