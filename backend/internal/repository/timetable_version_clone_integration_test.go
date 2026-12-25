package repository

import (
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestCreateRevisionFromInactivePublicationClonesAndArchivesAtomicallyPostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	ctx := fixture.ctx
	repo := NewAcademicRepository(fixture.pool)

	var academicYearID int64
	var yearStart, yearEnd time.Time
	if err := fixture.pool.QueryRow(ctx, `
		INSERT INTO public.academic_years(school_id,name,starts_on,ends_on,status)
		VALUES($1,'Inactive timetable clone test year',CURRENT_DATE - 30,CURRENT_DATE + 335,'active')
		RETURNING id,starts_on,ends_on
	`, fixture.schoolID).Scan(&academicYearID, &yearStart, &yearEnd); err != nil {
		t.Fatalf("create active timetable test year: %v", err)
	}
	if !yearEnd.After(yearStart.AddDate(0, 0, 2)) {
		t.Skip("academic year has insufficient dates to exercise a superseded revision")
	}

	suffix := fmt.Sprint(time.Now().UnixNano() % 1_000_000_000)
	var classID, sectionID, subjectID, teacherID, assignmentID, teacherRoleID int64
	tx, err := fixture.pool.Begin(ctx)
	if err != nil { t.Fatalf("begin allocation fixture: %v", err) }
	defer func() { _ = tx.Rollback(ctx) }()
	if err := tx.QueryRow(ctx, `
		INSERT INTO public.classes(school_id,name) VALUES($1,$2) RETURNING id
	`, fixture.schoolID, "Clone Class "+suffix).Scan(&classID); err != nil {
		t.Fatalf("create class: %v", err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO public.sections(school_id,academic_year_id,class_id,name) VALUES($1,$2,$3,'A') RETURNING id
	`, fixture.schoolID, academicYearID, classID).Scan(&sectionID); err != nil {
		t.Fatalf("create section: %v", err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO public.subjects(school_id,name) VALUES($1,$2) RETURNING id
	`, fixture.schoolID, "Clone Subject "+suffix).Scan(&subjectID); err != nil {
		t.Fatalf("create subject: %v", err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO public.users(school_id,username,password_hash,status)
		VALUES($1,$2,'integration-password-hash','active') RETURNING principal_id
	`, fixture.schoolID, "clone-teacher-"+suffix).Scan(&teacherID); err != nil {
		t.Fatalf("create teacher user: %v", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO public.staff_profiles(principal_id,school_id,employee_code,full_name,designation,mobile_number,staff_type,employment_status)
		VALUES($1,$2,$3,'Clone Integration Teacher','Teacher','9876543290','teaching','active')
	`, teacherID, fixture.schoolID, "CL-"+suffix); err != nil {
		t.Fatalf("create teacher profile: %v", err)
	}
	if err := tx.QueryRow(ctx, `
		SELECT id FROM public.roles
		WHERE school_id=$1 AND principal_type='staff' AND scope_type='school'
		  AND role_key='teacher' AND is_system=TRUE
	`, fixture.schoolID).Scan(&teacherRoleID); err != nil {
		t.Fatalf("load teacher role: %v", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO public.principal_roles(principal_id,role_id,assigned_by) VALUES($1,$2,$3)
	`, teacherID, teacherRoleID, fixture.adminPrincipalID); err != nil {
		t.Fatalf("assign teacher role: %v", err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO public.teacher_subject_assignments
			(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id,effective_from,effective_to)
		VALUES($1,$2,$3,$4,$5,$6,(CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata')::date,NULL)
		RETURNING id
	`, fixture.schoolID, academicYearID, sectionID, subjectID, teacherID, fixture.adminPrincipalID).Scan(&assignmentID); err != nil {
		t.Fatalf("create teacher subject assignment: %v", err)
	}
	if err := tx.Commit(ctx); err != nil { t.Fatalf("commit allocation fixture: %v", err) }

	start := yearStart.Format("2006-01-02")
	end := start
	source, err := repo.CreateTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID: academicYearID, ScopeType: "school_default", DayScopeType: "all_week",
		WeekdayMask: 127, Priority: 0, Name: "Regular",
		StartDate: &start, EndDate: &end, AutoPublish: false,
	})
	if err != nil { t.Fatalf("create source draft: %v", err) }
	timingSet, err := repo.CreateTimetableTimingSet(ctx, fixture.adminPrincipalID, fixture.schoolID,
		academicYearID, source.ID, "Regular timings", 1)
	if err != nil { t.Fatalf("create source timing set: %v", err) }
	secondTimingSet, err := repo.CreateTimetableTimingSet(ctx, fixture.adminPrincipalID, fixture.schoolID,
		academicYearID, source.ID, "Second timings", 2)
	if err != nil { t.Fatalf("create second source timing set: %v", err) }

	weekdayUpdates := make([]TimetableVersionWeekdayUpdate, 7)
	for day := 1; day <= 7; day++ {
		state := "non_working"
		var setID *int64
		if day == 1 { state = "working"; setID = &timingSet.ID }
		if day == 2 { state = "working"; setID = &secondTimingSet.ID }
		weekdayUpdates[day-1] = TimetableVersionWeekdayUpdate{ISOWeekday: day, DayState: state, TimingSetID: setID}
	}
	if _, err := repo.SetTimetableVersionWeekdays(ctx, fixture.adminPrincipalID, fixture.schoolID,
		academicYearID, source.ID, weekdayUpdates); err != nil {
		t.Fatalf("configure source weekdays: %v", err)
	}
	sourcePeriod, err := repo.SaveTimetableTimingSetPeriod(ctx, fixture.adminPrincipalID, fixture.schoolID,
		0, academicYearID, source.ID, timingSet.ID, 1, "Period 1", "09:00", "09:40", false)
	if err != nil { t.Fatalf("create source period: %v", err) }
	sourceEntry, err := repo.SaveTimetableVersionEntry(ctx, fixture.adminPrincipalID, fixture.schoolID,
		0, academicYearID, source.ID, sectionID, assignmentID, sourcePeriod.ID, 1, nil)
	if err != nil { t.Fatalf("create source allocation: %v", err) }
	secondSourcePeriod, err := repo.SaveTimetableTimingSetPeriod(ctx, fixture.adminPrincipalID, fixture.schoolID,
		0, academicYearID, source.ID, secondTimingSet.ID, 1, "Second Period 1", "10:00", "10:40", false)
	if err != nil { t.Fatalf("create second source period: %v", err) }
	secondSourceEntry, err := repo.SaveTimetableVersionEntry(ctx, fixture.adminPrincipalID, fixture.schoolID,
		0, academicYearID, source.ID, sectionID, assignmentID, secondSourcePeriod.ID, 2, nil)
	if err != nil { t.Fatalf("create second source allocation: %v", err) }

	nextStart := yearStart.AddDate(0, 0, 1)
	nextStartText := nextStart.Format("2006-01-02")
	successor, err := repo.CreateTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID: academicYearID, ScopeType: "school_default", DayScopeType: "all_week",
		WeekdayMask: 127, Priority: 0, Name: "Regular next",
		StartDate: &nextStartText, EndDate: &nextStartText, AutoPublish: false,
	})
	if err != nil { t.Fatalf("create successor draft: %v", err) }

	pubTx, err := fixture.pool.Begin(ctx)
	if err != nil { t.Fatalf("begin publication chain fixture: %v", err) }
	defer func() { _ = pubTx.Rollback(ctx) }()
	if err := lockAcademicScheduleWrite(ctx, pubTx, fixture.schoolID); err != nil {
		t.Fatalf("lock publication chain fixture: %v", err)
	}
	var rootPublicationID, successorPublicationID int64
	if err := pubTx.QueryRow(ctx, `
		INSERT INTO public.timetable_publications
			(school_id,academic_year_id,scope_type,section_id,day_scope_type,weekday_mask,priority,
			 timetable_version_id,effective_from,published_by_principal_id,reason)
		VALUES($1,$2,'school_default',NULL,'all_week',127,0,$3,$4,$5,'test root publication')
		RETURNING id
	`, fixture.schoolID, academicYearID, source.ID, yearStart, fixture.adminPrincipalID).Scan(&rootPublicationID); err != nil {
		t.Fatalf("append source publication: %v", err)
	}
	if _, err := pubTx.Exec(ctx, `
		INSERT INTO public.timetable_publication_school_lineage(publication_id,school_id,predecessor_publication_id,effective_from)
		VALUES($1,$2,NULL,$3)
	`, rootPublicationID, fixture.schoolID, yearStart); err != nil {
		t.Fatalf("append source lineage root: %v", err)
	}
	if err := pubTx.QueryRow(ctx, `
		INSERT INTO public.timetable_publications
			(school_id,academic_year_id,scope_type,section_id,day_scope_type,weekday_mask,priority,
			 timetable_version_id,effective_from,supersedes_publication_id,published_by_principal_id,reason)
		VALUES($1,$2,'school_default',NULL,'all_week',127,0,$3,$4,$5,$6,'test successor publication')
		RETURNING id
	`, fixture.schoolID, academicYearID, successor.ID, nextStart, rootPublicationID, fixture.adminPrincipalID).Scan(&successorPublicationID); err != nil {
		t.Fatalf("append successor publication: %v", err)
	}
	if _, err := pubTx.Exec(ctx, `
		INSERT INTO public.timetable_publication_school_lineage(publication_id,school_id,predecessor_publication_id,effective_from)
		VALUES($1,$2,$3,$4)
	`, successorPublicationID, fixture.schoolID, rootPublicationID, nextStart); err != nil {
		t.Fatalf("append successor lineage: %v", err)
	}
	if _, err := pubTx.Exec(ctx, `
		UPDATE public.timetable_versions SET status='published',updated_by_principal_id=$2,updated_at=statement_timestamp()
		WHERE school_id=$3 AND id=ANY($1::bigint[])
	`, []int64{source.ID, successor.ID}, fixture.adminPrincipalID, fixture.schoolID); err != nil {
		t.Fatalf("mark source and successor published: %v", err)
	}
	if err := pubTx.Commit(ctx); err != nil { t.Fatalf("commit publication chain fixture: %v", err) }

	clone, err := repo.CreateTimetableRevisionFromInactive(ctx, fixture.adminPrincipalID, fixture.schoolID, source.ID)
	if err != nil { t.Fatalf("clone inactive timetable: %v", err) }
	wantStart := nextStart.AddDate(0, 0, 1).Format("2006-01-02")
	if clone.Status != "draft" || clone.SourceVersionID == nil || *clone.SourceVersionID != source.ID ||
		clone.StartDate == nil || *clone.StartDate != wantStart || clone.EndDate == nil || *clone.EndDate != wantStart || clone.AutoPublish {
		t.Fatalf("unexpected cloned draft metadata: %+v; want date %s, source %d, auto-publish off", clone, wantStart, source.ID)
	}

	var copiedSets, copiedPeriods, copiedWeekdays, copiedEntries, archived int
	if err := fixture.pool.QueryRow(ctx, `
		SELECT
			(SELECT count(*) FROM public.timetable_timing_sets WHERE timetable_version_id=$1),
			(SELECT count(*) FROM public.timetable_periods p JOIN public.timetable_timing_sets ts ON ts.id=p.timing_set_id WHERE ts.timetable_version_id=$1),
			(SELECT count(*) FROM public.timetable_version_weekdays WHERE timetable_version_id=$1),
			(SELECT count(*) FROM public.timetable_entries WHERE timetable_version_id=$1),
			(SELECT count(*) FROM public.timetable_version_archives WHERE timetable_version_id=$2)
	`, clone.ID, source.ID).Scan(&copiedSets, &copiedPeriods, &copiedWeekdays, &copiedEntries, &archived); err != nil {
		t.Fatalf("verify clone row counts: %v", err)
	}
	if copiedSets != 2 || copiedPeriods != 2 || copiedWeekdays != 7 || copiedEntries != 2 || archived != 1 {
		t.Fatalf("unexpected cloned counts: sets=%d periods=%d weekdays=%d entries=%d source_archived=%d",
			copiedSets, copiedPeriods, copiedWeekdays, copiedEntries, archived)
	}
	var mappedWeekdays int
	if err := fixture.pool.QueryRow(ctx, `
		SELECT count(*)
		FROM public.timetable_version_weekdays w
		JOIN public.timetable_timing_sets ts ON ts.id=w.timing_set_id
		WHERE w.timetable_version_id=$1
		  AND ((w.iso_weekday=1 AND ts.name='Regular timings')
		    OR (w.iso_weekday=2 AND ts.name='Second timings'))
	`, clone.ID).Scan(&mappedWeekdays); err != nil {
		t.Fatalf("verify cloned weekday-to-timing-set mappings: %v", err)
	}
	if mappedWeekdays != 2 { t.Fatalf("cloned weekday timing-set mappings=%d, want 2", mappedWeekdays) }
	var mappedEntries int
	if err := fixture.pool.QueryRow(ctx, `
		SELECT count(*)
		FROM public.timetable_entries e
		JOIN public.timetable_periods p ON p.id=e.period_id
		JOIN public.timetable_timing_sets ts ON ts.id=p.timing_set_id
		WHERE e.timetable_version_id=$1
		  AND ((e.day_of_week=1 AND ts.name='Regular timings')
		    OR (e.day_of_week=2 AND ts.name='Second timings'))
	`, clone.ID).Scan(&mappedEntries); err != nil {
		t.Fatalf("verify cloned entries retain their timing-set mappings: %v", err)
	}
	if mappedEntries != 2 { t.Fatalf("cloned entry timing-set mappings=%d, want 2", mappedEntries) }
	var copiedPeriodID, copiedEntryID, copiedAssignmentID, copiedSectionID, copiedSubjectID int64
	if err := fixture.pool.QueryRow(ctx, `
		SELECT p.id,e.id,e.teacher_subject_assignment_id,e.section_id,e.subject_id
		FROM public.timetable_periods p
		JOIN public.timetable_timing_sets ts ON ts.id=p.timing_set_id
		JOIN public.timetable_entries e ON e.period_id=p.id AND e.timetable_version_id=ts.timetable_version_id
		WHERE ts.timetable_version_id=$1
	`, clone.ID).Scan(&copiedPeriodID, &copiedEntryID, &copiedAssignmentID, &copiedSectionID, &copiedSubjectID); err != nil {
		t.Fatalf("read cloned allocation: %v", err)
	}
	if copiedPeriodID == sourcePeriod.ID || copiedPeriodID == secondSourcePeriod.ID ||
		copiedEntryID == sourceEntry.ID || copiedEntryID == secondSourceEntry.ID ||
		copiedAssignmentID != assignmentID || copiedSectionID != sectionID || copiedSubjectID != subjectID {
		t.Fatalf("cloned allocation did not preserve data with independent row IDs: period=%d entry=%d assignment=%d section=%d subject=%d",
			copiedPeriodID, copiedEntryID, copiedAssignmentID, copiedSectionID, copiedSubjectID)
	}
	var originalRows int
	if err := fixture.pool.QueryRow(ctx, `
		SELECT (SELECT count(*) FROM public.timetable_periods WHERE id=$1)
		     + (SELECT count(*) FROM public.timetable_entries WHERE id=$2)
	`, sourcePeriod.ID, sourceEntry.ID).Scan(&originalRows); err != nil {
		t.Fatalf("verify original timetable data remains: %v", err)
	}
	if originalRows != 2 { t.Fatalf("original timetable rows after clone=%d, want 2", originalRows) }

	listed, err := repo.ListTimetableVersions(ctx, fixture.adminPrincipalID, fixture.schoolID, academicYearID)
	if err != nil { t.Fatalf("list versions after clone: %v", err) }
	foundClone := false
	for _, item := range listed {
		if item.ID == source.ID { t.Fatal("archived source is still present in the Versions list") }
		if item.ID == clone.ID { foundClone = true }
	}
	if !foundClone { t.Fatal("new cloned draft is missing from the Versions list") }

	var originalPublicationCount int
	if err := fixture.pool.QueryRow(ctx, `
		SELECT count(*) FROM public.timetable_publications WHERE id IN ($1,$2)
	`, rootPublicationID, successorPublicationID).Scan(&originalPublicationCount); err != nil {
		t.Fatalf("verify original publication ledger: %v", err)
	}
	if originalPublicationCount != 2 { t.Fatalf("original publication rows=%d, want 2", originalPublicationCount) }
	if _, err := repo.CreateTimetableRevisionFromInactive(ctx, fixture.adminPrincipalID, fixture.schoolID, successor.ID); !errors.Is(err, ErrTimetableRevisionBlocked) {
		t.Fatalf("copying the current publication error=%v, want ErrTimetableRevisionBlocked", err)
	}
	var successorArchived int
	if err := fixture.pool.QueryRow(ctx, `
		SELECT count(*) FROM public.timetable_version_archives
		WHERE school_id=$1 AND timetable_version_id=$2
	`, fixture.schoolID, successor.ID).Scan(&successorArchived); err != nil {
		t.Fatalf("verify current publication remains unarchived: %v", err)
	}
	if successorArchived != 0 { t.Fatalf("current publication was archived after rejected clone: count=%d", successorArchived) }
}
