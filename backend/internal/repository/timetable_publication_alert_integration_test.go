package repository

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestV158UpcomingReminderPersistsUntilScheduledDatePostgresIntegration(t *testing.T) {
	fixture:=newStaffLeaveIntegrationFixture(t)
	ctx,cancel:=context.WithTimeout(context.WithoutCancel(fixture.ctx),45*time.Second)
	defer cancel()
	repo:=NewAcademicRepository(fixture.pool)

	var yearStart,yearEnd,today,timezone string
	if err:=fixture.pool.QueryRow(ctx,`
		SELECT to_char(ay.starts_on,'YYYY-MM-DD'),to_char(ay.ends_on,'YYYY-MM-DD'),
		       (statement_timestamp() AT TIME ZONE s.timezone)::date::text,s.timezone
		FROM public.academic_years ay JOIN public.schools s ON s.id=ay.school_id
		WHERE ay.id=$1 AND ay.school_id=$2
	`,fixture.academicYearID,fixture.schoolID).Scan(&yearStart,&yearEnd,&today,&timezone);err!=nil {
		t.Fatalf("load school-local alert dates: %v",err)
	}
	todayDate,err:=time.Parse("2006-01-02",today)
	if err!=nil { t.Fatal(err) }
	yearStart=today
	yearEnd=todayDate.AddDate(1,0,-1).Format("2006-01-02")
	if _,err:=fixture.pool.Exec(ctx,`
		UPDATE public.academic_years SET starts_on=$2::date,ends_on=$3::date
		 WHERE id=$1 AND school_id=$4
	`,fixture.academicYearID,yearStart,yearEnd,fixture.schoolID);err!=nil {
		t.Fatalf("align alert fixture academic year with school-local today: %v",err)
	}
	expiryDate:=todayDate.AddDate(0,0,3).Format("2006-01-02")
	nextDate:=todayDate.AddDate(0,0,4).Format("2006-01-02")
	yearEndDate,err:=time.Parse("2006-01-02",yearEnd)
	if err!=nil { t.Fatal(err) }
	nextDateParsed,_:=time.Parse("2006-01-02",nextDate)
	if nextDateParsed.After(yearEndDate) { t.Skip("fixture academic year ends within four days") }
	expiryDisplay:=todayDate.AddDate(0,0,3).Format("02 Jan 2006")
	nextDisplay:=todayDate.AddDate(0,0,4).Format("02 Jan 2006")

	suffix:=fmt.Sprint(time.Now().UnixNano())
	currentName:="V156 expiring current "+suffix
	nextName:="V156 scheduled next "+suffix
	currentVersion,err:=repo.CreateTimetableVersion(ctx,fixture.adminPrincipalID,fixture.schoolID,CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID:fixture.academicYearID,ScopeType:"school_default",DayScopeType:"all_week",
		WeekdayMask:127,Priority:0,Name:currentName,StartDate:&yearStart,EndDate:&expiryDate,
	})
	if err!=nil { t.Fatalf("create expiring timetable: %v",err) }
	nextVersion,err:=repo.CreateTimetableVersion(ctx,fixture.adminPrincipalID,fixture.schoolID,CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID:fixture.academicYearID,ScopeType:"school_default",DayScopeType:"all_week",
		WeekdayMask:127,Priority:0,Name:nextName,StartDate:&nextDate,EndDate:&yearEnd,
	})
	if err!=nil { t.Fatalf("create upcoming timetable: %v",err) }

	tx,err:=fixture.pool.Begin(ctx)
	if err!=nil { t.Fatalf("begin upcoming/expiry alert fixture: %v",err) }
	defer func(){ _=tx.Rollback(ctx) }()
	if err:=lockAcademicScheduleWrite(ctx,tx,fixture.schoolID);err!=nil { t.Fatalf("lock school schedule: %v",err) }
	var publicationID int64
	if err:=tx.QueryRow(ctx,`
		INSERT INTO public.timetable_publications(
			school_id,academic_year_id,scope_type,section_id,day_scope_type,weekday_mask,
			priority,timetable_version_id,effective_from,supersedes_publication_id,
			published_by_principal_id,reason
		) VALUES($1,$2,'school_default',NULL,'all_week',127,0,$3,$4::date,NULL,$5,'expiry alert fixture')
		RETURNING id
	`,fixture.schoolID,fixture.academicYearID,currentVersion.ID,yearStart,fixture.adminPrincipalID).Scan(&publicationID);err!=nil {
		t.Fatalf("insert current timetable publication: %v",err)
	}
	if _,err:=tx.Exec(ctx,`
		INSERT INTO public.timetable_publication_school_lineage(publication_id,school_id,predecessor_publication_id,effective_from)
		VALUES($1,$2,NULL,$3::date)
	`,publicationID,fixture.schoolID,yearStart);err!=nil { t.Fatalf("insert global lineage root: %v",err) }
	if _,err:=tx.Exec(ctx,`
		UPDATE public.timetable_versions SET status='published',updated_by_principal_id=$2,updated_at=statement_timestamp()
		WHERE id=$1 AND school_id=$3 AND status='draft'
	`,currentVersion.ID,fixture.adminPrincipalID,fixture.schoolID);err!=nil {
		t.Fatalf("mark current timetable published: %v",err)
	}
	if _,err:=tx.Exec(ctx,`
		UPDATE public.timetable_versions SET auto_publish=TRUE,updated_by_principal_id=$2,updated_at=statement_timestamp()
		WHERE id=$1 AND school_id=$3 AND status='draft'
	`,nextVersion.ID,fixture.adminPrincipalID,fixture.schoolID);err!=nil {
		t.Fatalf("enable Auto-publish for upcoming timetable: %v",err)
	}
	if err:=tx.Commit(ctx);err!=nil { t.Fatalf("commit upcoming/expiry fixture: %v",err) }

	var refreshed int
	if err:=fixture.pool.QueryRow(ctx,`SELECT public.refresh_timetable_publication_alerts()`).Scan(&refreshed);err!=nil {
		t.Fatalf("refresh upcoming/expiry alerts: %v",err)
	}
	var crossSchoolCount int
	if err:=fixture.pool.QueryRow(ctx,`
		SELECT count(*) FROM public.list_timetable_publication_alerts($1,$2)
	`,fixture.adminPrincipalID,fixture.schoolID+999999).Scan(&crossSchoolCount);err==nil {
		t.Fatalf("alert listing accepted a principal outside the requested school; returned %d rows",crossSchoolCount)
	}
	var upcomingMessage,expiryMessage string
	if err:=fixture.pool.QueryRow(ctx,`
		SELECT message FROM public.list_timetable_publication_alerts($1,$2)
		WHERE alert_type='auto_publish_upcoming' AND timetable_version_id=$3
	`,fixture.adminPrincipalID,fixture.schoolID,nextVersion.ID).Scan(&upcomingMessage);err!=nil {
		t.Fatalf("load upcoming timetable reminder: %v",err)
	}
	if !strings.Contains(upcomingMessage,nextName) || !strings.Contains(upcomingMessage,nextDisplay) {
		t.Fatalf("upcoming reminder omitted timetable/date: %s",upcomingMessage)
	}

	// The upcoming reminder is a persistent seven-day warning, not a
	// one-time toast: repeated refresh/list cycles must retain the same row,
	// and admins cannot dismiss it before the scheduled date.
	var upcomingAlertID, refreshedUpcomingAlertID int64
	if err:=fixture.pool.QueryRow(ctx,`
		SELECT id FROM public.list_timetable_publication_alerts($1,$2)
		WHERE alert_type='auto_publish_upcoming' AND timetable_version_id=$3
	`,fixture.adminPrincipalID,fixture.schoolID,nextVersion.ID).Scan(&upcomingAlertID);err!=nil {
		t.Fatalf("load persistent upcoming alert ID: %v",err)
	}
	if _,err:=fixture.pool.Exec(ctx,`SELECT public.refresh_timetable_publication_alerts()`);err!=nil {
		t.Fatalf("repeat upcoming alert refresh: %v",err)
	}
	if err:=fixture.pool.QueryRow(ctx,`
		SELECT id FROM public.list_timetable_publication_alerts($1,$2)
		WHERE alert_type='auto_publish_upcoming' AND timetable_version_id=$3
	`,fixture.adminPrincipalID,fixture.schoolID,nextVersion.ID).Scan(&refreshedUpcomingAlertID);err!=nil {
		t.Fatalf("reload persistent upcoming alert: %v",err)
	}
	if refreshedUpcomingAlertID!=upcomingAlertID {
		t.Fatalf("upcoming reminder was not retained across refresh: before=%d after=%d",upcomingAlertID,refreshedUpcomingAlertID)
	}
	var acknowledged bool
	if err:=fixture.pool.QueryRow(ctx,`
		SELECT public.acknowledge_timetable_publication_alert($1,$2,$3)
	`,fixture.adminPrincipalID,fixture.schoolID,upcomingAlertID).Scan(&acknowledged);err!=nil {
		t.Fatalf("attempt to acknowledge upcoming reminder: %v",err)
	}
	if acknowledged {
		t.Fatal("upcoming reminder was dismissible before its scheduled date")
	}
	var pendingUpcomingCount int
	if err:=fixture.pool.QueryRow(ctx,`
		SELECT count(*) FROM public.list_timetable_publication_alerts($1,$2)
		WHERE alert_type='auto_publish_upcoming' AND timetable_version_id=$3
	`,fixture.adminPrincipalID,fixture.schoolID,nextVersion.ID).Scan(&pendingUpcomingCount);err!=nil {
		t.Fatalf("verify upcoming reminder remains visible: %v",err)
	}
	if pendingUpcomingCount!=1 {
		t.Fatalf("upcoming reminder should remain visible once throughout its window; got %d rows",pendingUpcomingCount)
	}
	if err:=fixture.pool.QueryRow(ctx,`
		SELECT message FROM public.list_timetable_publication_alerts($1,$2)
		WHERE alert_type='timetable_expiring' AND publication_id=$3
	`,fixture.adminPrincipalID,fixture.schoolID,publicationID).Scan(&expiryMessage);err!=nil {
		t.Fatalf("load current timetable expiry reminder: %v",err)
	}
	if !strings.Contains(expiryMessage,currentName) || !strings.Contains(expiryMessage,nextName) ||
		!strings.Contains(expiryMessage,expiryDisplay) || !strings.Contains(expiryMessage,nextDisplay) {
		t.Fatalf("expiry reminder omitted current/upcoming timetable or dates: %s",expiryMessage)
	}
	if refreshed < 2 { t.Fatalf("refresh inserted %d alerts, want upcoming and expiry reminders",refreshed) }

	// Turning Auto-publish OFF must cancel its pending schedule and clear the
	// stale upcoming reminder; the current expiry message must then show the
	// no-successor action instead of the cancelled timetable.
	if _,err:=fixture.pool.Exec(ctx,`
		UPDATE public.timetable_versions
		   SET auto_publish=FALSE,updated_by_principal_id=$2,updated_at=statement_timestamp()
		 WHERE id=$1 AND school_id=$3 AND status='draft'
	`,nextVersion.ID,fixture.adminPrincipalID,fixture.schoolID);err!=nil {
		t.Fatalf("turn off upcoming timetable Auto-publish: %v",err)
	}
	if _,err:=fixture.pool.Exec(ctx,`SELECT public.refresh_timetable_publication_alerts()`);err!=nil {
		t.Fatalf("refresh alerts after Auto-publish OFF: %v",err)
	}
	var staleUpcomingCount int
	if err:=fixture.pool.QueryRow(ctx,`
		SELECT count(*) FROM public.list_timetable_publication_alerts($1,$2)
		WHERE alert_type='auto_publish_upcoming' AND timetable_version_id=$3
	`,fixture.adminPrincipalID,fixture.schoolID,nextVersion.ID).Scan(&staleUpcomingCount);err!=nil {
		t.Fatalf("count stale upcoming reminders: %v",err)
	}
	if staleUpcomingCount!=0 { t.Fatalf("stale upcoming reminder remains after Auto-publish OFF: %d",staleUpcomingCount) }
	if err:=fixture.pool.QueryRow(ctx,`
		SELECT message FROM public.list_timetable_publication_alerts($1,$2)
		WHERE alert_type='timetable_expiring' AND publication_id=$3
	`,fixture.adminPrincipalID,fixture.schoolID,publicationID).Scan(&expiryMessage);err!=nil {
		t.Fatalf("reload expiry alert after Auto-publish OFF: %v",err)
	}
	if !strings.Contains(expiryMessage,"Extend its End Date or create a new timetable and enable Auto-publish") ||
		strings.Contains(expiryMessage,nextName) {
		t.Fatalf("expiry reminder still references cancelled upcoming timetable: %s",expiryMessage)
	}
	_ = timezone
}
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
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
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
		SELECT id,title,message FROM public.list_timetable_publication_alerts($1,$2)
		WHERE schedule_id=$3 AND alert_type='auto_publish_failed'
	`,fixture.adminPrincipalID,fixture.schoolID,scheduleID).Scan(&alertID,&title,&message);err!=nil {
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
		SELECT count(*)::integer FROM public.list_timetable_publication_alerts($1,$2) WHERE id=$3
	`,fixture.adminPrincipalID,fixture.schoolID,alertID).Scan(&remaining);err!=nil {
		t.Fatalf("verify acknowledged alert is no longer pending: %v",err)
	}
	if remaining!=0 { t.Fatalf("acknowledged alert remains pending (%d rows)",remaining) }
	_ = firstRefresh
	_ = secondRefresh
}


