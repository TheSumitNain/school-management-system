package repository

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"school-management-system/internal/schooltime"
)

// TestStaffSubstitutionRejectsActualForeignSchoolRecordsPostgresIntegration
// proves record-level tenant isolation with real IDs created for a second
// school. The entire fixture is rolled back; no persistent school data remains.
func TestStaffSubstitutionRejectsActualForeignSchoolRecordsPostgresIntegration(t *testing.T) {
	_, pool, homeUserID := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin rollback-scoped tenant-isolation test: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var homeSchoolID, homeActorID int64
	if err := tx.QueryRow(ctx, `SELECT school_id, principal_id FROM users WHERE id=$1`, homeUserID).
		Scan(&homeSchoolID, &homeActorID); err != nil {
		t.Fatalf("load home actor fixture: %v", err)
	}
	ctx = integrationSchoolCalendarContextForSchool(t, ctx, pool, homeSchoolID)
	// The shared integration helper creates a user/principal but deliberately
	// does not create an HR profile. Repository authorization requires active
	// staff employment, so complete the home actor fixture before assigning role.
	suffix := time.Now().UnixNano()
	if _, err := tx.Exec(ctx, `INSERT INTO staff_profiles
		(principal_id,school_id,employee_code,full_name,designation,mobile_number,staff_type)
		VALUES($1,$2,$3,'Home School Admin','School Administrator','9876543212','non_teaching')`,
		homeActorID, homeSchoolID, fmt.Sprintf("HA-%d", suffix)); err != nil {
		t.Fatalf("create home actor staff profile: %v", err)
	}

	// The repository requires the normal School Admin permission path. Grant
	// the helper-created home actor the provisioned system role as existing
	// substitution integration tests do.
	var homeAdminRoleID int64
	if err := tx.QueryRow(ctx, `SELECT id FROM roles
		WHERE school_id=$1 AND principal_type='staff' AND scope_type='school'
		  AND role_key='school_admin' AND is_system=TRUE`, homeSchoolID).Scan(&homeAdminRoleID); err != nil {
		t.Fatalf("load home School Admin role: %v", err)
	}
	var platformAdminID int64
	err = tx.QueryRow(ctx, `SELECT ap.id FROM platform_admin_accounts pa
		JOIN auth_principals ap ON ap.id=pa.principal_id
		JOIN principal_roles pr ON pr.principal_id=ap.id AND pr.revoked_at IS NULL
		JOIN roles r ON r.id=pr.role_id
		JOIN role_permissions rp ON rp.role_id=r.id
		JOIN permissions p ON p.id=rp.permission_id
		WHERE ap.principal_type='platform_admin' AND ap.status='active'
		  AND r.role_key='platform_admin' AND r.scope_type='platform' AND r.is_system=TRUE
		  AND p.permission_key='platform.school_admins.create'
		LIMIT 1`).Scan(&platformAdminID)
	if errors.Is(err, pgx.ErrNoRows) {
		var bootstrapExists bool
		if checkErr := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM platform_admin_accounts)
			OR EXISTS(SELECT 1 FROM principal_roles pr JOIN roles r ON r.id=pr.role_id
				WHERE r.principal_type='platform_admin' AND r.scope_type='platform'
				  AND r.role_key='platform_admin')`).Scan(&bootstrapExists); checkErr != nil {
			t.Fatalf("check Platform Admin bootstrap state: %v", checkErr)
		}
		if bootstrapExists {
			t.Skip("Platform Admin bootstrap exists but no active administrator has platform.school_admins.create")
		}
		platformAdminID, err = NewPlatformAdminRepository(pool).bootstrapFirstInTx(
			ctx, tx, fmt.Sprintf("substitution-tenant-test-%d@example.invalid", time.Now().UnixNano()),
			"integration-test-password-hash",
		)
	}
	if err != nil {
		t.Fatalf("resolve Platform Admin fixture: %v", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO principal_roles(principal_id,role_id,assigned_by)
		VALUES($1,$2,$3)`, homeActorID, homeAdminRoleID, platformAdminID); err != nil {
		t.Fatalf("grant home actor School Admin role: %v", err)
	}

	var foreignSchoolID int64
	if err := tx.QueryRow(ctx, `INSERT INTO schools(name,code,status)
		VALUES($1,$2,'pending_setup') RETURNING id`,
		fmt.Sprintf("Foreign substitution school %d", suffix), fmt.Sprintf("FST-%d", suffix),
	).Scan(&foreignSchoolID); err != nil {
		t.Fatalf("create second school and provision its system roles: %v", err)
	}
	// Date-sensitive timetable triggers fail closed until each tenant has an
	// explicitly configured timezone. Configure the foreign fixture school
	// before creating timetable entries; the home-school context above does
	// not configure or substitute for the foreign tenant's timezone.
	if _, err := tx.Exec(ctx, `UPDATE schools SET timezone='America/Los_Angeles' WHERE id=$1`, foreignSchoolID); err != nil {
		t.Fatalf("configure foreign school timezone: %v", err)
	}

	var foreignOriginalID, foreignSubstituteID int64
	for _, staff := range []struct {
		username, code, name string
		target *int64
	}{
		{fmt.Sprintf("forig-%d", suffix), fmt.Sprintf("FO-%d", suffix), "Foreign Original Teacher", &foreignOriginalID},
		{fmt.Sprintf("fsub-%d", suffix), fmt.Sprintf("FS-%d", suffix), "Foreign Substitute Teacher", &foreignSubstituteID},
	} {
		var userID int64
		if err := tx.QueryRow(ctx, `INSERT INTO users(school_id,username,password_hash,status)
			VALUES($1,$2,'integration-test-password-hash','active')
			RETURNING id,principal_id`, foreignSchoolID, staff.username).Scan(&userID, staff.target); err != nil {
			t.Fatalf("create foreign teacher %s: %v", staff.name, err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO staff_profiles
			(principal_id,school_id,employee_code,full_name,designation,mobile_number,staff_type)
			VALUES($1,$2,$3,$4,'Teacher','9876543210','teaching')`,
			*staff.target, foreignSchoolID, staff.code, staff.name); err != nil {
			t.Fatalf("create foreign staff profile %s: %v", staff.name, err)
		}
	}
	var foreignTeacherRoleID, foreignAdminRoleID int64
	if err := tx.QueryRow(ctx, `SELECT id FROM roles
		WHERE school_id=$1 AND principal_type='staff' AND scope_type='school'
		  AND role_key='teacher' AND is_system=TRUE`, foreignSchoolID).Scan(&foreignTeacherRoleID); err != nil {
		t.Fatalf("load foreign Teacher role: %v", err)
	}
	if err := tx.QueryRow(ctx, `SELECT id FROM roles
		WHERE school_id=$1 AND principal_type='staff' AND scope_type='school'
		  AND role_key='school_admin' AND is_system=TRUE`, foreignSchoolID).Scan(&foreignAdminRoleID); err != nil {
		t.Fatalf("load foreign School Admin role: %v", err)
	}
	// School Admin role assignment is the one staff-role bootstrap path that
	// a Platform Admin with platform.school_admins.create may perform.
	var foreignAdminID int64
	if err := tx.QueryRow(ctx, `INSERT INTO users(school_id,username,password_hash,status)
		VALUES($1,$2,'integration-test-password-hash','active') RETURNING principal_id`,
		foreignSchoolID, fmt.Sprintf("fadmin-%d", suffix)).Scan(&foreignAdminID); err != nil {
		t.Fatalf("create foreign School Admin user: %v", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO staff_profiles
		(principal_id,school_id,employee_code,full_name,designation,mobile_number,staff_type)
		VALUES($1,$2,$3,'Foreign School Admin','School Administrator','9876543211','non_teaching')`,
		foreignAdminID, foreignSchoolID, fmt.Sprintf("FA-%d", suffix)); err != nil {
		t.Fatalf("create foreign School Admin profile: %v", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO principal_roles(principal_id,role_id,assigned_by)
		VALUES($1,$2,$3)`, foreignAdminID, foreignAdminRoleID, platformAdminID); err != nil {
		t.Fatalf("assign foreign School Admin role: %v", err)
	}
	// Routine Teacher role assignments must then be performed by that same-
	// school School Admin, not by the Platform Admin.
	for _, principalID := range []int64{foreignOriginalID, foreignSubstituteID} {
		if _, err := tx.Exec(ctx, `INSERT INTO principal_roles(principal_id,role_id,assigned_by)
			VALUES($1,$2,$3)`, principalID, foreignTeacherRoleID, foreignAdminID); err != nil {
			t.Fatalf("assign foreign Teacher role to principal %d: %v", principalID, err)
		}
	}

	var yearID, classID, sectionID, subjectID, periodOneID, periodTwoID int64
	if err := tx.QueryRow(ctx, `INSERT INTO academic_years(school_id,name,starts_on,ends_on,status)
		VALUES($1,$2,DATE '2026-04-01',DATE '2027-03-31','active') RETURNING id`,
		foreignSchoolID, fmt.Sprintf("Foreign AY %d", suffix)).Scan(&yearID); err != nil {
		t.Fatalf("create foreign academic year: %v", err)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO classes(school_id,name)
		VALUES($1,$2) RETURNING id`, foreignSchoolID, fmt.Sprintf("Foreign class %d", suffix)).Scan(&classID); err != nil {
		t.Fatalf("create foreign class: %v", err)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO sections(school_id,academic_year_id,class_id,name)
		VALUES($1,$2,$3,'A') RETURNING id`, foreignSchoolID, yearID, classID).Scan(&sectionID); err != nil {
		t.Fatalf("create foreign section: %v", err)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO subjects(school_id,name)
		VALUES($1,$2) RETURNING id`, foreignSchoolID, fmt.Sprintf("Foreign subject %d", suffix)).Scan(&subjectID); err != nil {
		t.Fatalf("create foreign subject: %v", err)
	}
	for _, period := range []struct {
		number int
		name string
		target *int64
	}{
		{1, "Foreign Period 1", &periodOneID},
		{2, "Foreign Period 2", &periodTwoID},
	} {
		if err := tx.QueryRow(ctx, `INSERT INTO timetable_periods
			(school_id,academic_year_id,period_number,name,starts_at,ends_at)
			VALUES($1,$2,$3,$4,TIME '09:00' + ($3 - 1) * INTERVAL '1 hour',
			       TIME '09:40' + ($3 - 1) * INTERVAL '1 hour') RETURNING id`,
			foreignSchoolID, yearID, period.number, period.name).Scan(period.target); err != nil {
			t.Fatalf("create %s: %v", period.name, err)
		}
	}

	var originalAssignmentID, substituteAssignmentID int64
	if err := tx.QueryRow(ctx, `INSERT INTO teacher_subject_assignments
		(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id,effective_from)
		VALUES($1,$2,$3,$4,$5,$6,DATE '2026-04-01') RETURNING id`,
		foreignSchoolID, yearID, sectionID, subjectID, foreignOriginalID, foreignAdminID).Scan(&originalAssignmentID); err != nil {
		t.Fatalf("create foreign original teacher assignment: %v", err)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO teacher_subject_assignments
		(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id,effective_from)
		VALUES($1,$2,$3,$4,$5,$6,DATE '2026-04-01') RETURNING id`,
		foreignSchoolID, yearID, sectionID, subjectID, foreignSubstituteID, foreignAdminID).Scan(&substituteAssignmentID); err != nil {
		t.Fatalf("create foreign substitute assignment: %v", err)
	}

	foreignCalendar, calendarErr := schooltime.NewCalendar("America/Los_Angeles")
	if calendarErr != nil { t.Fatalf("create foreign-school calendar: %v", calendarErr) }
	foreignTodayValue, calendarErr := foreignCalendar.TodayDateAt(time.Now())
	if calendarErr != nil { t.Fatalf("derive foreign-school date: %v", calendarErr) }
	foreignToday, calendarErr := time.Parse("2006-01-02", foreignTodayValue)
	if calendarErr != nil { t.Fatalf("parse foreign-school date %q: %v", foreignTodayValue, calendarErr) }
	daysUntilMonday := (int(time.Monday) - int(foreignToday.Weekday()) + 7) % 7
	if daysUntilMonday == 0 { daysUntilMonday = 7 }
	coverDate := foreignToday.AddDate(0, 0, daysUntilMonday).Format("2006-01-02")
	var foreignSubstitutionEntryID, foreignUncoveredEntryID int64
	for _, lesson := range []struct {
		periodID, assignmentID int64
		target *int64
	}{
		{periodOneID, originalAssignmentID, &foreignSubstitutionEntryID},
		{periodTwoID, originalAssignmentID, &foreignUncoveredEntryID},
	} {
		if err := tx.QueryRow(ctx, `INSERT INTO timetable_entries
			(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,
			 teacher_subject_assignment_id,period_id,day_of_week,created_by_principal_id,updated_by_principal_id)
			VALUES($1,$2,$3,$4,$5,$6,$7,1,$5,$5) RETURNING id`,
			foreignSchoolID, yearID, sectionID, subjectID, foreignOriginalID,
			lesson.assignmentID, lesson.periodID).Scan(lesson.target); err != nil {
			t.Fatalf("create foreign timetable lesson: %v", err)
		}
	}

	var foreignSubstitutionID int64
	if err := tx.QueryRow(ctx, `INSERT INTO staff_substitutions
		(school_id,timetable_entry_id,period_id,cover_date,original_teacher_principal_id,
		 substitute_teacher_principal_id,reason,created_by_principal_id)
		VALUES($1,$2,$3,$4::date,$5,$6,'Foreign school cover',$5) RETURNING id`,
		foreignSchoolID, foreignSubstitutionEntryID, periodOneID, coverDate,
		foreignOriginalID, foreignSubstituteID).Scan(&foreignSubstitutionID); err != nil {
		t.Fatalf("create actual foreign substitution record: %v", err)
	}
	var foreignUncoveredID int64
	if err := tx.QueryRow(ctx, `INSERT INTO staff_substitution_uncovered_periods
		(school_id,timetable_entry_id,cover_date,reason,recorded_by_principal_id)
		VALUES($1,$2,$3::date,'Foreign school uncovered lesson',$4) RETURNING id`,
		foreignSchoolID, foreignUncoveredEntryID, coverDate, foreignOriginalID).Scan(&foreignUncoveredID); err != nil {
		t.Fatalf("create actual foreign uncovered-period record: %v", err)
	}

	homeRepo := NewAcademicRepository(tx)
	substitutions, err := homeRepo.ListStaffSubstitutions(ctx, homeActorID, homeSchoolID, coverDate, coverDate, 0)
	if err != nil {
		t.Fatalf("list home-school substitutions: %v", err)
	}
	for _, item := range substitutions {
		if item.ID == foreignSubstitutionID {
			t.Fatalf("home-school substitution list leaked foreign record ID %d", foreignSubstitutionID)
		}
	}
	if err := homeRepo.CancelStaffSubstitution(ctx, homeActorID, homeSchoolID, foreignSubstitutionID); !errors.Is(err, ErrStaffSubstitutionNotFound) {
		t.Fatalf("cancel using actual foreign substitution ID returned %v; want ErrStaffSubstitutionNotFound", err)
	}
	if _, err := homeRepo.ReplaceStaffSubstitution(ctx, homeActorID, homeSchoolID, foreignSubstitutionID, foreignSubstituteID, "Foreign record isolation"); !errors.Is(err, ErrStaffSubstitutionNotFound) {
		t.Fatalf("replace using actual foreign substitution ID returned %v; want ErrStaffSubstitutionNotFound", err)
	}
	var foreignStatus string
	if err := tx.QueryRow(ctx, `SELECT status FROM staff_substitutions WHERE school_id=$1 AND id=$2`, foreignSchoolID, foreignSubstitutionID).Scan(&foreignStatus); err != nil {
		t.Fatalf("verify foreign substitution after rejected home-school mutations: %v", err)
	}
	if foreignStatus != "active" {
		t.Fatalf("foreign substitution status changed after home-school cancel/replace attempts: %q", foreignStatus)
	}
	var foreignReplacementCount int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM staff_substitutions WHERE school_id=$1 AND timetable_entry_id=$2 AND cover_date=$3::date`, foreignSchoolID, foreignSubstitutionEntryID, coverDate).Scan(&foreignReplacementCount); err != nil {
		t.Fatalf("count foreign substitution rows after rejected replacement: %v", err)
	}
	if foreignReplacementCount != 1 {
		t.Fatalf("foreign substitution rows=%d after rejected replacement; want original row only", foreignReplacementCount)
	}

	uncoveredPage, err := homeRepo.ListStaffSubstitutionUncoveredPage(ctx, homeActorID, homeSchoolID, coverDate, coverDate, 1, 50)
	if err != nil {
		t.Fatalf("list home-school uncovered decisions: %v", err)
	}
	for _, item := range uncoveredPage.Items {
		if item.ID == foreignUncoveredID {
			t.Fatalf("home-school uncovered list leaked foreign record ID %d", foreignUncoveredID)
		}
	}
	if _, err := homeRepo.MarkStaffSubstitutionUncovered(ctx, homeActorID, homeSchoolID, foreignUncoveredEntryID, coverDate, "Must not cross school boundary"); !errors.Is(err, ErrInvalidStaffSubstitution) {
		t.Fatalf("mark uncovered using actual foreign timetable ID returned %v; want ErrInvalidStaffSubstitution", err)
	}
	var homeUncoveredCount int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM staff_substitution_uncovered_periods WHERE school_id=$1 AND timetable_entry_id=$2 AND cover_date=$3::date`, homeSchoolID, foreignUncoveredEntryID, coverDate).Scan(&homeUncoveredCount); err != nil {
		t.Fatalf("verify no home-school uncovered row was created for foreign timetable ID: %v", err)
	}
	if homeUncoveredCount != 0 {
		t.Fatalf("home-school uncovered rows created for foreign timetable ID: %d", homeUncoveredCount)
	}
	if _, err := homeRepo.ListStaffSubstitutionCandidates(ctx, homeActorID, homeSchoolID, foreignSubstitutionEntryID, 0, coverDate); !errors.Is(err, ErrStaffSubstitutionNotFound) {
		t.Fatalf("candidate lookup using actual foreign timetable ID returned %v; want ErrStaffSubstitutionNotFound", err)
	}
}
