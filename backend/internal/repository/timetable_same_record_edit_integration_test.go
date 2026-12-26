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
	endDate := parsedToday.AddDate(0, 0, 2).Format("2006-01-02")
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

	// Simulate a legacy Published-edit workspace left behind by the retired
	// child-version workflow. It must not lock the original timetable's
	// current same-record editor.
	legacyChild, err := repo.CreateTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		AcademicYearID: academicYearID,
		ScopeType: "school_default",
		DayScopeType: "all_week",
		WeekdayMask: 127,
		Priority: 0,
		Name: "Legacy workspace child (test fixture)",
		StartDate: &schoolToday,
		EndDate: &endDate,
	})
	if err != nil {
		t.Fatalf("create isolated legacy workspace child fixture: %v", err)
	}
	var sourceLifecycleHeadID int64
	if err := fixture.pool.QueryRow(ctx, `
		SELECT id FROM public.timetable_publication_lifecycle_events
		 WHERE school_id=$1 AND publication_id=$2 AND event_type='published'
		 ORDER BY id DESC LIMIT 1
	`, fixture.schoolID, initialPublication.ID).Scan(&sourceLifecycleHeadID); err != nil {
		t.Fatalf("read legacy workspace source lifecycle head: %v", err)
	}
	if _, err := fixture.pool.Exec(ctx, `
		INSERT INTO public.timetable_published_edit_workspaces(
			school_id,academic_year_id,source_version_id,source_publication_id,
			source_lifecycle_head_event_id,child_version_id,editor_principal_id,
			state,expires_at
		) VALUES($1,$2,$3,$4,$5,$6,$7,'editing',statement_timestamp()+INTERVAL '1 day')
	`, fixture.schoolID, academicYearID, version.ID, initialPublication.ID,
		sourceLifecycleHeadID, legacyChild.ID, fixture.adminPrincipalID); err != nil {
		t.Fatalf("seed retired Published-edit workspace lock: %v", err)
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

	// Create a non-overlapping future Auto-publish timetable so the same
	// affected recipients can see both the applied notice and the full-window
	// upcoming reminder.
	futureStartDate := parsedToday.AddDate(0, 0, 3).Format("2006-01-02")
	futureVersion, err := repo.CreateTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		AcademicYearID: academicYearID,
		ScopeType: "school_default",
		DayScopeType: "all_week",
		WeekdayMask: 127,
		Priority: 0,
		Name: "Upcoming affected timetable",
		StartDate: &futureStartDate,
		EndDate: &yearEnd,
		SchoolStartAt: &newSchoolStart,
		SchoolEndAt: &newSchoolEnd,
	})
	if err != nil {
		t.Fatalf("create upcoming Auto-publish timetable: %v", err)
	}
	futureTimingSet, err := repo.CreateTimetableTimingSet(ctx, fixture.adminPrincipalID, fixture.schoolID,
		academicYearID, futureVersion.ID, "Upcoming clock", 1)
	if err != nil {
		t.Fatalf("create upcoming timetable timing set: %v", err)
	}
	futureWeekdays := make([]TimetableVersionWeekday, 0, 7)
	for weekday := 1; weekday <= 7; weekday++ {
		item := TimetableVersionWeekday{
			SchoolID: fixture.schoolID,
			AcademicYearID: academicYearID,
			TimetableVersionID: futureVersion.ID,
			ISOWeekday: weekday,
			DayState: "non_working",
		}
		if weekday == 1 {
			item.DayState = "working"
			item.TimingSetID = &futureTimingSet.ID
		}
		futureWeekdays = append(futureWeekdays, item)
	}
	if _, err := repo.SetTimetableVersionWeekday(ctx, fixture.adminPrincipalID, fixture.schoolID,
		academicYearID, futureVersion.ID, 1, "working", &futureTimingSet.ID); err != nil {
		t.Fatalf("set upcoming Monday working: %v", err)
	}
	for weekday := 2; weekday <= 7; weekday++ {
		if _, err := repo.SetTimetableVersionWeekday(ctx, fixture.adminPrincipalID, fixture.schoolID,
			academicYearID, futureVersion.ID, weekday, "non_working", nil); err != nil {
			t.Fatalf("set upcoming weekday %d non-working: %v", weekday, err)
		}
	}
	futurePeriod, err := repo.SaveTimetableTimingSetPeriod(ctx, fixture.adminPrincipalID, fixture.schoolID,
		0, academicYearID, futureVersion.ID, futureTimingSet.ID, 1, "Upcoming period", "09:10", "09:50", false)
	if err != nil {
		t.Fatalf("create upcoming timetable period: %v", err)
	}
	if _, err := repo.SaveTimetableVersionEntry(ctx, fixture.adminPrincipalID, fixture.schoolID,
		0, academicYearID, futureVersion.ID, sectionID, assignmentID, futurePeriod.ID, 1, nil); err != nil {
		t.Fatalf("create upcoming timetable allocation: %v", err)
	}
	futureVersion, err = repo.UpdateTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, futureVersion.ID,
		CreateTimetableVersionInput{
			AcademicYearID: academicYearID,
			ScopeType: "school_default",
			DayScopeType: "all_week",
			WeekdayMask: 127,
			Priority: 0,
			Name: "Upcoming affected timetable",
			StartDate: &futureStartDate,
			EndDate: &yearEnd,
			AutoPublish: true,
			SchoolStartAt: &newSchoolStart,
			SchoolEndAt: &newSchoolEnd,
			Weekdays: futureWeekdays,
		})
	if err != nil {
		t.Fatalf("schedule upcoming Auto-publish timetable: %v", err)
	}
	if !futureVersion.AutoPublish {
		t.Fatalf("upcoming timetable Auto-publish was not saved: %+v", futureVersion)
	}
	var futureScheduleID int64
	if err := fixture.pool.QueryRow(ctx, `
		SELECT id FROM public.timetable_publication_schedules
		 WHERE school_id=$1 AND academic_year_id=$2 AND timetable_version_id=$3
		   AND effective_from=$4::date AND status='scheduled'
	`, fixture.schoolID, academicYearID, futureVersion.ID, futureStartDate).Scan(&futureScheduleID); err != nil {
		t.Fatalf("verify upcoming Auto-publish schedule: %v", err)
	}

	// Link one authenticated parent to the timetable's section and another to
	// an unaffected section. Only the first parent should receive the alerts.
	var otherSectionID int64
	if err := fixture.pool.QueryRow(ctx, `
		INSERT INTO public.sections(school_id,academic_year_id,class_id,name)
		VALUES($1,$2,$3,'B') RETURNING id
	`, fixture.schoolID, academicYearID, classID).Scan(&otherSectionID); err != nil {
		t.Fatalf("create unrelated section: %v", err)
	}
	createLinkedParent := func(targetSectionID int64, sectionName, label string) int64 {
		t.Helper()
		mobile := fmt.Sprintf("+919%09d", (time.Now().UnixNano()+int64(len(label))*1009)%1_000_000_000)
		var studentID, guardianID, parentPrincipalID int64
		if err := fixture.pool.QueryRow(ctx, `
			INSERT INTO public.students(school_id,admission_number,full_name)
			VALUES($1,$2,$3) RETURNING id
		`, fixture.schoolID, "NTF-"+label+"-"+suffix, "Notification Student "+label).Scan(&studentID); err != nil {
			t.Fatalf("create %s notification student: %v", label, err)
		}
		if err := fixture.pool.QueryRow(ctx, `
			INSERT INTO public.guardians(
				school_id,full_name,mobile_number,mobile_number_e164,
				parent_portal_enabled_at,parent_portal_enabled_by
			) VALUES($1,$2,$3,$3,statement_timestamp(),$4) RETURNING id
		`, fixture.schoolID, "Notification Guardian "+label, mobile, fixture.adminPrincipalID).Scan(&guardianID); err != nil {
			t.Fatalf("create %s portal-enabled guardian: %v", label, err)
		}
		if _, err := fixture.pool.Exec(ctx, `
			INSERT INTO public.student_guardians(school_id,student_id,guardian_id,relationship_type)
			VALUES($1,$2,$3,'mother')
		`, fixture.schoolID, studentID, guardianID); err != nil {
			t.Fatalf("link %s student to guardian: %v", label, err)
		}
		if _, err := fixture.pool.Exec(ctx, `
			INSERT INTO public.student_enrollments(
				school_id,student_id,academic_year_id,class_id,section_id,
				class_name_snapshot,section_name_snapshot,enrolled_at
			) VALUES($1,$2,$3,$4,$5,$6,$7,$8::date)
		`, fixture.schoolID, studentID, academicYearID, classID, targetSectionID,
			"Same-record Class "+suffix, sectionName, schoolToday); err != nil {
			t.Fatalf("enroll %s notification student: %v", label, err)
		}
		// Provision the Parent principal, verified mobile subtype, role, and official
		// guardian link through the same transaction boundary used by production.
		parentRegistration, err := NewParentRegistrationRepository(fixture.pool).ProvisionVerifiedMobile(ctx, mobile)
		if err != nil {
			t.Fatalf("provision %s verified Parent account and guardian link: %v", label, err)
		}
		parentPrincipalID = parentRegistration.Principal.ID
		return parentPrincipalID
	}
	affectedParentPrincipalID := createLinkedParent(sectionID, "A", "affected")
	unrelatedParentPrincipalID := createLinkedParent(otherSectionID, "B", "unrelated")

	hasAlertType := func(items []TimetablePublicationAlert, alertType string) (TimetablePublicationAlert, bool) {
		for _, item := range items {
			if item.AlertType == alertType {
				return item, true
			}
		}
		return TimetablePublicationAlert{}, false
	}
	teacherAlerts, err := repo.ListTimetablePublicationAlerts(ctx, fixture.staffPrincipalID, fixture.schoolID)
	if err != nil {
		t.Fatalf("list recipient-scoped alerts for affected teacher: %v", err)
	}
	parentAlerts, err := repo.ListTimetablePublicationAlerts(ctx, affectedParentPrincipalID, fixture.schoolID)
	if err != nil {
		t.Fatalf("list recipient-scoped alerts for affected parent: %v", err)
	}
	unrelatedParentAlerts, err := repo.ListTimetablePublicationAlerts(ctx, unrelatedParentPrincipalID, fixture.schoolID)
	if err != nil {
		t.Fatalf("list recipient-scoped alerts for unrelated parent: %v", err)
	}
	adminAlerts, err := repo.ListTimetablePublicationAlerts(ctx, fixture.adminPrincipalID, fixture.schoolID)
	if err != nil {
		t.Fatalf("list school-admin timetable alerts: %v", err)
	}
	teacherAppliedAlerts := make([]TimetablePublicationAlert, 0)
	for _, alert := range teacherAlerts {
		if alert.AlertType == "timetable_applied" { teacherAppliedAlerts = append(teacherAppliedAlerts, alert) }
	}
	parentAppliedAlerts := make([]TimetablePublicationAlert, 0)
	for _, alert := range parentAlerts {
		if alert.AlertType == "timetable_applied" { parentAppliedAlerts = append(parentAppliedAlerts, alert) }
	}
	_, teacherHasUpcoming := hasAlertType(teacherAlerts, "auto_publish_upcoming")
	_, parentHasUpcoming := hasAlertType(parentAlerts, "auto_publish_upcoming")
	_, adminHasApplied := hasAlertType(adminAlerts, "timetable_applied")
	_, adminHasUpcoming := hasAlertType(adminAlerts, "auto_publish_upcoming")
	if len(teacherAppliedAlerts)==0 || !teacherHasUpcoming || len(parentAppliedAlerts)==0 || !parentHasUpcoming ||
		!adminHasApplied || !adminHasUpcoming {
		t.Fatalf("affected recipients did not receive both applied/upcoming alerts: teacher=%+v parent=%+v admin=%+v",
			teacherAlerts, parentAlerts, adminAlerts)
	}
	if len(unrelatedParentAlerts) != 0 {
		t.Fatalf("unrelated parent received timetable alerts for another section: %+v", unrelatedParentAlerts)
	}

	for _, alert := range teacherAppliedAlerts {
		if err := repo.AcknowledgeTimetablePublicationAlert(ctx, fixture.staffPrincipalID, fixture.schoolID, alert.ID); err != nil {
			t.Fatalf("teacher acknowledges own applied notice %d: %v", alert.ID, err)
		}
	}
	teacherAlerts, err = repo.ListTimetablePublicationAlerts(ctx, fixture.staffPrincipalID, fixture.schoolID)
	if err != nil {
		t.Fatalf("reload teacher alerts after acknowledgement: %v", err)
	}
	parentAlerts, err = repo.ListTimetablePublicationAlerts(ctx, affectedParentPrincipalID, fixture.schoolID)
	if err != nil {
		t.Fatalf("reload parent alerts after teacher acknowledgement: %v", err)
	}
	if _, exists := hasAlertType(teacherAlerts, "timetable_applied"); exists {
		t.Fatalf("teacher still sees own acknowledged applied notice: %+v", teacherAlerts)
	}
	if _, exists := hasAlertType(parentAlerts, "timetable_applied"); !exists {
		t.Fatalf("teacher acknowledgement incorrectly hid the parent's applied notice: %+v", parentAlerts)
	}
	for _, alert := range parentAppliedAlerts {
		if err := repo.AcknowledgeTimetablePublicationAlert(ctx, affectedParentPrincipalID, fixture.schoolID, alert.ID); err != nil {
			t.Fatalf("parent acknowledges own applied notice %d: %v", alert.ID, err)
		}
	}
	parentAlerts, err = repo.ListTimetablePublicationAlerts(ctx, affectedParentPrincipalID, fixture.schoolID)
	if err != nil {
		t.Fatalf("reload parent alerts after acknowledgement: %v", err)
	}
	if _, exists := hasAlertType(parentAlerts, "timetable_applied"); exists {
		t.Fatalf("parent still sees own acknowledged applied notice: %+v", parentAlerts)
	}

	_, upcomingAlertExists := hasAlertType(teacherAlerts, "auto_publish_upcoming")
	if !upcomingAlertExists {
		t.Fatalf("teacher lost upcoming reminder after applied notice acknowledgement: %+v", teacherAlerts)
	}
	upcomingAlert, _ := hasAlertType(teacherAlerts, "auto_publish_upcoming")
	if err := repo.AcknowledgeTimetablePublicationAlert(ctx, fixture.staffPrincipalID, fixture.schoolID, upcomingAlert.ID); err == nil {
		t.Fatal("upcoming seven-day reminder was dismissible")
	}
	teacherAlerts, err = repo.ListTimetablePublicationAlerts(ctx, fixture.staffPrincipalID, fixture.schoolID)
	if err != nil {
		t.Fatalf("reload teacher alerts after attempted upcoming dismissal: %v", err)
	}
	if _, exists := hasAlertType(teacherAlerts, "auto_publish_upcoming"); !exists {
		t.Fatalf("upcoming reminder disappeared after attempted dismissal: %+v", teacherAlerts)
	}

	// Deletion must also ignore the retired source-workspace lock, withdraw
	// the current publication, and preserve the legacy workspace/publication
	// history while tombstoning the same original timetable record.
	if err := repo.DeleteTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, version.ID); err != nil {
		t.Fatalf("delete same Published timetable with a retired workspace row: %v", err)
	}
	var deletedArchiveCount, retainedPublicationCount, retainedWorkspaceCount int
	if err := fixture.pool.QueryRow(ctx, `
		SELECT
			(SELECT count(*) FROM public.timetable_version_archives
			  WHERE school_id=$1 AND timetable_version_id=$2 AND removal_action='deleted'),
			(SELECT count(*) FROM public.timetable_publications
			  WHERE school_id=$1 AND timetable_version_id=$2),
			(SELECT count(*) FROM public.timetable_published_edit_workspaces
			  WHERE school_id=$1 AND source_version_id=$2 AND state='editing')
	`, fixture.schoolID, version.ID).Scan(&deletedArchiveCount, &retainedPublicationCount, &retainedWorkspaceCount); err != nil {
		t.Fatalf("verify delete preserves legacy workspace and publication history: %v", err)
	}
	if deletedArchiveCount != 1 || retainedPublicationCount != 3 || retainedWorkspaceCount != 1 {
		t.Fatalf("delete with retired workspace did not preserve expected history: archives=%d publications=%d workspaces=%d; want 1/3/1",
			deletedArchiveCount, retainedPublicationCount, retainedWorkspaceCount)
	}

}
