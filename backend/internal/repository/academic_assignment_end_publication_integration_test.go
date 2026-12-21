package repository

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type v134AssignmentEndFixture struct {
	pool *pgxpool.Pool
	ctx context.Context
	schoolID int64
	yearID int64
	sectionID int64
	assignmentID int64
	actorID int64
	today time.Time
	todayDate string
	yearStart string
	yearEnd string
}

func newV134AssignmentEndFixture(t *testing.T) *v134AssignmentEndFixture {
	t.Helper()
	_, pool, actorUserID := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	t.Cleanup(cancel)
	ctx, err := integrationSchoolCalendarContext(ctx, pool, actorUserID)
	if err != nil {
		t.Fatalf("attach school calendar: %v", err)
	}
	var actorID, schoolID int64
	if err := pool.QueryRow(ctx, `SELECT principal_id, school_id FROM users WHERE id=$1`, actorUserID).Scan(&actorID, &schoolID); err != nil {
		t.Fatalf("load integration actor: %v", err)
	}
	platformAdminID := ensurePlatformAdminLifecycleActor(t, pool)
	var schoolAdminRoleID int64
	if err := pool.QueryRow(ctx, `SELECT id FROM public.roles WHERE school_id=$1
		AND principal_type='staff' AND scope_type='school'
		AND role_key='school_admin' AND is_system=TRUE`, schoolID).Scan(&schoolAdminRoleID); err != nil {
		t.Fatalf("load School Admin role: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO public.principal_roles(principal_id,role_id,assigned_by)
		VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, actorID, schoolAdminRoleID, platformAdminID); err != nil {
		t.Fatalf("grant School Admin role to integration actor: %v", err)
	}
	today, todayDate := integrationSchoolCalendarDateAt(t, ctx, time.Now())
	yearStart := today.AddDate(0, 0, -30).Format("2006-01-02")
	yearEnd := today.AddDate(0, 0, 365).Format("2006-01-02")
	suffix := fmt.Sprintf("%x", time.Now().UnixNano())
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin V134 fixture: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockAcademicScheduleWrite(ctx, tx, schoolID); err != nil {
		t.Fatalf("lock V134 fixture schedule: %v", err)
	}
	var yearID, classID, sectionID, subjectID, assignmentID, teacherID int64
	if err := tx.QueryRow(ctx, `INSERT INTO public.academic_years(school_id,name,starts_on,ends_on,status)
		VALUES($1,$2,$3::date,$4::date,'active') RETURNING id`,
		schoolID, "V134 Assignment End "+suffix, yearStart, yearEnd).Scan(&yearID); err != nil {
		t.Fatalf("create V134 academic year: %v", err)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO public.classes(school_id,name)
		VALUES($1,$2) RETURNING id`, schoolID, "V134 Class "+suffix).Scan(&classID); err != nil {
		t.Fatalf("create V134 class: %v", err)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO public.sections(school_id,academic_year_id,class_id,name)
		VALUES($1,$2,$3,'A') RETURNING id`, schoolID, yearID, classID).Scan(&sectionID); err != nil {
		t.Fatalf("create V134 section: %v", err)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO public.subjects(school_id,name)
		VALUES($1,$2) RETURNING id`, schoolID, "V134 Subject "+suffix).Scan(&subjectID); err != nil {
		t.Fatalf("create V134 subject: %v", err)
	}
	mobileNumber := fmt.Sprintf("9%09d", time.Now().UnixNano()%1_000_000_000)
	if err := tx.QueryRow(ctx, `INSERT INTO public.users(school_id,username,password_hash,status)
		VALUES($1,$2,'integration-password-hash','active') RETURNING principal_id`,
		schoolID, "v134-teacher-"+suffix).Scan(&teacherID); err != nil {
		t.Fatalf("create V134 teacher account: %v", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO public.staff_profiles
		(principal_id,school_id,employee_code,full_name,designation,mobile_number,staff_type,employment_status)
		VALUES($1,$2,$3,'V134 Teacher','Teacher',$4,'teaching','active')`,
		teacherID, schoolID, "V134-"+suffix, mobileNumber); err != nil {
		t.Fatalf("create V134 teacher profile: %v", err)
	}
	var teacherRoleID int64
	if err := tx.QueryRow(ctx, `SELECT id FROM public.roles WHERE school_id=$1
		AND principal_type='staff' AND scope_type='school'
		AND role_key='teacher' AND is_system=TRUE`, schoolID).Scan(&teacherRoleID); err != nil {
		t.Fatalf("load Teacher role: %v", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO public.principal_roles(principal_id,role_id,assigned_by)
		VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, teacherID, teacherRoleID, actorID); err != nil {
		t.Fatalf("grant Teacher role to V134 teacher: %v", err)
	}
	// Integration databases may reuse soft-revoked role rows. Ensure the fixture
	// principal is actively eligible exactly as the V17 assignment trigger checks.
	if _, err := tx.Exec(ctx, `UPDATE public.principal_roles
		SET revoked_at=NULL
		WHERE principal_id=$1 AND role_id=$2`, teacherID, teacherRoleID); err != nil {
		t.Fatalf("activate Teacher role for V134 teacher: %v", err)
	}
	var eligible bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM public.auth_principals ap
		JOIN public.users u ON u.principal_id=ap.id
		WHERE ap.id=$1 AND ap.principal_type='staff' AND ap.status='active'
		  AND u.status='active' AND u.school_id=$2
		  AND EXISTS (SELECT 1 FROM public.principal_roles pr
			JOIN public.roles ro ON ro.id=pr.role_id
			WHERE pr.principal_id=ap.id AND pr.revoked_at IS NULL
			  AND ro.school_id=$2 AND ro.principal_type='staff'
			  AND ro.scope_type='school' AND ro.role_key='teacher' AND ro.is_system=TRUE)
	)`, teacherID, schoolID).Scan(&eligible); err != nil {
		t.Fatalf("verify V134 teacher eligibility: %v", err)
	}
	if !eligible {
		t.Fatalf("V134 fixture teacher %d is not an active same-school staff principal with the Teacher role", teacherID)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO public.teacher_subject_assignments
		(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id,effective_from)
		VALUES($1,$2,$3,$4,$5,$6,$7::date) RETURNING id`,
		schoolID, yearID, sectionID, subjectID, teacherID, actorID, todayDate).Scan(&assignmentID); err != nil {
		t.Fatalf("create V134 teacher-subject assignment: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit V134 fixture: %v", err)
	}
	return &v134AssignmentEndFixture{
		pool: pool, ctx: ctx, schoolID: schoolID, yearID: yearID,
		sectionID: sectionID, assignmentID: assignmentID, actorID: actorID,
		today: today, todayDate: todayDate, yearStart: yearStart, yearEnd: yearEnd,
	}
}