func TestV156ExpiryAlertWithoutUpcomingScheduleExplainsNextAdminActionPostgresIntegration(t *testing.T) {
	fixture:=newStaffLeaveIntegrationFixture(t)
	ctx,cancel:=context.WithTimeout(context.WithoutCancel(fixture.ctx),30*time.Second)
	defer cancel()
	repo:=NewAcademicRepository(fixture.pool)
	var yearStart,yearEnd,today string
	if err:=fixture.pool.QueryRow(ctx,`
		SELECT to_char(ay.starts_on,'YYYY-MM-DD'),to_char(ay.ends_on,'YYYY-MM-DD'),
		       (statement_timestamp() AT TIME ZONE s.timezone)::date::text
		FROM public.academic_years ay JOIN public.schools s ON s.id=ay.school_id
		WHERE ay.id=$1 AND ay.school_id=$2
	`,fixture.academicYearID,fixture.schoolID).Scan(&yearStart,&yearEnd,&today);err!=nil {
		t.Fatalf("load no-upcoming expiry dates: %v",err)
	}
	todayDate,err:=time.Parse("2006-01-02",today)
	if err!=nil { t.Fatal(err) }
	yearStart=today
	yearEnd=todayDate.AddDate(1,0,-1).Format("2006-01-02")
	if _,err:=fixture.pool.Exec(ctx,`
		UPDATE public.academic_years SET starts_on=$2::date,ends_on=$3::date
		 WHERE id=$1 AND school_id=$4
	`,fixture.academicYearID,yearStart,yearEnd,fixture.schoolID);err!=nil {
		t.Fatalf("align no-upcoming alert academic year with school-local today: %v",err)
	}
	expiry:=todayDate.AddDate(0,0,3).Format("2006-01-02")
	yearEndDate,err:=time.Parse("2006-01-02",yearEnd)
	if err!=nil { t.Fatal(err) }
	if expiryDate,_:=time.Parse("2006-01-02",expiry);expiryDate.After(yearEndDate) { t.Skip("fixture academic year ends within three days") }

	name:=fmt.Sprintf("V156 no upcoming %d",time.Now().UnixNano())
	version,err:=repo.CreateTimetableVersion(ctx,fixture.adminPrincipalID,fixture.schoolID,CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID:fixture.academicYearID,ScopeType:"school_default",DayScopeType:"all_week",
		WeekdayMask:127,Priority:0,Name:name,StartDate:&yearStart,EndDate:&expiry,
	})
	if err!=nil { t.Fatalf("create expiring timetable without successor: %v",err) }
	tx,err:=fixture.pool.Begin(ctx)
	if err!=nil { t.Fatalf("begin no-upcoming publication fixture: %v",err) }
	defer func(){ _=tx.Rollback(ctx) }()
	if err:=lockAcademicScheduleWrite(ctx,tx,fixture.schoolID);err!=nil { t.Fatalf("lock school publication chain: %v",err) }
	var publicationID int64
	if err:=tx.QueryRow(ctx,`
		INSERT INTO public.timetable_publications(
			school_id,academic_year_id,scope_type,section_id,day_scope_type,weekday_mask,
			priority,timetable_version_id,effective_from,supersedes_publication_id,
			published_by_principal_id,reason
		) VALUES($1,$2,'school_default',NULL,'all_week',127,0,$3,$4::date,NULL,$5,'no upcoming expiry alert')
		RETURNING id
	`,fixture.schoolID,fixture.academicYearID,version.ID,yearStart,fixture.adminPrincipalID).Scan(&publicationID);err!=nil {
		t.Fatalf("insert current publication without successor: %v",err)
	}
	if _,err:=tx.Exec(ctx,`
		INSERT INTO public.timetable_publication_school_lineage(publication_id,school_id,predecessor_publication_id,effective_from)
		VALUES($1,$2,NULL,$3::date)
	`,publicationID,fixture.schoolID,yearStart);err!=nil { t.Fatalf("insert global root without successor: %v",err) }
	if _,err:=tx.Exec(ctx,`
		UPDATE public.timetable_versions SET status='published',updated_by_principal_id=$2,updated_at=statement_timestamp()
		WHERE id=$1 AND school_id=$3 AND status='draft'
	`,version.ID,fixture.adminPrincipalID,fixture.schoolID);err!=nil {
		t.Fatalf("mark expiring version published: %v",err)
	}
	if err:=tx.Commit(ctx);err!=nil { t.Fatalf("commit no-upcoming expiry fixture: %v",err) }
	if _,err:=fixture.pool.Exec(ctx,`SELECT public.refresh_timetable_publication_alerts()`);err!=nil {
		t.Fatalf("refresh no-upcoming expiry alert: %v",err)
	}
	var message string
	if err:=fixture.pool.QueryRow(ctx,`
		SELECT message FROM public.list_timetable_publication_alerts($1,$2)
		WHERE alert_type='timetable_expiring' AND publication_id=$3
	`,fixture.adminPrincipalID,fixture.schoolID,publicationID).Scan(&message);err!=nil {
		t.Fatalf("load no-upcoming expiry alert: %v",err)
	}
	if !strings.Contains(message,"Extend its End Date or create a new timetable and enable Auto-publish") {
		t.Fatalf("expiry alert omitted required admin next action: %s",message)
	}
}


