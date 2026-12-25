package repository

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// isolateDueTimetablePublicationWorkerQueue clears already-due scheduled jobs
// through the approved Auto-publish OFF lifecycle. Directly changing a pending
// schedule to cancelled is forbidden while its timetable still has Auto-publish
// enabled. The production claim function is global across schools, so acquire
// each affected school's schedule mutex before toggling the owning drafts OFF.
func isolateDueTimetablePublicationWorkerQueue(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin worker queue isolation: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `
		SELECT pg_catalog.pg_advisory_xact_lock(
			pg_catalog.hashtextextended('school-schedule-write:' || school.id::TEXT, 0)
		)
		FROM public.schools school
		WHERE EXISTS (
			SELECT 1
			FROM public.timetable_publication_schedules s
			WHERE s.school_id=school.id
			  AND s.status='scheduled'
			  AND s.next_attempt_at<=statement_timestamp()
			  AND (statement_timestamp() AT TIME ZONE school.timezone)::date>=s.effective_from
		)
		ORDER BY school.id
	`); err != nil {
		t.Fatalf("lock schools for worker queue isolation: %v", err)
	}
	_, err = tx.Exec(ctx, `
		UPDATE public.timetable_versions v
		   SET auto_publish=FALSE,updated_at=statement_timestamp()
		 WHERE v.auto_publish
		   AND EXISTS (
			 SELECT 1
			   FROM public.timetable_publication_schedules s
			   JOIN public.schools school ON school.id=s.school_id
			  WHERE s.timetable_version_id=v.id
			    AND s.school_id=v.school_id
			    AND s.academic_year_id=v.academic_year_id
			    AND s.status='scheduled'
			    AND s.next_attempt_at<=statement_timestamp()
			    AND (statement_timestamp() AT TIME ZONE school.timezone)::date>=s.effective_from
		   )
	`)
	if err != nil {
		t.Fatalf("turn off Auto-publish for due fixture schedules: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit worker queue isolation: %v", err)
	}
}

