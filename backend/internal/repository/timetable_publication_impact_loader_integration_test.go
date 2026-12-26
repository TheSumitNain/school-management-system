package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestTimetablePublicationImpactAndAtomicPublishPostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	// The publication definer reads academic_years without requesting a row lock.
	// school_owner owns this table and therefore retains PostgreSQL's implicit UPDATE
	// privilege; school_runtime must have no direct access. A successful publish below
	// proves the publication path does not depend on an UPDATE privilege for row locking.
	var ownerSelect, ownerUpdate, runtimeSelect, runtimeUpdate bool
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT has_table_privilege('school_owner','public.academic_years','SELECT'),
		       has_table_privilege('school_owner','public.academic_years','UPDATE'),
		       has_table_privilege('school_runtime','public.academic_years','SELECT'),
		       has_table_privilege('school_runtime','public.academic_years','UPDATE')
	`).Scan(&ownerSelect, &ownerUpdate, &runtimeSelect, &runtimeUpdate); err != nil {
		t.Fatalf("inspect least-privilege academic-year access: %v", err)
	}
	if !ownerSelect || !ownerUpdate || runtimeSelect || runtimeUpdate {
		var relationACL, runtimeMemberships string
		_ = fixture.pool.QueryRow(fixture.ctx, `
			SELECT COALESCE(c.relacl::text, '<default ACL>')
			  FROM pg_catalog.pg_class c
			  JOIN pg_catalog.pg_namespace n ON n.oid=c.relnamespace
			 WHERE n.nspname='public' AND c.relname='academic_years'
		`).Scan(&relationACL)
		_ = fixture.pool.QueryRow(fixture.ctx, `
			SELECT COALESCE(string_agg(granted.rolname, ', ' ORDER BY granted.rolname), '<none>')
			  FROM pg_catalog.pg_auth_members m
			  JOIN pg_catalog.pg_roles member ON member.oid=m.member
			  JOIN pg_catalog.pg_roles granted ON granted.oid=m.roleid
			 WHERE member.rolname='school_runtime'
		`).Scan(&runtimeMemberships)
		t.Fatalf("academic_years privileges owner(select=%t update=%t) runtime(select=%t update=%t); ACL=%s runtime_memberships=%s; want owner access as table owner and no runtime access",
			ownerSelect, ownerUpdate, runtimeSelect, runtimeUpdate, relationACL, runtimeMemberships)
	}
	var publisherExecute, publisherSelect, publisherUpdate bool
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT has_function_privilege('school_timetable_publisher',
		         'public.get_timetable_academic_year_bounds(bigint,bigint)','EXECUTE'),
		       has_table_privilege('school_timetable_publisher','public.academic_years','SELECT'),
		       has_table_privilege('school_timetable_publisher','public.academic_years','UPDATE')
	`).Scan(&publisherExecute, &publisherSelect, &publisherUpdate); err != nil {
		t.Fatalf("inspect publisher academic-year helper boundary: %v", err)
	}
	if !publisherExecute || publisherSelect || publisherUpdate {
		t.Fatalf("publisher academic-year access execute=%t select=%t update=%t; want helper EXECUTE only and no direct table access",
			publisherExecute, publisherSelect, publisherUpdate)
	}
	var publishDefinition string
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT pg_catalog.pg_get_functiondef(
			'public.publish_timetable_version_unverified(bigint,bigint,bigint,bigint,date,text,bigint)'::regprocedure
		)
	`).Scan(&publishDefinition); err != nil {
		t.Fatalf("inspect internal publication function definition: %v", err)
	}
	yearReadStart := strings.Index(publishDefinition, "FROM public.academic_years ay")
	if yearReadStart < 0 {
		t.Fatal("publication function no longer contains the expected academic-year metadata read")
	}
	yearReadEnd := strings.Index(publishDefinition[yearReadStart:], "IF NOT FOUND")
	if yearReadEnd < 0 || strings.Contains(publishDefinition[yearReadStart:yearReadStart+yearReadEnd], "FOR SHARE") {
		t.Fatal("publication academic-year metadata read must not request FOR SHARE")
	}
	if !strings.Contains(publishDefinition, "school schedule write mutex must be acquired before publishing a timetable version") {
		t.Fatal("publication function must retain its school schedule-write mutex guard")
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(fixture.ctx), 2*time.Minute)
	defer cancel()
	_, schoolToday, err := attendanceCalendarSnapshot(ctx, time.Now().UTC())
	if err != nil {
		t.Fatalf("resolve school-local today: %v", err)
	}
	today, err := time.Parse("2006-01-02", schoolToday)
	if err != nil {
		t.Fatalf("parse school-local today: %v", err)
	}
	// The recurring Weekly Timetable view always resolves the publication
	// effective on school-local today; it does not preview a future week.
	effectiveDate := today
	effectiveFrom := effectiveDate.Format("2006-01-02")
	firstEndDate := effectiveDate.AddDate(0, 0, 6).Format("2006-01-02")
	secondEffectiveFrom := effectiveDate.AddDate(0, 0, 7).Format("2006-01-02")
	secondEndDate := effectiveDate.AddDate(0, 0, 13).Format("2006-01-02")
	nextDate := effectiveDate.AddDate(0, 0, 14).Format("2006-01-02")
	yearEndInclusive := today.AddDate(0, 0, 335).Format("2006-01-02")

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
	defer func() { _ = tx.Rollback(context.Background()) }()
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

	repo := newTimetablePublicationIntegrationRepository(t, fixture.ctx, fixture.pool)
	version, err := repo.CreateTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID: academicYearID, ScopeType: "school_default",
		DayScopeType: "all_week", WeekdayMask: 127, Priority: 0, Name: "Impact Monday",
		StartDate: &effectiveFrom, EndDate: &firstEndDate,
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
	for day:=2;day<=7;day++ {
		if _,err:=repo.SetTimetableVersionWeekday(ctx,fixture.adminPrincipalID,fixture.schoolID,academicYearID,version.ID,day,"non_working",nil);err!=nil {
			t.Fatalf("set impact weekday %d non-working: %v",day,err)
		}
	}
	period, err := repo.SaveTimetableTimingSetPeriod(ctx, fixture.adminPrincipalID, fixture.schoolID, 0, academicYearID, version.ID, set.ID, 1, "Impact Period", "09:00", "09:40", false)
	if err != nil {
		t.Fatalf("create impact period: %v", err)
	}
	if _, err := repo.SaveTimetableVersionEntry(ctx, fixture.adminPrincipalID, fixture.schoolID, 0, academicYearID, version.ID, sectionID, assignmentID, period.ID, 1, nil); err != nil {
		t.Fatalf("create impact timetable entry for section A: %v", err)
	}
	sectionBPeriod, err := repo.SaveTimetableTimingSetPeriod(ctx, fixture.adminPrincipalID, fixture.schoolID, 0, academicYearID, version.ID, set.ID, 2, "Impact Section B Period", "10:00", "10:40", false)
	if err != nil {
		t.Fatalf("create impact period for section B: %v", err)
	}
	if _, err := repo.SaveTimetableVersionEntry(ctx, fixture.adminPrincipalID, fixture.schoolID, 0, academicYearID, version.ID, overrideSectionID, overrideAssignmentID, sectionBPeriod.ID, 1, nil); err != nil {
		t.Fatalf("create impact timetable entry for section B: %v", err)
	}


	// An actor without timetable.manage must not learn whether a version ID
	// exists by comparing the preview endpoint's resource lookup errors.
	for _, requestedVersionID := range []int64{version.ID, version.ID + 1_000_000_000} {
		if _, err := repo.LoadTimetablePublicationImpactForVersion(ctx, teacherID, fixture.schoolID, requestedVersionID, TimetablePublicationImpactInput{
			EffectiveFrom: effectiveFrom, Reason: "Unauthorized preview probe",
		}); !errors.Is(err, ErrTimetableAccessDenied) {
			t.Fatalf("unauthorized publication preview for version %d error=%v; want ErrTimetableAccessDenied", requestedVersionID, err)
		}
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
	if !snapshot.CanPublish || len(snapshot.AffectedSections) != 2 ||
		len(snapshot.AffectedTeachers) != 1 || snapshot.AffectedTeachers[0] != teacherID ||
		snapshot.EffectiveFrom != effectiveFrom || snapshot.EffectiveUntilExclusive == "" ||
		snapshot.Version.ID != version.ID {
		t.Fatalf("unexpected preview summary: can_publish=%v sections=%v teachers=%v effective=%s..%s version=%d",
			snapshot.CanPublish, snapshot.AffectedSections, snapshot.AffectedTeachers,
			snapshot.EffectiveFrom, snapshot.EffectiveUntilExclusive, snapshot.Version.ID)
	}
	seenSections := map[int64]bool{}
	for _, selection := range snapshot.Selections {
		if selection.VersionID != version.ID || selection.ScopeType != "school_default" {
			t.Fatalf("school-wide timetable was not selected for every section: %+v", selection)
		}
		seenSections[selection.SectionID] = true
	}
	if !seenSections[sectionID] || !seenSections[overrideSectionID] {
		t.Fatalf("school-wide publication did not cover both sections: %+v", seenSections)
	}
	if snapshot.Plan.Publication.TimetableVersionID != version.ID || snapshot.Plan.Publication.EffectiveFrom != effectiveFrom {
		t.Fatalf("unexpected hypothetical publication plan: %+v", snapshot.Plan.Publication)
	}
	var publicationCount int
	if err := fixture.pool.QueryRow(ctx, "SELECT count(*) FROM public.timetable_publications WHERE school_id=$1 AND academic_year_id=$2", fixture.schoolID, academicYearID).Scan(&publicationCount); err != nil {
		t.Fatalf("verify read-only impact left publication ledger unchanged: %v", err)
	}
	if publicationCount != 0 {
		t.Fatalf("impact loader changed publication ledger count to %d; want no existing publication rows", publicationCount)
	}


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
	if rollbackLedgerCount != 0 {
		t.Fatalf("failed publication changed ledger count to %d; want no publication rows after rollback", rollbackLedgerCount)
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
	defer func() { _ = writerBarrier.Rollback(context.Background()) }()
	if err := writerBarrier.QueryRow(ctx, "SELECT id FROM public.timetable_periods WHERE id=$1 FOR UPDATE", legacyPeriod.ID).Scan(new(int64)); err != nil {
		t.Fatalf("hold legacy period row for writer-first race: %v", err)
	}
	writerResult := make(chan error, 1)
	go func() {
		_, writeErr := repo.SaveTimetablePeriod(ctx, fixture.adminPrincipalID, fixture.schoolID, legacyPeriod.ID, academicYearID, 1, "Publication Race Period Updated", "11:05", "11:45", false)
		writerResult <- writeErr
	}()
	select {
	case writeErr := <-writerResult:
		t.Fatalf("schedule writer completed before the held period row was released: %v", writeErr)
	case <-time.After(100 * time.Millisecond):
	}
	writerWaitQueries := waitForPublicationLockWait(t, ctx, writerBarrier, "", 1)
	if !strings.Contains(strings.ToLower(strings.Join(writerWaitQueries, "\n")), "timetable_periods") {
		t.Fatalf("schedule writer is waiting on an unexpected lock before the period row: %q", writerWaitQueries)
	}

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
	select {
	case result := <-results:
		t.Fatalf("publisher completed before the writer released the held period row: %v", result.err)
	case <-time.After(100 * time.Millisecond):
	}
	publisherWaitQueries := waitForSchoolScheduleMutexWaiters(t, ctx, writerBarrier, fixture.schoolID, 2)
	if len(publisherWaitQueries) < 2 {
		t.Fatalf("both publishers should be waiting on the school schedule mutex before the writer releases: %q", publisherWaitQueries)
	}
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
		if errors.Is(result.err, ErrTimetablePublicationConflict) || strings.Contains(strings.ToLower(result.err.Error()), "already published") {
			conflicts++
			continue
		}
		t.Fatalf("concurrent timetable publication returned unexpected error: %v", result.err)
	}
	if successes != 1 || conflicts != 1 || published == nil {
		t.Fatalf("writer-first publication outcomes: successes=%d conflicts=%d publication=%+v; want one winner and one stable conflict", successes, conflicts, published)
	}

	if published.TimetableVersionID != version.ID || published.EffectiveFrom != effectiveFrom ||
		published.EffectiveUntilExclusive == "" || published.PublishedAt == nil {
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

	// The operational weekly view must resolve each weekday independently:
	// Monday uses the published school default/section override, Tuesday falls
	// back to the legacy baseline, and an unpublished Wednesday draft stays hidden.
	var legacyPeriodID int64
	var legacyStartsAt, legacyEndsAt string
	if err := fixture.pool.QueryRow(ctx, `
		SELECT to_char(slot::time,'HH24:MI'),to_char((slot + INTERVAL '00:40')::time,'HH24:MI')
		FROM generate_series(TIMESTAMP '2000-01-01 07:00',TIMESTAMP '2000-01-01 18:00',INTERVAL '00:50') AS slot
		WHERE NOT EXISTS (
			SELECT 1 FROM public.timetable_periods existing
			WHERE existing.school_id=$1 AND existing.academic_year_id=$2
			  AND existing.timing_set_id IS NULL
			  AND existing.starts_at < (slot + INTERVAL '00:40')::time
			  AND existing.ends_at > slot::time
		)
		ORDER BY slot LIMIT 1
	`, fixture.schoolID, academicYearID).Scan(&legacyStartsAt,&legacyEndsAt); err != nil {
		t.Fatalf("find non-overlapping legacy fallback slot: %v", err)
	}
	if err := fixture.pool.QueryRow(ctx, `
		INSERT INTO public.timetable_periods
			(school_id,academic_year_id,period_number,name,starts_at,ends_at,is_break)
		VALUES($1,$2,2,'Legacy Tuesday Period',$3::time,$4::time,FALSE)
		RETURNING id
	`, fixture.schoolID, academicYearID, legacyStartsAt, legacyEndsAt).Scan(&legacyPeriodID); err != nil {
		t.Fatalf("create legacy fallback period: %v", err)
	}
	if _, err := fixture.pool.Exec(ctx, `
		INSERT INTO public.timetable_entries
			(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,
			 teacher_subject_assignment_id,period_id,day_of_week,created_by_principal_id,
			 updated_by_principal_id,timetable_version_id)
		VALUES($1,$2,$3,$4,$5,$6,$7,2,$8,$8,NULL)
	`, fixture.schoolID, academicYearID, sectionID, subjectID, teacherID,
		assignmentID, legacyPeriodID, fixture.adminPrincipalID); err != nil {
		t.Fatalf("create legacy Tuesday entry: %v", err)
	}

	draftWednesday, err := repo.CreateTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID: academicYearID, ScopeType: "school_default",
		DayScopeType: "all_week", WeekdayMask: 127, Priority: 5, Name: "Unpublished Wednesday draft",
		StartDate: &effectiveFrom, EndDate: &firstEndDate,
	})
	if err != nil { t.Fatalf("create unpublished Wednesday draft: %v", err) }
	draftWednesdaySet, err := repo.CreateTimetableTimingSet(ctx, fixture.adminPrincipalID, fixture.schoolID, academicYearID, draftWednesday.ID, "Draft Wednesday clock", 1)
	if err != nil { t.Fatalf("create unpublished Wednesday timing set: %v", err) }
	if _, err := repo.SetTimetableVersionWeekday(ctx, fixture.adminPrincipalID, fixture.schoolID, academicYearID, draftWednesday.ID, 3, "working", &draftWednesdaySet.ID); err != nil {
		t.Fatalf("set unpublished Wednesday working: %v", err)
	}
	draftWednesdayPeriod, err := repo.SaveTimetableTimingSetPeriod(ctx, fixture.adminPrincipalID, fixture.schoolID, 0, academicYearID, draftWednesday.ID, draftWednesdaySet.ID, 1, "Draft Wednesday Period", "12:00", "12:40", false)
	if err != nil { t.Fatalf("create unpublished Wednesday period: %v", err) }
	if _, err := repo.SaveTimetableVersionEntry(ctx, fixture.adminPrincipalID, fixture.schoolID, 0, academicYearID, draftWednesday.ID, sectionID, assignmentID, draftWednesdayPeriod.ID, 3, nil); err != nil {
		t.Fatalf("create unpublished Wednesday entry: %v", err)
	}

	operationalWeek, err := repo.ListOperationalTimetableWeek(ctx, fixture.adminPrincipalID, fixture.schoolID, academicYearID, 0, effectiveFrom)
	if err != nil { t.Fatalf("load date-effective operational week: %v", err) }
	if !operationalWeek.HasPublishedTimetable || len(operationalWeek.Entries) != 2 {
		t.Fatalf("operational week published=%v entries=%d, want only the two school-wide published entries",
			operationalWeek.HasPublishedTimetable, len(operationalWeek.Entries))
	}
	seenSectionA, seenSectionB := false, false
	seenDraft := false
	for _, entry := range operationalWeek.Entries {
		switch {
		case entry.SectionID == sectionID &&
			entry.TimetableVersionID != nil && *entry.TimetableVersionID == version.ID:
			seenSectionA = true
		case entry.SectionID == overrideSectionID &&
			entry.TimetableVersionID != nil && *entry.TimetableVersionID == version.ID:
			seenSectionB = true
		case entry.TimetableVersionID != nil && *entry.TimetableVersionID == draftWednesday.ID:
			seenDraft = true
		}
	}
	if !seenSectionA || !seenSectionB || seenDraft {
		t.Fatalf("operational week selection mismatch: sectionA=%v sectionB=%v draft=%v entries=%+v",
			seenSectionA, seenSectionB, seenDraft, operationalWeek.Entries)
	}
	daysUntilMonday := (8 - int(today.Weekday())) % 7
	if daysUntilMonday == 0 { daysUntilMonday = 7 }
	workloadWeekOf := today.AddDate(0, 0, daysUntilMonday).Format("2006-01-02")
	workloads, err := NewAcademicRepository(fixture.pool).ListOperationalTeacherWorkloadReport(
		ctx, fixture.adminPrincipalID, fixture.schoolID, academicYearID, workloadWeekOf,
	)
	if err != nil { t.Fatalf("load date-effective operational workload report: %v", err) }
	mondayWorkload, tuesdayWorkload := false, false
	for _, workload := range workloads {
		if workload.TeacherPrincipalID != teacherID { continue }
		switch workload.DayOfWeek {
		case 1:
			mondayWorkload = workload.ScheduledPeriods == 2 && workload.DistinctSections == 2 && workload.DistinctSubjects == 1
		case 2:
			tuesdayWorkload = true
		case 3:
			t.Fatalf("unpublished Wednesday draft leaked into workload report: %+v", workload)
		}
	}
	if !mondayWorkload || tuesdayWorkload {
		t.Fatalf("operational workload did not match the school-wide published timetable with no legacy fallback: %+v", workloads)
	}
	periodIDs := make(map[int64]bool, len(operationalWeek.Periods))
	for _, period := range operationalWeek.Periods { periodIDs[period.ID] = true }
	if !periodIDs[period.ID] || !periodIDs[sectionBPeriod.ID] || periodIDs[legacyPeriodID] || periodIDs[draftWednesdayPeriod.ID] {
		t.Fatalf("operational period catalogue mismatch: periods=%+v", operationalWeek.Periods)
	}
	for _, item := range operationalWeek.Periods {
		if item.DayOfWeek < 1 || item.DayOfWeek > 7 {
			t.Fatalf("operational period lost its selected weekday/date context: %+v", item)
		}
	}

	daysSinceTuesday := (int(effectiveDate.Weekday()) - int(time.Tuesday) + 7) % 7
	if daysSinceTuesday == 0 { daysSinceTuesday = 7 }
	previousTuesday := effectiveDate.AddDate(0, 0, -daysSinceTuesday)
	previousDateEntries, err := repo.ListPublishedTimetableEntriesForDate(
		ctx, fixture.adminPrincipalID, fixture.schoolID, academicYearID, sectionID,
		previousTuesday.Format("2006-01-02"),
	)
	if err != nil { t.Fatalf("load pre-publication legacy Tuesday: %v", err) }
	if len(previousDateEntries) != 1 || previousDateEntries[0].TimetableVersionID != nil ||
		previousDateEntries[0].PeriodID != legacyPeriodID {
		t.Fatalf("pre-publication Tuesday should remain legacy-only: %+v", previousDateEntries)
	}

	// Publisher-first order: hold the draft row so publication acquires the
	// timezone SHARE lock and schedule mutex before it blocks inside V129.
	// Then queue an exclusive timezone update ahead of a competing writer.
	// PostgreSQL's row-lock queue makes the writer's SHARE request wait behind
	// that exclusive request, proving it attempts the timezone lock before
	// it can reach the schedule advisory mutex.
	secondVersion, err := repo.CreateTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID: academicYearID, ScopeType: "school_default", DayScopeType: "all_week",
		WeekdayMask: 127, Priority: 0, Name: "Impact Monday Second Revision",
		StartDate: &secondEffectiveFrom, EndDate: &secondEndDate,
	})
	if err != nil { t.Fatalf("create second revision for publisher-first race: %v", err) }
	secondSet, err := repo.CreateTimetableTimingSet(ctx, fixture.adminPrincipalID, fixture.schoolID, academicYearID, secondVersion.ID, "Second revision clock", 1)
	if err != nil { t.Fatalf("create second revision timing set: %v", err) }
	if _, err := repo.SetTimetableVersionWeekday(ctx, fixture.adminPrincipalID, fixture.schoolID, academicYearID, secondVersion.ID, 1, "working", &secondSet.ID); err != nil {
		t.Fatalf("set second revision Monday working: %v", err)
	}
	for day:=2;day<=7;day++ {
		if _,err:=repo.SetTimetableVersionWeekday(ctx,fixture.adminPrincipalID,fixture.schoolID,academicYearID,secondVersion.ID,day,"non_working",nil);err!=nil {
			t.Fatalf("set second revision weekday %d non-working: %v",day,err)
		}
	}
	secondPeriod, err := repo.SaveTimetableTimingSetPeriod(ctx, fixture.adminPrincipalID, fixture.schoolID, 0, academicYearID, secondVersion.ID, secondSet.ID, 1, "Second revision P1", "09:00", "09:40", false)
	if err != nil { t.Fatalf("create second revision period: %v", err) }
	if _, err := repo.SaveTimetableVersionEntry(ctx, fixture.adminPrincipalID, fixture.schoolID, 0, academicYearID, secondVersion.ID, sectionID, assignmentID, secondPeriod.ID, 1, nil); err != nil {
		t.Fatalf("create second revision entry: %v", err)
	}
	replacementPreview, err := repo.LoadTimetablePublicationImpact(ctx, fixture.adminPrincipalID, fixture.schoolID, academicYearID, secondVersion.ID, TimetablePublicationImpactInput{
		EffectiveFrom: secondEffectiveFrom, Reason: "Confirm current timetable replacement",
	})
	if err != nil { t.Fatalf("preview current timetable replacement: %v", err) }
	if replacementPreview.CurrentPublication == nil ||
		replacementPreview.CurrentPublication.TimetableVersionID != version.ID ||
		replacementPreview.CurrentPublication.Name != version.Name {
		t.Fatalf("replacement preview current timetable=%+v; want version %d (%s)",
			replacementPreview.CurrentPublication, version.ID, version.Name)
	}
	versionBarrier, err := fixture.pool.Begin(ctx)
	if err != nil { t.Fatalf("begin publisher-first version row barrier: %v", err) }
	defer func() { _ = versionBarrier.Rollback(context.Background()) }()
	var versionBarrierPID int32
	if err := versionBarrier.QueryRow(ctx, "SELECT pg_backend_pid()").Scan(&versionBarrierPID); err != nil {
		t.Fatalf("read version barrier backend pid: %v", err)
	}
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
	// The publisher is blocked by the draft-row barrier only after it has
	// acquired the school schedule mutex and then the timezone SHARE lock.
	waitForPublicationLockWaitBlockedBy(t, ctx, versionBarrier, "", "transactionid", versionBarrierPID, publisherResult)

	timezoneBarrier, err := fixture.pool.Begin(ctx)
	if err != nil { t.Fatalf("begin publisher-first timezone row barrier: %v", err) }
	defer func() { _ = timezoneBarrier.Rollback(context.Background()) }()
	var timezoneBarrierPID int32
	if err := timezoneBarrier.QueryRow(ctx, "SELECT pg_backend_pid()").Scan(&timezoneBarrierPID); err != nil {
		t.Fatalf("read timezone barrier backend pid: %v", err)
	}
	timezoneBarrierResult := make(chan error, 1)
	go func() {
		timezoneBarrierResult <- timezoneBarrier.QueryRow(ctx, `
			SELECT id FROM public.schools /* timetable-publication-timezone-row-barrier */
			WHERE id=$1 FOR UPDATE
		`, fixture.schoolID).Scan(new(int64))
	}()
	waitForBackendLockWaitChainedThrough(t, ctx, versionBarrier, timezoneBarrierPID, versionBarrierPID, timezoneBarrierResult)

	secondWriterResult := make(chan error, 1)
	secondWriterStarted := make(chan struct{})
	writerPoolBaseline := fixture.pool.Stat()
	writerPoolAcquireBaseline := writerPoolBaseline.AcquireCount()
	writerPoolEmptyAcquireBaseline := writerPoolBaseline.EmptyAcquireCount()
	go func() {
		close(secondWriterStarted)
		_, writeErr := repo.SaveTimetablePeriod(ctx, fixture.adminPrincipalID, fixture.schoolID, legacyPeriod.ID, academicYearID, 1, "Publication Race Period Second Update", "11:10", "11:50", false)
		secondWriterResult <- writeErr
	}()
	// The schedule writer must remain blocked somewhere in the PostgreSQL lock
	// chain rooted at the publisher's draft-row barrier. PostgreSQL can report
	// the direct blocker as the publisher or a queued timezone-row waiter, so
	// assert the complete transitive chain rather than one direct blocker PID.
	waitForPublicationLockChainCount(t, ctx, fixture.pool, secondWriterStarted, writerPoolAcquireBaseline, writerPoolEmptyAcquireBaseline, versionBarrierPID, 3, secondWriterResult)
	if err := versionBarrier.Commit(ctx); err != nil { t.Fatalf("release publisher-first version row barrier: %v", err) }
	if err := <-publisherResult; err != nil { t.Fatalf("publisher failed in publisher-first race: %v", err) }
	if err := <-timezoneBarrierResult; err != nil { t.Fatalf("timezone barrier failed after publisher commit: %v", err) }
	if err := timezoneBarrier.Commit(ctx); err != nil { t.Fatalf("release publisher-first timezone row barrier: %v", err) }
	if err := <-secondWriterResult; err != nil { t.Fatalf("schedule writer failed after publisher-first commit: %v", err) }

	// Two different ready drafts in the same publication chain and with the
	// same effective date must not both append as successors of the same tip.
	// This is distinct from the duplicate-request test above: each contender
	// owns a different version row and can otherwise pass its own draft checks.
	makeReadyCandidate := func(name string) (*TimetableVersion, error) {
		candidate, createErr := repo.CreateTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
			AcademicYearID: academicYearID, ScopeType: "school_default",
			DayScopeType: "all_week", WeekdayMask: 127, Priority: 0, Name: name,
			StartDate: &nextDate, EndDate: &yearEndInclusive,
		})
		if createErr != nil { return nil, createErr }
		candidateSet, setErr := repo.CreateTimetableTimingSet(ctx, fixture.adminPrincipalID, fixture.schoolID,
			academicYearID, candidate.ID, name+" clock", 1)
		if setErr != nil { return nil, setErr }
		if _, setErr = repo.SetTimetableVersionWeekday(ctx, fixture.adminPrincipalID, fixture.schoolID,
			academicYearID, candidate.ID, 1, "working", &candidateSet.ID); setErr != nil { return nil, setErr }
		for weekday := 2; weekday <= 7; weekday++ {
			if _, setErr = repo.SetTimetableVersionWeekday(ctx, fixture.adminPrincipalID, fixture.schoolID,
				academicYearID, candidate.ID, weekday, "non_working", nil); setErr != nil { return nil, setErr }
		}
		candidatePeriod, periodErr := repo.SaveTimetableTimingSetPeriod(ctx, fixture.adminPrincipalID, fixture.schoolID,
			0, academicYearID, candidate.ID, candidateSet.ID, 1, name+" P1", "09:00", "09:40", false)
		if periodErr != nil { return nil, periodErr }
		if _, entryErr := repo.SaveTimetableVersionEntry(ctx, fixture.adminPrincipalID, fixture.schoolID, 0,
			academicYearID, candidate.ID, sectionID, assignmentID, candidatePeriod.ID, 1, nil); entryErr != nil {
			return nil, entryErr
		}
		return candidate, nil
	}
	contenders := make([]*TimetableVersion, 0, 2)
	for _, name := range []string{"Competing successor A", "Competing successor B"} {
		candidate, createErr := makeReadyCandidate(name)
		if createErr != nil { t.Fatalf("create competing publication candidate %q: %v", name, createErr) }
		contenders = append(contenders, candidate)
	}

	type competingResult struct {
		versionID int64
		publication *TimetablePublication
		err error
	}
	competeStart := make(chan struct{})
	competeResults := make(chan competingResult, len(contenders))
	for _, candidate := range contenders {
		candidate := candidate
		go func() {
			<-competeStart
			publication, publishErr := repo.PublishTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID,
				candidate.ID, PublishTimetableVersionInput{
					EffectiveFrom: nextDate, Reason: "Concurrent distinct-version successor proof",
				})
			competeResults <- competingResult{versionID: candidate.ID, publication: publication, err: publishErr}
		}()
	}
	close(competeStart)
	competingSuccesses, competingConflicts := 0, 0
	var winningVersionID, winningPublicationID int64
	for range contenders {
		result := <-competeResults
		if result.err == nil {
			competingSuccesses++
			if result.publication == nil { t.Fatal("successful competing publisher returned no publication") }
			winningVersionID, winningPublicationID = result.versionID, result.publication.ID
			continue
		}
		if errors.Is(result.err, ErrTimetablePublicationConflict) {
			competingConflicts++
			continue
		}
		t.Fatalf("distinct-version concurrent publication returned unexpected error: %v", result.err)
	}
	if competingSuccesses != 1 || competingConflicts != 1 || winningPublicationID <= 0 {
		t.Fatalf("distinct-version successor outcomes: successes=%d conflicts=%d winner_version=%d publication=%d; want one winner and one conflict",
			competingSuccesses, competingConflicts, winningVersionID, winningPublicationID)
	}

	var priorTipPublicationID int64
	if err := fixture.pool.QueryRow(ctx, `
		SELECT id FROM public.timetable_publications
		 WHERE school_id=$1 AND academic_year_id=$2 AND timetable_version_id=$3
	`, fixture.schoolID, academicYearID, secondVersion.ID).Scan(&priorTipPublicationID); err != nil {
		t.Fatalf("load prior publication chain tip: %v", err)
	}
	var successorCount int
	if err := fixture.pool.QueryRow(ctx, `
		SELECT count(*) FROM public.timetable_publications
		 WHERE school_id=$1 AND academic_year_id=$2 AND supersedes_publication_id=$3
	`, fixture.schoolID, academicYearID, priorTipPublicationID).Scan(&successorCount); err != nil {
		t.Fatalf("count competing successors from prior tip: %v", err)
	}
	if successorCount != 1 {
		t.Fatalf("publication chain tip has %d successors; want exactly one", successorCount)
	}
	for _, candidate := range contenders {
		var status string
		if err := fixture.pool.QueryRow(ctx, `
			SELECT status FROM public.timetable_versions WHERE id=$1 AND school_id=$2
		`, candidate.ID, fixture.schoolID).Scan(&status); err != nil {
			t.Fatalf("read competing candidate %d status: %v", candidate.ID, err)
		}
		if candidate.ID == winningVersionID {
			if status != "published" { t.Fatalf("winning candidate %d status=%q, want published", candidate.ID, status) }
		} else if status != "draft" {
			t.Fatalf("losing candidate %d status=%q, want draft", candidate.ID, status)
		}
	}
	var winnerLedgerCount int
	if err := fixture.pool.QueryRow(ctx, `
		SELECT count(*) FROM public.timetable_publications
		 WHERE id=$1 AND timetable_version_id=$2
	`, winningPublicationID, winningVersionID).Scan(&winnerLedgerCount); err != nil {
		t.Fatalf("verify winning publication ledger row: %v", err)
	}
	if winnerLedgerCount != 1 { t.Fatalf("winning publication ledger rows=%d, want exactly one", winnerLedgerCount) }

}

func timeMustAddDays(t *testing.T, date string, days int) string {
	t.Helper()
	parsed, err := time.Parse("2006-01-02", date)
	if err != nil { t.Fatalf("parse fixture date %q: %v", date, err) }
	return parsed.AddDate(0, 0, days).Format("2006-01-02")
}
