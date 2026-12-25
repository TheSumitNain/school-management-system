package repository

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"time"
)

func TestTimetablePublicationBlocksDetachedLegacyUncoveredDecisionPostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	ctx := fixture.ctx
	suffix := fmt.Sprintf("%09d", time.Now().UnixNano()%1_000_000_000)
	_, schoolToday, err := attendanceCalendarSnapshot(ctx, time.Now().UTC())
	if err != nil {
		t.Fatalf("resolve school-local today for detachment fixture: %v", err)
	}
	today, err := time.Parse("2006-01-02", schoolToday)
	if err != nil {
		t.Fatalf("parse school-local today %q: %v", schoolToday, err)
	}
	daysUntilMonday := (8 - int(today.Weekday())) % 7
	if daysUntilMonday == 0 {
		daysUntilMonday = 7
	}
	effectiveDate := today.AddDate(0, 0, daysUntilMonday)
	effectiveFrom := effectiveDate.Format("2006-01-02")
	academicYearStart := today.AddDate(0, 0, -30).Format("2006-01-02")
	academicYearEnd := today.AddDate(0, 0, 335).Format("2006-01-02")

	var yearID, classID, sectionID, subjectID, teacherID, substituteID, roleID, assignmentID, substituteAssignmentID int64
	if err := fixture.pool.QueryRow(ctx, `
		INSERT INTO public.academic_years(school_id,name,starts_on,ends_on,status)
		VALUES($1,$2,$3::date,$4::date,'active') RETURNING id
	`, fixture.schoolID, "Detached uncovered publication "+suffix, academicYearStart, academicYearEnd).Scan(&yearID); err != nil {
		t.Fatalf("create active academic year: %v", err)
	}
	if err := fixture.pool.QueryRow(ctx, "INSERT INTO public.classes(school_id,name) VALUES($1,$2) RETURNING id", fixture.schoolID, "Detached Class "+suffix).Scan(&classID); err != nil {
		t.Fatalf("create class: %v", err)
	}
	if err := fixture.pool.QueryRow(ctx, "INSERT INTO public.sections(school_id,academic_year_id,class_id,name) VALUES($1,$2,$3,'A') RETURNING id", fixture.schoolID, yearID, classID).Scan(&sectionID); err != nil {
		t.Fatalf("create section: %v", err)
	}
	if err := fixture.pool.QueryRow(ctx, "INSERT INTO public.subjects(school_id,name) VALUES($1,$2) RETURNING id", fixture.schoolID, "Detached Subject "+suffix).Scan(&subjectID); err != nil {
		t.Fatalf("create subject: %v", err)
	}
	if err := fixture.pool.QueryRow(ctx, "INSERT INTO public.users(school_id,username,password_hash,status) VALUES($1,$2,'integration-password-hash','active') RETURNING principal_id", fixture.schoolID, "detached-"+suffix).Scan(&teacherID); err != nil {
		t.Fatalf("create teacher account: %v", err)
	}
	if _, err := fixture.pool.Exec(ctx, `INSERT INTO public.staff_profiles
		(principal_id,school_id,employee_code,full_name,designation,mobile_number,staff_type,employment_status)
		VALUES($1,$2,$3,'Detached Teacher','Teacher','9876543212','teaching','active')`,
		teacherID, fixture.schoolID, "DET-"+suffix); err != nil {
		t.Fatalf("create teacher profile: %v", err)
	}
	if err := fixture.pool.QueryRow(ctx, `SELECT id FROM public.roles
		WHERE school_id=$1 AND principal_type='staff' AND scope_type='school'
		  AND role_key='teacher' AND is_system=TRUE`, fixture.schoolID).Scan(&roleID); err != nil {
		t.Fatalf("load Teacher role: %v", err)
	}
	if _, err := fixture.pool.Exec(ctx, "INSERT INTO public.principal_roles(principal_id,role_id,assigned_by) VALUES($1,$2,$3)", teacherID, roleID, fixture.adminPrincipalID); err != nil {
		t.Fatalf("assign Teacher role: %v", err)
	}
	if err := fixture.pool.QueryRow(ctx, "INSERT INTO public.users(school_id,username,password_hash,status) VALUES($1,$2,'integration-password-hash','active') RETURNING principal_id", fixture.schoolID, "detached-sub-"+suffix).Scan(&substituteID); err != nil {
		t.Fatalf("create substitute account: %v", err)
	}
	if _, err := fixture.pool.Exec(ctx, `INSERT INTO public.staff_profiles
		(principal_id,school_id,employee_code,full_name,designation,mobile_number,staff_type,employment_status)
		VALUES($1,$2,$3,'Detached Substitute','Teacher','9876543213','teaching','active')`,
		substituteID, fixture.schoolID, "DETSUB-"+suffix); err != nil {
		t.Fatalf("create substitute profile: %v", err)
	}
	if _, err := fixture.pool.Exec(ctx, "INSERT INTO public.principal_roles(principal_id,role_id,assigned_by) VALUES($1,$2,$3)", substituteID, roleID, fixture.adminPrincipalID); err != nil {
		t.Fatalf("assign substitute Teacher role: %v", err)
	}
	if err := fixture.pool.QueryRow(ctx, `INSERT INTO public.teacher_subject_assignments
		(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id,effective_from)
		VALUES($1,$2,$3,$4,$5,$6,$7::date) RETURNING id`,
		fixture.schoolID, yearID, sectionID, subjectID, teacherID, fixture.adminPrincipalID, schoolToday).Scan(&assignmentID); err != nil {
		t.Fatalf("create teacher assignment: %v", err)
	}
	if err := fixture.pool.QueryRow(ctx, `INSERT INTO public.teacher_subject_assignments
		(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id,effective_from)
		VALUES($1,$2,$3,$4,$5,$6,$7::date) RETURNING id`,
		fixture.schoolID, yearID, sectionID, subjectID, substituteID, fixture.adminPrincipalID, effectiveFrom).Scan(&substituteAssignmentID); err != nil {
		t.Fatalf("create substitute teacher assignment: %v", err)
	}


	repo := newTimetablePublicationIntegrationRepository(t, fixture.ctx, fixture.pool)
	legacyPeriod, err := repo.SaveTimetablePeriod(ctx, fixture.adminPrincipalID, fixture.schoolID, 0, yearID, 1, "Legacy Monday", "09:00", "09:40", false)
	if err != nil { t.Fatalf("create legacy period: %v", err) }
	legacyEntry, err := repo.SaveTimetableEntry(ctx, fixture.adminPrincipalID, fixture.schoolID, 0, yearID, sectionID, subjectID, teacherID, assignmentID, legacyPeriod.ID, 1, nil)
	if err != nil { t.Fatalf("create legacy Monday timetable entry: %v", err) }
	uncovered, err := repo.MarkStaffSubstitutionUncovered(ctx, fixture.adminPrincipalID, fixture.schoolID, legacyEntry.ID, effectiveFrom, "Existing future lesson will be detached by first publication")
	if err != nil { t.Fatalf("record open uncovered decision for legacy lesson: %v", err) }
	secondLegacyPeriod, err := repo.SaveTimetablePeriod(ctx, fixture.adminPrincipalID, fixture.schoolID, 0, yearID, 2, "Legacy Monday P2", "09:45", "10:25", false)
	if err != nil { t.Fatalf("create second legacy period: %v", err) }
	secondLegacyEntry, err := repo.SaveTimetableEntry(ctx, fixture.adminPrincipalID, fixture.schoolID, 0, yearID, sectionID, subjectID, teacherID, assignmentID, secondLegacyPeriod.ID, 1, nil)
	if err != nil { t.Fatalf("create second legacy timetable entry: %v", err) }
	substitution, err := repo.CreateStaffSubstitution(ctx, fixture.adminPrincipalID, fixture.schoolID, secondLegacyEntry.ID, teacherID, substituteID, effectiveFrom, nil, "Existing future substitute will be detached by first publication")
	if err != nil { t.Fatalf("create active substitution on second legacy lesson: %v", err) }

	candidate, err := repo.CreateTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID: yearID, ScopeType: "school_default", DayScopeType: "all_week",
		WeekdayMask: 127, Priority: 0, Name: "Replacement Monday",
		StartDate: &effectiveFrom, EndDate: &academicYearEnd,
	})
	if err != nil { t.Fatalf("create candidate version: %v", err) }
	set, err := repo.CreateTimetableTimingSet(ctx, fixture.adminPrincipalID, fixture.schoolID, yearID, candidate.ID, "Replacement clock", 1)
	if err != nil { t.Fatalf("create candidate timing set: %v", err) }
	if _, err := repo.SetTimetableVersionWeekday(ctx, fixture.adminPrincipalID, fixture.schoolID, yearID, candidate.ID, 1, "working", &set.ID); err != nil {
		t.Fatalf("set candidate Monday working: %v", err)
	}
	for day:=2;day<=7;day++ {
		if _,err:=repo.SetTimetableVersionWeekday(ctx,fixture.adminPrincipalID,fixture.schoolID,yearID,candidate.ID,day,"non_working",nil);err!=nil {
			t.Fatalf("set candidate weekday %d non-working: %v",day,err)
		}
	}
	period, err := repo.SaveTimetableTimingSetPeriod(ctx, fixture.adminPrincipalID, fixture.schoolID, 0, yearID, candidate.ID, set.ID, 1, "Replacement P1", "10:00", "10:40", false)
	if err != nil { t.Fatalf("create candidate period: %v", err) }
	if _, err := repo.SaveTimetableVersionEntry(ctx, fixture.adminPrincipalID, fixture.schoolID, 0, yearID, candidate.ID, sectionID, assignmentID, period.ID, 1, nil); err != nil {
		t.Fatalf("create candidate timetable entry: %v", err)
	}

	impact, err := repo.LoadTimetablePublicationImpactForVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, candidate.ID, TimetablePublicationImpactInput{
		EffectiveFrom: effectiveFrom, Reason: "First publication preview",
	})
	if err != nil { t.Fatalf("load publication impact with detached legacy uncovered decision: %v", err) }
	if len(impact.Blockers) != 2 {
		t.Fatalf("publication blockers=%+v; want uncovered and active substitution blockers", impact.Blockers)
	}
	blockersByKind := map[string]TimetablePublicationOperationalBlocker{}
	for _, blocker := range impact.Blockers {
		if blocker.Date != effectiveFrom { t.Fatalf("publication blocker date=%s; want %s", blocker.Date, effectiveFrom) }
		blockersByKind[blocker.Kind] = blocker
	}
	uncoveredBlocker := blockersByKind["open_uncovered_period"]
	substitutionBlocker := blockersByKind["active_substitution"]
	if uncoveredBlocker.EntryID != legacyEntry.ID || uncoveredBlocker.OperationalRecordType != "staff_substitution_uncovered_periods" || uncoveredBlocker.OperationalRecordID != uncovered.ID {
		t.Fatalf("detached uncovered blocker identity mismatch: %+v", uncoveredBlocker)
	}
	if substitutionBlocker.EntryID != secondLegacyEntry.ID || substitutionBlocker.OperationalRecordType != "staff_substitutions" || substitutionBlocker.OperationalRecordID != substitution.ID {
		t.Fatalf("detached substitution blocker identity mismatch: %+v", substitutionBlocker)
	}
	if impact.CanPublish {
		t.Fatal("preview says can_publish despite an open uncovered decision on the detached legacy lesson")
	}
	// A valid but intentionally empty candidate still detaches every old
	// lesson in its scope. The operational-cover scan must not be skipped just
	// because there are no candidate entry IDs to validate for teacher eligibility.
	emptyCandidate, err := repo.CreateTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID: yearID, ScopeType: "school_default", DayScopeType: "all_week",
		WeekdayMask: 127, Priority: 0, Name: "Empty replacement Monday",
		StartDate: &effectiveFrom, EndDate: &academicYearEnd,
	})
	if err != nil { t.Fatalf("create empty replacement candidate: %v", err) }
	emptySet, err := repo.CreateTimetableTimingSet(ctx, fixture.adminPrincipalID, fixture.schoolID, yearID, emptyCandidate.ID, "Empty replacement clock", 1)
	if err != nil { t.Fatalf("create empty replacement timing set: %v", err) }
	if _, err := repo.SetTimetableVersionWeekday(ctx, fixture.adminPrincipalID, fixture.schoolID, yearID, emptyCandidate.ID, 1, "working", &emptySet.ID); err != nil {
		t.Fatalf("set empty replacement Monday working: %v", err)
	}
	for day:=2;day<=7;day++ {
		if _,err:=repo.SetTimetableVersionWeekday(ctx,fixture.adminPrincipalID,fixture.schoolID,yearID,emptyCandidate.ID,day,"non_working",nil);err!=nil {
			t.Fatalf("set empty replacement weekday %d non-working: %v",day,err)
		}
	}
	if _, err := repo.SaveTimetableTimingSetPeriod(ctx, fixture.adminPrincipalID, fixture.schoolID, 0, yearID,
		emptyCandidate.ID, emptySet.ID, 1, "Empty replacement P1", "10:00", "10:40", false); err != nil {
		t.Fatalf("create empty replacement period: %v", err)
	}
	emptyImpact, err := repo.LoadTimetablePublicationImpactForVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, emptyCandidate.ID, TimetablePublicationImpactInput{
		EffectiveFrom: effectiveFrom, Reason: "Empty replacement must retain operational covers",
	})
	if err != nil { t.Fatalf("load impact for empty replacement candidate: %v", err) }
	emptyBlockersByKind := map[string]TimetablePublicationOperationalBlocker{}
	for _, blocker := range emptyImpact.Blockers { emptyBlockersByKind[blocker.Kind] = blocker }
	emptyUncoveredBlocker := emptyBlockersByKind["open_uncovered_period"]
	emptySubstitutionBlocker := emptyBlockersByKind["active_substitution"]
	if emptyUncoveredBlocker.OperationalRecordID != uncovered.ID ||
		emptyUncoveredBlocker.EntryID != legacyEntry.ID ||
		emptySubstitutionBlocker.OperationalRecordID != substitution.ID ||
		emptySubstitutionBlocker.EntryID != secondLegacyEntry.ID {
		t.Fatalf("empty candidate failed to report detached future operational records: %+v", emptyImpact.Blockers)
	}
	if emptyImpact.CanPublish {
		t.Fatal("empty candidate preview says can_publish despite detached future operational records")
	}
	if _, err := repo.PublishTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, emptyCandidate.ID, PublishTimetableVersionInput{
		EffectiveFrom: effectiveFrom, Reason: "Empty candidate must not detach future covers",
	}); err != ErrTimetablePublicationBlocked {
		t.Fatalf("publish empty candidate with detached future covers error=%v; want ErrTimetablePublicationBlocked", err)
	}

	if _, err := repo.PublishTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, candidate.ID, PublishTimetableVersionInput{
		EffectiveFrom: effectiveFrom, Reason: "Must not detach uncovered lesson",
	}); err != ErrTimetablePublicationBlocked {
		t.Fatalf("publish with detached uncovered decision error=%v; want ErrTimetablePublicationBlocked", err)
	}
	var publicationCount int
	if err := fixture.pool.QueryRow(ctx, "SELECT count(*) FROM public.timetable_publications WHERE school_id=$1 AND academic_year_id=$2", fixture.schoolID, yearID).Scan(&publicationCount); err != nil {
		t.Fatalf("verify blocked publication ledger: %v", err)
	}
	if publicationCount != 0 {
		t.Fatalf("blocked publication wrote %d ledger rows; want none", publicationCount)
	}
}