func (f *v134AssignmentEndFixture) addLegacyEntry(t *testing.T) {
	t.Helper()
	tx, err := f.pool.Begin(f.ctx)
	if err != nil { t.Fatalf("begin legacy entry fixture: %v", err) }
	defer func() { _ = tx.Rollback(f.ctx) }()
	if err := lockAcademicScheduleWrite(f.ctx, tx, f.schoolID); err != nil { t.Fatalf("lock legacy entry fixture: %v", err) }
	var subjectID, teacherID, periodID int64
	if err := tx.QueryRow(f.ctx, `SELECT subject_id,teacher_principal_id FROM teacher_subject_assignments WHERE id=$1`, f.assignmentID).Scan(&subjectID,&teacherID); err != nil { t.Fatalf("load legacy entry assignment: %v",err) }
	if err := tx.QueryRow(f.ctx, `INSERT INTO timetable_periods(school_id,academic_year_id,period_number,name,starts_at,ends_at)
		VALUES($1,$2,1,'V134 Legacy Period',TIME '09:00',TIME '09:40') RETURNING id`,
		f.schoolID,f.yearID).Scan(&periodID); err != nil { t.Fatalf("create legacy period: %v",err) }
	if _,err:=tx.Exec(f.ctx,`INSERT INTO timetable_entries
		(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,teacher_subject_assignment_id,period_id,day_of_week,created_by_principal_id,updated_by_principal_id)
		VALUES($1,$2,$3,$4,$5,$6,$7,1,$8,$8)`,
		f.schoolID,f.yearID,f.sectionID,subjectID,teacherID,f.assignmentID,periodID,f.actorID);err!=nil{t.Fatalf("create legacy timetable entry: %v",err)}
	if err:=tx.Commit(f.ctx);err!=nil{t.Fatalf("commit legacy entry fixture: %v",err)}
}

