package repository

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestV152GlobalPublicationLineageCrossesAcademicYearBoundaryPostgresIntegration(t *testing.T) {
	fixture:=newStaffLeaveIntegrationFixture(t)
	ctx,cancel:=context.WithTimeout(context.WithoutCancel(fixture.ctx),45*time.Second)
	defer cancel()
	repo:=NewAcademicRepository(fixture.pool)

	var schoolToday string
	if err:=fixture.pool.QueryRow(ctx,`
		SELECT to_char((CURRENT_TIMESTAMP AT TIME ZONE timezone)::date,'YYYY-MM-DD')
		FROM public.schools WHERE id=$1
	`,fixture.schoolID).Scan(&schoolToday);err!=nil {
		t.Fatalf("load school-local today for cross-year fixture: %v",err)
	}
	// Use two adjacent historical academic years. V88 correctly rejects
	// recurring timetable entries whose teacher assignment starts in the
	// future, so both year-owned assignments must already be effective today.
	var firstStart,firstEnd,secondStart,secondAcademicYearEnd string
	if err:=fixture.pool.QueryRow(ctx,`
		SELECT to_char(($1::date-INTERVAL '2 years')::date,'YYYY-MM-DD'),
		       to_char(($1::date-INTERVAL '1 year'-INTERVAL '1 day')::date,'YYYY-MM-DD'),
		       to_char(($1::date-INTERVAL '1 year')::date,'YYYY-MM-DD'),
		       to_char($1::date,'YYYY-MM-DD')
	`,schoolToday).Scan(&firstStart,&firstEnd,&secondStart,&secondAcademicYearEnd);err!=nil {
		t.Fatalf("calculate adjacent historical academic-year bounds: %v",err)
	}
	yearName:=fmt.Sprintf("V152 cross-year %d",time.Now().UnixNano())
	var firstYearID,secondYearID int64
	if err:=fixture.pool.QueryRow(ctx,`
		INSERT INTO public.academic_years(school_id,name,starts_on,ends_on,status,is_current)
		VALUES($1,$2,$3::date,$4::date,'planned',FALSE)
		RETURNING id
	`,fixture.schoolID,yearName+" previous",firstStart,firstEnd).Scan(&firstYearID);err!=nil {
		t.Fatalf("create previous academic year: %v",err)
	}
	if err:=fixture.pool.QueryRow(ctx,`
		INSERT INTO public.academic_years(school_id,name,starts_on,ends_on,status,is_current)
		VALUES($1,$2,$3::date,$4::date,'planned',FALSE)
		RETURNING id
	`,fixture.schoolID,yearName+" successor",secondStart,secondAcademicYearEnd).Scan(&secondYearID);err!=nil {
		t.Fatalf("create successor academic year: %v",err)
	}

	firstVersion,err:=repo.CreateTimetableVersion(ctx,fixture.adminPrincipalID,fixture.schoolID,CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID:firstYearID,ScopeType:"school_default",DayScopeType:"all_week",
		WeekdayMask:127,Priority:0,Name:yearName+" first",
		StartDate:&firstStart,EndDate:&firstEnd,
	})
	if err!=nil { t.Fatalf("create first-year timetable version: %v",err) }
	secondConfiguredEnd := secondStart
	if parsed, parseErr := time.Parse("2006-01-02", secondStart); parseErr != nil {
		t.Fatalf("parse successor academic-year start: %v", parseErr)
	} else {
		secondConfiguredEnd = parsed.AddDate(0, 0, 30).Format("2006-01-02")
	}
	secondVersion,err:=repo.CreateTimetableVersion(ctx,fixture.adminPrincipalID,fixture.schoolID,CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID:secondYearID,ScopeType:"school_default",DayScopeType:"all_week",
		WeekdayMask:127,Priority:0,Name:yearName+" second",
		StartDate:&secondStart,EndDate:&secondConfiguredEnd,
	})
	if err!=nil { t.Fatalf("create successor-year timetable version: %v",err) }

	// Build real versioned recurring entries in both academic years. The
	// operational resolver must select the matching version before the
	// boundary, reject the old year's entry after the boundary, and never
	// revive a legacy entry after the successor's configured End Date.
	var classID, subjectID, teacherRoleID int64
	if err:=fixture.pool.QueryRow(ctx,`INSERT INTO public.classes(school_id,name) VALUES($1,$2) RETURNING id`,
		fixture.schoolID,yearName+" class").Scan(&classID);err!=nil { t.Fatalf("create cross-year class: %v",err) }
	if err:=fixture.pool.QueryRow(ctx,`INSERT INTO public.subjects(school_id,name) VALUES($1,$2) RETURNING id`,
		fixture.schoolID,yearName+" subject").Scan(&subjectID);err!=nil { t.Fatalf("create cross-year subject: %v",err) }
	if err:=fixture.pool.QueryRow(ctx,`SELECT id FROM public.roles WHERE school_id=$1 AND principal_type='staff'
		AND scope_type='school' AND role_key='teacher' AND is_system=TRUE`,fixture.schoolID).Scan(&teacherRoleID);err!=nil {
		t.Fatalf("load Teacher role: %v",err)
	}
	if _,err:=fixture.pool.Exec(ctx,`UPDATE public.staff_profiles
		SET staff_type='teaching',joining_date=$3::date
		WHERE principal_id=$1 AND school_id=$2`,fixture.staffPrincipalID,fixture.schoolID,firstStart);err!=nil {
		t.Fatalf("align integration teacher profile with first academic year: %v",err)
	}
	if _,err:=fixture.pool.Exec(ctx,`INSERT INTO public.principal_roles(principal_id,role_id,assigned_by)
		VALUES($1,$2,$3) ON CONFLICT DO NOTHING`,fixture.staffPrincipalID,teacherRoleID,fixture.adminPrincipalID);err!=nil {
		t.Fatalf("ensure integration teacher role: %v",err)
	}
	createOperationalEntry := func(yearID,versionID int64, label string, legacy bool) (int64,string) {
		t.Helper()
		var yearStartDate string
		if err:=fixture.pool.QueryRow(ctx,`SELECT to_char(starts_on,'YYYY-MM-DD') FROM public.academic_years WHERE id=$1 AND school_id=$2`,
			yearID,fixture.schoolID).Scan(&yearStartDate);err!=nil { t.Fatalf("load %s academic-year start: %v",label,err) }
		startDate,err:=time.Parse("2006-01-02",yearStartDate)
		if err!=nil { t.Fatalf("parse %s academic-year start: %v",label,err) }
		monday:=startDate.AddDate(0,0,(int(time.Monday)-int(startDate.Weekday())+7)%7).Format("2006-01-02")
		var sectionID,timingSetID,periodID,assignmentID,entryID int64
		if err:=fixture.pool.QueryRow(ctx,`INSERT INTO public.sections(school_id,academic_year_id,class_id,name)
			VALUES($1,$2,$3,$4) RETURNING id`,fixture.schoolID,yearID,classID,label).Scan(&sectionID);err!=nil {
			t.Fatalf("create %s section: %v",label,err)
		}
		if !legacy {
			if err:=fixture.pool.QueryRow(ctx,`INSERT INTO public.timetable_timing_sets
				(school_id,academic_year_id,timetable_version_id,name,sort_order,created_by_principal_id)
				VALUES($1,$2,$3,$4,1,$5) RETURNING id`,fixture.schoolID,yearID,versionID,label+" timing",fixture.adminPrincipalID).Scan(&timingSetID);err!=nil {
				t.Fatalf("create %s timing set: %v",label,err)
			}
			if _,err:=fixture.pool.Exec(ctx,`UPDATE public.timetable_version_weekdays
				SET day_state=CASE WHEN iso_weekday=1 THEN 'working' ELSE 'non_working' END,
				    timing_set_id=CASE WHEN iso_weekday=1 THEN $4::bigint ELSE NULL END,
				    updated_by_principal_id=$5,updated_at=statement_timestamp()
				WHERE school_id=$1 AND academic_year_id=$2 AND timetable_version_id=$3`,
				fixture.schoolID,yearID,versionID,timingSetID,fixture.adminPrincipalID);err!=nil {
				t.Fatalf("configure %s weekdays: %v",label,err)
			}
		}
		periodTimingSetID:=any(timingSetID)
		if legacy { periodTimingSetID=nil }
		if err:=fixture.pool.QueryRow(ctx,`INSERT INTO public.timetable_periods
			(school_id,academic_year_id,period_number,name,starts_at,ends_at,timing_set_id)
			VALUES($1,$2,1,$3,TIME '09:00',TIME '09:40',$4) RETURNING id`,
			fixture.schoolID,yearID,label+" period",periodTimingSetID).Scan(&periodID);err!=nil {
			t.Fatalf("create %s period: %v",label,err)
		}
		if err:=fixture.pool.QueryRow(ctx,`INSERT INTO public.teacher_subject_assignments
			(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id,effective_from)
			VALUES($1,$2,$3,$4,$5,$6,$7::date) RETURNING id`,
			fixture.schoolID,yearID,sectionID,subjectID,fixture.staffPrincipalID,fixture.adminPrincipalID,yearStartDate).Scan(&assignmentID);err!=nil {
			t.Fatalf("create %s teacher assignment: %v",label,err)
		}
		var entryVersion any=versionID
		if legacy { entryVersion=nil }
		if err:=fixture.pool.QueryRow(ctx,`INSERT INTO public.timetable_entries
			(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,teacher_subject_assignment_id,
			 period_id,day_of_week,timetable_version_id,created_by_principal_id,updated_by_principal_id)
			VALUES($1,$2,$3,$4,$5,$6,$7,1,$8,$9,$9) RETURNING id`,
			fixture.schoolID,yearID,sectionID,subjectID,fixture.staffPrincipalID,assignmentID,periodID,entryVersion,fixture.adminPrincipalID).Scan(&entryID);err!=nil {
			t.Fatalf("create %s timetable entry: %v",label,err)
		}
		return entryID,monday
	}
	firstEntryID,firstMonday:=createOperationalEntry(firstYearID,firstVersion.ID,"first-year",false)
	secondEntryID,secondMonday:=createOperationalEntry(secondYearID,secondVersion.ID,"next-year",false)
	legacyEntryID,_:=createOperationalEntry(secondYearID,secondVersion.ID,"next-year-legacy",true)

	tx,err:=fixture.pool.Begin(ctx)
	if err!=nil { t.Fatalf("begin cross-year publication transaction: %v",err) }
	defer func(){ _=tx.Rollback(ctx) }()
	if err:=lockAcademicScheduleWrite(ctx,tx,fixture.schoolID);err!=nil { t.Fatalf("lock school publication chain: %v",err) }

	var firstPublicationID int64
	if err:=tx.QueryRow(ctx,`
		INSERT INTO public.timetable_publications(
			school_id,academic_year_id,scope_type,section_id,day_scope_type,weekday_mask,
			priority,timetable_version_id,effective_from,supersedes_publication_id,
			published_by_principal_id,reason
		) VALUES($1,$2,'school_default',NULL,'all_week',127,0,$3,$4::date,NULL,$5,'cross-year lineage first publication')
		RETURNING id
	`,fixture.schoolID,firstYearID,firstVersion.ID,firstStart,fixture.adminPrincipalID).Scan(&firstPublicationID);err!=nil {
		t.Fatalf("insert first academic-year publication: %v",err)
	}
	if _,err:=tx.Exec(ctx,`
		INSERT INTO public.timetable_publication_school_lineage(publication_id,school_id,predecessor_publication_id,effective_from)
		VALUES($1,$2,NULL,$3::date)
	`,firstPublicationID,fixture.schoolID,firstStart);err!=nil {
		t.Fatalf("insert global lineage root: %v",err)
	}
	if err:=appendTimetablePublicationLifecycleFixture(ctx,tx,fixture.schoolID,firstPublicationID);err!=nil {
		t.Fatalf("append first-year publication lifecycle event: %v",err)
	}
	if _,err:=tx.Exec(ctx,`
		UPDATE public.timetable_versions SET status='published',updated_by_principal_id=$2,updated_at=statement_timestamp()
		WHERE id=$1 AND school_id=$3 AND status='draft'
	`,firstVersion.ID,fixture.adminPrincipalID,fixture.schoolID);err!=nil {
		t.Fatalf("mark first version published: %v",err)
	}

	var secondPublicationID int64
	if err:=tx.QueryRow(ctx,`
		INSERT INTO public.timetable_publications(
			school_id,academic_year_id,scope_type,section_id,day_scope_type,weekday_mask,
			priority,timetable_version_id,effective_from,supersedes_publication_id,
			published_by_principal_id,reason
		) VALUES($1,$2,'school_default',NULL,'all_week',127,0,$3,$4::date,NULL,$5,'cross-year lineage successor')
		RETURNING id
	`,fixture.schoolID,secondYearID,secondVersion.ID,secondStart,fixture.adminPrincipalID).Scan(&secondPublicationID);err!=nil {
		t.Fatalf("insert next academic-year publication: %v",err)
	}
	if _,err:=tx.Exec(ctx,`
		INSERT INTO public.timetable_publication_school_lineage(publication_id,school_id,predecessor_publication_id,effective_from)
		VALUES($1,$2,$3,$4::date)
	`,secondPublicationID,fixture.schoolID,firstPublicationID,secondStart);err!=nil {
		t.Fatalf("append next academic-year global predecessor: %v",err)
	}
	if err:=appendTimetablePublicationLifecycleFixture(ctx,tx,fixture.schoolID,secondPublicationID);err!=nil {
		t.Fatalf("append next-year publication lifecycle event: %v",err)
	}
	if _,err:=tx.Exec(ctx,`
		UPDATE public.timetable_versions SET status='published',updated_by_principal_id=$2,updated_at=statement_timestamp()
		WHERE id=$1 AND school_id=$3 AND status='draft'
	`,secondVersion.ID,fixture.adminPrincipalID,fixture.schoolID);err!=nil {
		t.Fatalf("mark next-year version published: %v",err)
	}
	if err:=tx.Commit(ctx);err!=nil { t.Fatalf("commit cross-year lineage: %v",err) }

	assertOperational := func(entryID int64, date string, want bool, label string) {
		t.Helper()
		var got bool
		if err:=fixture.pool.QueryRow(ctx,`SELECT public.v135_timetable_entry_is_operational_on_date($1,$2,$3::date)`,
			fixture.schoolID,entryID,date).Scan(&got);err!=nil {
			t.Fatalf("%s operational resolver: %v",label,err)
		}
		if got!=want { t.Fatalf("%s operational=%t; want %t (entry=%d date=%s)",label,got,want,entryID,date) }
	}
	assertOperational(firstEntryID,firstMonday,true,"first-year entry before transition")
	assertOperational(secondEntryID,secondMonday,true,"next-year entry after transition")
	assertOperational(firstEntryID,secondMonday,false,"previous-year entry after transition")
	assertOperational(legacyEntryID,secondMonday,false,"legacy entry while successor publication is active")
	parsedSecondEnd,err:=time.Parse("2006-01-02",secondConfiguredEnd)
	if err!=nil { t.Fatalf("parse successor configured end date: %v",err) }
	expired:=parsedSecondEnd.AddDate(0,0,1).Format("2006-01-02")
	assertOperational(secondEntryID,expired,false,"successor entry after configured expiry")
	assertOperational(legacyEntryID,expired,false,"legacy entry must not return after successor expiry")

	var rootCount,lineageCount int
	if err:=fixture.pool.QueryRow(ctx,`
		SELECT count(*) FILTER(WHERE predecessor_publication_id IS NULL)::integer,count(*)::integer
		FROM public.timetable_publication_school_lineage WHERE school_id=$1
	`,fixture.schoolID).Scan(&rootCount,&lineageCount);err!=nil {
		t.Fatalf("verify global chain cardinality: %v",err)
	}
	if rootCount!=1 || lineageCount!=2 {
		t.Fatalf("global lineage roots=%d rows=%d; want one root and two rows",rootCount,lineageCount)
	}
	var selectedPublicationID,selectedVersionID,selectedYearID int64
	if err:=fixture.pool.QueryRow(ctx,`
		SELECT p.id,p.timetable_version_id,p.academic_year_id
		FROM public.timetable_publication_school_lineage l
		JOIN public.timetable_publications p ON p.id=l.publication_id AND p.school_id=l.school_id
		WHERE l.school_id=$1 AND l.effective_from<=$2::date
		ORDER BY l.effective_from DESC,l.publication_id DESC LIMIT 1
	`,fixture.schoolID,secondStart).Scan(&selectedPublicationID,&selectedVersionID,&selectedYearID);err!=nil {
		t.Fatalf("resolve global chain tip on next academic-year start: %v",err)
	}
	if selectedPublicationID!=secondPublicationID || selectedVersionID!=secondVersion.ID || selectedYearID!=secondYearID {
		t.Fatalf("global resolver selected publication=%d version=%d year=%d; want publication=%d version=%d year=%d",
			selectedPublicationID,selectedVersionID,selectedYearID,secondPublicationID,secondVersion.ID,secondYearID)
	}
	var predecessorID int64
	if err:=fixture.pool.QueryRow(ctx,`
		SELECT predecessor_publication_id FROM public.timetable_publication_school_lineage
		WHERE publication_id=$1 AND school_id=$2
	`,secondPublicationID,fixture.schoolID).Scan(&predecessorID);err!=nil {
		t.Fatalf("read cross-year predecessor: %v",err)
	}
	if predecessorID!=firstPublicationID {
		t.Fatalf("next-year predecessor=%d; want previous academic-year publication %d",predecessorID,firstPublicationID)
	}
}
