package repository

import (
	"errors"
	"fmt"
	"sync"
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
	var classID, sectionID, overrideSectionID, subjectID, teacherID, assignmentID, overrideAssignmentID, teacherRoleID int64
	if err := tx.QueryRow(ctx, "INSERT INTO public.classes(school_id,name) VALUES($1,$2) RETURNING id", fixture.schoolID, "Impact Class "+suffix).Scan(&classID); err != nil {
		t.Fatalf("create impact class: %v", err)
	}
	if err := tx.QueryRow(ctx, "INSERT INTO public.sections(school_id,academic_year_id,class_id,name) VALUES($1,$2,$3,'A') RETURNING id", fixture.schoolID, academicYearID, classID).Scan(&sectionID); err != nil {
		t.Fatalf("create impact section: %v", err)
	}
	if err := tx.QueryRow(ctx, "INSERT INTO public.sections(school_id,academic_year_id,class_id,name) VALUES($1,$2,$3,'B') RETURNING id", fixture.schoolID, academicYearID, classID).Scan(&overrideSectionID); err != nil {
		t.Fatalf("create override impact section: %v", err)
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
	if err := tx.QueryRow(ctx, `INSERT INTO public.teacher_subject_assignments
		(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id,effective_from)
		VALUES($1,$2,$3,$4,$5,$6,$7::date) RETURNING id`,
		fixture.schoolID, academicYearID, overrideSectionID, subjectID, teacherID, fixture.adminPrincipalID, schoolToday).Scan(&overrideAssignmentID); err != nil {
		t.Fatalf("create override impact teacher assignment: %v", err)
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

	// Seed a separately published section override for section B. The
	// school-default candidate must affect section A without replacing B's
	// independently selected override timetable.
	overrideVersion, err := repo.CreateTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		AcademicYearID: academicYearID, ScopeType: "section_override", SectionID: &overrideSectionID,
		DayScopeType: "selected_weekdays", WeekdayMask: 1, Priority: 10, Name: "Impact Monday Override",
	})
	if err != nil { t.Fatalf("create section override timetable version: %v", err) }
	overrideSet, err := repo.CreateTimetableTimingSet(ctx, fixture.adminPrincipalID, fixture.schoolID, academicYearID, overrideVersion.ID, "Override clock", 1)
	if err != nil { t.Fatalf("create override timing set: %v", err) }
	if _, err := repo.SetTimetableVersionWeekday(ctx, fixture.adminPrincipalID, fixture.schoolID, academicYearID, overrideVersion.ID, 1, "working", &overrideSet.ID); err != nil {
		t.Fatalf("set override Monday working: %v", err)
	}
	overridePeriod, err := repo.SaveTimetableTimingSetPeriod(ctx, fixture.adminPrincipalID, fixture.schoolID, 0, academicYearID, overrideVersion.ID, overrideSet.ID, 1, "Override Period", "10:00", "10:40", false)
	if err != nil { t.Fatalf("create override period: %v", err) }
	if _, err := repo.SaveTimetableVersionEntry(ctx, fixture.adminPrincipalID, fixture.schoolID, 0, academicYearID, overrideVersion.ID, overrideSectionID, overrideAssignmentID, overridePeriod.ID, 1, nil); err != nil {
		t.Fatalf("create override timetable entry: %v", err)
	}
	if _, err := repo.PublishTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, overrideVersion.ID, PublishTimetableVersionInput{
		EffectiveFrom: effectiveFrom, Reason: "Existing section override",
	}); err != nil {
		t.Fatalf("publish existing section override: %v", err)
	}

	if _, err := repo.LoadTimetablePublicationImpactForVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, version.ID, TimetablePublicationImpactInput{
		EffectiveFrom: "not-a-date", Reason: "Invalid preview input",
	}); !errors.Is(err, ErrInvalidTimetableInput) {
		t.Fatalf("invalid preview date error=%v; want ErrInvalidTimetableInput", err)
	}

	snapshot, err := repo.LoadTimetablePublicationImpact(ctx, fixture.adminPrincipalID, fixture.schoolID, academicYearID, version.ID, TimetablePublicationImpactInput{
		EffectiveFrom: effectiveFrom, Reason: "Initial timetable publication impact integration",
	})
	if err != nil {
		t.Fatalf("load timetable publication impact: %v", err)
	}
	if len(snapshot.AffectedDates) == 0 || len(snapshot.Selections) != len(snapshot.AffectedDates)*2 {
		t.Fatalf("unexpected affected dates/selections: dates=%d selections=%d", len(snapshot.AffectedDates), len(snapshot.Selections))
	}
	if len(snapshot.Entries) != 2 || len(snapshot.Conflicts) != 0 || len(snapshot.Blockers) != 0 {
		t.Fatalf("unexpected impact snapshot: entries=%d conflicts=%+v blockers=%+v", len(snapshot.Entries), snapshot.Conflicts, snapshot.Blockers)
	}
	if !snapshot.CanPublish || len(snapshot.AffectedSections) != 1 || snapshot.AffectedSections[0] != sectionID ||
		len(snapshot.AffectedTeachers) != 1 || snapshot.AffectedTeachers[0] != teacherID ||
		snapshot.EffectiveFrom != effectiveFrom || snapshot.EffectiveUntilExclusive == "" ||
		snapshot.Version.ID != version.ID {
		t.Fatalf("unexpected preview summary: can_publish=%v sections=%v teachers=%v effective=%s..%s version=%d",
			snapshot.CanPublish, snapshot.AffectedSections, snapshot.AffectedTeachers,
			snapshot.EffectiveFrom, snapshot.EffectiveUntilExclusive, snapshot.Version.ID)
	}
	for _, selection := range snapshot.Selections {
		if selection.SectionID == sectionID && selection.VersionID != version.ID {
			t.Fatalf("default candidate not selected for section A: %+v", selection)
		}
		if selection.SectionID == overrideSectionID && (selection.VersionID != overrideVersion.ID || selection.ScopeType != "section_override") {
			t.Fatalf("section override was not preserved for section B: %+v", selection)
		}
	}
	if snapshot.Plan.Publication.TimetableVersionID != version.ID || snapshot.Plan.Publication.EffectiveFrom != effectiveFrom {
		t.Fatalf("unexpected hypothetical publication plan: %+v", snapshot.Plan.Publication)
	}
	var publicationCount int
	if err := fixture.pool.QueryRow(ctx, "SELECT count(*) FROM public.timetable_publications WHERE school_id=$1 AND academic_year_id=$2", fixture.schoolID, academicYearID).Scan(&publicationCount); err != nil {
		t.Fatalf("verify read-only impact left publication ledger unchanged: %v", err)
	}
	if publicationCount != 1 {
		t.Fatalf("impact loader changed publication ledger count to %d; want existing override row only", publicationCount)
	}

	// An assignment that expires before the candidate's effective Monday
	// must become a hard blocker, and the publish workflow must refuse it.
	setAssignmentEnd := func(endDate any) {
		t.Helper()
		tx, err := fixture.pool.Begin(ctx)
		if err != nil { t.Fatalf("begin assignment blocker fixture update: %v", err) }
		defer func() { _ = tx.Rollback(ctx) }()
		timezone, _, err := attendanceCalendarSnapshot(ctx, time.Now().UTC())
		if err != nil { t.Fatalf("resolve school timezone for assignment fixture update: %v", err) }
		if err := lockAndVerifySchoolTimezone(ctx, tx, fixture.schoolID, timezone); err != nil { t.Fatalf("lock school timezone for assignment fixture update: %v", err) }
		if err := lockSchoolScheduleWrite(ctx, tx, fixture.schoolID); err != nil { t.Fatalf("lock schedule mutex for assignment fixture update: %v", err) }
		if _, err := tx.Exec(ctx, "UPDATE public.teacher_subject_assignments SET effective_to=$1::date WHERE id=$2 AND school_id=$3", endDate, assignmentID, fixture.schoolID); err != nil {
			t.Fatalf("update assignment effective end for blocker test: %v", err)
		}
		if err := tx.Commit(ctx); err != nil { t.Fatalf("commit assignment blocker fixture update: %v", err) }
	}
	setAssignmentEnd(schoolToday)
	blockedImpact, err := repo.LoadTimetablePublicationImpact(ctx, fixture.adminPrincipalID, fixture.schoolID, academicYearID, version.ID, TimetablePublicationImpactInput{
		EffectiveFrom: effectiveFrom, Reason: "Verify assignment blocker",
	})
	if err != nil {
		t.Fatalf("load impact with expired assignment: %v", err)
	}
	if len(blockedImpact.Blockers) != 1 || blockedImpact.Blockers[0].Kind != "teacher_assignment_ineligible" {
		t.Fatalf("expired assignment blockers=%+v; want one teacher_assignment_ineligible blocker", blockedImpact.Blockers)
	}
	if _, err := repo.PublishTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, version.ID, PublishTimetableVersionInput{
		EffectiveFrom: effectiveFrom, Reason: "Must not publish with expired assignment",
	}); !errors.Is(err, ErrTimetablePublicationBlocked) {
		t.Fatalf("publish with expired teacher assignment error=%v; want ErrTimetablePublicationBlocked", err)
	}
	setAssignmentEnd(nil)

	// Force an error after the immutable publication INSERT and version
	// transition have run. The audit failure must roll the entire transaction
	// back, leaving both the ledger and draft state untouched.
	auditTrigger := "reject_timetable_publication_audit_" + suffix
	auditFunction := auditTrigger + "_fn"
	if _, err := fixture.pool.Exec(ctx, fmt.Sprintf(`
		CREATE FUNCTION public.%s() RETURNS trigger LANGUAGE plpgsql AS $fn$
		BEGIN
			IF NEW.action='school.timetable.version.published'
			   AND NEW.resource_type='timetable_publication' THEN
				RAISE EXCEPTION 'forced publication audit failure' USING ERRCODE='P0001';
			END IF;
			RETURN NEW;
		END
		$fn$
	`, auditFunction)); err != nil {
		t.Fatalf("create forced publication audit failure function: %v", err)
	}
	if _, err := fixture.pool.Exec(ctx, fmt.Sprintf(`
		CREATE TRIGGER %s BEFORE INSERT ON public.audit_events
		FOR EACH ROW EXECUTE FUNCTION public.%s()
	`, auditTrigger, auditFunction)); err != nil {
		t.Fatalf("install forced publication audit failure trigger: %v", err)
	}
	_, rollbackErr := repo.PublishTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, version.ID, PublishTimetableVersionInput{
		EffectiveFrom: effectiveFrom, Reason: "Verify atomic publication rollback",
	})
	if rollbackErr == nil {
		t.Fatal("publication unexpectedly succeeded while audit insertion was forced to fail")
	}
	var rollbackLedgerCount int
	if err := fixture.pool.QueryRow(ctx, "SELECT count(*) FROM public.timetable_publications WHERE school_id=$1 AND academic_year_id=$2", fixture.schoolID, academicYearID).Scan(&rollbackLedgerCount); err != nil {
		t.Fatalf("verify publication rollback ledger: %v", err)
	}
	if rollbackLedgerCount != 1 {
		t.Fatalf("failed publication changed ledger count to %d; want only the pre-existing override row", rollbackLedgerCount)
	}
	var rollbackStatus string
	if err := fixture.pool.QueryRow(ctx, "SELECT status FROM public.timetable_versions WHERE id=$1 AND school_id=$2", version.ID, fixture.schoolID).Scan(&rollbackStatus); err != nil {
		t.Fatalf("verify publication rollback version status: %v", err)
	}
	if rollbackStatus != "draft" {
		t.Fatalf("failed publication left version status %q; want draft", rollbackStatus)
	}
	if _, err := fixture.pool.Exec(ctx, fmt.Sprintf("DROP TRIGGER %s ON public.audit_events", auditTrigger)); err != nil {
		t.Fatalf("remove forced publication audit failure trigger: %v", err)
	}
	if _, err := fixture.pool.Exec(ctx, fmt.Sprintf("DROP FUNCTION public.%s()", auditFunction)); err != nil {
		t.Fatalf("remove forced publication audit failure function: %v", err)
	}

	// Writer-first order: a real period edit owns timezone + schedule mutex,
	// then waits on the period row. Both publishers must queue behind it.
	legacyPeriod, err := repo.SaveTimetablePeriod(ctx, fixture.adminPrincipalID, fixture.schoolID, 0, academicYearID, 1, "Publication Race Period", "11:00", "11:40", false)
	if err != nil { t.Fatalf("create legacy period for writer/publisher race: %v", err) }
	writerBarrier, err := fixture.pool.Begin(ctx)
	if err != nil { t.Fatalf("begin writer-first period row barrier: %v", err) }
	if err := writerBarrier.QueryRow(ctx, "SELECT id FROM public.timetable_periods WHERE id=$1 FOR UPDATE", legacyPeriod.ID).Scan(new(int64)); err != nil {
		t.Fatalf("hold legacy period row for writer-first race: %v", err)
	}
	writerResult := make(chan error, 1)
	go func() {
		_, writeErr := repo.SaveTimetablePeriod(ctx, fixture.adminPrincipalID, fixture.schoolID, legacyPeriod.ID, academicYearID, 1, "Publication Race Period Updated", "11:05", "11:45", false)
		writerResult <- writeErr
	}()
	waitForPublicationLockWait(t, ctx, fixture.pool, "%FROM timetable_periods%", 1)

	type publishResult struct {
		publication *TimetablePublication
		err         error
	}
	startPublishers := make(chan struct{})
	results := make(chan publishResult, 2)
	var publishers sync.WaitGroup
	for i := 0; i < 2; i++ {
		publishers.Add(1)
		go func() {
			defer publishers.Done()
			<-startPublishers
			publication, publishErr := repo.PublishTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, version.ID, PublishTimetableVersionInput{
				EffectiveFrom: effectiveFrom, Reason: "Initial timetable publication atomic integration",
			})
			results <- publishResult{publication: publication, err: publishErr}
		}()
	}
	close(startPublishers)
	waitForPublicationLockWait(t, ctx, fixture.pool, "%lock_school_timezone_row%", 2)
	if err := writerBarrier.Commit(ctx); err != nil { t.Fatalf("release writer-first period row barrier: %v", err) }
	if err := <-writerResult; err != nil { t.Fatalf("schedule writer failed in writer-first race: %v", err) }
	publishers.Wait()
	close(results)
	var published *TimetablePublication
	successes, conflicts := 0, 0
	for result := range results {
		if result.err == nil {
			successes++
			published = result.publication
			continue
		}
		if errors.Is(result.err, ErrTimetablePublicationConflict) {
			conflicts++
			continue
		}
		t.Fatalf("concurrent timetable publication returned unexpected error: %v", result.err)
	}
	if successes != 1 || conflicts != 1 || published == nil {
		t.Fatalf("writer-first publication outcomes: successes=%d conflicts=%d publication=%+v; want one winner and one stable conflict", successes, conflicts, published)
	}

	if published.TimetableVersionID != version.ID || published.EffectiveFrom != effectiveFrom ||
		published.EffectiveUntilExclusive == "" || published.PublishedAt.IsZero() {
		t.Fatalf("unexpected published ledger response: %+v", published)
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

	// Publisher-first order: hold the next draft's row so its publisher owns
	// timezone + schedule mutex while blocked inside V129. A real period writer
	// must wait at the timezone-row lock and proceed only after publish commits.
	secondVersion, err := repo.CreateTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		AcademicYearID: academicYearID, ScopeType: "school_default", DayScopeType: "selected_weekdays",
		WeekdayMask: 1, Priority: 0, Name: "Impact Monday Second Revision",
	})
	if err != nil { t.Fatalf("create second revision for publisher-first race: %v", err) }
	secondSet, err := repo.CreateTimetableTimingSet(ctx, fixture.adminPrincipalID, fixture.schoolID, academicYearID, secondVersion.ID, "Second revision clock", 1)
	if err != nil { t.Fatalf("create second revision timing set: %v", err) }
	if _, err := repo.SetTimetableVersionWeekday(ctx, fixture.adminPrincipalID, fixture.schoolID, academicYearID, secondVersion.ID, 1, "working", &secondSet.ID); err != nil {
		t.Fatalf("set second revision Monday working: %v", err)
	}
	secondPeriod, err := repo.SaveTimetableTimingSetPeriod(ctx, fixture.adminPrincipalID, fixture.schoolID, 0, academicYearID, secondVersion.ID, secondSet.ID, 1, "Second revision P1", "09:00", "09:40", false)
	if err != nil { t.Fatalf("create second revision period: %v", err) }
	if _, err := repo.SaveTimetableVersionEntry(ctx, fixture.adminPrincipalID, fixture.schoolID, 0, academicYearID, secondVersion.ID, sectionID, assignmentID, secondPeriod.ID, 1, nil); err != nil {
		t.Fatalf("create second revision entry: %v", err)
	}
	firstEffectiveDate, err := time.Parse("2006-01-02", effectiveFrom)
	if err != nil { t.Fatalf("parse first publication effective date: %v", err) }
	secondEffectiveFrom := firstEffectiveDate.AddDate(0, 0, 7).Format("2006-01-02")

	versionBarrier, err := fixture.pool.Begin(ctx)
	if err != nil { t.Fatalf("begin publisher-first version row barrier: %v", err) }
	if err := versionBarrier.QueryRow(ctx, "SELECT id FROM public.timetable_versions WHERE id=$1 FOR UPDATE", secondVersion.ID).Scan(new(int64)); err != nil {
		t.Fatalf("hold second draft row for publisher-first race: %v", err)
	}
	publisherResult := make(chan error, 1)
	go func() {
		_, publishErr := repo.PublishTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, secondVersion.ID, PublishTimetableVersionInput{
			EffectiveFrom: secondEffectiveFrom, Reason: "Publisher-first schedule writer race",
		})
		publisherResult <- publishErr
	}()
	waitForPublicationLockWait(t, ctx, fixture.pool, "%publish_timetable_version%", 1)

	secondWriterResult := make(chan error, 1)
	go func() {
		_, writeErr := repo.SaveTimetablePeriod(ctx, fixture.adminPrincipalID, fixture.schoolID, legacyPeriod.ID, academicYearID, 1, "Publication Race Period Second Update", "11:10", "11:50", false)
		secondWriterResult <- writeErr
	}()
	waitForPublicationLockWait(t, ctx, fixture.pool, "%lock_school_timezone_row%", 1)
	if err := versionBarrier.Commit(ctx); err != nil { t.Fatalf("release publisher-first version row barrier: %v", err) }
	if err := <-publisherResult; err != nil { t.Fatalf("publisher failed in publisher-first race: %v", err) }
	if err := <-secondWriterResult; err != nil { t.Fatalf("schedule writer failed after publisher-first commit: %v", err) }
}
