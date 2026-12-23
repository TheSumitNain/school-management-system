package repository

import (
	"testing"
	"time"
)

func TestCreateRevisionFromInactivePublicationClonesAndArchivesAtomicallyPostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	repo := NewAcademicRepository(fixture.pool)

	var yearStart, yearEnd time.Time
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT starts_on, ends_on FROM public.academic_years WHERE id=$1 AND school_id=$2
	`, fixture.academicYearID, fixture.schoolID).Scan(&yearStart, &yearEnd); err != nil {
		t.Fatalf("load academic-year bounds: %v", err)
	}
	if !yearEnd.After(yearStart.AddDate(0, 0, 2)) {
		t.Skip("academic year has insufficient remaining dates to exercise a superseded revision")
	}
	start := yearStart.Format("2006-01-02")
	end := start
	source, err := repo.CreateTimetableVersion(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		AcademicYearID: fixture.academicYearID, ScopeType: "school_default", DayScopeType: "all_week",
		WeekdayMask: 127, Priority: 0, Name: "Regular",
		StartDate: &start, EndDate: &end, AutoPublish: false,
	})
	if err != nil { t.Fatalf("create source draft: %v", err) }

	timingSet, err := repo.CreateTimetableTimingSet(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID,
		fixture.academicYearID, source.ID, "Regular timings", 1)
	if err != nil { t.Fatalf("create source timing set: %v", err) }
	weekdayUpdates := make([]TimetableVersionWeekdayUpdate, 7)
	for day := 1; day <= 6; day++ {
		weekdayUpdates[day-1] = TimetableVersionWeekdayUpdate{ISOWeekday: day, DayState: "working", TimingSetID: &timingSet.ID}
	}
	weekdayUpdates[6] = TimetableVersionWeekdayUpdate{ISOWeekday: 7, DayState: "non_working"}
	if _, err := repo.SetTimetableVersionWeekdays(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID,
		fixture.academicYearID, source.ID, weekdayUpdates); err != nil {
		t.Fatalf("configure source weekdays: %v", err)
	}
	var sourcePeriodID int64
	if err := fixture.pool.QueryRow(fixture.ctx, `
		INSERT INTO public.timetable_periods
			(school_id,academic_year_id,period_number,name,starts_at,ends_at,is_break,timing_set_id)
		VALUES($1,$2,1,'Period 1','09:00','09:40',FALSE,$3) RETURNING id
	`, fixture.schoolID, fixture.academicYearID, timingSet.ID).Scan(&sourcePeriodID); err != nil {
		t.Fatalf("create source version period: %v", err)
	}

	nextStart := yearStart.AddDate(0, 0, 1)
	nextStartText := nextStart.Format("2006-01-02")
	successorEndText := nextStartText
	successor, err := repo.CreateTimetableVersion(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		AcademicYearID: fixture.academicYearID, ScopeType: "school_default", DayScopeType: "all_week",
		WeekdayMask: 127, Priority: 0, Name: "Regular next",
		StartDate: &nextStartText, EndDate: &successorEndText, AutoPublish: false,
	})
	if err != nil { t.Fatalf("create successor draft: %v", err) }

	var rootPublicationID, successorPublicationID int64
	if err := fixture.pool.QueryRow(fixture.ctx, `
		INSERT INTO public.timetable_publications
			(school_id,academic_year_id,scope_type,section_id,day_scope_type,weekday_mask,priority,
			 timetable_version_id,effective_from,published_by_principal_id,reason)
		VALUES($1,$2,'school_default',NULL,'all_week',127,0,$3,$4,$5,'test root publication')
		RETURNING id
	`, fixture.schoolID, fixture.academicYearID, source.ID, yearStart, fixture.adminPrincipalID).Scan(&rootPublicationID); err != nil {
		t.Fatalf("append source publication: %v", err)
	}
	if _, err := fixture.pool.Exec(fixture.ctx, `
		INSERT INTO public.timetable_publication_school_lineage(publication_id,school_id,predecessor_publication_id,effective_from)
		VALUES($1,$2,NULL,$3)
	`, rootPublicationID, fixture.schoolID, yearStart); err != nil {
		t.Fatalf("append source lineage root: %v", err)
	}
	if _, err := fixture.pool.Exec(fixture.ctx, `
		UPDATE public.timetable_versions SET status='published',updated_at=statement_timestamp()
		WHERE id=$1 AND school_id=$2
	`, source.ID, fixture.schoolID); err != nil {
		t.Fatalf("mark source published: %v", err)
	}

	if err := fixture.pool.QueryRow(fixture.ctx, `
		INSERT INTO public.timetable_publications
			(school_id,academic_year_id,scope_type,section_id,day_scope_type,weekday_mask,priority,
			 timetable_version_id,effective_from,supersedes_publication_id,published_by_principal_id,reason)
		VALUES($1,$2,'school_default',NULL,'all_week',127,0,$3,$4,$5,$6,'test successor publication')
		RETURNING id
	`, fixture.schoolID, fixture.academicYearID, successor.ID, nextStart, rootPublicationID, fixture.adminPrincipalID).Scan(&successorPublicationID); err != nil {
		t.Fatalf("append successor publication: %v", err)
	}
	if _, err := fixture.pool.Exec(fixture.ctx, `
		INSERT INTO public.timetable_publication_school_lineage(publication_id,school_id,predecessor_publication_id,effective_from)
		VALUES($1,$2,$3,$4)
	`, successorPublicationID, fixture.schoolID, rootPublicationID, nextStart); err != nil {
		t.Fatalf("append successor lineage: %v", err)
	}
	if _, err := fixture.pool.Exec(fixture.ctx, `
		UPDATE public.timetable_versions SET status='published',updated_at=statement_timestamp()
		WHERE id=$1 AND school_id=$2
	`, successor.ID, fixture.schoolID); err != nil {
		t.Fatalf("mark successor published: %v", err)
	}

	clone, err := repo.CreateTimetableRevisionFromInactive(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, source.ID)
	if err != nil { t.Fatalf("clone inactive timetable: %v", err) }
	wantStart := nextStart.AddDate(0, 0, 1).Format("2006-01-02")
	if clone.Status != "draft" || clone.SourceVersionID == nil || *clone.SourceVersionID != source.ID ||
		clone.StartDate == nil || *clone.StartDate != wantStart || clone.AutoPublish {
		t.Fatalf("unexpected cloned draft metadata: %+v; want start %s, source %d, auto-publish off", clone, wantStart, source.ID)
	}

	var copiedSets, copiedPeriods, copiedWeekdays, copiedEntries, archived int
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT
			(SELECT count(*) FROM public.timetable_timing_sets WHERE timetable_version_id=$1),
			(SELECT count(*) FROM public.timetable_periods p JOIN public.timetable_timing_sets ts ON ts.id=p.timing_set_id WHERE ts.timetable_version_id=$1),
			(SELECT count(*) FROM public.timetable_version_weekdays WHERE timetable_version_id=$1),
			(SELECT count(*) FROM public.timetable_entries WHERE timetable_version_id=$1),
			(SELECT count(*) FROM public.timetable_version_archives WHERE timetable_version_id=$2)
	`, clone.ID, source.ID).Scan(&copiedSets, &copiedPeriods, &copiedWeekdays, &copiedEntries, &archived); err != nil {
		t.Fatalf("verify clone row counts: %v", err)
	}
	if copiedSets != 1 || copiedPeriods != 1 || copiedWeekdays != 7 || copiedEntries != 0 || archived != 1 {
		t.Fatalf("unexpected cloned counts: sets=%d periods=%d weekdays=%d entries=%d source_archived=%d",
			copiedSets, copiedPeriods, copiedWeekdays, copiedEntries, archived)
	}
	var copiedPeriodID int64
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT p.id FROM public.timetable_periods p
		JOIN public.timetable_timing_sets ts ON ts.id=p.timing_set_id
		WHERE ts.timetable_version_id=$1
	`, clone.ID).Scan(&copiedPeriodID); err != nil {
		t.Fatalf("read cloned period: %v", err)
	}
	if copiedPeriodID == sourcePeriodID {
		t.Fatalf("clone reused original period ID %d; period identities must be independent", sourcePeriodID)
	}
	listed, err := repo.ListTimetableVersions(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, fixture.academicYearID)
	if err != nil { t.Fatalf("list versions after clone: %v", err) }
	for _, item := range listed {
		if item.ID == source.ID {
			t.Fatal("archived source is still present in the Versions list")
		}
	}
	foundClone := false
	for _, item := range listed { if item.ID == clone.ID { foundClone = true } }
	if !foundClone { t.Fatal("new cloned draft is missing from the Versions list") }

	var originalPublicationCount int
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT count(*) FROM public.timetable_publications WHERE id IN ($1,$2)
	`, rootPublicationID, successorPublicationID).Scan(&originalPublicationCount); err != nil {
		t.Fatalf("verify original publication ledger: %v", err)
	}
	if originalPublicationCount != 2 {
		t.Fatalf("original append-only publication rows=%d, want 2", originalPublicationCount)
	}
	if _, err := repo.CreateTimetableRevisionFromInactive(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, successor.ID); !errors.Is(err, ErrTimetableRevisionBlocked) {
		t.Fatalf("copying the current publication error=%v, want ErrTimetableRevisionBlocked", err)
	}
	var successorArchived int
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT count(*) FROM public.timetable_version_archives
		WHERE school_id=$1 AND timetable_version_id=$2
	`, fixture.schoolID, successor.ID).Scan(&successorArchived); err != nil {
		t.Fatalf("verify current publication remains unarchived: %v", err)
	}
	if successorArchived != 0 {
		t.Fatalf("current publication was archived after rejected clone: count=%d", successorArchived)
	}
}