func TestV141ScheduledPublicationWorkerLeaseLifecyclePostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	isolateDueTimetablePublicationWorkerQueue(t, fixture.ctx, fixture.pool)
	ctx, cancel := context.WithTimeout(context.WithoutCancel(fixture.ctx), 45*time.Second)
	defer cancel()

	var timezone, today string
	if err := fixture.pool.QueryRow(ctx, `
		SELECT timezone,(statement_timestamp() AT TIME ZONE timezone)::date::text
		FROM public.schools WHERE id=$1
	`, fixture.schoolID).Scan(&timezone, &today); err != nil {
		t.Fatalf("load school timezone and local date: %v", err)
	}

	// Align the disposable academic year with the due school-local date.
	if _,err:=fixture.pool.Exec(ctx,`
		UPDATE public.academic_years
		   SET starts_on=$2::date,
		       ends_on=($2::date+INTERVAL '1 year'-INTERVAL '1 day')::date
		 WHERE id=$1
	`,fixture.academicYearID,today);err!=nil {
		t.Fatalf("align disposable academic year with due worker date: %v",err)
	}
	repo:=NewAcademicRepository(fixture.pool)
	startDate:=today
	endDate:=today
	version,err:=repo.CreateTimetableVersion(ctx,fixture.adminPrincipalID,fixture.schoolID,CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID:fixture.academicYearID,ScopeType:"school_default",DayScopeType:"all_week",
		WeekdayMask:127,Priority:0,Name:fmt.Sprintf("V141 worker lease %d",time.Now().UnixNano()),
		StartDate:&startDate,EndDate:&endDate,
	})
	if err!=nil { t.Fatalf("create disposable draft timetable version: %v",err) }
	versionID:=version.ID
	defer func() {
		_,_=fixture.pool.Exec(context.Background(),`
			DELETE FROM public.timetable_publication_schedules WHERE timetable_version_id=$1
		`,versionID)
		_,_=fixture.pool.Exec(context.Background(),`
			DELETE FROM public.timetable_versions WHERE id=$1 AND school_id=$2
		`,versionID,fixture.schoolID)
	}()
	tx,err:=fixture.pool.Begin(ctx)
	if err!=nil { t.Fatalf("begin Auto-publish fixture update: %v",err) }
	defer func(){ _=tx.Rollback(ctx) }()
	if err:=lockAcademicScheduleWrite(ctx,tx,fixture.schoolID);err!=nil {
		t.Fatalf("lock school schedule before enabling Auto-publish: %v",err)
	}
	if _,err:=tx.Exec(ctx,`
		UPDATE public.timetable_versions
		   SET auto_publish=TRUE,updated_by_principal_id=$2,updated_at=statement_timestamp()
		 WHERE id=$1 AND school_id=$3 AND status='draft'
	`,versionID,fixture.adminPrincipalID,fixture.schoolID);err!=nil {
		t.Fatalf("enable Auto-publish for worker lease fixture: %v",err)
	}
	if err:=tx.Commit(ctx);err!=nil { t.Fatalf("commit Auto-publish fixture update: %v",err) }
	var scheduleID int64
	if err:=fixture.pool.QueryRow(ctx,`
		SELECT id FROM public.timetable_publication_schedules
		 WHERE school_id=$1 AND timetable_version_id=$2 AND status='scheduled'
		 ORDER BY id DESC LIMIT 1
	`,fixture.schoolID,versionID).Scan(&scheduleID);err!=nil {
		t.Fatalf("load due Auto-publish schedule: %v",err)
	}
	claim := func() (string, error) {
		var token string
		err := fixture.pool.QueryRow(ctx, `
			SELECT lease_token::text
			FROM public.claim_due_timetable_publication_schedules(1)
			WHERE id=$1
		`, scheduleID).Scan(&token)
		return token, err
	}
	token, err := claim()
	if err != nil {
		var diagnostic string
		_ = fixture.pool.QueryRow(ctx, `
			SELECT format('status=%s effective_from=%s next_attempt_at=%s local_today=%s timezone=%s academic_year=%s..%s date_due=%s retry_due=%s version_match=%s prior_chain_blocker=%s migration_version=%s/%s claim_function=%s',
			 s.status,s.effective_from,s.next_attempt_at,
			 (statement_timestamp() AT TIME ZONE school.timezone)::date,school.timezone,
			 ay.starts_on,ay.ends_on,
			 (statement_timestamp() AT TIME ZONE school.timezone)::date>=s.effective_from,
			 s.next_attempt_at<=statement_timestamp(),
			 EXISTS(SELECT 1 FROM public.timetable_versions v WHERE v.id=s.timetable_version_id
			   AND v.school_id=s.school_id AND v.academic_year_id=s.academic_year_id),
			 EXISTS(SELECT 1 FROM public.timetable_publication_schedules p
			   JOIN public.timetable_versions pv ON pv.id=p.timetable_version_id
			   JOIN public.timetable_versions cv ON cv.id=s.timetable_version_id
			   WHERE p.school_id=s.school_id AND p.academic_year_id=s.academic_year_id
			     AND p.status IN ('scheduled','processing') AND p.id<>s.id
			     AND (p.effective_from,p.id)<(s.effective_from,s.id)
			     AND pv.scope_type=cv.scope_type AND pv.section_id IS NOT DISTINCT FROM cv.section_id
			     AND pv.day_scope_type=cv.day_scope_type AND pv.weekday_mask=cv.weekday_mask),
			 (SELECT version FROM public.schema_migrations LIMIT 1),
			 (SELECT dirty FROM public.schema_migrations LIMIT 1),
			 pg_catalog.pg_get_functiondef('public.claim_due_timetable_publication_schedules(integer)'::regprocedure))
			FROM public.timetable_publication_schedules s
			JOIN public.schools school ON school.id=s.school_id
			JOIN public.academic_years ay ON ay.id=s.academic_year_id
			WHERE s.id=$1
		`, scheduleID).Scan(&diagnostic)
		t.Fatalf("claim due publication schedule: %v (%s)", err, diagnostic)
	}
	if token == "" {
		t.Fatal("claim returned an empty lease token")
	}

	// V169's publisher-side fence must lock and validate the exact active lease
	// after the caller has acquired the school schedule mutex.
	leaseTx, err := fixture.pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin schedule lease fence transaction: %v", err)
	}
	if err := lockAcademicScheduleWrite(ctx, leaseTx, fixture.schoolID); err != nil {
		_ = leaseTx.Rollback(ctx)
		t.Fatalf("lock school schedule before lease fence: %v", err)
	}
	var leaseValid bool
	if err := leaseTx.QueryRow(ctx, `
		SELECT public.assert_timetable_publication_schedule_lease($1,$2::uuid,$3,$4)
	`, scheduleID, token, fixture.schoolID, versionID).Scan(&leaseValid); err != nil {
		_ = leaseTx.Rollback(ctx)
		t.Fatalf("assert active Auto-publish lease: %v", err)
	}
	if !leaseValid {
		_ = leaseTx.Rollback(ctx)
		t.Fatal("active claimed Auto-publish lease was rejected")
	}
	if err := leaseTx.QueryRow(ctx, `
		SELECT public.assert_timetable_publication_schedule_lease($1,$2::uuid,$3,$4)
	`, scheduleID, "00000000-0000-0000-0000-000000000001", fixture.schoolID, versionID).Scan(&leaseValid); err != nil {
		_ = leaseTx.Rollback(ctx)
		t.Fatalf("assert mismatched Auto-publish lease: %v", err)
	}
	if leaseValid {
		_ = leaseTx.Rollback(ctx)
		t.Fatal("mismatched Auto-publish lease token was accepted")
	}
	if err := leaseTx.Commit(ctx); err != nil {
		t.Fatalf("commit schedule lease fence transaction: %v", err)
	}

	var renewed bool
	if err := fixture.pool.QueryRow(ctx, `
		SELECT public.renew_timetable_publication_schedule_lease($1,$2::uuid)
	`, scheduleID, token).Scan(&renewed); err != nil {
		t.Fatalf("renew claimed schedule lease: %v", err)
	}
	if !renewed {
		t.Fatal("active lease was not renewed")
	}

	var retried bool
	if err := fixture.pool.QueryRow(ctx, `
		SELECT public.retry_timetable_publication_schedule($1,$2::uuid,'temporary integration failure')
	`, scheduleID, token).Scan(&retried); err != nil {
		t.Fatalf("record transient retry: %v", err)
	}
	if !retried {
		t.Fatal("retry did not accept the current lease")
	}

	if _, err := fixture.pool.Exec(ctx, `
		UPDATE public.timetable_publication_schedules
		   SET next_attempt_at=statement_timestamp()
		 WHERE id=$1 AND status='scheduled'
	`, scheduleID); err != nil {
		t.Fatalf("make retry immediately due for deterministic test: %v", err)
	}
	secondToken, err := claim()
	if err != nil {
		t.Fatalf("reclaim retried schedule: %v", err)
	}
	if secondToken == "" || secondToken == token {
		t.Fatalf("reclaim did not rotate the lease token: first=%q second=%q", token, secondToken)
	}

	var failed bool
	if err := fixture.pool.QueryRow(ctx, `
		SELECT public.fail_timetable_publication_schedule($1,$2::uuid,'terminal integration failure')
	`, scheduleID, secondToken).Scan(&failed); err != nil {
		t.Fatalf("record terminal schedule failure: %v", err)
	}
	if !failed {
		t.Fatal("terminal failure did not accept the current lease")
	}

	var status, lastError string
	var attempts int
	if err := fixture.pool.QueryRow(ctx, `
		SELECT status,last_error,attempts FROM public.timetable_publication_schedules WHERE id=$1
	`, scheduleID).Scan(&status, &lastError, &attempts); err != nil {
		t.Fatalf("read final schedule state: %v", err)
	}
	if status != "failed" || lastError != "terminal integration failure" || attempts != 2 {
		t.Fatalf("final schedule state status=%q error=%q attempts=%d", status, lastError, attempts)
	}

	// A stale lease must never be able to mutate the terminal schedule.
	if err := fixture.pool.QueryRow(ctx, `
		SELECT public.renew_timetable_publication_schedule_lease($1,$2::uuid)
	`, scheduleID, secondToken).Scan(&renewed); err != nil {
		t.Fatalf("check stale lease after terminal failure: %v", err)
	}
	if renewed {
		t.Fatal("terminal schedule accepted a stale lease renewal")
	}
}