func (f *v134AssignmentEndFixture) addVersionedEntry(t *testing.T, successor bool, malformedDraftLedger bool, draftOnly bool) int64 {
	t.Helper()
	tx, err := f.pool.Begin(f.ctx)
	if err != nil { t.Fatalf("begin versioned entry fixture: %v", err) }
	defer func() { _ = tx.Rollback(f.ctx) }()
	if err := lockAcademicScheduleWrite(f.ctx, tx, f.schoolID); err != nil { t.Fatalf("lock versioned entry fixture: %v", err) }

	var subjectID, teacherID int64
	if err := tx.QueryRow(f.ctx, `SELECT subject_id,teacher_principal_id FROM teacher_subject_assignments WHERE id=$1`, f.assignmentID).Scan(&subjectID,&teacherID); err != nil { t.Fatalf("load versioned entry assignment: %v",err) }

	createVersion := func(name,startDate,endDate string) (int64,int64) {
		var versionID,timingSetID,periodID int64
		if err:=tx.QueryRow(f.ctx,`
			SELECT id FROM public.create_timetable_version_draft(
				$1,$2,$3,'school_default',NULL::bigint,'all_week',127::smallint,0,
				$4,$5::date,$6::date,FALSE
			)
		`,f.actorID,f.schoolID,f.yearID,name,startDate,endDate).Scan(&versionID);err!=nil {
			t.Fatalf("create %s school-wide version: %v",name,err)
		}
		if err:=tx.QueryRow(f.ctx,`INSERT INTO timetable_timing_sets
			(school_id,academic_year_id,timetable_version_id,name,sort_order)
			VALUES($1,$2,$3,$4,1) RETURNING id`,f.schoolID,f.yearID,versionID,name+" timing").Scan(&timingSetID);err!=nil {
			t.Fatalf("create %s timing set: %v",name,err)
		}
		if _,err:=tx.Exec(f.ctx,`INSERT INTO timetable_version_weekdays
			(school_id,academic_year_id,timetable_version_id,iso_weekday,day_state,timing_set_id)
			SELECT $1,$2,$3,d,
			       CASE WHEN d=1 THEN 'working' ELSE 'non_working' END,
			       CASE WHEN d=1 THEN $4::bigint ELSE NULL END
			  FROM generate_series(1,7) AS weekdays(d)`,
			f.schoolID,f.yearID,versionID,timingSetID);err!=nil {
			t.Fatalf("configure %s all-week calendar: %v",name,err)
		}
		if err:=tx.QueryRow(f.ctx,`INSERT INTO timetable_periods
			(school_id,academic_year_id,period_number,name,starts_at,ends_at,timing_set_id)
			VALUES($1,$2,$3,$4,TIME '09:00',TIME '09:40',$5) RETURNING id`,
			f.schoolID,f.yearID,2+int(versionID%1000),name+" period",timingSetID).Scan(&periodID);err!=nil {
			t.Fatalf("create %s period: %v",name,err)
		}
		return versionID,periodID
	}

	linkedEndDate:=f.yearEnd
	if successor { linkedEndDate=f.todayDate }
	linkedVersionID,periodID:=createVersion("V134 linked",f.yearStart,linkedEndDate)
	if _,err:=tx.Exec(f.ctx,`INSERT INTO timetable_entries
		(school_id,academic_year_id,timetable_version_id,section_id,subject_id,teacher_principal_id,teacher_subject_assignment_id,period_id,day_of_week,created_by_principal_id,updated_by_principal_id)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,1,$9,$9)`,
		f.schoolID,f.yearID,linkedVersionID,f.sectionID,subjectID,teacherID,f.assignmentID,periodID,f.actorID);err!=nil {
		t.Fatalf("create linked versioned entry: %v",err)
	}

	var firstPublicationID int64
	if !draftOnly {
		if err:=tx.QueryRow(f.ctx,`INSERT INTO timetable_publications
			(school_id,academic_year_id,scope_type,section_id,day_scope_type,weekday_mask,priority,timetable_version_id,effective_from,supersedes_publication_id,published_by_principal_id,reason)
			VALUES($1,$2,'school_default',NULL,'all_week',127,0,$3,$4::date,NULL,$5,'V134 integration root')
			RETURNING id`,f.schoolID,f.yearID,linkedVersionID,f.yearStart,f.actorID).Scan(&firstPublicationID);err!=nil {
			t.Fatalf("insert linked publication: %v",err)
		}
		if _,err:=tx.Exec(f.ctx,`INSERT INTO timetable_publication_school_lineage
			(publication_id,school_id,predecessor_publication_id,effective_from)
			VALUES($1,$2,NULL,$3::date)`,firstPublicationID,f.schoolID,f.yearStart);err!=nil {
			t.Fatalf("insert linked publication global root: %v",err)
		}
		if _,err:=tx.Exec(f.ctx,`UPDATE timetable_versions SET status='published',updated_by_principal_id=$2,updated_at=statement_timestamp() WHERE id=$1`,linkedVersionID,f.actorID);err!=nil {
			t.Fatalf("publish linked version fixture: %v",err)
		}
	}

	if successor {
		successorDate:=f.today.AddDate(0,0,1).Format("2006-01-02")
		successorVersionID,_:=createVersion("V134 successor",successorDate,f.yearEnd)
		var successorPublicationID int64
		if err:=tx.QueryRow(f.ctx,`INSERT INTO timetable_publications
			(school_id,academic_year_id,scope_type,section_id,day_scope_type,weekday_mask,priority,timetable_version_id,effective_from,supersedes_publication_id,published_by_principal_id,reason)
			VALUES($1,$2,'school_default',NULL,'all_week',127,0,$3,$4::date,$5,$6,'V134 integration successor')
			RETURNING id`,f.schoolID,f.yearID,successorVersionID,successorDate,firstPublicationID,f.actorID).Scan(&successorPublicationID);err!=nil {
			t.Fatalf("insert successor publication: %v",err)
		}
		if _,err:=tx.Exec(f.ctx,`INSERT INTO timetable_publication_school_lineage
			(publication_id,school_id,predecessor_publication_id,effective_from)
			VALUES($1,$2,$3,$4::date)`,successorPublicationID,f.schoolID,firstPublicationID,successorDate);err!=nil {
			t.Fatalf("insert successor global lineage: %v",err)
		}
		if _,err:=tx.Exec(f.ctx,`UPDATE timetable_versions SET status='published',updated_by_principal_id=$2,updated_at=statement_timestamp() WHERE id=$1`,successorVersionID,f.actorID);err!=nil {
			t.Fatalf("publish successor version fixture: %v",err)
		}
	}
	if malformedDraftLedger && !draftOnly {
		malformedDate:=f.today.AddDate(0,0,2).Format("2006-01-02")
		draftVersionID,_:=createVersion("V134 malformed draft ledger",malformedDate,f.yearEnd)
		var malformedPublicationID int64
		if err:=tx.QueryRow(f.ctx,`INSERT INTO timetable_publications
			(school_id,academic_year_id,scope_type,section_id,day_scope_type,weekday_mask,priority,timetable_version_id,effective_from,supersedes_publication_id,published_by_principal_id,reason)
			VALUES($1,$2,'school_default',NULL,'all_week',127,0,$3,$4::date,$5,$6,'V134 malformed draft ledger')
			RETURNING id`,f.schoolID,f.yearID,draftVersionID,malformedDate,firstPublicationID,f.actorID).Scan(&malformedPublicationID);err!=nil {
			t.Fatalf("insert malformed draft publication: %v",err)
		}
		if _,err:=tx.Exec(f.ctx,`INSERT INTO timetable_publication_school_lineage
			(publication_id,school_id,predecessor_publication_id,effective_from)
			VALUES($1,$2,$3,$4::date)`,malformedPublicationID,f.schoolID,firstPublicationID,malformedDate);err!=nil {
			t.Fatalf("insert malformed draft global lineage: %v",err)
		}
	}
	if err:=tx.Commit(f.ctx);err!=nil{t.Fatalf("commit versioned entry fixture: %v",err)}
	return linkedVersionID
}

