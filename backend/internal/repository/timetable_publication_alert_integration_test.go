package repository

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestV156FailedAutoPublishCreatesDeduplicatedAdminAlertPostgresIntegration(t *testing.T) {
	fixture:=newStaffLeaveIntegrationFixture(t)
	ctx,cancel:=context.WithTimeout(context.WithoutCancel(fixture.ctx),30*time.Second)
	defer cancel()
	repo:=NewAcademicRepository(fixture.pool)

	var yearStart,yearEnd,timezone string
	if err:=fixture.pool.QueryRow(ctx,`
		SELECT to_char(ay.starts_on,'YYYY-MM-DD'),to_char(ay.ends_on,'YYYY-MM-DD'),s.timezone
		FROM public.academic_years ay JOIN public.schools s ON s.id=ay.school_id
		WHERE ay.id=$1 AND ay.school_id=$2
	`,fixture.academicYearID,fixture.schoolID).Scan(&yearStart,&yearEnd,&timezone);err!=nil {
		t.Fatalf("load alert fixture school settings: %v",err)
	}
	version,err:=repo.CreateTimetableVersion(ctx,fixture.adminPrincipalID,fixture.schoolID,CreateTimetableVersionInput{
		AcademicYearID:fixture.academicYearID,ScopeType:"school_default",DayScopeType:"all_week",
		WeekdayMask:127,Priority:0,Name:fmt.Sprintf("V156 failed alert %d",time.Now().UnixNano()),
		StartDate:&yearStart,EndDate:&yearEnd,
	})
	if err!=nil { t.Fatalf("create alert timetable version: %v",err) }

	var scheduleID int64
	if err:=fixture.pool.QueryRow(ctx,`
		INSERT INTO public.timetable_publication_schedules(
			school_id,academic_year_id,timetable_version_id,actor_principal_id,
			effective_from,school_timezone,reason,status,last_error
		) VALUES($1,$2,$3,$4,$5::date,$6,'Alert integration failure','failed',
		        'Readiness changed before scheduled publication.')
		RETURNING id
	`,fixture.schoolID,fixture.academicYearID,version.ID,fixture.adminPrincipalID,yearStart,timezone).Scan(&scheduleID);err!=nil {
		t.Fatalf("insert failed Auto-publish schedule: %v",err)
	}

	var firstRefresh int
	if err:=fixture.pool.QueryRow(ctx,`SELECT public.refresh_timetable_publication_alerts()`).Scan(&firstRefresh);err!=nil {
		t.Fatalf("refresh timetable publication alerts: %v",err)
	}
	var alertID int64
	var title,message string
	if err:=fixture.pool.QueryRow(ctx,`
		SELECT id,title,message FROM public.list_timetable_publication_alerts($1)
		WHERE schedule_id=$2 AND alert_type='auto_publish_failed'
	`,fixture.schoolID,scheduleID).Scan(&alertID,&title,&message);err!=nil {
		t.Fatalf("load failed Auto-publish admin alert: %v",err)
	}
	if title!="Timetable auto-publish failed" || !strings.Contains(message,"Readiness changed before scheduled publication.") {
		t.Fatalf("unexpected failed schedule alert title=%q message=%q",title,message)
	}

	var secondRefresh int
	if err:=fixture.pool.QueryRow(ctx,`SELECT public.refresh_timetable_publication_alerts()`).Scan(&secondRefresh);err!=nil {
		t.Fatalf("refresh alerts a second time: %v",err)
	}
	var duplicateCount int
	if err:=fixture.pool.QueryRow(ctx,`
		SELECT count(*)::integer FROM public.timetable_publication_alerts
		WHERE school_id=$1 AND dedupe_key=$2
	`,fixture.schoolID,fmt.Sprintf("auto-publish-failed:%d",scheduleID)).Scan(&duplicateCount);err!=nil {
		t.Fatalf("count deduplicated failure alerts: %v",err)
	}
	if duplicateCount!=1 { t.Fatalf("failure alert count=%d, want one",duplicateCount) }

	var acknowledged bool
	if err:=fixture.pool.QueryRow(ctx,`
		SELECT public.acknowledge_timetable_publication_alert($1,$2,$3)
	`,fixture.adminPrincipalID,fixture.schoolID,alertID).Scan(&acknowledged);err!=nil {
		t.Fatalf("acknowledge failed Auto-publish alert: %v",err)
	}
	if !acknowledged { t.Fatal("expected first alert acknowledgement to succeed") }
	var remaining int
	if err:=fixture.pool.QueryRow(ctx,`
		SELECT count(*)::integer FROM public.list_timetable_publication_alerts($1) WHERE id=$2
	`,fixture.schoolID,alertID).Scan(&remaining);err!=nil {
		t.Fatalf("verify acknowledged alert is no longer pending: %v",err)
	}
	if remaining!=0 { t.Fatalf("acknowledged alert remains pending (%d rows)",remaining) }
	_ = firstRefresh
	_ = secondRefresh
}
