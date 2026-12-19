package repository

import (
	"fmt"
	"testing"
	"time"
)

func TestStaffSubstitutionDatabaseGuardUsesOperationalClockOverlapPostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	ctx := fixture.ctx
	repo := NewAcademicRepository(fixture.pool)

	today := time.Now().In(fixture.fixtureLocation)
	coverDay := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, fixture.fixtureLocation)
	for coverDay.Weekday() != time.Monday {
		coverDay = coverDay.AddDate(0, 0, 1)
	}
	coverDate := coverDay.Format("2006-01-02")
	// This test needs both an assignment effective today and a cover date inside
	// the academic year. The shared leave fixture normally creates a future AY,
	// so move its otherwise-empty AY boundary to the current calendar year.
	assignmentStartDate := today.Format("2006-01-02")
	academicYearStartDate := time.Date(today.Year(), time.January, 1, 0, 0, 0, 0, fixture.fixtureLocation).Format("2006-01-02")
	academicYearEndDate := time.Date(today.Year(), time.December, 31, 0, 0, 0, 0, fixture.fixtureLocation).Format("2006-01-02")
	suffix := fmt.Sprint(time.Now().UnixNano())

	tx, err := fixture.pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin clock-overlap substitution fixture: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockAcademicScheduleWrite(ctx, tx, fixture.schoolID); err != nil {
		t.Fatalf("lock schedule writer for clock-overlap fixture: %v", err)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE public.academic_years
		SET starts_on=$3::date,ends_on=$4::date
		WHERE id=$1 AND school_id=$2
	`, fixture.academicYearID, fixture.schoolID, academicYearStartDate, academicYearEndDate); err != nil {
		t.Fatalf("align empty fixture academic year to current calendar year: %v", err)
	}

	var teacherRoleID int64
	if err := tx.QueryRow(ctx, `
		SELECT id FROM public.roles
		WHERE school_id=$1 AND principal_type='staff' AND scope_type='school'
		  AND role_key='teacher' AND is_system=TRUE
	`, fixture.schoolID).Scan(&teacherRoleID); err != nil {
		t.Fatalf("load Teacher role: %v", err)
	}
	// The role guard requires the staff profile to be active Teaching staff
	// before the Teacher role can be granted.
	if _, err := tx.Exec(ctx, `
		UPDATE public.staff_profiles
		SET staff_type='teaching', employment_status='active', employment_end_date=NULL
		WHERE principal_id=$1 AND school_id=$2
	`, fixture.staffPrincipalID, fixture.schoolID); err != nil {
		t.Fatalf("ensure substitute is active teaching staff: %v", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO public.principal_roles(principal_id,role_id,assigned_by)
		VALUES($1,$2,$3) ON CONFLICT DO NOTHING
	`, fixture.staffPrincipalID, teacherRoleID, fixture.adminPrincipalID); err != nil {
		t.Fatalf("assign Teacher role to substitute: %v", err)
	}

	var originalPrincipalID int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO public.users(school_id,username,password_hash,status)
		VALUES($1,$2,'integration-password-hash','active')
		RETURNING principal_id
	`, fixture.schoolID, "co-original-"+suffix).Scan(&originalPrincipalID); err != nil {
		t.Fatalf("create original teacher account: %v", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO public.staff_profiles(
			principal_id,school_id,employee_code,full_name,designation,
			mobile_number,staff_type,employment_status
		) VALUES($1,$2,$3,'Clock Overlap Original','Teacher','9876543212','teaching','active')
	`, originalPrincipalID, fixture.schoolID, "CO-"+suffix); err != nil {
		t.Fatalf("create original teacher profile: %v", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO public.principal_roles(principal_id,role_id,assigned_by)
		VALUES($1,$2,$3) ON CONFLICT DO NOTHING
	`, originalPrincipalID, teacherRoleID, fixture.adminPrincipalID); err != nil {
		t.Fatalf("assign Teacher role to original teacher: %v", err)
	}

	var classID, targetSectionID, busySectionID, targetSubjectID, busySubjectID int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO public.classes(school_id,name)
		VALUES($1,$2) RETURNING id
	`, fixture.schoolID, "Clock Overlap Class "+suffix).Scan(&classID); err != nil {
		t.Fatalf("create clock-overlap class: %v", err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO public.sections(school_id,academic_year_id,class_id,name)
		VALUES($1,$2,$3,'A') RETURNING id
	`, fixture.schoolID, fixture.academicYearID, classID).Scan(&targetSectionID); err != nil {
		t.Fatalf("create target section: %v", err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO public.sections(school_id,academic_year_id,class_id,name)
		VALUES($1,$2,$3,'B') RETURNING id
	`, fixture.schoolID, fixture.academicYearID, classID).Scan(&busySectionID); err != nil {
		t.Fatalf("create busy section: %v", err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO public.subjects(school_id,name) VALUES($1,$2) RETURNING id
	`, fixture.schoolID, "Clock Overlap Target "+suffix).Scan(&targetSubjectID); err != nil {
		t.Fatalf("create target subject: %v", err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO public.subjects(school_id,name) VALUES($1,$2) RETURNING id
	`, fixture.schoolID, "Clock Overlap Busy "+suffix).Scan(&busySubjectID); err != nil {
		t.Fatalf("create busy subject: %v", err)
	}

	var targetVersionID, busyVersionID int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO public.timetable_versions(
			school_id,academic_year_id,scope_type,section_id,
			day_scope_type,weekday_mask,priority,name,revision_number,
			status,created_by_principal_id,updated_by_principal_id
		) VALUES($1,$2,'section_override',$3,'selected_weekdays',1,0,$4,1,'draft',$5,$5)
		RETURNING id
	`, fixture.schoolID, fixture.academicYearID, targetSectionID,
		"Clock overlap target "+suffix, fixture.adminPrincipalID).Scan(&targetVersionID); err != nil {
		t.Fatalf("create target timetable version: %v", err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO public.timetable_versions(
			school_id,academic_year_id,scope_type,section_id,
			day_scope_type,weekday_mask,priority,name,revision_number,
			status,created_by_principal_id,updated_by_principal_id
		) VALUES($1,$2,'section_override',$3,'selected_weekdays',1,0,$4,1,'draft',$5,$5)
		RETURNING id
	`, fixture.schoolID, fixture.academicYearID, busySectionID,
		"Clock overlap busy "+suffix, fixture.adminPrincipalID).Scan(&busyVersionID); err != nil {
		t.Fatalf("create busy timetable version: %v", err)
	}

	var targetTimingSetID, busyTimingSetID int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO public.timetable_timing_sets(
			school_id,academic_year_id,timetable_version_id,name,sort_order,created_by_principal_id
		) VALUES($1,$2,$3,'Target timing',1,$4) RETURNING id
	`, fixture.schoolID, fixture.academicYearID, targetVersionID, fixture.adminPrincipalID).Scan(&targetTimingSetID); err != nil {
		t.Fatalf("create target timing set: %v", err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO public.timetable_timing_sets(
			school_id,academic_year_id,timetable_version_id,name,sort_order,created_by_principal_id
		) VALUES($1,$2,$3,'Busy timing',1,$4) RETURNING id
	`, fixture.schoolID, fixture.academicYearID, busyVersionID, fixture.adminPrincipalID).Scan(&busyTimingSetID); err != nil {
		t.Fatalf("create busy timing set: %v", err)
	}
	for _, item := range []struct {
		versionID, timingSetID int64
	}{
		{targetVersionID, targetTimingSetID},
		{busyVersionID, busyTimingSetID},
	} {
		if _, err := tx.Exec(ctx, `
			INSERT INTO public.timetable_version_weekdays(
				school_id,academic_year_id,timetable_version_id,iso_weekday,
				day_state,timing_set_id,updated_by_principal_id
			) VALUES($1,$2,$3,1,'working',$4,$5)
		`, fixture.schoolID, fixture.academicYearID, item.versionID,
			item.timingSetID, fixture.adminPrincipalID); err != nil {
			t.Fatalf("configure Monday timing set for version %d: %v", item.versionID, err)
		}
	}

	var overlapPeriodID, laterPeriodID, busyPeriodID int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO public.timetable_periods(
			school_id,academic_year_id,timing_set_id,period_number,name,starts_at,ends_at
		) VALUES($1,$2,$3,1,'Target P1',TIME '09:00',TIME '09:40') RETURNING id
	`, fixture.schoolID, fixture.academicYearID, targetTimingSetID).Scan(&overlapPeriodID); err != nil {
		t.Fatalf("create target period: %v", err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO public.timetable_periods(
			school_id,academic_year_id,timing_set_id,period_number,name,starts_at,ends_at
		) VALUES($1,$2,$3,2,'Target P2',TIME '11:00',TIME '11:40') RETURNING id
	`, fixture.schoolID, fixture.academicYearID, targetTimingSetID).Scan(&laterPeriodID); err != nil {
		t.Fatalf("create non-overlapping target period: %v", err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO public.timetable_periods(
			school_id,academic_year_id,timing_set_id,period_number,name,starts_at,ends_at
		) VALUES($1,$2,$3,1,'Busy P1',TIME '09:20',TIME '10:00') RETURNING id
	`, fixture.schoolID, fixture.academicYearID, busyTimingSetID).Scan(&busyPeriodID); err != nil {
		t.Fatalf("create overlapping period in a different timing set: %v", err)
	}

	var originalTargetAssignmentID, substituteTargetAssignmentID, substituteBusyAssignmentID int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO public.teacher_subject_assignments(
			school_id,academic_year_id,section_id,subject_id,teacher_principal_id,
			assigned_by_principal_id,effective_from
		) VALUES($1,$2,$3,$4,$5,$6,$7::date) RETURNING id
	`, fixture.schoolID, fixture.academicYearID, targetSectionID, targetSubjectID,
		originalPrincipalID, fixture.adminPrincipalID, assignmentStartDate).Scan(&originalTargetAssignmentID); err != nil {
		t.Fatalf("assign original target teacher: %v", err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO public.teacher_subject_assignments(
			school_id,academic_year_id,section_id,subject_id,teacher_principal_id,
			assigned_by_principal_id,effective_from
		) VALUES($1,$2,$3,$4,$5,$6,$7::date) RETURNING id
	`, fixture.schoolID, fixture.academicYearID, targetSectionID, targetSubjectID,
		fixture.staffPrincipalID, fixture.adminPrincipalID, assignmentStartDate).Scan(&substituteTargetAssignmentID); err != nil {
		t.Fatalf("assign substitute to target subject: %v", err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO public.teacher_subject_assignments(
			school_id,academic_year_id,section_id,subject_id,teacher_principal_id,
			assigned_by_principal_id,effective_from
		) VALUES($1,$2,$3,$4,$5,$6,$7::date) RETURNING id
	`, fixture.schoolID, fixture.academicYearID, busySectionID, busySubjectID,
		fixture.staffPrincipalID, fixture.adminPrincipalID, assignmentStartDate).Scan(&substituteBusyAssignmentID); err != nil {
		t.Fatalf("assign substitute to their existing busy lesson: %v", err)
	}

	var overlapEntryID, laterEntryID int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO public.timetable_entries(
			school_id,academic_year_id,section_id,subject_id,teacher_principal_id,
			teacher_subject_assignment_id,period_id,day_of_week,timetable_version_id,
			created_by_principal_id,updated_by_principal_id
		) VALUES($1,$2,$3,$4,$5,$6,$7,1,$8,$9,$9) RETURNING id
	`, fixture.schoolID, fixture.academicYearID, targetSectionID, targetSubjectID,
		originalPrincipalID, originalTargetAssignmentID, overlapPeriodID,
		targetVersionID, fixture.adminPrincipalID).Scan(&overlapEntryID); err != nil {
		t.Fatalf("create target lesson with overlapping interval: %v", err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO public.timetable_entries(
			school_id,academic_year_id,section_id,subject_id,teacher_principal_id,
			teacher_subject_assignment_id,period_id,day_of_week,timetable_version_id,
			created_by_principal_id,updated_by_principal_id
		) VALUES($1,$2,$3,$4,$5,$6,$7,1,$8,$9,$9) RETURNING id
	`, fixture.schoolID, fixture.academicYearID, targetSectionID, targetSubjectID,
		originalPrincipalID, originalTargetAssignmentID, laterPeriodID,
		targetVersionID, fixture.adminPrincipalID).Scan(&laterEntryID); err != nil {
		t.Fatalf("create target lesson with non-overlapping interval: %v", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO public.timetable_entries(
			school_id,academic_year_id,section_id,subject_id,teacher_principal_id,
			teacher_subject_assignment_id,period_id,day_of_week,timetable_version_id,
			created_by_principal_id,updated_by_principal_id
		) VALUES($1,$2,$3,$4,$5,$6,$7,1,$8,$9,$9)
	`, fixture.schoolID, fixture.academicYearID, busySectionID, busySubjectID,
		fixture.staffPrincipalID, substituteBusyAssignmentID, busyPeriodID,
		busyVersionID, fixture.adminPrincipalID); err != nil {
		t.Fatalf("create substitute's existing overlapping lesson: %v", err)
	}

	for _, item := range []struct {
		versionID int64
		sectionID int64
	}{
		{targetVersionID, targetSectionID},
		{busyVersionID, busySectionID},
	} {
		if _, err := tx.Exec(ctx, `
			INSERT INTO public.timetable_publications(
				school_id,academic_year_id,scope_type,section_id,
				day_scope_type,weekday_mask,priority,timetable_version_id,
				effective_from,supersedes_publication_id,published_by_principal_id,reason
			) VALUES($1,$2,'section_override',$3,'selected_weekdays',1,0,$4,$5::date,NULL,$6,'clock-overlap integration')
		`, fixture.schoolID, fixture.academicYearID, item.sectionID,
			item.versionID, coverDate, fixture.adminPrincipalID); err != nil {
			t.Fatalf("publish section timetable version %d in fixture ledger: %v", item.versionID, err)
		}
		if _, err := tx.Exec(ctx, `
			UPDATE public.timetable_versions
			SET status='published',updated_by_principal_id=$2,updated_at=statement_timestamp()
			WHERE id=$1 AND school_id=$3 AND status='draft'
		`, item.versionID, fixture.adminPrincipalID, fixture.schoolID); err != nil {
			t.Fatalf("mark timetable version %d published: %v", item.versionID, err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit clock-overlap timetable fixture: %v", err)
	}

	candidates, err := repo.ListStaffSubstitutionCandidates(
		ctx, fixture.adminPrincipalID, fixture.schoolID, overlapEntryID, 0, coverDate,
	)
	if err != nil {
		t.Fatalf("list candidates for overlapping timing-set periods: %v", err)
	}
	for _, candidate := range candidates {
		if candidate.PrincipalID == fixture.staffPrincipalID {
			t.Fatalf("candidate list exposed teacher with an operational overlapping lesson: %+v", candidate)
		}
	}
	if _, err := repo.CreateStaffSubstitution(
		ctx, fixture.adminPrincipalID, fixture.schoolID, overlapEntryID,
		originalPrincipalID, fixture.staffPrincipalID, coverDate, nil,
		"Must reject overlapping clock-time lesson",
	); err == nil {
		t.Fatal("database accepted substitute whose different timing-set period overlaps by clock time")
	}

	candidates, err = repo.ListStaffSubstitutionCandidates(
		ctx, fixture.adminPrincipalID, fixture.schoolID, laterEntryID, 0, coverDate,
	)
	if err != nil {
		t.Fatalf("list candidates for non-overlapping timing-set period: %v", err)
	}
	foundAvailable := false
	for _, candidate := range candidates {
		if candidate.PrincipalID == fixture.staffPrincipalID {
			foundAvailable = true
		}
	}
	if !foundAvailable {
		t.Fatalf("teacher with a non-overlapping lesson should remain eligible; candidates=%+v", candidates)
	}
	if _, err := repo.CreateStaffSubstitution(
		ctx, fixture.adminPrincipalID, fixture.schoolID, laterEntryID,
		originalPrincipalID, fixture.staffPrincipalID, coverDate, nil,
		"Non-overlapping clock-time control",
	); err != nil {
		t.Fatalf("database rejected a substitute whose existing lesson does not overlap: %v", err)
	}
}
