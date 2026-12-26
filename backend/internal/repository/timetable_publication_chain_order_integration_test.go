package repository

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestV151ClaimDoesNotOvertakeEarlierActiveSchoolWideSchedulePostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	ctx, cancel := context.WithTimeout(context.WithoutCancel(fixture.ctx), 45*time.Second)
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
	start, err := time.Parse("2006-01-02", today)
	if err != nil { t.Fatal(err) }
	ayStart, err := time.Parse("2006-01-02", yearStart)
	if err != nil { t.Fatal(err) }
	ayEnd, err := time.Parse("2006-01-02", yearEnd)
	if err != nil { t.Fatal(err) }
	if start.Before(ayStart) { start = ayStart }
	later := start.AddDate(0,0,1)
	if later.After(ayEnd) { t.Skip("academic year has no room for two sequential Auto-publish dates") }
	firstDate := start.Format("2006-01-02")
	laterDate := later.Format("2006-01-02")

	createVersion := func(name, startDate string) int64 {
		t.Helper()
		endDate := startDate
		v, err := repo.CreateTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
			AcademicYearID: fixture.academicYearID,
			ScopeType: "school_default", DayScopeType: "all_week", WeekdayMask: 127,
			Priority: 0, Name: fmt.Sprintf("%s %d",name,time.Now().UnixNano()),
			StartDate: &startDate, EndDate: &endDate,
		})
		if err != nil { t.Fatalf("create draft %s: %v",name,err) }
		// The test exercises the worker's claim ordering, so it enables the
		// durable Auto-publish trigger directly instead of building lesson data.
		tx,err:=fixture.pool.Begin(ctx)
		if err!=nil { t.Fatalf("begin Auto-publish setup for %s: %v",name,err) }
		defer func(){ _=tx.Rollback(ctx) }()
		if err:=lockAcademicScheduleWrite(ctx,tx,fixture.schoolID);err!=nil {
			t.Fatalf("lock school schedule before enabling Auto-publish for %s: %v",name,err)
		}
		if _,err:=tx.Exec(ctx,`
			UPDATE public.timetable_versions
			   SET auto_publish=TRUE,updated_by_principal_id=$2,updated_at=statement_timestamp()
			 WHERE id=$1 AND school_id=$3 AND status='draft'
		`,v.ID,fixture.adminPrincipalID,fixture.schoolID);err!=nil {
			t.Fatalf("enable Auto-publish for %s: %v",name,err)
		}
		if err:=tx.Commit(ctx);err!=nil { t.Fatalf("commit Auto-publish setup for %s: %v",name,err) }
		return v.ID
	}

	earlierVersion := createVersion("V151 earlier school schedule",firstDate)
	laterVersion := createVersion("V151 later school schedule",laterDate)

	var earlierID,laterID int64
	if err := fixture.pool.QueryRow(ctx,`
		SELECT id FROM public.timetable_publication_schedules
		 WHERE school_id=$1 AND timetable_version_id=$2 AND status='scheduled'
	`,fixture.schoolID,earlierVersion).Scan(&earlierID); err != nil {
		t.Fatalf("load earlier Auto-publish schedule: %v",err)
	}
	if err := fixture.pool.QueryRow(ctx,`
		SELECT id FROM public.timetable_publication_schedules
		 WHERE school_id=$1 AND timetable_version_id=$2 AND status='scheduled'
	`,fixture.schoolID,laterVersion).Scan(&laterID); err != nil {
		t.Fatalf("load later Auto-publish schedule: %v",err)
	}

	// Keep the earlier schedule actively leased. Even if the later schedule
	// becomes due, the school-wide worker must not overtake this predecessor.
	if _,err:=fixture.pool.Exec(ctx,`
		UPDATE public.timetable_publication_schedules
		   SET status='processing',attempts=1,lease_token=gen_random_uuid(),
		       lease_expires_at=statement_timestamp()+interval '2 minutes'
		 WHERE id=$1
	`,earlierID);err!=nil { t.Fatalf("mark earlier schedule processing: %v",err) }

	rows,err:=fixture.pool.Query(ctx,`SELECT id FROM public.claim_due_timetable_publication_schedules(10)`)
	if err!=nil { t.Fatalf("claim with earlier active lease: %v",err) }
	if rows.Next() { var got int64; _=rows.Scan(&got); rows.Close(); t.Fatalf("later schedule %d overtook earlier active schedule %d",got,earlierID) }
	if err:=rows.Err();err!=nil { rows.Close();t.Fatalf("read blocked claim result: %v",err) }
	rows.Close()

	if _,err:=fixture.pool.Exec(ctx,`
		UPDATE public.timetable_publication_schedules
		   SET lease_expires_at=statement_timestamp()-interval '1 second'
		 WHERE id=$1
	`,earlierID);err!=nil { t.Fatalf("expire earlier lease: %v",err) }

	rows,err=fixture.pool.Query(ctx,`SELECT id FROM public.claim_due_timetable_publication_schedules(10)`)
	if err!=nil { t.Fatalf("claim after earlier lease expiry: %v",err) }
	var claimed []int64
	for rows.Next(){var id int64;if err:=rows.Scan(&id);err!=nil{rows.Close();t.Fatalf("scan claim: %v",err)};claimed=append(claimed,id)}
	if err:=rows.Err();err!=nil{rows.Close();t.Fatalf("iterate claims: %v",err)}
	rows.Close()
	if len(claimed)!=1 || claimed[0]!=earlierID {
		t.Fatalf("claimed ids=%v, want only earlier schedule %d (later %d must wait)",claimed,earlierID,laterID)
	}
}