func (f *v134AssignmentEndFixture) revokeAssignment() error {
	_, err := f.pool.Exec(f.ctx, `UPDATE public.teacher_subject_assignments SET revoked_at=statement_timestamp() WHERE id=$1 AND school_id=$2`,
		f.assignmentID, f.schoolID)
	return err
}

func (f *v134AssignmentEndFixture) addSectionOverridePublication(t *testing.T, weekdayMask int) int64 {
	t.Helper()
	tx, err := f.pool.Begin(f.ctx)
	if err != nil { t.Fatalf("begin section override fixture: %v", err) }
	defer func() { _ = tx.Rollback(f.ctx) }()
	if err := lockAcademicScheduleWrite(f.ctx, tx, f.schoolID); err != nil { t.Fatalf("lock section override fixture: %v", err) }

	dayScope := "selected_weekdays"
	if weekdayMask == 127 { dayScope = "all_week" }
	var versionID, timingSetID int64
	if err := tx.QueryRow(f.ctx, `INSERT INTO timetable_versions
		(school_id,academic_year_id,scope_type,section_id,day_scope_type,weekday_mask,priority,name,revision_number,status)
		VALUES($1,$2,'section_override',$3,$4,$5,100,'V134 section override',1,'draft') RETURNING id`,
		f.schoolID,f.yearID,f.sectionID,dayScope,weekdayMask).Scan(&versionID); err != nil {
		t.Fatalf("create section override version: %v", err)
	}
	if err := tx.QueryRow(f.ctx, `INSERT INTO timetable_timing_sets
		(school_id,academic_year_id,timetable_version_id,name,sort_order)
		VALUES($1,$2,$3,'V134 section override timing',1) RETURNING id`,
		f.schoolID,f.yearID,versionID).Scan(&timingSetID); err != nil {
		t.Fatalf("create section override timing set: %v", err)
	}
	workingWeekday := 1
	for weekday := 1; weekday <= 7; weekday++ {
		if weekdayMask&(1<<(weekday-1)) != 0 { workingWeekday = weekday; break }
	}
	if _,err:=tx.Exec(f.ctx,`INSERT INTO timetable_version_weekdays
		(school_id,academic_year_id,timetable_version_id,iso_weekday,day_state,timing_set_id)
		SELECT $1,$2,$3,d,
		       CASE WHEN d=$4 THEN 'working'
		            WHEN ($5::integer & (1 << (d-1))) <> 0 THEN 'non_working'
		            ELSE 'out_of_scope' END,
		       CASE WHEN d=$4 THEN $6::bigint ELSE NULL END
		  FROM generate_series(1,7) AS weekdays(d)`,
		f.schoolID,f.yearID,versionID,workingWeekday,weekdayMask,timingSetID);err!=nil{
		t.Fatalf("configure section override weekday calendar: %v",err)
	}
	periodNumber := 2 + int(versionID%1000)
	if _,err:=tx.Exec(f.ctx,`INSERT INTO timetable_periods
		(school_id,academic_year_id,period_number,name,starts_at,ends_at,timing_set_id)
		VALUES($1,$2,$3,'V134 section override period',
		       TIME '09:00' + (($3 % 10) * INTERVAL '1 minute'),
		       TIME '09:40' + (($3 % 10) * INTERVAL '1 minute'),$4)`,
		f.schoolID,f.yearID,periodNumber,timingSetID);err!=nil{
		t.Fatalf("create section override period: %v",err)
	}
	if _,err:=tx.Exec(f.ctx,`INSERT INTO timetable_publications
		(school_id,academic_year_id,scope_type,section_id,day_scope_type,weekday_mask,priority,timetable_version_id,effective_from,supersedes_publication_id,published_by_principal_id,reason)
		VALUES($1,$2,'section_override',$3,$4,$5,100,$6,$7::date,NULL,$8,'V134 section override')`,
		f.schoolID,f.yearID,f.sectionID,dayScope,weekdayMask,versionID,f.yearStart,f.actorID);err!=nil{
		t.Fatalf("insert section override publication: %v",err)
	}
	if _,err:=tx.Exec(f.ctx,`UPDATE timetable_versions SET status='published',updated_by_principal_id=$2,updated_at=statement_timestamp() WHERE id=$1`,versionID,f.actorID);err!=nil{
		t.Fatalf("publish section override version: %v",err)
	}
	if err:=tx.Commit(f.ctx);err!=nil{t.Fatalf("commit section override fixture: %v",err)}
	return versionID
}

