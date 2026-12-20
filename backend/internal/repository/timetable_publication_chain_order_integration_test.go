package repository

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestV144ClaimDoesNotOvertakeEarlierActivePublicationInSameChainPostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	ctx, cancel := context.WithTimeout(context.WithoutCancel(fixture.ctx), 45*time.Second)
	defer cancel()
	repo := NewAcademicRepository(fixture.pool)

	createVersion := func(name string) int64 {
		t.Helper()
		v, err := repo.CreateTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
			AcademicYearID: fixture.academicYearID,
			ScopeType: "school_default", DayScopeType: "all_week", WeekdayMask: 127,
			Priority: 0, Name: fmt.Sprintf("%s %d", name, time.Now().UnixNano()),
		})
		if err != nil { t.Fatalf("create draft: %v", err) }
		return v.ID
	}
	earlierVersion := createVersion("V144 earlier chain")
	laterVersion := createVersion("V144 later chain")

	var timezone, today string
	if err := fixture.pool.QueryRow(ctx, `
		SELECT timezone,(statement_timestamp() AT TIME ZONE timezone)::date::text
		FROM public.schools WHERE id=$1
	`, fixture.schoolID).Scan(&timezone,&today); err != nil { t.Fatalf("school local date: %v",err) }

	var earlierID,laterID int64
	if err := fixture.pool.QueryRow(ctx, `
		INSERT INTO public.timetable_publication_schedules
		 (school_id,academic_year_id,timetable_version_id,actor_principal_id,effective_from,
		  school_timezone,reason,status,attempts,lease_token,lease_expires_at)
		VALUES($1,$2,$3,$4,$5::date-1,$6,'earlier chain schedule','processing',1,
		       gen_random_uuid(),statement_timestamp()+interval '2 minutes')
		RETURNING id
	`,fixture.schoolID,fixture.academicYearID,earlierVersion,fixture.adminPrincipalID,today,timezone).Scan(&earlierID); err != nil {
		t.Fatalf("insert earlier processing schedule: %v",err)
	}
	if err := fixture.pool.QueryRow(ctx, `
		INSERT INTO public.timetable_publication_schedules
		 (school_id,academic_year_id,timetable_version_id,actor_principal_id,effective_from,
		  school_timezone,reason,status)
		VALUES($1,$2,$3,$4,$5::date,$6,'later chain schedule','scheduled')
		RETURNING id
	`,fixture.schoolID,fixture.academicYearID,laterVersion,fixture.adminPrincipalID,today,timezone).Scan(&laterID); err != nil {
		t.Fatalf("insert later scheduled row: %v",err)
	}

	rows, err := fixture.pool.Query(ctx, `SELECT id FROM public.claim_due_timetable_publication_schedules(10)`)
	if err != nil { t.Fatalf("claim with earlier active lease: %v",err) }
	if rows.Next() { var got int64; _=rows.Scan(&got); rows.Close(); t.Fatalf("later schedule %d overtook earlier active schedule %d",got,earlierID) }
	if err := rows.Err(); err != nil { rows.Close(); t.Fatalf("read blocked claim result: %v",err) }
	rows.Close()

	if _,err:=fixture.pool.Exec(ctx,`
		UPDATE public.timetable_publication_schedules
		   SET lease_expires_at=statement_timestamp()-interval '1 second'
		 WHERE id=$1
	`,earlierID); err!=nil { t.Fatalf("expire earlier lease: %v",err) }

	rows,err=fixture.pool.Query(ctx,`SELECT id FROM public.claim_due_timetable_publication_schedules(10)`)
	if err!=nil { t.Fatalf("claim after earlier lease expiry: %v",err) }
	var claimed []int64
	for rows.Next(){var id int64;if err:=rows.Scan(&id);err!=nil{rows.Close();t.Fatalf("scan claim: %v",err)};claimed=append(claimed,id)}
	if err:=rows.Err();err!=nil{rows.Close();t.Fatalf("iterate claims: %v",err)}
	rows.Close()
	if len(claimed)!=1 || claimed[0]!=earlierID { t.Fatalf("claimed ids=%v, want only earlier schedule %d (later %d must wait)",claimed,earlierID,laterID) }
}