func TestV129PublicationReasonLimitUsesUTF8BytesPostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	ctx := fixture.ctx

	callPublication := func(reason string) error {
		var publicationID int64
		return fixture.pool.QueryRow(ctx, `
			SELECT id
			FROM public.publish_timetable_version_unverified($1,$2,$3,$4,$5::date,$6,$7)
		`, fixture.adminPrincipalID, fixture.schoolID, int64(1), int64(1), "2026-12-16", reason, nil).Scan(&publicationID)
	}

	// 251 Unicode characters occupy 502 UTF-8 bytes. The old character-count
	// check accepted this even though Go's signed canonical contract caps bytes.
	err := callPublication(strings.Repeat("é", 251))
	var tooLong *pgconn.PgError
	if !errors.As(err, &tooLong) || tooLong.Code != "23514" {
		t.Fatalf("502-byte reason error = %v, want SQLSTATE 23514 before actor/lock checks", err)
	}

	// Exactly 500 UTF-8 bytes must pass the input-length guard and reach the
	// next invariant. This fixture deliberately holds no schedule mutex.
	err = callPublication(strings.Repeat("é", 250))
	var missingMutex *pgconn.PgError
	if !errors.As(err, &missingMutex) || missingMutex.Code != "55000" {
		t.Fatalf("500-byte reason error = %v, want SQLSTATE 55000 from missing schedule mutex", err)
	}
}