func (f *v134AssignmentEndFixture) endAssignment() error {
	_,err:=f.pool.Exec(f.ctx,`UPDATE public.teacher_subject_assignments SET effective_to=$2::date WHERE id=$1 AND school_id=$3`,
		f.assignmentID,f.todayDate,f.schoolID)
	return err
}

func requireV134CheckViolation(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("expected fail-closed publication classifier to reject the update")
	}
	pgErr, ok := err.(*pgconn.PgError)
	if !ok || pgErr.Code != "23514" {
		t.Fatalf("assignment-end error=%v; want SQLSTATE 23514", err)
	}
}

func requireV134DependencyConstraint(t *testing.T, err error) {
	t.Helper()
	if err==nil { t.Fatal("expected assignment-end dependency guard to reject the update") }
	pgErr,ok:=err.(*pgconn.PgError)
	if !ok || pgErr.Code!="23514" || pgErr.ConstraintName!="teacher_assignment_end_timetable_dependencies" {
		t.Fatalf("assignment-end error=%v; want SQLSTATE 23514 and teacher_assignment_end_timetable_dependencies",err)
	}
}

func TestV134AssignmentEndPublicationDependencyGuardPostgresIntegration(t *testing.T) {
	t.Run("legacy weekly entry remains a blocker",func(t *testing.T){
		f:=newV134AssignmentEndFixture(t)
		f.addLegacyEntry(t)
		requireV134DependencyConstraint(t,f.endAssignment())
	})
	t.Run("selected published version remains a blocker",func(t *testing.T){
		f:=newV134AssignmentEndFixture(t)
		f.addVersionedEntry(t,false,false,false)
		requireV134DependencyConstraint(t,f.endAssignment())
	})
	t.Run("revocation retains the conservative broad blocker",func(t *testing.T){
		f:=newV134AssignmentEndFixture(t)
		f.addLegacyEntry(t)
		if err:=f.revokeAssignment();err==nil{t.Fatal("revocation with a linked weekly entry was accepted")}
		var revokedAt *time.Time
		if err:=f.pool.QueryRow(f.ctx,`SELECT revoked_at FROM teacher_subject_assignments WHERE id=$1`,f.assignmentID).Scan(&revokedAt);err!=nil{t.Fatalf("verify revocation was rolled back: %v",err)}
		if revokedAt!=nil{t.Fatal("blocked revocation changed assignment history")}
	})
	t.Run("superseded published version is retained unchanged",func(t *testing.T){
		f:=newV134AssignmentEndFixture(t)
		versionID:=f.addVersionedEntry(t,true,false,false)
		if err:=f.endAssignment();err!=nil{t.Fatalf("end assignment with a superseded immutable row: %v",err)}
		var retained int
		if err:=f.pool.QueryRow(f.ctx,`SELECT count(*) FROM timetable_entries WHERE teacher_subject_assignment_id=$1 AND timetable_version_id=$2`,f.assignmentID,versionID).Scan(&retained);err!=nil{t.Fatalf("verify superseded row retained: %v",err)}
		if retained!=1{t.Fatalf("superseded timetable rows retained=%d; want 1 unchanged row",retained)}
	})
	t.Run("repository preview and confirmation block the selected published version",func(t *testing.T){
		f:=newV134AssignmentEndFixture(t)
		f.addVersionedEntry(t,false,false,false)
		preview,err:=NewAcademicRepository(f.pool).PreviewTeacherSubjectAssignmentDependencies(
			f.ctx,f.actorID,f.schoolID,f.assignmentID,f.today,
		)
		if err!=nil{t.Fatalf("preview active published dependency: %v",err)}
		if len(preview.Dependencies)!=1 || preview.Dependencies[0].DependencyKind!="published_active" ||
			!preview.Dependencies[0].BlocksAssignmentEnd || preview.Dependencies[0].RequiresResolution {
			t.Fatalf("active published dependency preview = %+v",preview.Dependencies)
		}
		if _,err:=NewAcademicRepository(f.pool).EndTeacherSubjectAssignmentWithResolutions(
			f.ctx,f.actorID,f.schoolID,f.assignmentID,f.today,nil,
		);err!=ErrTimetablePublishedVersionImmutable{
			t.Fatalf("end with selected published dependency error=%v; want ErrTimetablePublishedVersionImmutable",err)
		}
	})
	t.Run("confirmation reclassifies publication changes after preview",func(t *testing.T){
		f:=newV134AssignmentEndFixture(t)
		linkedVersionID:=f.addVersionedEntry(t,false,false,false)
		preview,err:=NewAcademicRepository(f.pool).PreviewTeacherSubjectAssignmentDependencies(
			f.ctx,f.actorID,f.schoolID,f.assignmentID,f.today,
		)
		if err!=nil{t.Fatalf("preview active published dependency: %v",err)}
		if len(preview.Dependencies)!=1 || preview.Dependencies[0].DependencyKind!="published_active" {
			t.Fatalf("initial preview = %+v; want active published dependency",preview.Dependencies)
		}

		// A section override is published after the preview. Confirmation must
		// resolve the current ledger under the schedule mutex rather than trust
		// the earlier preview's active-publication classification.
		f.addSectionOverridePublication(t,127)
		if _,err:=NewAcademicRepository(f.pool).EndTeacherSubjectAssignmentWithResolutions(
			f.ctx,f.actorID,f.schoolID,f.assignmentID,f.today,nil,
		);err!=nil{
			t.Fatalf("confirmation did not reclassify the superseded linked version: %v",err)
		}
		var retained int
		if err:=f.pool.QueryRow(f.ctx,`SELECT count(*) FROM timetable_entries
			WHERE teacher_subject_assignment_id=$1 AND timetable_version_id=$2`,
			f.assignmentID,linkedVersionID).Scan(&retained);err!=nil{
			t.Fatalf("verify immutable linked row retained: %v",err)
		}
		if retained!=1{t.Fatalf("linked immutable rows retained=%d; want 1",retained)}
	})
	t.Run("section override replaces the default publication",func(t *testing.T){
		f:=newV134AssignmentEndFixture(t)
		linkedVersionID:=f.addVersionedEntry(t,false,false,false)
		f.addSectionOverridePublication(t,127)
		preview,err:=NewAcademicRepository(f.pool).PreviewTeacherSubjectAssignmentDependencies(
			f.ctx,f.actorID,f.schoolID,f.assignmentID,f.today,
		)
		if err!=nil{t.Fatalf("preview section override dependency: %v",err)}
		if len(preview.Dependencies)!=1 || preview.Dependencies[0].DependencyKind!="published_superseded" {
			t.Fatalf("section override should supersede the default version: %+v",preview.Dependencies)
		}
		if _,err:=NewAcademicRepository(f.pool).EndTeacherSubjectAssignmentWithResolutions(
			f.ctx,f.actorID,f.schoolID,f.assignmentID,f.today,nil,
		);err!=nil{t.Fatalf("end assignment after section override publication: %v",err)}
		var retained int
		if err:=f.pool.QueryRow(f.ctx,`SELECT count(*) FROM timetable_entries WHERE teacher_subject_assignment_id=$1 AND timetable_version_id=$2`,f.assignmentID,linkedVersionID).Scan(&retained);err!=nil{t.Fatalf("verify default immutable row retained: %v",err)}
		if retained!=1{t.Fatalf("default immutable row count=%d; want 1",retained)}
	})
	t.Run("nonmatching selected-weekday override does not supersede the default",func(t *testing.T){
		f:=newV134AssignmentEndFixture(t)
		f.addVersionedEntry(t,false,false,false)
		f.addSectionOverridePublication(t,2) // Tuesday only; linked entry is Monday.
		preview,err:=NewAcademicRepository(f.pool).PreviewTeacherSubjectAssignmentDependencies(
			f.ctx,f.actorID,f.schoolID,f.assignmentID,f.today,
		)
		if err!=nil{t.Fatalf("preview weekday-scoped override: %v",err)}
		if len(preview.Dependencies)!=1 || preview.Dependencies[0].DependencyKind!="published_active" {
			t.Fatalf("Tuesday-only override must not replace the Monday default: %+v",preview.Dependencies)
		}
		if _,err:=NewAcademicRepository(f.pool).EndTeacherSubjectAssignmentWithResolutions(
			f.ctx,f.actorID,f.schoolID,f.assignmentID,f.today,nil,
		);err!=ErrTimetablePublishedVersionImmutable{
			t.Fatalf("end with selected Monday default error=%v; want published-version conflict",err)
		}
		requireV134DependencyConstraint(t,f.endAssignment())
	})
	t.Run("repository preview and confirmation retain superseded immutable rows",func(t *testing.T){
		f:=newV134AssignmentEndFixture(t)
		versionID:=f.addVersionedEntry(t,true,false,false)
		preview,err:=NewAcademicRepository(f.pool).PreviewTeacherSubjectAssignmentDependencies(
			f.ctx,f.actorID,f.schoolID,f.assignmentID,f.today,
		)
		if err!=nil{t.Fatalf("preview superseded published dependency: %v",err)}
		if len(preview.Dependencies)!=1 || preview.Dependencies[0].DependencyKind!="published_superseded" ||
			preview.Dependencies[0].BlocksAssignmentEnd || preview.Dependencies[0].RequiresResolution {
			t.Fatalf("superseded published dependency preview = %+v",preview.Dependencies)
		}
		if _,err:=NewAcademicRepository(f.pool).EndTeacherSubjectAssignmentWithResolutions(
			f.ctx,f.actorID,f.schoolID,f.assignmentID,f.today,nil,
		);err!=nil{t.Fatalf("end assignment with superseded immutable row: %v",err)}
		var retained int
		if err:=f.pool.QueryRow(f.ctx,`SELECT count(*) FROM timetable_entries WHERE teacher_subject_assignment_id=$1 AND timetable_version_id=$2`,f.assignmentID,versionID).Scan(&retained);err!=nil{t.Fatalf("verify superseded row retained: %v",err)}
		if retained!=1{t.Fatalf("superseded row count=%d; want 1",retained)}
	})
	t.Run("draft timetable entry is non-operational and retained",func(t *testing.T){
		f:=newV134AssignmentEndFixture(t)
		versionID:=f.addVersionedEntry(t,false,false,true)
		if err:=f.endAssignment();err!=nil{t.Fatalf("end assignment with a draft timetable row: %v",err)}
		var retained int
		if err:=f.pool.QueryRow(f.ctx,`SELECT count(*) FROM timetable_entries WHERE teacher_subject_assignment_id=$1 AND timetable_version_id=$2`,f.assignmentID,versionID).Scan(&retained);err!=nil{t.Fatalf("verify draft row retained: %v",err)}
		if retained!=1{t.Fatalf("draft timetable rows retained=%d; want 1 unchanged row",retained)}
	})
	t.Run("inconsistent publication ledger fails closed",func(t *testing.T){
		f:=newV134AssignmentEndFixture(t)
		f.addVersionedEntry(t,false,true,false)
		requireV134CheckViolation(t,f.endAssignment())
	})
}