// This simulates the crash window after the immutable publication ledger commit
// but before the worker can mark its schedule complete. The recovery path must
// link the already-committed publication and must not need publisher credentials.
func TestV140ScheduledPublicationWorkerRecoversCommittedPublicationPostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	isolateDueTimetablePublicationWorkerQueue(t, fixture.ctx, fixture.pool)
	ctx, cancel := context.WithTimeout(context.WithoutCancel(fixture.ctx), 45*time.Second)
	defer cancel()

	repo := NewAcademicRepository(fixture.pool)
	var timezone, effectiveFrom string
	if err := fixture.pool.QueryRow(ctx, `
		SELECT timezone,(statement_timestamp() AT TIME ZONE timezone)::date::text
		FROM public.schools WHERE id=$1
	`, fixture.schoolID).Scan(&timezone, &effectiveFrom); err != nil {
		t.Fatalf("load school-local publication date: %v", err)
	}

	// The shared fixture creates a next-calendar-year academic year. Move its
	// disposable boundary to include today's school-local date so the claim is
	// immediately due while remaining inside the academic year.
	if _, err := fixture.pool.Exec(ctx, `
		UPDATE public.academic_years
		   SET starts_on=$2::date,
		       ends_on=($2::date+INTERVAL '1 year'-INTERVAL '1 day')::date
		 WHERE id=$1
	`, fixture.academicYearID, effectiveFrom); err != nil {
		t.Fatalf("align disposable academic year with due recovery date: %v", err)
	}

	effectiveDate, err := time.Parse("2006-01-02", effectiveFrom)
	if err != nil {
		t.Fatalf("parse worker recovery effective date: %v", err)
	}
	startDate := effectiveFrom
	endDate := effectiveDate.AddDate(1, 0, -1).Format("2006-01-02")
	version, err := repo.CreateTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID: fixture.academicYearID,
		ScopeType:      "school_default",
		DayScopeType:   "all_week",
		WeekdayMask:    127,
		Priority:       0,
		Name:           fmt.Sprintf("V140 crash recovery %d", time.Now().UnixNano()),
		StartDate:      &startDate,
		EndDate:        &endDate,
	})
	if err != nil {
		t.Fatalf("create disposable timetable version: %v", err)
	}
	tx,err:=fixture.pool.Begin(ctx)
	if err!=nil { t.Fatalf("begin crash-recovery Auto-publish setup: %v",err) }
	defer func(){ _=tx.Rollback(ctx) }()
	if err:=lockAcademicScheduleWrite(ctx,tx,fixture.schoolID);err!=nil {
		t.Fatalf("lock school schedule before crash-recovery Auto-publish: %v",err)
	}
	if _,err:=tx.Exec(ctx,`
		UPDATE public.timetable_versions
		   SET auto_publish=TRUE,updated_by_principal_id=$2,updated_at=statement_timestamp()
		 WHERE id=$1 AND school_id=$3 AND status='draft'
	`,version.ID,fixture.adminPrincipalID,fixture.schoolID);err!=nil {
		t.Fatalf("enable Auto-publish for crash recovery fixture: %v",err)
	}
	if err:=tx.Commit(ctx);err!=nil { t.Fatalf("commit crash-recovery Auto-publish setup: %v",err) }

	// The ledger row represents a publication transaction that committed just
	// before a worker crash. The schedule is deliberately left in scheduled
	// state to reproduce the completion gap.
	var publicationID int64
	if err := fixture.pool.QueryRow(ctx, `
		INSERT INTO public.timetable_publications
			(school_id,academic_year_id,scope_type,section_id,day_scope_type,
			 weekday_mask,priority,timetable_version_id,effective_from,
			 supersedes_publication_id,published_by_principal_id,reason)
		VALUES($1,$2,'school_default',NULL,'all_week',127,0,$3,$4::date,
		       NULL,$5,'Committed before worker completion crash')
		RETURNING id
	`, fixture.schoolID, fixture.academicYearID, version.ID, effectiveFrom, fixture.adminPrincipalID).Scan(&publicationID); err != nil {
		t.Fatalf("insert committed publication ledger fixture: %v", err)
	}

	if _, err := fixture.pool.Exec(ctx, `
		INSERT INTO public.timetable_publication_school_lineage
			(publication_id,school_id,predecessor_publication_id,effective_from)
		VALUES($1,$2,NULL,$3::date)
	`, publicationID, fixture.schoolID, effectiveFrom); err != nil {
		t.Fatalf("insert committed publication global lineage fixture: %v", err)
	}
	if _, err := fixture.pool.Exec(ctx, `
		UPDATE public.timetable_versions
		   SET status='published',updated_by_principal_id=$2,updated_at=statement_timestamp()
		 WHERE id=$1 AND school_id=$3 AND status='draft'
	`, version.ID, fixture.adminPrincipalID, fixture.schoolID); err != nil {
		t.Fatalf("mark committed publication version as published: %v", err)
	}

	var scheduleID int64
	if err := fixture.pool.QueryRow(ctx, `
		SELECT id FROM public.timetable_publication_schedules
		 WHERE school_id=$1 AND academic_year_id=$2 AND timetable_version_id=$3
		   AND status='scheduled'
	`, fixture.schoolID, fixture.academicYearID, version.ID).Scan(&scheduleID); err != nil {
		t.Fatalf("load Auto-publish schedule awaiting crash recovery: %v", err)
	}


	claimed, err := scanTimetablePublicationSchedule(fixture.pool.QueryRow(ctx, `
		SELECT `+timetablePublicationScheduleColumns+`
		FROM public.claim_due_timetable_publication_schedules(1)
		WHERE id=$1
	`, scheduleID))
	if err != nil {
		var diagnostic string
		_ = fixture.pool.QueryRow(ctx, `
			SELECT format('status=%s effective_from=%s next_attempt_at=%s local_today=%s version=%s/%s/%s/%s academic_year=%s..%s date_due=%s retry_due=%s version_match=%s prior_chain_blocker=%s migration_version=%s/%s claim_function=%s',
			 s.status,s.effective_from,s.next_attempt_at,
			 (statement_timestamp() AT TIME ZONE school.timezone)::date,
			 v.scope_type,v.day_scope_type,v.weekday_mask,v.status,ay.starts_on,ay.ends_on,
			 (statement_timestamp() AT TIME ZONE school.timezone)::date>=s.effective_from,
			 s.next_attempt_at<=statement_timestamp(),
			 (v.school_id=s.school_id AND v.academic_year_id=s.academic_year_id),
			 EXISTS(SELECT 1 FROM public.timetable_publication_schedules p
			   JOIN public.timetable_versions pv ON pv.id=p.timetable_version_id
			   WHERE p.school_id=s.school_id AND p.academic_year_id=s.academic_year_id
			     AND p.status IN ('scheduled','processing') AND p.id<>s.id
			     AND (p.effective_from,p.id)<(s.effective_from,s.id)
			     AND pv.scope_type=v.scope_type AND pv.section_id IS NOT DISTINCT FROM v.section_id
			     AND pv.day_scope_type=v.day_scope_type AND pv.weekday_mask=v.weekday_mask),
			 (SELECT version FROM public.schema_migrations LIMIT 1),
			 (SELECT dirty FROM public.schema_migrations LIMIT 1),
			 pg_catalog.pg_get_functiondef('public.claim_due_timetable_publication_schedules(integer)'::regprocedure))
			FROM public.timetable_publication_schedules s
			JOIN public.schools school ON school.id=s.school_id
			JOIN public.timetable_versions v ON v.id=s.timetable_version_id
			JOIN public.academic_years ay ON ay.id=s.academic_year_id
			WHERE s.id=$1
		`, scheduleID).Scan(&diagnostic)
		t.Fatalf("claim schedule left after publication commit: %v (%s)", err, diagnostic)
	}
	if claimed.LeaseToken == "" || claimed.Status != "processing" {
		t.Fatalf("claimed recovery schedule has no active lease: %+v", claimed)
	}

	// This repository has no publisher DB or signing key. Recovery succeeds
	// only if the worker recognizes the existing ledger row and completes it.
	if err := repo.processClaimedTimetablePublicationSchedule(ctx, *claimed); err != nil {
		t.Fatalf("recover schedule after committed publication: %v", err)
	}

	var status string
	var linkedPublicationID *int64
	if err := fixture.pool.QueryRow(ctx, `
		SELECT status,publication_id
		FROM public.timetable_publication_schedules WHERE id=$1
	`, scheduleID).Scan(&status, &linkedPublicationID); err != nil {
		t.Fatalf("read recovered schedule state: %v", err)
	}
	if status != "published" || linkedPublicationID == nil || *linkedPublicationID != publicationID {
		t.Fatalf("recovered schedule status=%q publication_id=%v, want published and publication %d", status, linkedPublicationID, publicationID)
	}

	var publicationCount int
	if err := fixture.pool.QueryRow(ctx, `
		SELECT count(*) FROM public.timetable_publications WHERE timetable_version_id=$1
	`, version.ID).Scan(&publicationCount); err != nil {
		t.Fatalf("count publication rows after recovery: %v", err)
	}
	if publicationCount != 1 {
		t.Fatalf("recovery created duplicate publication rows: got %d, want 1", publicationCount)
	}
}


