package repository

import (
	"context"
	"fmt"
	"testing"
	"time"

)

func TestV141ScheduledPublicationWorkerLeaseLifecyclePostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	ctx, cancel := context.WithTimeout(context.WithoutCancel(fixture.ctx), 45*time.Second)
	defer cancel()

	var timezone, today string
	if err := fixture.pool.QueryRow(ctx, `
		SELECT timezone,(statement_timestamp() AT TIME ZONE timezone)::date::text
		FROM public.schools WHERE id=$1
	`, fixture.schoolID).Scan(&timezone, &today); err != nil {
		t.Fatalf("load school timezone and local date: %v", err)
	}

	var versionID int64
	versionNonce := time.Now().UnixNano()
	versionName := fmt.Sprintf("V141 worker lease %d", versionNonce)
	revisionNumber := int(versionNonce%2_000_000_000) + 1
	if err := fixture.pool.QueryRow(ctx, `
		INSERT INTO public.timetable_versions
			(school_id,academic_year_id,scope_type,day_scope_type,weekday_mask,
			 priority,name,revision_number,status,created_by_principal_id)
		VALUES($1,$2,'school_default','all_week',127,0,$3,$4,'draft',$5)
		RETURNING id
	`, fixture.schoolID, fixture.academicYearID, versionName, revisionNumber, fixture.adminPrincipalID).Scan(&versionID); err != nil {
		t.Fatalf("create disposable draft timetable version: %v", err)
	}
	defer func() {
		_, _ = fixture.pool.Exec(context.Background(), `
			DELETE FROM public.timetable_publication_schedules WHERE timetable_version_id=$1
		`, versionID)
		_, _ = fixture.pool.Exec(context.Background(), `
			DELETE FROM public.timetable_versions WHERE id=$1 AND school_id=$2
		`, versionID, fixture.schoolID)
	}()

	var scheduleID int64
	if err := fixture.pool.QueryRow(ctx, `
		INSERT INTO public.timetable_publication_schedules
			(school_id,academic_year_id,timetable_version_id,actor_principal_id,
			 effective_from,school_timezone,reason,status)
		VALUES($1,$2,$3,$4,$5::date,$6,'V141 lease lifecycle integration','scheduled')
		RETURNING id
	`, fixture.schoolID, fixture.academicYearID, versionID, fixture.adminPrincipalID, today, timezone).Scan(&scheduleID); err != nil {
		t.Fatalf("create due publication schedule: %v", err)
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
		t.Fatalf("claim due publication schedule: %v", err)
	}
	if token == "" {
		t.Fatal("claim returned an empty lease token")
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