func TestListPublishedTimetableEntriesForDatePostgresIntegration(t *testing.T) {
	f := newV134AssignmentEndFixture(t)
	versionID := f.addVersionedEntry(t, false, false, false)
	parsedToday, err := time.Parse("2006-01-02", f.todayDate)
	if err != nil {
		t.Fatalf("parse fixture school-local date: %v", err)
	}
	daysUntilMonday := (8 - int(parsedToday.Weekday())) % 7
	if daysUntilMonday == 0 {
		daysUntilMonday = 7
	}
	monday := parsedToday.AddDate(0, 0, daysUntilMonday).Format("2006-01-02")

	items, err := NewAcademicRepository(f.pool).ListPublishedTimetableEntriesForDate(
		f.ctx, f.actorID, f.schoolID, f.yearID, f.sectionID, monday,
	)
	if err != nil {
		t.Fatalf("list date-resolved published timetable entries: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("resolved Monday entries=%d; want 1: %+v", len(items), items)
	}
	if items[0].TimetableVersionID == nil || *items[0].TimetableVersionID != versionID {
		t.Fatalf("resolved entry version=%v; want %d", items[0].TimetableVersionID, versionID)
	}
	if items[0].SectionID != f.sectionID || items[0].DayOfWeek != 1 {
		t.Fatalf("resolved entry scope/day mismatch: %+v", items[0])
	}

	// An authorized school admin still receives an empty result for a date
	// whose selected published version contains no entries on that weekday.
	tuesday := parsedToday.AddDate(0, 0, (9-int(parsedToday.Weekday())+7)%7)
	if tuesday.Format("2006-01-02") == monday {
		tuesday = tuesday.AddDate(0, 0, 7)
	}
	empty, err := NewAcademicRepository(f.pool).ListPublishedTimetableEntriesForDate(
		f.ctx, f.actorID, f.schoolID, f.yearID, f.sectionID, tuesday.Format("2006-01-02"),
	)
	if err != nil {
		t.Fatalf("list date-resolved Tuesday timetable entries: %v", err)
	}
	if len(empty) != 0 {
		t.Fatalf("Tuesday entries=%d; want 0", len(empty))
	}
}


func TestV136AssignmentEndOutOfYearLegacyDependencyPostgresIntegration(t *testing.T) {
	f := newV134AssignmentEndFixture(t)
	if _, err := f.pool.Exec(f.ctx, `
		UPDATE public.academic_years
		   SET ends_on = $2::date
		 WHERE id = $1 AND school_id = $3
	`, f.yearID, f.todayDate, f.schoolID); err != nil {
		t.Fatalf("set academic-year end to the assignment end date: %v", err)
	}
	f.addLegacyEntry(t)

	preview, err := NewAcademicRepository(f.pool).PreviewTeacherSubjectAssignmentDependencies(
		f.ctx, f.actorID, f.schoolID, f.assignmentID, f.today,
	)
	if err != nil {
		t.Fatalf("preview legacy dependency with no in-year future occurrence: %v", err)
	}
	if len(preview.Dependencies) != 1 ||
		preview.Dependencies[0].DependencyKind != "out_of_year" ||
		preview.Dependencies[0].RequiresResolution ||
		preview.Dependencies[0].BlocksAssignmentEnd {
		t.Fatalf("out-of-year legacy dependency preview = %+v; want retained, non-blocking dependency", preview.Dependencies)
	}

	result, err := NewAcademicRepository(f.pool).EndTeacherSubjectAssignmentWithResolutions(
		f.ctx, f.actorID, f.schoolID, f.assignmentID, f.today, nil,
	)
	if err != nil {
		t.Fatalf("end assignment when the next legacy occurrence is outside the academic year: %v", err)
	}
	if result.RemovedEntries != 0 || result.ReplacedEntries != 0 {
		t.Fatalf("out-of-year legacy entry was changed: %+v", result)
	}
	var effectiveTo string
	if err := f.pool.QueryRow(f.ctx, `
		SELECT to_char(effective_to, 'YYYY-MM-DD')
		FROM public.teacher_subject_assignments WHERE id = $1
	`, f.assignmentID).Scan(&effectiveTo); err != nil {
		t.Fatalf("verify assignment end date: %v", err)
	}
	if effectiveTo != f.todayDate {
		t.Fatalf("assignment effective_to=%s; want %s", effectiveTo, f.todayDate)
	}
	var retained int
	if err := f.pool.QueryRow(f.ctx, `
		SELECT count(*) FROM public.timetable_entries
		WHERE teacher_subject_assignment_id = $1
	`, f.assignmentID).Scan(&retained); err != nil {
		t.Fatalf("verify legacy timetable row retained: %v", err)
	}
	if retained != 1 {
		t.Fatalf("retained legacy timetable rows=%d; want 1 unchanged row", retained)
	}
}