func TestV206AppliedTimetableAlertPersistsUntilRecipientAcknowledgesPostgresIntegration(t *testing.T) {
	fixture:=newStaffLeaveIntegrationFixture(t)
	ctx,cancel:=context.WithTimeout(context.WithoutCancel(fixture.ctx),45*time.Second)
	defer cancel()
	repo:=NewAcademicRepository(fixture.pool)

	var today,timezone string
	if err:=fixture.pool.QueryRow(ctx,`
		SELECT (statement_timestamp() AT TIME ZONE s.timezone)::date::text,s.timezone
		FROM public.schools s WHERE s.id=$1
	`,fixture.schoolID).Scan(&today,&timezone);err!=nil {
		t.Fatalf("load school-local date: %v",err)
	}
	todayDate,err:=time.Parse("2006-01-02",today)
	if err!=nil { t.Fatal(err) }
	effectiveDate:=todayDate.AddDate(0,0,-8).Format("2006-01-02")
	yearEnd:=todayDate.AddDate(1,0,0).Format("2006-01-02")
	if _,err:=fixture.pool.Exec(ctx,`
		UPDATE public.academic_years SET starts_on=$2::date,ends_on=$3::date
		WHERE id=$1 AND school_id=$4
	`,fixture.academicYearID,effectiveDate,yearEnd,fixture.schoolID);err!=nil {
		t.Fatalf("align academic year to historical effective date: %v",err)
	}

	name:=fmt.Sprintf("V206 persistent applied alert %d",time.Now().UnixNano())
	version,err:=repo.CreateTimetableVersion(ctx,fixture.adminPrincipalID,fixture.schoolID,CreateTimetableVersionInput{
		SchoolStartAt:timetableTestStringPointer("08:30"),
		SchoolEndAt:timetableTestStringPointer("14:00"),
		AcademicYearID:fixture.academicYearID,ScopeType:"school_default",DayScopeType:"all_week",
		WeekdayMask:127,Priority:0,Name:name,StartDate:&effectiveDate,EndDate:&yearEnd,
	})
	if err!=nil { t.Fatalf("create historical timetable: %v",err) }

	tx,err:=fixture.pool.Begin(ctx)
	if err!=nil { t.Fatalf("begin historical publication fixture: %v",err) }
	defer func(){ _=tx.Rollback(ctx) }()
	if err:=lockAcademicScheduleWrite(ctx,tx,fixture.schoolID);err!=nil { t.Fatalf("lock school schedule: %v",err) }
	var publicationID int64
	if err:=tx.QueryRow(ctx,`
		INSERT INTO public.timetable_publications(
			school_id,academic_year_id,scope_type,section_id,day_scope_type,weekday_mask,
			priority,timetable_version_id,effective_from,supersedes_publication_id,
			published_by_principal_id,reason
		) VALUES($1,$2,'school_default',NULL,'all_week',127,0,$3,$4::date,NULL,$5,'V206 durable applied notice fixture')
		RETURNING id
	`,fixture.schoolID,fixture.academicYearID,version.ID,effectiveDate,fixture.adminPrincipalID).Scan(&publicationID);err!=nil {
		t.Fatalf("insert historical publication and capture immutable snapshot: %v",err)
	}
	if _,err:=tx.Exec(ctx,`
		INSERT INTO public.timetable_publication_school_lineage(publication_id,school_id,predecessor_publication_id,effective_from)
		VALUES($1,$2,NULL,$3::date)
	`,publicationID,fixture.schoolID,effectiveDate);err!=nil {
		t.Fatalf("insert publication lineage: %v",err)
	}
	if _,err:=tx.Exec(ctx,`
		UPDATE public.timetable_versions SET status='published',updated_by_principal_id=$2,updated_at=statement_timestamp()
		WHERE id=$1 AND school_id=$3 AND status='draft'
	`,version.ID,fixture.adminPrincipalID,fixture.schoolID);err!=nil {
		t.Fatalf("mark historical timetable published: %v",err)
	}
	if err:=tx.Commit(ctx);err!=nil { t.Fatalf("commit historical publication fixture: %v",err) }

	var refreshed int
	if err:=fixture.pool.QueryRow(ctx,`SELECT public.refresh_timetable_publication_alerts()`).Scan(&refreshed);err!=nil {
		t.Fatalf("refresh recipient-scoped publication alerts: %v",err)
	}
	var alertID int64
	var message string
	if err:=fixture.pool.QueryRow(ctx,`
		SELECT id,message FROM public.list_timetable_publication_alerts($1,$2)
		WHERE alert_type='timetable_applied' AND publication_id=$3
	`,fixture.adminPrincipalID,fixture.schoolID,publicationID).Scan(&alertID,&message);err!=nil {
		t.Fatalf("applied notice for an eight-day-old publication was not retained: %v",err)
	}
	if alertID<=0 || !strings.Contains(message,name) || !strings.Contains(message,todayDate.AddDate(0,0,-8).Format("02 Jan 2006")) {
		t.Fatalf("applied notice did not preserve publication snapshot identity/date: id=%d message=%q",alertID,message)
	}

	if err:=fixture.pool.QueryRow(ctx,`SELECT public.refresh_timetable_publication_alerts()`).Scan(&refreshed);err!=nil {
		t.Fatalf("repeat applied notice refresh: %v",err)
	}
	var duplicateCount int
	if err:=fixture.pool.QueryRow(ctx,`
		SELECT count(*)::integer FROM public.timetable_publication_alerts
		WHERE school_id=$1 AND publication_id=$2 AND alert_type='timetable_applied'
	`,fixture.schoolID,publicationID).Scan(&duplicateCount);err!=nil {
		t.Fatalf("count idempotent applied notices: %v",err)
	}
	if duplicateCount!=1 { t.Fatalf("applied notice count=%d, want exactly one",duplicateCount) }

	var acknowledged bool
	if err:=fixture.pool.QueryRow(ctx,`
		SELECT public.acknowledge_timetable_publication_alert($1,$2,$3)
	`,fixture.adminPrincipalID,fixture.schoolID,alertID).Scan(&acknowledged);err!=nil {
		t.Fatalf("acknowledge applied timetable notice: %v",err)
	}
	if !acknowledged { t.Fatal("expected recipient acknowledgement to succeed") }
	var remaining int
	if err:=fixture.pool.QueryRow(ctx,`
		SELECT count(*)::integer FROM public.list_timetable_publication_alerts($1,$2) WHERE id=$3
	`,fixture.adminPrincipalID,fixture.schoolID,alertID).Scan(&remaining);err!=nil {
		t.Fatalf("verify acknowledged applied notice is hidden from recipient inbox: %v",err)
	}
	if remaining!=0 { t.Fatalf("acknowledged applied notice remains visible (%d rows)",remaining) }
}
