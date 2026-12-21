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

	var firstStart,firstEnd string
	if err:=fixture.pool.QueryRow(ctx,`
		SELECT to_char(starts_on,'YYYY-MM-DD'),to_char(ends_on,'YYYY-MM-DD')
		FROM public.academic_years WHERE id=$1 AND school_id=$2
	`,fixture.academicYearID,fixture.schoolID).Scan(&firstStart,&firstEnd);err!=nil {
		t.Fatalf("load first academic year bounds: %v",err)
	}
	var nextStart,nextEnd string
	if err:=fixture.pool.QueryRow(ctx,`
		SELECT to_char(($1::date+1),'YYYY-MM-DD'),
		       to_char(($1::date+1+INTERVAL '1 year'-INTERVAL '1 day')::date,'YYYY-MM-DD')
	`,firstEnd).Scan(&nextStart,&nextEnd);err!=nil {
		t.Fatalf("calculate next academic year bounds: %v",err)
	}
	yearName:=fmt.Sprintf("V152 cross-year %d",time.Now().UnixNano())
	var nextYearID int64
	if err:=fixture.pool.QueryRow(ctx,`
		INSERT INTO public.academic_years(school_id,name,starts_on,ends_on,status,is_current)
		VALUES($1,$2,$3::date,$4::date,'planned',FALSE)
		RETURNING id
	`,fixture.schoolID,yearName,nextStart,nextEnd).Scan(&nextYearID);err!=nil {
		t.Fatalf("create next academic year: %v",err)
	}

	firstVersion,err:=repo.CreateTimetableVersion(ctx,fixture.adminPrincipalID,fixture.schoolID,CreateTimetableVersionInput{
		AcademicYearID:fixture.academicYearID,ScopeType:"school_default",DayScopeType:"all_week",
		WeekdayMask:127,Priority:0,Name:yearName+" first",
		StartDate:&firstStart,EndDate:&firstEnd,
	})
	if err!=nil { t.Fatalf("create first-year timetable version: %v",err) }
	secondVersion,err:=repo.CreateTimetableVersion(ctx,fixture.adminPrincipalID,fixture.schoolID,CreateTimetableVersionInput{
		AcademicYearID:nextYearID,ScopeType:"school_default",DayScopeType:"all_week",
		WeekdayMask:127,Priority:0,Name:yearName+" second",
		StartDate:&nextStart,EndDate:&nextEnd,
	})
	if err!=nil { t.Fatalf("create next-year timetable version: %v",err) }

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
	`,fixture.schoolID,fixture.academicYearID,firstVersion.ID,firstStart,fixture.adminPrincipalID).Scan(&firstPublicationID);err!=nil {
		t.Fatalf("insert first academic-year publication: %v",err)
	}
	if _,err:=tx.Exec(ctx,`
		INSERT INTO public.timetable_publication_school_lineage(publication_id,school_id,predecessor_publication_id,effective_from)
		VALUES($1,$2,NULL,$3::date)
	`,firstPublicationID,fixture.schoolID,firstStart);err!=nil {
		t.Fatalf("insert global lineage root: %v",err)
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
	`,fixture.schoolID,nextYearID,secondVersion.ID,nextStart,fixture.adminPrincipalID).Scan(&secondPublicationID);err!=nil {
		t.Fatalf("insert next academic-year publication: %v",err)
	}
	if _,err:=tx.Exec(ctx,`
		INSERT INTO public.timetable_publication_school_lineage(publication_id,school_id,predecessor_publication_id,effective_from)
		VALUES($1,$2,$3,$4::date)
	`,secondPublicationID,fixture.schoolID,firstPublicationID,nextStart);err!=nil {
		t.Fatalf("append next academic-year global predecessor: %v",err)
	}
	if _,err:=tx.Exec(ctx,`
		UPDATE public.timetable_versions SET status='published',updated_by_principal_id=$2,updated_at=statement_timestamp()
		WHERE id=$1 AND school_id=$3 AND status='draft'
	`,secondVersion.ID,fixture.adminPrincipalID,fixture.schoolID);err!=nil {
		t.Fatalf("mark next-year version published: %v",err)
	}
	if err:=tx.Commit(ctx);err!=nil { t.Fatalf("commit cross-year lineage: %v",err) }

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
	`,fixture.schoolID,nextStart).Scan(&selectedPublicationID,&selectedVersionID,&selectedYearID);err!=nil {
		t.Fatalf("resolve global chain tip on next academic-year start: %v",err)
	}
	if selectedPublicationID!=secondPublicationID || selectedVersionID!=secondVersion.ID || selectedYearID!=nextYearID {
		t.Fatalf("global resolver selected publication=%d version=%d year=%d; want publication=%d version=%d year=%d",
			selectedPublicationID,selectedVersionID,selectedYearID,secondPublicationID,secondVersion.ID,nextYearID)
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