func TestV149ExplicitAutoPublishOffCancelsPendingSchedulePostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	ctx, cancel := context.WithTimeout(context.WithoutCancel(fixture.ctx), 30*time.Second)
	defer cancel()

	repo := NewAcademicRepository(fixture.pool)
	var timezone, today, yearStart, yearEnd string
	if err := fixture.pool.QueryRow(ctx, `
		SELECT s.timezone,(statement_timestamp() AT TIME ZONE s.timezone)::date::text,
		       to_char(ay.starts_on,'YYYY-MM-DD'),to_char(ay.ends_on,'YYYY-MM-DD')
		FROM public.schools s
		JOIN public.academic_years ay ON ay.id=$2 AND ay.school_id=s.id
		WHERE s.id=$1
	`, fixture.schoolID, fixture.academicYearID).Scan(&timezone,&today,&yearStart,&yearEnd); err != nil {
		t.Fatalf("load school timezone and academic-year bounds: %v",err)
	}
	effectiveDate, err := time.Parse("2006-01-02",today)
	if err != nil { t.Fatal(err) }
	yearStartDate, err := time.Parse("2006-01-02",yearStart)
	if err != nil { t.Fatal(err) }
	yearEndDate, err := time.Parse("2006-01-02",yearEnd)
	if err != nil { t.Fatal(err) }
	if effectiveDate.Before(yearStartDate) { effectiveDate=yearStartDate }
	if effectiveDate.After(yearEndDate) { t.Skip("fixture academic year has expired") }
	startDate := effectiveDate.Format("2006-01-02")
	endDate := startDate

	version, err := repo.CreateTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID: fixture.academicYearID,
		ScopeType: "school_default",
		DayScopeType: "all_week",
		WeekdayMask: 127,
		Priority: 0,
		Name: fmt.Sprintf("V149 cancellation %d",time.Now().UnixNano()),
		StartDate: &startDate,
		EndDate: &endDate,
	})
	if err != nil { t.Fatalf("create disposable timetable version: %v",err) }

	// Enable Auto-publish; the metadata trigger creates the pending schedule.
	tx,err:=fixture.pool.Begin(ctx)
	if err!=nil { t.Fatalf("begin Auto-publish cancellation setup: %v",err) }
	defer func(){ _=tx.Rollback(ctx) }()
	if err:=lockAcademicScheduleWrite(ctx,tx,fixture.schoolID);err!=nil {
		t.Fatalf("lock school schedule before enabling Auto-publish: %v",err)
	}
	if _,err:=tx.Exec(ctx,`
		UPDATE public.timetable_versions
		   SET auto_publish=TRUE,updated_by_principal_id=$2,updated_at=statement_timestamp()
		 WHERE id=$1 AND school_id=$3 AND status='draft'
	`,version.ID,fixture.adminPrincipalID,fixture.schoolID);err!=nil {
		t.Fatalf("enable Auto-publish: %v",err)
	}
	if err:=tx.Commit(ctx);err!=nil { t.Fatalf("commit Auto-publish cancellation setup: %v",err) }
	loadScheduledID:=func() int64 {
		t.Helper()
		var id int64
		if err:=fixture.pool.QueryRow(ctx,`
			SELECT id FROM public.timetable_publication_schedules
			 WHERE school_id=$1 AND timetable_version_id=$2 AND status='scheduled'
			 ORDER BY id DESC LIMIT 1
		`,fixture.schoolID,version.ID).Scan(&id);err!=nil { t.Fatalf("load pending Auto-publish schedule: %v",err) }
		return id
	}
	scheduledID:=loadScheduledID()

	// Generic cancellation cannot bypass the explicit Auto-publish OFF switch.
	if err:=repo.CancelTimetableVersionPublicationSchedule(ctx,fixture.adminPrincipalID,fixture.schoolID,scheduledID);!errors.Is(err,ErrTimetablePublicationScheduleNotCancellable) {
		t.Fatalf("generic cancellation while Auto-publish is ON returned %v; want ErrTimetablePublicationScheduleNotCancellable",err)
	}
	var status string
	if err:=fixture.pool.QueryRow(ctx,"SELECT status FROM public.timetable_publication_schedules WHERE id=$1",scheduledID).Scan(&status);err!=nil {
		t.Fatalf("read still-pending schedule: %v",err)
	}
	if status!="scheduled" { t.Fatalf("generic cancellation changed schedule status to %q; want scheduled",status) }

	// Only changing the timetable's Auto-publish flag OFF cancels the pending row.
	version,err=repo.UpdateTimetableVersion(ctx,fixture.adminPrincipalID,fixture.schoolID,version.ID,CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID:fixture.academicYearID,ScopeType:"school_default",DayScopeType:"all_week",
		WeekdayMask:127,Priority:version.Priority,Name:version.Name,
		StartDate:&startDate,EndDate:&endDate,AutoPublish:false,
	})
	if err!=nil { t.Fatalf("turn Auto-publish OFF: %v",err) }
	if err:=fixture.pool.QueryRow(ctx,"SELECT status FROM public.timetable_publication_schedules WHERE id=$1",scheduledID).Scan(&status);err!=nil {
		t.Fatalf("read explicitly cancelled schedule: %v",err)
	}
	if status!="cancelled" { t.Fatalf("explicit Auto-publish OFF left schedule status=%q; want cancelled",status) }
	var auditCount int
	if err:=fixture.pool.QueryRow(ctx,`
		SELECT count(*)::integer FROM public.audit_events
		WHERE actor_principal_id=$1 AND school_id=$2
		  AND action='school.timetable.publication.schedule_cancelled'
		  AND resource_type='timetable_publication_schedule' AND resource_id=$3
		  AND outcome='success'
	`,fixture.adminPrincipalID,fixture.schoolID,fmt.Sprint(scheduledID)).Scan(&auditCount);err!=nil {
		t.Fatalf("verify cancellation audit event: %v",err)
	}
	if auditCount!=1 { t.Fatalf("cancellation audit event count=%d, want 1",auditCount) }

	// Re-enable Auto-publish, move the new pending row to processing, and prove
	// that a processing job cannot be cancelled by the generic endpoint.
	reenableTx,err:=fixture.pool.Begin(ctx)
	if err!=nil { t.Fatalf("begin Auto-publish processing-guard setup: %v",err) }
	defer func(){ _=reenableTx.Rollback(ctx) }()
	if err:=lockAcademicScheduleWrite(ctx,reenableTx,fixture.schoolID);err!=nil {
		t.Fatalf("lock school schedule before re-enabling Auto-publish: %v",err)
	}
	if _,err:=reenableTx.Exec(ctx,`
		UPDATE public.timetable_versions
		   SET auto_publish=TRUE,updated_by_principal_id=$2,updated_at=statement_timestamp()
		 WHERE id=$1 AND school_id=$3 AND status='draft'
	`,version.ID,fixture.adminPrincipalID,fixture.schoolID);err!=nil {
		t.Fatalf("re-enable Auto-publish for processing guard: %v",err)
	}
	if err:=reenableTx.Commit(ctx);err!=nil { t.Fatalf("commit Auto-publish processing-guard setup: %v",err) }
	processingID:=loadScheduledID()
	if _,err:=fixture.pool.Exec(ctx,`
		UPDATE public.timetable_publication_schedules
		   SET status='processing',attempts=1,lease_token=gen_random_uuid(),
		       lease_expires_at=statement_timestamp()+interval '2 minutes'
		 WHERE id=$1
	`,processingID);err!=nil { t.Fatalf("mark schedule processing: %v",err) }
	if err:=repo.CancelTimetableVersionPublicationSchedule(ctx,fixture.adminPrincipalID,fixture.schoolID,processingID);!errors.Is(err,ErrTimetablePublicationScheduleNotCancellable) {
		t.Fatalf("processing schedule cancellation error=%v; want ErrTimetablePublicationScheduleNotCancellable",err)
	}
}
