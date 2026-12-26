package repository

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestPublishedTimetableSettingsAndPeriodsEditSameRecordPostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	ctx := fixture.ctx
	repo := newTimetablePublicationIntegrationRepository(t, ctx, fixture.pool)

	schoolToday := time.Now().In(fixture.fixtureLocation).Format("2006-01-02")
	parsedToday, err := time.Parse("2006-01-02", schoolToday)
	if err != nil {
		t.Fatalf("parse school-local today: %v", err)
	}
	yearStart := parsedToday.AddDate(0, 0, -30).Format("2006-01-02")
	yearEnd := parsedToday.AddDate(0, 0, 335).Format("2006-01-02")
	endDate := parsedToday.AddDate(0, 0, 30).Format("2006-01-02")
	suffix := fmt.Sprint(time.Now().UnixNano())

	var academicYearID int64
	if err := fixture.pool.QueryRow(ctx, `
		INSERT INTO public.academic_years(school_id,name,starts_on,ends_on,status,is_current)
		VALUES($1,$2,$3::date,$4::date,'active',TRUE)
		RETURNING id
	`, fixture.schoolID, "Same-record edit AY "+suffix, yearStart, yearEnd).Scan(&academicYearID); err != nil {
		t.Fatalf("create same-record edit academic year: %v", err)
	}

	tx, err := fixture.pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin same-record edit fixture: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var classID, sectionID, subjectID, teacherRoleID, assignmentID int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO public.classes(school_id,name) VALUES($1,$2) RETURNING id
	`, fixture.schoolID, "Same-record Class "+suffix).Scan(&classID); err != nil {
		t.Fatalf("create same-record edit class: %v", err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO public.sections(school_id,academic_year_id,class_id,name)
		VALUES($1,$2,$3,'A') RETURNING id
	`, fixture.schoolID, academicYearID, classID).Scan(&sectionID); err != nil {
		t.Fatalf("create same-record edit section: %v", err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO public.subjects(school_id,name) VALUES($1,$2) RETURNING id
	`, fixture.schoolID, "Same-record Subject "+suffix).Scan(&subjectID); err != nil {
		t.Fatalf("create same-record edit subject: %v", err)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE public.staff_profiles
		   SET staff_type='teaching',designation='Teacher'
		 WHERE school_id=$1 AND principal_id=$2 AND employment_status='active'
	`, fixture.schoolID, fixture.staffPrincipalID); err != nil {
		t.Fatalf("ensure fixture staff profile is teaching staff: %v", err)
	}
	if err := tx.QueryRow(ctx, `
		SELECT id FROM public.roles
		 WHERE school_id=$1 AND principal_type='staff' AND scope_type='school'
		   AND role_key='teacher' AND is_system=TRUE
	`, fixture.schoolID).Scan(&teacherRoleID); err != nil {
		t.Fatalf("load teacher role: %v", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO public.principal_roles(principal_id,role_id,assigned_by)
		VALUES($1,$2,$3) ON CONFLICT DO NOTHING
	`, fixture.staffPrincipalID, teacherRoleID, fixture.adminPrincipalID); err != nil {
		t.Fatalf("assign teacher role to fixture staff: %v", err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO public.teacher_subject_assignments
			(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,
			 assigned_by_principal_id,effective_from)
		VALUES($1,$2,$3,$4,$5,$6,$7::date) RETURNING id
	`, fixture.schoolID, academicYearID, sectionID, subjectID, fixture.staffPrincipalID,
		fixture.adminPrincipalID, schoolToday).Scan(&assignmentID); err != nil {
		t.Fatalf("create same-record edit teacher assignment: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit same-record edit fixture: %v", err)
	}

	version, err := repo.CreateTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		AcademicYearID: academicYearID,
		ScopeType: "school_default",
		DayScopeType: "all_week",
		WeekdayMask: 127,
		Priority: 0,
		Name: "Original timetable",
		StartDate: &schoolToday,
		EndDate: &endDate,
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
	})
	if err != nil {
		t.Fatalf("create original timetable version: %v", err)
	}
	timingSet, err := repo.CreateTimetableTimingSet(ctx, fixture.adminPrincipalID, fixture.schoolID,
		academicYearID, version.ID, "Original clock", 1)
	if err != nil {
		t.Fatalf("create original timetable timing set: %v", err)
	}
	if _, err := repo.SetTimetableVersionWeekday(ctx, fixture.adminPrincipalID, fixture.schoolID,
		academicYearID, version.ID, 1, "working", &timingSet.ID); err != nil {
		t.Fatalf("set Monday working: %v", err)
	}
	for weekday := 2; weekday <= 7; weekday++ {
		if _, err := repo.SetTimetableVersionWeekday(ctx, fixture.adminPrincipalID, fixture.schoolID,
			academicYearID, version.ID, weekday, "non_working", nil); err != nil {
			t.Fatalf("set weekday %d non-working: %v", weekday, err)
		}
	}
	period, err := repo.SaveTimetableTimingSetPeriod(ctx, fixture.adminPrincipalID, fixture.schoolID,
		0, academicYearID, version.ID, timingSet.ID, 1, "Original period", "09:00", "09:40", false)
	if err != nil {
		t.Fatalf("create original timetable period: %v", err)
	}
	if _, err := repo.SaveTimetableVersionEntry(ctx, fixture.adminPrincipalID, fixture.schoolID,
		0, academicYearID, version.ID, sectionID, assignmentID, period.ID, 1, nil); err != nil {
		t.Fatalf("create original timetable allocation: %v", err)
	}

	initialPublication, err := repo.PublishTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID,
		version.ID, PublishTimetableVersionInput{
			EffectiveFrom: schoolToday,
			Reason: "Initial same-record edit integration publication",
		})
	if err != nil {
		t.Fatalf("publish original timetable: %v", err)
	}
	if initialPublication == nil || initialPublication.ID <= 0 {
		t.Fatalf("initial publication returned an invalid publication identity: %+v", initialPublication)
	}
	var initialPublicationMatches int
	if err := fixture.pool.QueryRow(ctx, `
		SELECT count(*) FROM public.timetable_publications
		 WHERE id=$1 AND school_id=$2 AND timetable_version_id=$3
	`, initialPublication.ID, fixture.schoolID, version.ID).Scan(&initialPublicationMatches); err != nil {
		t.Fatalf("verify initial publication uses the original timetable record: %v", err)
	}
	if initialPublicationMatches != 1 {
		t.Fatalf("initial publication rows for original timetable %d = %d; want one", version.ID, initialPublicationMatches)
	}

	var versionCountBefore int
	if err := fixture.pool.QueryRow(ctx, `
		SELECT count(*) FROM public.timetable_versions
		 WHERE school_id=$1 AND academic_year_id=$2
	`, fixture.schoolID, academicYearID).Scan(&versionCountBefore); err != nil {
		t.Fatalf("count timetable versions before edit: %v", err)
	}
	var originalSnapshot []byte
	if err := fixture.pool.QueryRow(ctx, `
		SELECT content_snapshot FROM public.timetable_publication_content_snapshots
		 WHERE school_id=$1 AND publication_id=$2
	`, fixture.schoolID, initialPublication.ID).Scan(&originalSnapshot); err != nil {
		t.Fatalf("read immutable original publication snapshot: %v", err)
	}
	if !strings.Contains(string(originalSnapshot), "Original timetable") ||
		!strings.Contains(string(originalSnapshot), "Original period") ||
		!strings.Contains(string(originalSnapshot), "08:30:00") {
		t.Fatalf("original publication snapshot is missing original version/period/school-hours values: %s", string(originalSnapshot))
	}

	weekdays := make([]TimetableVersionWeekday, 0, 7)
	for weekday := 1; weekday <= 7; weekday++ {
		item := TimetableVersionWeekday{
			SchoolID: fixture.schoolID,
			AcademicYearID: academicYearID,
			TimetableVersionID: version.ID,
			ISOWeekday: weekday,
			DayState: "non_working",
		}
		if weekday == 1 {
			item.DayState = "working"
			item.TimingSetID = &timingSet.ID
		}
		weekdays = append(weekdays, item)
	}
	updatedName := "Edited same timetable record"
	newSchoolStart := "08:15"
	newSchoolEnd := "14:15"
	updatedVersion, err := repo.UpdateTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, version.ID,
		CreateTimetableVersionInput{
			AcademicYearID: academicYearID,
			ScopeType: "school_default",
			DayScopeType: "all_week",
			WeekdayMask: 127,
			Priority: 0,
			Name: updatedName,
			StartDate: &schoolToday,
			EndDate: &endDate,
			EffectiveFrom: &schoolToday,
			AutoPublish: false,
			SchoolStartAt: &newSchoolStart,
			SchoolEndAt: &newSchoolEnd,
			Weekdays: weekdays,
		})
	if err != nil {
		t.Fatalf("edit Published timetable settings in place: %v", err)
	}
	if updatedVersion.ID != version.ID || updatedVersion.Status != "published" ||
		updatedVersion.RevisionNumber != version.RevisionNumber || updatedVersion.SourceVersionID != nil {
		t.Fatalf("Published settings edit changed timetable identity/lifecycle: before=%+v after=%+v", version, updatedVersion)
	}

	editedPeriod, err := repo.SaveTimetableTimingSetPeriod(ctx, fixture.adminPrincipalID, fixture.schoolID,
		period.ID, academicYearID, version.ID, timingSet.ID, 1, "Edited period", "09:10", "09:50", false)
	if err != nil {
		t.Fatalf("edit Published timetable period in place: %v", err)
	}
	if editedPeriod.ID != period.ID {
		t.Fatalf("Published period edit created a new period row: before=%d after=%d", period.ID, editedPeriod.ID)
	}

	var versionCountAfter, publicationCount, snapshotCount, publishedEvents, withdrawnEvents, activePublications int
	if err := fixture.pool.QueryRow(ctx, `
		SELECT
			(SELECT count(*) FROM public.timetable_versions
			  WHERE school_id=$1 AND academic_year_id=$2),
			(SELECT count(*) FROM public.timetable_publications
			  WHERE school_id=$1 AND academic_year_id=$2 AND timetable_version_id=$3),
			(SELECT count(*) FROM public.timetable_publication_content_snapshots
			  WHERE school_id=$1 AND timetable_version_id=$3),
			(SELECT count(*) FROM public.timetable_publication_lifecycle_events e
			  JOIN public.timetable_publications p ON p.id=e.publication_id AND p.school_id=e.school_id
			  WHERE e.school_id=$1 AND p.timetable_version_id=$3 AND e.event_type='published'),
			(SELECT count(*) FROM public.timetable_publication_lifecycle_events e
			  JOIN public.timetable_publications p ON p.id=e.publication_id AND p.school_id=e.school_id
			  WHERE e.school_id=$1 AND p.timetable_version_id=$3 AND e.event_type='withdrawn'),
			(SELECT count(*) FROM public.timetable_publications p
			  WHERE p.school_id=$1 AND p.timetable_version_id=$3
			    AND NOT EXISTS (
			      SELECT 1 FROM public.timetable_publication_lifecycle_events e
			       WHERE e.school_id=p.school_id AND e.publication_id=p.id AND e.event_type='withdrawn'
			    ))
	`, fixture.schoolID, academicYearID, version.ID).Scan(
		&versionCountAfter, &publicationCount, &snapshotCount, &publishedEvents, &withdrawnEvents, &activePublications,
	); err != nil {
		t.Fatalf("inspect same-record edit persistence: %v", err)
	}
	if versionCountAfter != versionCountBefore {
		t.Fatalf("same-record edits changed timetable row count from %d to %d", versionCountBefore, versionCountAfter)
	}
	if publicationCount != 3 || snapshotCount != 3 || publishedEvents != 3 || withdrawnEvents != 2 || activePublications != 1 {
		t.Fatalf("same-record publication history publication=%d snapshots=%d published=%d withdrawn=%d active=%d; want 3/3/3/2/1",
			publicationCount, snapshotCount, publishedEvents, withdrawnEvents, activePublications)
	}

	var originalSnapshotAfter, settingsSnapshot, finalSnapshot []byte
	var publicationIDs []int64
	rows, err := fixture.pool.Query(ctx, `
		SELECT id FROM public.timetable_publications
		 WHERE school_id=$1 AND timetable_version_id=$2 ORDER BY id
	`, fixture.schoolID, version.ID)
	if err != nil {
		t.Fatalf("list same-record publication episodes: %v", err)
	}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			t.Fatalf("scan same-record publication episode: %v", err)
		}
		publicationIDs = append(publicationIDs, id)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		t.Fatalf("iterate same-record publication episodes: %v", err)
	}
	rows.Close()
	if len(publicationIDs) != 3 || publicationIDs[0] != initialPublication.ID {
		t.Fatalf("same-record publication episode IDs=%v; original publication=%d", publicationIDs, initialPublication.ID)
	}
	readSnapshot := func(publicationID int64) []byte {
		t.Helper()
		var snapshot []byte
		if err := fixture.pool.QueryRow(ctx, `
			SELECT content_snapshot FROM public.timetable_publication_content_snapshots
			 WHERE school_id=$1 AND publication_id=$2
		`, fixture.schoolID, publicationID).Scan(&snapshot); err != nil {
			t.Fatalf("read publication %d snapshot: %v", publicationID, err)
		}
		return snapshot
	}
	originalSnapshotAfter = readSnapshot(publicationIDs[0])
	settingsSnapshot = readSnapshot(publicationIDs[1])
	finalSnapshot = readSnapshot(publicationIDs[2])
	if !bytes.Equal(originalSnapshot, originalSnapshotAfter) {
		t.Fatal("original immutable publication snapshot changed after same-record edits")
	}
	if !strings.Contains(string(settingsSnapshot), updatedName) ||
		!strings.Contains(string(settingsSnapshot), "08:15:00") ||
		!strings.Contains(string(settingsSnapshot), "Original period") {
		t.Fatalf("settings edit snapshot does not preserve the edited settings and prior period: %s", string(settingsSnapshot))
	}
	if !strings.Contains(string(finalSnapshot), updatedName) ||
		!strings.Contains(string(finalSnapshot), "08:15:00") ||
		!strings.Contains(string(finalSnapshot), "Edited period") {
		t.Fatalf("period edit snapshot does not contain the latest same-record content: %s", string(finalSnapshot))
	}

	var status, name, schoolStart, schoolEnd string
	var revisionNumber int
	var sourceVersionID int64
	if err := fixture.pool.QueryRow(ctx, `
		SELECT status,name,to_char(school_start_at,'HH24:MI'),to_char(school_end_at,'HH24:MI'),
		       revision_number,COALESCE(source_version_id,0)
		  FROM public.timetable_versions
		 WHERE id=$1 AND school_id=$2 AND academic_year_id=$3
	`, version.ID, fixture.schoolID, academicYearID).Scan(
		&status, &name, &schoolStart, &schoolEnd, &revisionNumber, &sourceVersionID,
	); err != nil {
		t.Fatalf("read final same-record timetable row: %v", err)
	}
	if status != "published" || name != updatedName || schoolStart != newSchoolStart ||
		schoolEnd != newSchoolEnd || revisionNumber != version.RevisionNumber || sourceVersionID != 0 {
		t.Fatalf("final timetable row does not preserve same Published record: status=%q name=%q hours=%s-%s revision=%d source=%d",
			status, name, schoolStart, schoolEnd, revisionNumber, sourceVersionID)
	}

	var pendingEditMarkers, deletionArchives, timingSetPeriodRows int
	if err := fixture.pool.QueryRow(ctx, `
		SELECT
			(SELECT count(*) FROM public.timetable_same_record_edit_transactions
			  WHERE school_id=$1 AND timetable_version_id=$2),
			(SELECT count(*) FROM public.timetable_version_archives
			  WHERE school_id=$1 AND timetable_version_id=$2),
			(SELECT count(*) FROM public.timetable_periods
			  WHERE school_id=$1 AND academic_year_id=$3 AND timing_set_id=$4)
	`, fixture.schoolID, version.ID, academicYearID, timingSet.ID).Scan(
		&pendingEditMarkers, &deletionArchives, &timingSetPeriodRows,
	); err != nil {
		t.Fatalf("verify same-record edit cleanup: %v", err)
	}
	if pendingEditMarkers != 0 || deletionArchives != 0 || timingSetPeriodRows != 1 {
		t.Fatalf("same-record edit left marker/archive/period rows=%d/%d/%d; want 0/0/1",
			pendingEditMarkers, deletionArchives, timingSetPeriodRows)
	}
}
