package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"school-management-system/internal/models"
	"school-management-system/internal/schooltime"
)

// TestAcademicFoundationAndStudentLifecyclePostgresIntegration exercises
// academic setup, enrollment history, teacher scope, tenant FKs, and the
// current section-curriculum and student-choice lifecycle through production repositories.
func TestAcademicFoundationAndStudentLifecyclePostgresIntegration(t *testing.T) {
	_, pool, userID := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin rollback-scoped V17 test: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Expected constraint failures are isolated in nested transactions because
	// PostgreSQL aborts the current transaction after a failed statement.
	expectRejected := func(label string, operation func() error) {
		t.Helper()
		savepoint, savepointErr := tx.Begin(ctx)
		if savepointErr != nil {
			t.Fatalf("begin savepoint for %s: %v", label, savepointErr)
		}
		operationErr := operation()
		if rollbackErr := savepoint.Rollback(ctx); rollbackErr != nil {
			t.Fatalf("rollback savepoint for %s: %v", label, rollbackErr)
		}
		if operationErr == nil {
			t.Fatalf("%s unexpectedly succeeded", label)
		}
	}

	var schoolID, actorPrincipalID, teacherPrincipalID int64
	if err := tx.QueryRow(ctx, `
		SELECT school_id, principal_id FROM users WHERE id = $1
	`, userID).Scan(&schoolID, &actorPrincipalID); err != nil {
		t.Fatalf("load active staff actor fixture: %v", err)
	}
	var timezone string
	if err := tx.QueryRow(ctx, `SELECT timezone FROM schools WHERE id=$1`, schoolID).Scan(&timezone); err != nil { t.Fatalf("load school timezone: %v", err) }
	calendar, err := schooltime.NewCalendar(timezone)
	if err != nil { t.Fatalf("create school calendar: %v", err) }
	ctx, err = schooltime.WithCalendar(ctx, calendar)
	if err != nil { t.Fatalf("attach school calendar: %v", err) }
	today, err := calendar.TodayDateAt(time.Now().UTC())
	if err != nil { t.Fatalf("resolve school-local today: %v", err) }

	var hasV17 bool
	if err := tx.QueryRow(ctx, `
		SELECT to_regclass('public.academic_years') IS NOT NULL
		   AND to_regclass('public.classes') IS NOT NULL
		   AND to_regclass('public.sections') IS NOT NULL
		   AND to_regclass('public.subjects') IS NOT NULL
		   AND to_regclass('public.student_enrollments') IS NOT NULL
		   AND to_regclass('public.teacher_subject_assignments') IS NOT NULL
		   AND to_regclass('public.class_incharge_assignments') IS NOT NULL
	`).Scan(&hasV17); err != nil {
		t.Fatalf("detect V17 academic schema: %v", err)
	}
	if !hasV17 {
		t.Fatal("V17 academic foundation is missing; apply migrations to school_management_test first")
	}
	var enrolledAtHasDefault bool
	if err := tx.QueryRow(ctx, `
		SELECT column_default IS NOT NULL
		  FROM information_schema.columns
		 WHERE table_schema='public' AND table_name='student_enrollments' AND column_name='enrolled_at'
	`).Scan(&enrolledAtHasDefault); err != nil { t.Fatalf("inspect enrollment DATE default: %v", err) }
	if enrolledAtHasDefault { t.Fatal("student_enrollments.enrolled_at must require an explicit school-local DATE") }

	var hasV44 bool
	if err := tx.QueryRow(ctx, `
		SELECT to_regclass('public.class_curricula') IS NOT NULL
		   AND to_regclass('public.class_curriculum_optional_groups') IS NOT NULL
		   AND to_regclass('public.class_curriculum_subjects') IS NOT NULL
		   AND to_regclass('public.student_enrollment_curricula') IS NOT NULL
		   AND to_regclass('public.student_enrollment_subject_selections') IS NOT NULL
	`).Scan(&hasV44); err != nil {
		t.Fatalf("detect V44 student curriculum schema: %v", err)
	}
	if !hasV44 {
		t.Fatal("V44 student curriculum schema is missing; apply migrations to school_management_test first")
	}

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	if err := tx.QueryRow(ctx, `
		INSERT INTO users (school_id, username, password_hash, status)
		VALUES ($1, $2, $3, 'active') RETURNING principal_id
	`, schoolID, "v17-teacher-"+suffix, "integration-test-password-hash").Scan(&teacherPrincipalID); err != nil {
		t.Fatalf("create Teacher account fixture: %v", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO staff_profiles
			(principal_id, school_id, employee_code, full_name, designation, mobile_number, staff_type)
		VALUES ($1, $2, $3, 'V17 Teaching Teacher', 'Teacher', '9876543210', 'teaching')
	`, teacherPrincipalID, schoolID, "T0-"+suffix); err != nil {
		t.Fatalf("create Teaching profile for Teacher fixture: %v", err)
	}
	// The principal_roles guard requires the assigning actor to be an
	// authorized School Admin. Grant that role to the fixture actor through a
	// rollback-scoped Platform Admin, matching the production authorization path.
	var schoolAdminRoleID int64
	if err := tx.QueryRow(ctx, `
		SELECT id FROM roles
		 WHERE school_id = $1 AND principal_type = 'staff'
		   AND scope_type = 'school' AND role_key = 'school_admin' AND is_system = TRUE
	`, schoolID).Scan(&schoolAdminRoleID); err != nil {
		t.Fatalf("load system School Admin role: %v", err)
	}
	var platformAdminPrincipalID int64
	err = tx.QueryRow(ctx, `
		SELECT ap.id
		  FROM platform_admin_accounts pa
		  JOIN auth_principals ap ON ap.id = pa.principal_id
		  JOIN principal_roles pr ON pr.principal_id = ap.id AND pr.revoked_at IS NULL
		  JOIN roles r ON r.id = pr.role_id
		  JOIN role_permissions rp ON rp.role_id = r.id
		  JOIN permissions p ON p.id = rp.permission_id
		 WHERE ap.principal_type = 'platform_admin'
		   AND ap.status = 'active'
		   AND r.role_key = 'platform_admin'
		   AND r.scope_type = 'platform'
		   AND r.is_system = TRUE
		   AND p.permission_key = 'platform.permissions.delegate'
		   AND p.scope_type = 'platform'
		   AND p.is_active = TRUE
		 LIMIT 1
	`).Scan(&platformAdminPrincipalID)
	if err != nil {
		var bootstrapExists bool
		if checkErr := tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM platform_admin_accounts)
			    OR EXISTS (
			        SELECT 1 FROM principal_roles pr
			        JOIN roles r ON r.id = pr.role_id
			        WHERE r.principal_type = 'platform_admin'
			          AND r.scope_type = 'platform'
			          AND r.role_key = 'platform_admin'
			    )
		`).Scan(&bootstrapExists); checkErr != nil {
			t.Fatalf("check Platform Admin bootstrap state: %v", checkErr)
		}
		if bootstrapExists {
			t.Skip("Platform Admin bootstrap exists but no active administrator has platform.permissions.delegate")
		}
		platformAdminPrincipalID, err = NewPlatformAdminRepository(pool).bootstrapFirstInTx(
			ctx, tx, fmt.Sprintf("academic-v17-%s@example.invalid", suffix),
			"integration-test-password-hash",
		)
		if err != nil {
			t.Fatalf("create rollback-scoped Platform Admin fixture: %v", err)
		}
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO principal_roles (principal_id, role_id, assigned_by)
		VALUES ($1, $2, $3)
	`, actorPrincipalID, schoolAdminRoleID, platformAdminPrincipalID); err != nil {
		t.Fatalf("grant School Admin role to fixture actor: %v", err)
	}

	var teacherRoleID int64
	if err := tx.QueryRow(ctx, `
		SELECT id FROM roles
		 WHERE school_id = $1 AND principal_type = 'staff'
		   AND scope_type = 'school' AND role_key = 'teacher' AND is_system = TRUE
	`, schoolID).Scan(&teacherRoleID); err != nil {
		t.Fatalf("load system Teacher role: %v", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO principal_roles (principal_id, role_id, assigned_by)
		VALUES ($1, $2, $3)
	`, teacherPrincipalID, teacherRoleID, actorPrincipalID); err != nil {
		t.Fatalf("assign Teacher role to fixture: %v", err)
	}
	var successorTeacherPrincipalID int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO users (school_id, username, password_hash, status)
		VALUES ($1, $2, $3, 'active') RETURNING principal_id
	`, schoolID, "v17-next-"+suffix, "integration-test-password-hash").Scan(&successorTeacherPrincipalID); err != nil {
		t.Fatalf("create successor Teacher account fixture: %v", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO staff_profiles
			(principal_id, school_id, employee_code, full_name, designation, mobile_number, staff_type)
		VALUES ($1, $2, $3, 'V17 Successor Teacher', 'Teacher', '9876543211', 'teaching')
	`, successorTeacherPrincipalID, schoolID, "T1-"+suffix); err != nil {
		t.Fatalf("create successor Teaching profile: %v", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO principal_roles (principal_id, role_id, assigned_by)
		VALUES ($1, $2, $3)
	`, successorTeacherPrincipalID, teacherRoleID, actorPrincipalID); err != nil {
		t.Fatalf("assign Teacher role to successor fixture: %v", err)
	}
	var nonTeachingPrincipalID int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO users (school_id, username, password_hash, status)
		VALUES ($1, $2, $3, 'active') RETURNING principal_id
	`, schoolID, "v17-nt-"+suffix, "integration-test-password-hash").Scan(&nonTeachingPrincipalID); err != nil {
		t.Fatalf("create non-teaching staff account: %v", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO staff_profiles
			(principal_id, school_id, employee_code, full_name, designation, mobile_number, employment_status, staff_type)
		VALUES ($1, $2, $3, 'Non-teaching Employee', 'Office Staff', '9876543212', 'active', 'non_teaching')
	`, nonTeachingPrincipalID, schoolID, "NT-"+suffix); err != nil {
		t.Fatalf("create non-teaching profile fixture: %v", err)
	}
	// V73 prevents the Teacher role from being assigned to Non-teaching staff.


	// Legacy profiles with NULL Staff Type and explicitly inactive Teaching
	// profiles remain ineligible. V73 prevents new Teacher grants to either; the
	// dedicated role repository integration test also simulates a legacy mismatch.
	var legacyPrincipalID, inactivePrincipalID int64
	teachingType := "teaching"
	for _, fixture := range []struct {
		username, code, fullName, employment string
		staffType *string
		principalID *int64
	}{
		{username: "v17-legacy-" + suffix, code: "LG-" + suffix, fullName: "Legacy Unclassified", employment: "active", staffType: nil, principalID: &legacyPrincipalID},
		{username: "v17-inactive-" + suffix, code: "IA-" + suffix, fullName: "Inactive Teaching", employment: "inactive", staffType: &teachingType, principalID: &inactivePrincipalID},
	} {
		if err := tx.QueryRow(ctx, `
			INSERT INTO users (school_id, username, password_hash, status)
			VALUES ($1, $2, $3, 'active') RETURNING principal_id
		`, schoolID, fixture.username, "integration-test-password-hash").Scan(fixture.principalID); err != nil {
			t.Fatalf("create %s staff account: %v", fixture.fullName, err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO staff_profiles
				(principal_id, school_id, employee_code, full_name, designation, mobile_number, employment_status, staff_type)
			VALUES ($1, $2, $3, $4, 'Teacher', '9876543213', 'active', $5)
		`, *fixture.principalID, schoolID, fixture.code, fixture.fullName, fixture.staffType); err != nil {
			t.Fatalf("create %s staff profile: %v", fixture.fullName, err)
		}
		// V73 and the effective-permission resolver keep legacy and inactive
		// profiles out of Teacher eligibility; no invalid role grant is created here.
		if fixture.employment == "inactive" {
			if _, err := tx.Exec(ctx, `UPDATE staff_profiles SET employment_status='inactive' WHERE principal_id=$1 AND school_id=$2`, *fixture.principalID, schoolID); err != nil {
				t.Fatalf("mark %s profile inactive after role setup: %v", fixture.fullName, err)
			}
		}
	}

	eligibleTeachers, err := NewAcademicRepository(tx).ListEligibleTeachers(ctx, actorPrincipalID, schoolID)
	if err != nil {
		t.Fatalf("list eligible same-school Teachers: %v", err)
	}
	foundEligibleTeacher := false
	for _, teacher := range eligibleTeachers {
		if teacher.PrincipalID == teacherPrincipalID {
			foundEligibleTeacher = true
			break
		}
	}
	if !foundEligibleTeacher {
		t.Fatalf("eligible teacher list did not include active Teacher principal %d: %+v", teacherPrincipalID, eligibleTeachers)
	}
	for _, ineligibleID := range []int64{nonTeachingPrincipalID, legacyPrincipalID, inactivePrincipalID} {
		for _, eligible := range eligibleTeachers {
			if eligible.PrincipalID == ineligibleID {
				t.Fatalf("ineligible staff principal %d appeared in eligible Teacher list: %+v", ineligibleID, eligibleTeachers)
			}
		}
	}

	var year1, year2, classLKG, classUKG, section1, section2, subjectID, subjectAltID, studentID int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO academic_years (school_id, name, starts_on, ends_on, status, is_current)
		VALUES ($1, $2, DATE '2026-04-01', DATE '2027-03-31', 'active', TRUE)
		RETURNING id
	`, schoolID, "2026-27-"+suffix).Scan(&year1); err != nil {
		t.Fatalf("create current academic year: %v", err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO academic_years (school_id, name, starts_on, ends_on, status)
		VALUES ($1, $2, DATE '2027-04-01', DATE '2028-03-31', 'planned')
		RETURNING id
	`, schoolID, "2027-28-"+suffix).Scan(&year2); err != nil {
		t.Fatalf("create next academic year: %v", err)
	}

	for _, item := range []struct {
		name string
		out  *int64
	}{
		{"LKG", &classLKG},
		{"UKG", &classUKG},
	} {
		if err := tx.QueryRow(ctx, `
			INSERT INTO classes (school_id, name, display_order)
			VALUES ($1, $2, 10)
			RETURNING id
		`, schoolID, item.name).Scan(item.out); err != nil {
			t.Fatalf("create configurable class %q: %v", item.name, err)
		}
	}
	// Class names are arbitrary school data, not a fixed enum. Duplicate names
	// are rejected after trimming and case-folding.
	expectRejected("normalized duplicate class name", func() error {
		_, err := tx.Exec(ctx, `INSERT INTO classes (school_id, name) VALUES ($1, $2)`, schoolID, "  lkg  ")
		return err
	})

	if err := tx.QueryRow(ctx, `
		INSERT INTO sections (school_id, academic_year_id, class_id, name)
		VALUES ($1, $2, $3, 'A') RETURNING id
	`, schoolID, year1, classLKG).Scan(&section1); err != nil {
		t.Fatalf("create LKG section for first year: %v", err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO sections (school_id, academic_year_id, class_id, name)
		VALUES ($1, $2, $3, 'A') RETURNING id
	`, schoolID, year2, classUKG).Scan(&section2); err != nil {
		t.Fatalf("create UKG section for next year: %v", err)
	}
	expectRejected("duplicate normalized section name", func() error {
		_, err := tx.Exec(ctx, `INSERT INTO sections (school_id, academic_year_id, class_id, name) VALUES ($1, $2, $3, ' a ')`, schoolID, year1, classLKG)
		return err
	})

	if err := tx.QueryRow(ctx, `
		INSERT INTO subjects (school_id, name, subject_code)
		VALUES ($1, 'Mathematics', $2) RETURNING id
	`, schoolID, "MATH-"+suffix).Scan(&subjectID); err != nil {
		t.Fatalf("create school subject: %v", err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO subjects (school_id, name, subject_code)
		VALUES ($1, 'Science', $2) RETURNING id
	`, schoolID, "SCI-"+suffix).Scan(&subjectAltID); err != nil {
		t.Fatalf("create alternate school subject: %v", err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO students (school_id, admission_number, full_name)
		VALUES ($1, $2, $3) RETURNING id
	`, schoolID, "V17-"+suffix, "V17 Promotion Student").Scan(&studentID); err != nil {
		t.Fatalf("create student fixture: %v", err)
	}

	var enrollment1, enrollment2 int64
	yearOneAdmissionNumber := "V17-ENR-" + suffix
	if err := tx.QueryRow(ctx, `
		INSERT INTO student_enrollments
			(school_id, student_id, academic_year_id, class_id, section_id, roll_number, admission_number, admission_date, enrolled_at)
		VALUES ($1, $2, $3, $4, $5, '01', $6, DATE '2026-04-01', public.school_local_date($1,statement_timestamp())) RETURNING id
	`, schoolID, studentID, year1, classLKG, section1, yearOneAdmissionNumber).Scan(&enrollment1); err != nil {
		t.Fatalf("enroll student in LKG: %v", err)
	}
	var historicalClassName, historicalSectionName string
	if err := tx.QueryRow(ctx, `
		SELECT class_name_snapshot, section_name_snapshot
		  FROM student_enrollments WHERE id = $1
	`, enrollment1).Scan(&historicalClassName, &historicalSectionName); err != nil {
		t.Fatalf("read enrollment-time class/section snapshots: %v", err)
	}
	if historicalClassName != "LKG" || historicalSectionName != "A" {
		t.Fatalf("enrollment snapshots = %q/%q, want LKG/A", historicalClassName, historicalSectionName)
	}
	if _, err := tx.Exec(ctx, `UPDATE classes SET name = 'Lower Kindergarten' WHERE id = $1`, classLKG); err != nil {
		t.Fatalf("rename configurable class: %v", err)
	}
	if err := tx.QueryRow(ctx, `
		SELECT class_name_snapshot FROM student_enrollments WHERE id = $1
	`, enrollment1).Scan(&historicalClassName); err != nil {
		t.Fatalf("re-read historical class snapshot after class rename: %v", err)
	}
	if historicalClassName != "LKG" {
		t.Fatalf("class rename rewrote historical enrollment label to %q", historicalClassName)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE student_enrollments SET roll_number = '02' WHERE id = $1
	`, enrollment1); err != nil {
		t.Fatalf("allow roll number correction while enrollment is active: %v", err)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE student_enrollments
		   SET status = 'promoted', ended_at = DATE '2027-03-31'
		 WHERE id = $1
	`, enrollment1); err != nil {
		t.Fatalf("close prior-year enrollment for promotion: %v", err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO student_enrollments
			(school_id, student_id, academic_year_id, class_id, section_id, roll_number, enrolled_at)
		VALUES ($1, $2, $3, $4, $5, '01', public.school_local_date($1,statement_timestamp())) RETURNING id
	`, schoolID, studentID, year2, classUKG, section2).Scan(&enrollment2); err != nil {
		t.Fatalf("create next-year UKG enrollment without overwriting history: %v", err)
	}
	var historyCount int
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM student_enrollments
		 WHERE student_id = $1 AND id IN ($2, $3)
	`, studentID, enrollment1, enrollment2).Scan(&historyCount); err != nil {
		t.Fatalf("count promotion history: %v", err)
	}
	if historyCount != 2 {
		t.Fatalf("promotion retained %d enrollment rows, want 2", historyCount)
	}
	expectRejected("historical enrollment deletion", func() error {
		_, err := tx.Exec(ctx, `DELETE FROM student_enrollments WHERE id = $1`, enrollment1)
		return err
	})
	expectRejected("closed enrollment roll-number update", func() error {
		_, err := tx.Exec(ctx, `UPDATE student_enrollments SET roll_number = '03' WHERE id = $1`, enrollment1)
		return err
	})
	expectRejected("historical enrollment identity rewrite", func() error {
		_, err := tx.Exec(ctx, `UPDATE student_enrollments SET class_id = $1 WHERE id = $2`, classLKG, enrollment1)
		return err
	})

	// Give the teacher a current-year assignment for the subject-only roster
	// assertion. The next-year assignment above is intentionally scheduled and
	// must not grant access before its effective_from date.
	if _, err := tx.Exec(ctx, `
		INSERT INTO teacher_subject_assignments
			(school_id, academic_year_id, section_id, subject_id,
			 teacher_principal_id, assigned_by_principal_id, effective_from)
		VALUES ($1, $2, $3, $4, $5, $6, DATE '2027-04-01')
	`, schoolID, year2, section2, subjectID, teacherPrincipalID, actorPrincipalID); err != nil {
		t.Fatalf("assign active same-school teacher to subject/section: %v", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO teacher_subject_assignments
			(school_id, academic_year_id, section_id, subject_id,
			 teacher_principal_id, assigned_by_principal_id, effective_from)
		VALUES ($1, $2, $3, $4, $5, $6, DATE '2026-04-01')
	`, schoolID, year1, section1, subjectID, teacherPrincipalID, actorPrincipalID); err != nil {
		t.Fatalf("assign current-year subject-only teacher to section: %v", err)
	}
	academicRepoForEligibility := NewAcademicRepository(tx)
	if _, err := academicRepoForEligibility.CreateTeacherSubjectAssignment(ctx, actorPrincipalID, schoolID, year2, section2, subjectAltID, nonTeachingPrincipalID); !errors.Is(err, ErrTeacherProfileIneligible) {
		t.Fatalf("non-teaching employee assignment error = %v, want ErrTeacherProfileIneligible", err)
	}
	if _, err := academicRepoForEligibility.CreateClassInchargeAssignment(ctx, actorPrincipalID, schoolID, year2, section2, nonTeachingPrincipalID); !errors.Is(err, ErrTeacherProfileIneligible) {
		t.Fatalf("non-teaching class in-charge error = %v, want ErrTeacherProfileIneligible", err)
	}
	if _, err := academicRepoForEligibility.CreateTeacherSubjectAssignment(ctx, actorPrincipalID, schoolID, year2, section2, subjectAltID, legacyPrincipalID); !errors.Is(err, ErrTeacherProfileIneligible) {
		t.Fatalf("legacy unclassified employee assignment error = %v, want ErrTeacherProfileIneligible", err)
	}
	if _, err := academicRepoForEligibility.CreateClassInchargeAssignment(ctx, actorPrincipalID, schoolID, year2, section2, inactivePrincipalID); !errors.Is(err, ErrTeacherProfileIneligible) {
		t.Fatalf("inactive Teaching employee class in-charge error = %v, want ErrTeacherProfileIneligible", err)
	}
	profileRepo := NewUserRepository(tx)
	for _, profile := range []models.StaffProfile{
		{StaffType: "non_teaching", EmployeeCode: "T0-"+suffix, FullName: "V17 Teaching Teacher", Designation: "Teacher", MobileNumber: "9876543210", EmploymentStatus: "active"},
		{StaffType: "teaching", EmployeeCode: "T0-"+suffix, FullName: "V17 Teaching Teacher", Designation: "Teacher", MobileNumber: "9876543210", EmploymentStatus: "inactive"},
	} {
		if _, err := profileRepo.UpdateStaffProfile(ctx, actorPrincipalID, schoolID, teacherPrincipalID, profile); !errors.Is(err, ErrStaffProfileHasActiveAssignments) {
			t.Fatalf("profile change with active teacher assignment error = %v, want ErrStaffProfileHasActiveAssignments", err)
		}
	}
	var storedType, storedEmployment string
	if err := tx.QueryRow(ctx, `SELECT staff_type, employment_status FROM staff_profiles WHERE principal_id=$1 AND school_id=$2`, teacherPrincipalID, schoolID).Scan(&storedType, &storedEmployment); err != nil {
		t.Fatalf("verify blocked profile change left profile intact: %v", err)
	}
	if storedType != "teaching" || storedEmployment != "active" {
		t.Fatalf("blocked profile change mutated assignment owner: staff_type=%q employment_status=%q", storedType, storedEmployment)
	}

	// Exercise the teacher-filtered timetable read in a savepoint so the additional
	// teaching assignment fixtures do not affect the later attendance-scope assertions.
	timetableScopeTx, err := tx.Begin(ctx)
	if err != nil { t.Fatalf("begin timetable scope savepoint: %v", err) }
	defer func() { _ = timetableScopeTx.Rollback(ctx) }()

	// Exercise the teacher-filtered timetable read against real PostgreSQL rows.
	// The School Admin may select either same-school teacher, while a Teacher
	// requesting another teacher's principal ID must still see only their own.

	var secondTeacherPrincipalID int64
	if err := timetableScopeTx.QueryRow(ctx, `
		INSERT INTO users (school_id, username, password_hash, status)
		VALUES ($1, $2, $3, 'active') RETURNING principal_id
	`, schoolID, "tt2-"+suffix, "integration-test-password-hash").Scan(&secondTeacherPrincipalID); err != nil {
		t.Fatalf("create second timetable Teacher account: %v", err)
	}
	if _, err := timetableScopeTx.Exec(ctx, `
		INSERT INTO staff_profiles
			(principal_id, school_id, employee_code, full_name, designation, mobile_number, staff_type)
		VALUES ($1, $2, $3, 'Scoped Teacher Two', 'Teacher', '9876543211', 'teaching')
	`, secondTeacherPrincipalID, schoolID, "T2-"+suffix); err != nil {
		t.Fatalf("create second teacher profile for timetable scope: %v", err)
	}
	if _, err := timetableScopeTx.Exec(ctx, `
		INSERT INTO principal_roles (principal_id, role_id, assigned_by)
		VALUES ($1, $2, $3)
	`, secondTeacherPrincipalID, teacherRoleID, actorPrincipalID); err != nil {
		t.Fatalf("assign Teacher role to second timetable teacher: %v", err)
	}
	var secondSectionID int64
	if err := timetableScopeTx.QueryRow(ctx, `
		INSERT INTO sections (school_id, academic_year_id, class_id, name)
		VALUES ($1, $2, $3, 'B') RETURNING id
	`, schoolID, year1, classUKG).Scan(&secondSectionID); err != nil {
		t.Fatalf("create second current-year section for timetable scope: %v", err)
	}
	var firstAssignmentID, secondAssignmentID int64
	if err := timetableScopeTx.QueryRow(ctx, `
		SELECT id FROM teacher_subject_assignments
		 WHERE school_id = $1 AND academic_year_id = $2 AND section_id = $3
		   AND subject_id = $4 AND teacher_principal_id = $5 AND revoked_at IS NULL
		 ORDER BY id DESC LIMIT 1
	`, schoolID, year1, section1, subjectID, teacherPrincipalID).Scan(&firstAssignmentID); err != nil {
		t.Fatalf("load existing current-year timetable assignment: %v", err)
	}
	if err := timetableScopeTx.QueryRow(ctx, `
		INSERT INTO teacher_subject_assignments
			(school_id, academic_year_id, section_id, subject_id, teacher_principal_id, assigned_by_principal_id)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id
	`, schoolID, year1, secondSectionID, subjectAltID, secondTeacherPrincipalID, actorPrincipalID).Scan(&secondAssignmentID); err != nil {
		t.Fatalf("create second current-year timetable assignment: %v", err)
	}
	var workloadPeriodID int64
	if err := timetableScopeTx.QueryRow(ctx, `
		INSERT INTO timetable_periods
			(school_id, academic_year_id, period_number, name, starts_at, ends_at)
		VALUES ($1, $2, 1, 'Workload Period 1', TIME '09:00', TIME '09:40') RETURNING id
	`, schoolID, year1).Scan(&workloadPeriodID); err != nil {
		t.Fatalf("create current-year workload period: %v", err)
	}
	for _, entry := range []struct {
		sectionID, subjectID, teacherID, assignmentID int64
	}{
		{section1, subjectID, teacherPrincipalID, firstAssignmentID},
		{secondSectionID, subjectAltID, secondTeacherPrincipalID, secondAssignmentID},
	} {
		if _, err := timetableScopeTx.Exec(ctx, `
			INSERT INTO timetable_entries
				(school_id, academic_year_id, section_id, subject_id, teacher_principal_id,
				 teacher_subject_assignment_id, period_id, day_of_week, created_by_principal_id, updated_by_principal_id)
			VALUES ($1, $2, $3, $4, $5, $6, $7, 1, $8, $8)
		`, schoolID, year1, entry.sectionID, entry.subjectID, entry.teacherID,
			entry.assignmentID, workloadPeriodID, actorPrincipalID); err != nil {
			t.Fatalf("create timetable entry for teacher %d: %v", entry.teacherID, err)
		}
	}
	timetableRepo := NewAcademicRepository(timetableScopeTx)
	adminScopedEntries, err := timetableRepo.ListTimetableEntries(ctx, actorPrincipalID, schoolID, year1, 0, teacherPrincipalID)
	if err != nil || len(adminScopedEntries) != 1 || adminScopedEntries[0].TeacherPrincipalID != teacherPrincipalID {
		t.Fatalf("School Admin teacher-scoped timetable = %+v, err=%v; want only teacher %d", adminScopedEntries, err, teacherPrincipalID)
	}
	secondTeacherEntries, err := timetableRepo.ListTimetableEntries(ctx, actorPrincipalID, schoolID, year1, 0, secondTeacherPrincipalID)
	if err != nil || len(secondTeacherEntries) != 1 || secondTeacherEntries[0].TeacherPrincipalID != secondTeacherPrincipalID {
		t.Fatalf("School Admin second teacher-scoped timetable = %+v, err=%v; want only teacher %d", secondTeacherEntries, err, secondTeacherPrincipalID)
	}
	teacherAttemptToReadPeer, err := timetableRepo.ListTimetableEntries(ctx, teacherPrincipalID, schoolID, year1, 0, secondTeacherPrincipalID)
	if err != nil || len(teacherAttemptToReadPeer) != 0 {
		t.Fatalf("Teacher peer timetable scope = %+v, err=%v; want no entries", teacherAttemptToReadPeer, err)
	}
	teacherSelfEntries, err := timetableRepo.ListTimetableEntries(ctx, teacherPrincipalID, schoolID, year1, 0, teacherPrincipalID)
	if err != nil || len(teacherSelfEntries) != 1 || teacherSelfEntries[0].TeacherPrincipalID != teacherPrincipalID {
		t.Fatalf("Teacher self timetable scope = %+v, err=%v; want only own entry", teacherSelfEntries, err)
	}

	legacyTeacherScope, err := timetableScopeTx.Begin(ctx)
	if err != nil { t.Fatalf("begin legacy Staff Type read-scope regression: %v", err) }
	if _, err := legacyTeacherScope.Exec(ctx, `SET LOCAL session_replication_role = replica`); err != nil {
		_ = legacyTeacherScope.Rollback(ctx)
		t.Fatalf("temporarily bypass profile trigger for legacy fixture: %v", err)
	}
	if _, err := legacyTeacherScope.Exec(ctx, `UPDATE staff_profiles SET staff_type=NULL WHERE principal_id=$1 AND school_id=$2`, teacherPrincipalID, schoolID); err != nil {
		_ = legacyTeacherScope.Rollback(ctx)
		t.Fatalf("simulate legacy unclassified teacher profile: %v", err)
	}
	if _, err := legacyTeacherScope.Exec(ctx, `SET LOCAL session_replication_role = origin`); err != nil {
		_ = legacyTeacherScope.Rollback(ctx)
		t.Fatalf("restore profile triggers after legacy fixture: %v", err)
	}
	legacyRepo := NewAcademicRepository(legacyTeacherScope)
	if _, err := legacyRepo.ListTimetableEntries(ctx, teacherPrincipalID, schoolID, year1, 0, 0); !errors.Is(err, ErrTimetableAccessDenied) {
		_ = legacyTeacherScope.Rollback(ctx)
		t.Fatalf("legacy unclassified teacher timetable access = %v, want ErrTimetableAccessDenied", err)
	}
	if _, err := legacyRepo.ListTeacherWorkloadReport(ctx, teacherPrincipalID, schoolID, year1); !errors.Is(err, ErrTimetableAccessDenied) {
		_ = legacyTeacherScope.Rollback(ctx)
		t.Fatalf("legacy unclassified teacher workload access = %v, want ErrTimetableAccessDenied", err)
	}
	legacyEnrollments, err := legacyRepo.ListStudentEnrollments(ctx, teacherPrincipalID, schoolID, year1, studentID)
	if !errors.Is(err, ErrAcademicAccessDenied) || len(legacyEnrollments) != 0 {
		_ = legacyTeacherScope.Rollback(ctx)
		t.Fatalf("legacy unclassified teacher enrollment access = %+v, err=%v; want ErrAcademicAccessDenied and no rows", legacyEnrollments, err)
	}
	legacyDirectory, legacyTotal, err := legacyRepo.ListStudentEnrollmentDirectory(ctx, teacherPrincipalID, schoolID, year1, 10, 0)
	if !errors.Is(err, ErrAcademicAccessDenied) || legacyTotal != 0 || len(legacyDirectory) != 0 {
		_ = legacyTeacherScope.Rollback(ctx)
		t.Fatalf("legacy unclassified teacher enrollment directory = %+v total=%d err=%v; want ErrAcademicAccessDenied and no rows", legacyDirectory, legacyTotal, err)
	}
	if _, err := legacyRepo.ListAttendance(ctx, teacherPrincipalID, schoolID, year1, section2, time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)); !errors.Is(err, ErrAttendanceAccessDenied) {
		_ = legacyTeacherScope.Rollback(ctx)
		t.Fatalf("legacy unclassified teacher attendance access = %v, want ErrAttendanceAccessDenied", err)
	}
	if err := legacyTeacherScope.Rollback(ctx); err != nil { t.Fatalf("rollback legacy Staff Type read-scope fixture: %v", err) }

	var foreignSchoolID, foreignTeacherPrincipalID int64
	if err := timetableScopeTx.QueryRow(ctx, `
		INSERT INTO schools (name, code, status)
		VALUES ($1, $2, 'active') RETURNING id
	`, "Timetable Scope School "+suffix, "TS-"+suffix).Scan(&foreignSchoolID); err != nil {
		t.Fatalf("create foreign school for timetable scope: %v", err)
	}
	if err := timetableScopeTx.QueryRow(ctx, `
		INSERT INTO users (school_id, username, password_hash, status)
		VALUES ($1, $2, $3, 'active') RETURNING principal_id
	`, foreignSchoolID, "foreign-tt-"+suffix, "integration-test-password-hash").Scan(&foreignTeacherPrincipalID); err != nil {
		t.Fatalf("create foreign-school Teacher principal: %v", err)
	}
	foreignSchoolEntries, err := timetableRepo.ListTimetableEntries(ctx, actorPrincipalID, schoolID, year1, 0, foreignTeacherPrincipalID)
	if err != nil || len(foreignSchoolEntries) != 0 {
		t.Fatalf("foreign-school teacher timetable scope = %+v, err=%v; want no entries", foreignSchoolEntries, err)
	}
	if err := timetableScopeTx.Rollback(ctx); err != nil {
		t.Fatalf("rollback timetable scope fixtures before the attendance tests: %v", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO class_incharge_assignments
			(school_id, academic_year_id, section_id,
			 teacher_principal_id, assigned_by_principal_id)
		VALUES ($1, $2, $3, $4, $5)
	`, schoolID, year2, section2, teacherPrincipalID, actorPrincipalID); err != nil {
		t.Fatalf("assign class in-charge teacher: %v", err)
	}
	// Give the same teacher a separate current-year section so attendance
	// behavior can be exercised against an enrollment whose date range includes
	// the database's current date.
	if _, err := tx.Exec(ctx, `
		INSERT INTO class_incharge_assignments
			(school_id, academic_year_id, section_id,
			 teacher_principal_id, assigned_by_principal_id)
		VALUES ($1, $2, $3, $4, $5)
	`, schoolID, year1, section1, teacherPrincipalID, actorPrincipalID); err != nil {
		t.Fatalf("assign current-year class in-charge teacher: %v", err)
	}
	attendanceRepo := NewAcademicRepository(tx)
	var attendanceDay time.Time
	if err := tx.QueryRow(ctx, `SELECT public.school_local_date($1,statement_timestamp())`, schoolID).Scan(&attendanceDay); err != nil {
		t.Fatalf("load school-local date for attendance fixture: %v", err)
	}
	attendance, err := attendanceRepo.MarkAttendance(
		ctx, teacherPrincipalID, schoolID, enrollment1, attendanceDay, "present", nil,
	)
	if err != nil {
		t.Fatalf("class-in-charge teacher could not mark current-section attendance: %v", err)
	}
	if attendance == nil || attendance.Status != "present" || attendance.SectionName != "A" ||
		attendance.AdmissionNumber != yearOneAdmissionNumber {
		t.Fatalf("unexpected marked attendance record or year-scoped admission projection: %+v", attendance)
	}
	attendanceItems, err := attendanceRepo.ListAttendance(
		ctx, teacherPrincipalID, schoolID, year1, section1, attendanceDay,
	)
	if err != nil || len(attendanceItems) != 1 || attendanceItems[0].ID != attendance.ID {
		t.Fatalf("class-in-charge teacher attendance listing: items=%+v err=%v", attendanceItems, err)
	}
	updatedAttendance, err := attendanceRepo.UpdateAttendance(
		ctx, teacherPrincipalID, schoolID, attendance.ID, "late", nil,
	)
	if err != nil || updatedAttendance == nil || updatedAttendance.Status != "late" {
		t.Fatalf("class-in-charge teacher same-day attendance update: record=%+v err=%v", updatedAttendance, err)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE class_incharge_assignments SET revoked_at = NOW()
		 WHERE school_id = $1 AND section_id = $2 AND teacher_principal_id = $3
		   AND revoked_at IS NULL
	`, schoolID, section1, teacherPrincipalID); err != nil {
		t.Fatalf("revoke current-year class-in-charge assignment: %v", err)
	}
	if _, err := attendanceRepo.ListAttendance(
		ctx, teacherPrincipalID, schoolID, year1, section1, attendanceDay,
	); !errors.Is(err, ErrAttendanceAccessDenied) {
		t.Fatalf("revoked class-in-charge attendance listing error = %v, want ErrAttendanceAccessDenied", err)
	}
	if _, err := attendanceRepo.MarkAttendance(
		ctx, teacherPrincipalID, schoolID, enrollment1, attendanceDay, "present", nil,
	); !errors.Is(err, ErrAttendanceAccessDenied) {
		t.Fatalf("revoked class-in-charge attendance marking error = %v, want ErrAttendanceAccessDenied", err)
	}
	if _, err := attendanceRepo.UpdateAttendance(
		ctx, teacherPrincipalID, schoolID, attendance.ID, "absent", nil,
	); !errors.Is(err, ErrAttendanceAccessDenied) {
		t.Fatalf("revoked class-in-charge attendance update error = %v, want ErrAttendanceAccessDenied", err)
	}

	// A subject assignment alone grants the minimal roster for that section,
	// but it must not grant class-in-charge attendance authority.
	teacherAcademicRepo := NewAcademicRepository(tx)
	subjectOnlyScope, err := tx.Begin(ctx)
	if err != nil {
		t.Fatalf("begin subject-only scope savepoint: %v", err)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE class_incharge_assignments SET revoked_at = NOW()
		 WHERE school_id = $1 AND section_id = $2 AND teacher_principal_id = $3
		   AND revoked_at IS NULL
	`, schoolID, section2, teacherPrincipalID); err != nil {
		_ = subjectOnlyScope.Rollback(ctx)
		t.Fatalf("temporarily revoke class-in-charge assignment: %v", err)
	}
	// Subject Teacher access is limited to the minimal directory roster;
	// it must not expose the full per-student enrollment-history operation.
	subjectOnlyHistory, err := teacherAcademicRepo.ListStudentEnrollments(ctx, teacherPrincipalID, schoolID, year1, studentID)
	if err != nil || len(subjectOnlyHistory) != 0 {
		_ = subjectOnlyScope.Rollback(ctx)
		t.Fatalf("subject-only teacher full enrollment history = %+v, err=%v; want no history rows", subjectOnlyHistory, err)
	}
	subjectOnlyPage, subjectOnlyTotal, err := teacherAcademicRepo.ListStudentEnrollmentDirectory(ctx, teacherPrincipalID, schoolID, 0, 10, 0)
	if err != nil || subjectOnlyTotal != 1 || len(subjectOnlyPage) != 1 || subjectOnlyPage[0].SectionID != section1 || !subjectOnlyPage[0].basicRosterOnly {
		_ = subjectOnlyScope.Rollback(ctx)
		t.Fatalf("subject-only paginated roster=%+v total=%d err=%v; want one minimal row for assigned section %d", subjectOnlyPage, subjectOnlyTotal, err, section1)
	}
	encodedRoster, err := json.Marshal(subjectOnlyPage[0])
	if err != nil {
		_ = subjectOnlyScope.Rollback(ctx)
		t.Fatalf("marshal subject-only teacher roster: %v", err)
	}
	var rosterFields map[string]json.RawMessage
	if err := json.Unmarshal(encodedRoster, &rosterFields); err != nil {
		_ = subjectOnlyScope.Rollback(ctx)
		t.Fatalf("decode subject-only teacher roster JSON: %v", err)
	}
	if len(rosterFields) != 4 || rosterFields["student_name"] == nil ||
		rosterFields["roll_number"] == nil || rosterFields["class_name_snapshot"] == nil ||
		rosterFields["section_name_snapshot"] == nil {
		_ = subjectOnlyScope.Rollback(ctx)
		t.Fatalf("subject-only teacher received fields outside the approved four-field roster: %s", encodedRoster)
	}
	attendanceAllowed, err := attendanceSectionAllowed(ctx, tx, teacherPrincipalID, schoolID, section2, today)
	if err != nil || attendanceAllowed {
		_ = subjectOnlyScope.Rollback(ctx)
		t.Fatalf("subject-only teacher attendance access = %v, err=%v; want denied", attendanceAllowed, err)
	}
	if err := subjectOnlyScope.Rollback(ctx); err != nil {
		t.Fatalf("restore class-in-charge assignment savepoint: %v", err)
	}

	// The only remaining Class In-charge assignment is for the next academic
	// year, so it must not grant current full enrollment-history access. The
	// current Subject Teacher assignment still grants only section 1's minimal
	// roster through the directory endpoint.
	teacherEnrollments, err := teacherAcademicRepo.ListStudentEnrollments(ctx, teacherPrincipalID, schoolID, 0, 0)
	if err != nil || len(teacherEnrollments) != 0 {
		t.Fatalf("future-only class-in-charge full enrollment history = %+v, err=%v; want no current history rows", teacherEnrollments, err)
	}
	teacherPage, teacherTotal, err := teacherAcademicRepo.ListStudentEnrollmentDirectory(ctx, teacherPrincipalID, schoolID, 0, 1, 0)
	if err != nil || teacherTotal != 1 || len(teacherPage) != 1 || teacherPage[0].SectionID != section1 || !teacherPage[0].basicRosterOnly {
		t.Fatalf("teacher enrollment directory page=%+v total=%d err=%v; want one minimal current subject roster for section %d", teacherPage, teacherTotal, err, section1)
	}
	outOfRangePage, outOfRangeTotal, err := teacherAcademicRepo.ListStudentEnrollmentDirectory(ctx, teacherPrincipalID, schoolID, 0, 1, 1)
	if err != nil || outOfRangeTotal != 1 || len(outOfRangePage) != 0 {
		t.Fatalf("out-of-range teacher page=%+v total=%d err=%v; want empty page with total 1", outOfRangePage, outOfRangeTotal, err)
	}
	if _, _, err := teacherAcademicRepo.ListStudentEnrollmentDirectory(ctx, teacherPrincipalID, schoolID, 0, 0, 0); !errors.Is(err, ErrInvalidAcademicInput) {
		t.Fatalf("zero enrollment directory limit error=%v; want ErrInvalidAcademicInput", err)
	}
	if _, _, err := teacherAcademicRepo.ListStudentEnrollmentDirectory(ctx, teacherPrincipalID, schoolID, 0, 10, -1); !errors.Is(err, ErrInvalidAcademicInput) {
		t.Fatalf("negative enrollment directory offset error=%v; want ErrInvalidAcademicInput", err)
	}
	var teacherHistoryAuditCount int
	var teacherHistoryAuditResultCount int
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*)::integer, COALESCE(MAX((metadata->>'result_count')::integer),-1)
		  FROM audit_events
		 WHERE school_id=$1 AND actor_principal_id=$2
		   AND action='school.student.enrollments.read'
		   AND resource_type='student_enrollment_collection' AND resource_id=$3
	`, schoolID, teacherPrincipalID, fmt.Sprint(schoolID)).Scan(&teacherHistoryAuditCount, &teacherHistoryAuditResultCount); err != nil {
		t.Fatalf("read teacher enrollment collection audit: %v", err)
	}
	if teacherHistoryAuditCount != 1 || teacherHistoryAuditResultCount != 0 {
		t.Fatalf("teacher enrollment collection audit count=%d result_count=%d; want 1 and 0 for denied full-history rows",
			teacherHistoryAuditCount, teacherHistoryAuditResultCount)
	}

	// A Teacher must never use the full student-profile endpoints, even when
	// they have a valid basic-roster assignment. Those endpoints expose the
	// school-sensitive student directory/profile and remain admin-only.
	if _, err := teacherAcademicRepo.GetStudent(ctx, teacherPrincipalID, schoolID, studentID); !errors.Is(err, ErrAcademicAccessDenied) {
		t.Fatalf("teacher full student profile access error = %v, want ErrAcademicAccessDenied", err)
	}
	if _, _, err := teacherAcademicRepo.ListStudents(ctx, teacherPrincipalID, schoolID, 0, "", "active", 10, 0); !errors.Is(err, ErrAcademicAccessDenied) {
		t.Fatalf("teacher full student directory access error = %v, want ErrAcademicAccessDenied", err)
	}
	futureAssignmentHistory, err := teacherAcademicRepo.ListStudentEnrollments(ctx, teacherPrincipalID, schoolID, 0, studentID)
	if err != nil {
		t.Fatalf("read history with only a future Class In-charge assignment: %v", err)
	}
	if len(futureAssignmentHistory) != 0 {
		t.Fatalf("future-only Class In-charge assignment exposed current enrollment history: %+v", futureAssignmentHistory)
	}
	expectRejected("second active class-in-charge", func() error {
		_, err := tx.Exec(ctx, `INSERT INTO class_incharge_assignments (school_id, academic_year_id, section_id, teacher_principal_id, assigned_by_principal_id) VALUES ($1, $2, $3, $4, $5)`, schoolID, year2, section2, teacherPrincipalID, actorPrincipalID)
		return err
	})

	// Academic sections may be deactivated after use, but must not be
	// reactivated once their class is inactive.
	if _, err := tx.Exec(ctx, `UPDATE classes SET is_active = FALSE WHERE id = $1`, classLKG); err != nil {
		t.Fatalf("deactivate historical LKG class: %v", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE sections SET is_active = FALSE WHERE id = $1`, section1); err != nil {
		t.Fatalf("deactivate historical LKG section: %v", err)
	}
	expectRejected("reactivate section under inactive class", func() error {
		_, err := tx.Exec(ctx, `UPDATE sections SET is_active = TRUE WHERE id = $1`, section1)
		return err
	})

	// Assignment records are append-only except for their one-way revocation.
	expectRejected("teacher subject assignment identity rewrite", func() error {
		_, err := tx.Exec(ctx, `UPDATE teacher_subject_assignments SET subject_id = $1 WHERE school_id = $2 AND section_id = $3 AND teacher_principal_id = $4 AND revoked_at IS NULL`, subjectAltID, schoolID, section2, teacherPrincipalID)
		return err
	})
	expectRejected("teacher subject assignment deletion", func() error {
		_, err := tx.Exec(ctx, `DELETE FROM teacher_subject_assignments WHERE school_id = $1 AND section_id = $2 AND teacher_principal_id = $3 AND revoked_at IS NULL`, schoolID, section2, teacherPrincipalID)
		return err
	})
	if _, err := tx.Exec(ctx, `
		UPDATE teacher_subject_assignments SET revoked_at = NOW()
		 WHERE school_id = $1 AND section_id = $2 AND teacher_principal_id = $3 AND revoked_at IS NULL
	`, schoolID, section2, teacherPrincipalID); err != nil {
		t.Fatalf("revoke teacher subject assignment: %v", err)
	}
	expectRejected("teacher assignment reactivation after revocation", func() error {
		_, err := tx.Exec(ctx, `
			UPDATE teacher_subject_assignments SET revoked_at = NULL
			 WHERE school_id = $1 AND section_id = $2 AND teacher_principal_id = $3
		`, schoolID, section2, teacherPrincipalID)
		return err
	})

	expectRejected("class in-charge assignment identity rewrite", func() error {
		_, err := tx.Exec(ctx, `UPDATE class_incharge_assignments SET assigned_by_principal_id = $1 WHERE school_id = $2 AND section_id = $3 AND teacher_principal_id = $4 AND revoked_at IS NULL`, platformAdminPrincipalID, schoolID, section2, teacherPrincipalID)
		return err
	})
	if _, err := tx.Exec(ctx, `
		UPDATE class_incharge_assignments SET revoked_at = NOW()
		 WHERE school_id = $1 AND section_id = $2 AND teacher_principal_id = $3 AND revoked_at IS NULL
	`, schoolID, section2, teacherPrincipalID); err != nil {
		t.Fatalf("revoke class in-charge assignment: %v", err)
	}

	// Revoking both assignment types must immediately remove the teacher's
	// minimal roster access, even while the Teacher role itself remains active.
	rosterAfterAssignmentRevocation, err := teacherAcademicRepo.ListStudentEnrollments(
		ctx, teacherPrincipalID, schoolID, year2, studentID,
	)
	if err != nil {
		t.Fatalf("read roster after assignment revocation: %v", err)
	}
	if len(rosterAfterAssignmentRevocation) != 0 {
		t.Fatalf("revoked assignments retained teacher roster access: %+v", rosterAfterAssignmentRevocation)
	}

	var otherSchoolID, foreignClassID int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO schools (name, code, status)
		VALUES ($1, $2, 'active') RETURNING id
	`, "V17 Isolation "+suffix, "V17-"+suffix).Scan(&otherSchoolID); err != nil {
		t.Fatalf("create second-school fixture: %v", err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO classes (school_id, name) VALUES ($1, 'Play Group') RETURNING id
	`, otherSchoolID).Scan(&foreignClassID); err != nil {
		t.Fatalf("create second-school configurable class: %v", err)
	}
	var foreignAcademicYearID int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO academic_years (school_id, name, starts_on, ends_on, status)
		VALUES ($1, $2, DATE '2028-04-01', DATE '2029-03-31', 'planned')
		RETURNING id
	`, otherSchoolID, "Foreign API Academic "+suffix).Scan(&foreignAcademicYearID); err != nil {
		t.Fatalf("create foreign-school academic year fixture: %v", err)
	}
	expectRejected("cross-school section class reference", func() error {
		_, err := tx.Exec(ctx, `INSERT INTO sections (school_id, academic_year_id, class_id, name) VALUES ($1, $2, $3, 'Foreign')`, schoolID, year1, foreignClassID)
		return err
	})
	expectRejected("class school ownership change", func() error {
		_, err := tx.Exec(ctx, `UPDATE classes SET school_id = $1 WHERE id = $2`, otherSchoolID, classLKG)
		return err
	})

	// Exercise the production repository/service-facing operations against the
	// same PostgreSQL schema and rollback-scoped School Admin fixture.
	academicRepo := NewAcademicRepository(tx)
	apiYear, err := academicRepo.SaveAcademicYear(ctx, actorPrincipalID, schoolID, 0,
		"API Academic "+suffix, time.Date(2028, 4, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2029, 3, 31, 0, 0, 0, 0, time.UTC), "planned", false)
	if err != nil { t.Fatalf("create academic year through repository: %v", err) }
	apiYear, err = academicRepo.SaveAcademicYear(ctx, actorPrincipalID, schoolID, apiYear.ID,
		apiYear.Name, apiYear.StartsOn, apiYear.EndsOn, "active", true)
	if err != nil || !apiYear.IsCurrent || apiYear.Status != "active" {
		t.Fatalf("activate current academic year through repository: year=%+v err=%v", apiYear, err)
	}
	apiClass, err := academicRepo.SaveClass(ctx, actorPrincipalID, schoolID, 0, "Pre-Nursery "+suffix, 5, true)
	if err != nil { t.Fatalf("create configurable class through repository: %v", err) }
	apiSection, err := academicRepo.SaveSection(ctx, actorPrincipalID, schoolID, 0, apiYear.ID, apiClass.ID, "B", 2, true)
	if err != nil { t.Fatalf("create year-specific section through repository: %v", err) }
	apiCode := "API-" + suffix
	apiSubject, err := academicRepo.SaveSubject(ctx, actorPrincipalID, schoolID, 0, "Environmental Studies "+suffix, &apiCode, true)
	if err != nil { t.Fatalf("create subject through repository: %v", err) }
	years, err := academicRepo.ListAcademicYears(ctx, actorPrincipalID, schoolID)
	if err != nil || len(years) < 3 { t.Fatalf("list academic years through repository: count=%d err=%v", len(years), err) }
	classes, err := academicRepo.ListClasses(ctx, actorPrincipalID, schoolID)
	if err != nil || len(classes) < 3 { t.Fatalf("list classes through repository: count=%d err=%v", len(classes), err) }
	if _, err := academicRepo.ListAcademicYears(ctx, actorPrincipalID, otherSchoolID); !errors.Is(err, ErrAcademicAccessDenied) {
		t.Fatalf("cross-school academic year list error = %v, want ErrAcademicAccessDenied", err)
	}
	if _, err := academicRepo.ListClasses(ctx, actorPrincipalID, otherSchoolID); !errors.Is(err, ErrAcademicAccessDenied) {
		t.Fatalf("cross-school class list error = %v, want ErrAcademicAccessDenied", err)
	}
	sections, err := academicRepo.ListSections(ctx, actorPrincipalID, schoolID, apiYear.ID)
	if err != nil || len(sections) != 1 || sections[0].ID != apiSection.ID { t.Fatalf("list sections through repository: items=%+v err=%v", sections, err) }
	subjects, err := academicRepo.ListSubjects(ctx, actorPrincipalID, schoolID)
	if err != nil || len(subjects) < 3 || apiSubject.ID <= 0 { t.Fatalf("list subjects through repository: count=%d err=%v", len(subjects), err) }

	// Force audit failures for each assignment mutation and verify that the
	// data mutation is rolled back with its mandatory audit event.
	if _, err := tx.Exec(ctx, `
		CREATE FUNCTION test_fail_academic_assignment_audit() RETURNS trigger
		LANGUAGE plpgsql AS 'BEGIN
			IF current_setting(''test.fail_academic_assignment_audit'', true) = NEW.action THEN
				RAISE EXCEPTION ''forced academic assignment audit failure'';
			END IF;
			RETURN NEW;
		END;'
	`); err != nil {
		t.Fatalf("create academic assignment audit failure function: %v", err)
	}
	if _, err := tx.Exec(ctx, `
		CREATE TRIGGER test_fail_academic_assignment_audit
		BEFORE INSERT ON audit_events FOR EACH ROW
		EXECUTE FUNCTION test_fail_academic_assignment_audit()
	`); err != nil {
		t.Fatalf("install academic assignment audit failure trigger: %v", err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('test.fail_academic_assignment_audit', 'school.teacher_subject_assignment.created', true)`); err != nil { t.Fatal(err) }
	if _, err := academicRepo.CreateTeacherSubjectAssignment(ctx, actorPrincipalID, schoolID, apiYear.ID, apiSection.ID, apiSubject.ID, teacherPrincipalID); err == nil {
		t.Fatal("teacher subject assignment create succeeded despite audit failure")
	}
	var failedTeacherCount int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*)::integer FROM teacher_subject_assignments WHERE school_id=$1 AND academic_year_id=$2 AND section_id=$3 AND subject_id=$4 AND teacher_principal_id=$5`, schoolID, apiYear.ID, apiSection.ID, apiSubject.ID, teacherPrincipalID).Scan(&failedTeacherCount); err != nil || failedTeacherCount != 0 {
		t.Fatalf("teacher subject assignment survived audit failure: count=%d err=%v", failedTeacherCount, err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('test.fail_academic_assignment_audit', '', true)`); err != nil { t.Fatal(err) }

	teacherAssignment, err := academicRepo.CreateTeacherSubjectAssignment(ctx, actorPrincipalID, schoolID,
		apiYear.ID, apiSection.ID, apiSubject.ID, teacherPrincipalID)
	if err != nil || teacherAssignment == nil || teacherAssignment.TeacherPrincipalID != teacherPrincipalID {
		t.Fatalf("create teacher subject assignment through repository: assignment=%+v err=%v", teacherAssignment, err)
	}
	teacherAssignments, err := academicRepo.ListTeacherSubjectAssignments(ctx, actorPrincipalID, schoolID, apiYear.ID, apiSection.ID)
	if err != nil || len(teacherAssignments) != 1 || teacherAssignments[0].ID != teacherAssignment.ID {
		t.Fatalf("list teacher subject assignments through repository: items=%+v err=%v", teacherAssignments, err)
	}
	if teacherAssignment.EffectiveFrom.IsZero() || teacherAssignment.EffectiveTo != nil {
		t.Fatalf("teacher assignment effective range not returned: %+v", teacherAssignment)
	}
	if _, err := academicRepo.CreateTeacherSubjectAssignmentWithDates(ctx, actorPrincipalID, schoolID,
		apiYear.ID, apiSection.ID, apiSubject.ID, teacherPrincipalID, teacherAssignment.EffectiveFrom, nil); !errors.Is(err, ErrTeacherSubjectAssignmentOverlap) {
		t.Fatalf("overlapping teacher subject assignment error=%v; want ErrTeacherSubjectAssignmentOverlap", err)
	}
	if items, err := academicRepo.ListTeacherSubjectAssignments(ctx, actorPrincipalID, schoolID, foreignAcademicYearID, 0); err != nil || len(items) != 0 {
		t.Fatalf("foreign academic year leaked into teacher assignment list: items=%+v err=%v", items, err)
	}
	if _, err := academicRepo.CreateTeacherSubjectAssignment(ctx, actorPrincipalID, schoolID,
		foreignAcademicYearID, apiSection.ID, subjectAltID, teacherPrincipalID); err == nil {
		t.Fatal("teacher subject assignment accepted a foreign-school academic year")
	}
	if _, err := academicRepo.ListEligibleTeachers(ctx, actorPrincipalID, otherSchoolID); !errors.Is(err, ErrAcademicAccessDenied) {
		t.Fatalf("forged foreign-school eligible teacher list error=%v; want access denied", err)
	}
	if _, err := academicRepo.ListTeacherSubjectAssignments(ctx, actorPrincipalID, otherSchoolID, apiYear.ID, apiSection.ID); !errors.Is(err, ErrAcademicAccessDenied) {
		t.Fatalf("forged foreign-school teacher assignment list error=%v; want access denied", err)
	}
	if _, err := academicRepo.CreateTeacherSubjectAssignment(ctx, actorPrincipalID, otherSchoolID,
		apiYear.ID, apiSection.ID, apiSubject.ID, teacherPrincipalID); !errors.Is(err, ErrAcademicAccessDenied) {
		t.Fatalf("forged foreign-school teacher assignment create error=%v; want access denied", err)
	}
	preview, previewErr := academicRepo.PreviewTeacherSubjectAssignmentDependencies(ctx, actorPrincipalID, schoolID, teacherAssignment.ID, teacherAssignment.EffectiveFrom)
	if previewErr != nil || preview == nil || preview.AssignmentID != teacherAssignment.ID || len(preview.Dependencies) != 0 {
		t.Fatalf("teacher assignment dependency preview mismatch: preview=%+v err=%v", preview, previewErr)
	}
	if _, previewErr := academicRepo.PreviewTeacherSubjectAssignmentDependencies(ctx, actorPrincipalID, otherSchoolID, teacherAssignment.ID, teacherAssignment.EffectiveFrom); !errors.Is(previewErr, ErrAcademicAccessDenied) {
		t.Fatalf("forged foreign-school assignment dependency preview error=%v; want access denied", previewErr)
	}
	if err := academicRepo.RevokeTeacherSubjectAssignment(ctx, actorPrincipalID, otherSchoolID, teacherAssignment.ID); !errors.Is(err, ErrAcademicAccessDenied) {
		t.Fatalf("forged foreign-school teacher assignment revoke error=%v; want access denied", err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('test.fail_academic_assignment_audit', 'school.teacher_subject_assignment.revoked', true)`); err != nil { t.Fatal(err) }
	if err := academicRepo.RevokeTeacherSubjectAssignment(ctx, actorPrincipalID, schoolID, teacherAssignment.ID); err == nil {
		t.Fatal("teacher subject assignment revoke succeeded despite audit failure")
	}
	var teacherRevokedAt *time.Time
	if err := tx.QueryRow(ctx, `SELECT revoked_at FROM teacher_subject_assignments WHERE id=$1`, teacherAssignment.ID).Scan(&teacherRevokedAt); err != nil || teacherRevokedAt != nil {
		t.Fatalf("teacher subject assignment revoke survived audit failure: revoked_at=%v err=%v", teacherRevokedAt, err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('test.fail_academic_assignment_audit', '', true)`); err != nil { t.Fatal(err) }
	if err := academicRepo.RevokeTeacherSubjectAssignment(ctx, actorPrincipalID, schoolID, teacherAssignment.ID); err != nil {
		t.Fatalf("revoke teacher subject assignment through repository: %v", err)
	}

	// Revocation retains the old row but releases its effective range, so the
	// same teacher may be assigned again. A different teacher may also co-teach
	// the same section/subject; overlap protection is teacher-specific.
	reassignedTeacherAssignment, err := academicRepo.CreateTeacherSubjectAssignmentWithDates(
		ctx, actorPrincipalID, schoolID, apiYear.ID, apiSection.ID, apiSubject.ID,
		teacherPrincipalID, teacherAssignment.EffectiveFrom, nil,
	)
	if err != nil || reassignedTeacherAssignment == nil {
		t.Fatalf("reassign teacher after revocation: assignment=%+v err=%v", reassignedTeacherAssignment, err)
	}
	coTeachingAssignment, err := academicRepo.CreateTeacherSubjectAssignmentWithDates(
		ctx, actorPrincipalID, schoolID, apiYear.ID, apiSection.ID, apiSubject.ID,
		successorTeacherPrincipalID, teacherAssignment.EffectiveFrom, nil,
	)
	if err != nil || coTeachingAssignment == nil {
		t.Fatalf("allow a second teacher to co-teach the same subject and section: assignment=%+v err=%v", coTeachingAssignment, err)
	}
	if _, err := academicRepo.CreateTeacherSubjectAssignmentWithDates(
		ctx, actorPrincipalID, schoolID, apiYear.ID, apiSection.ID, apiSubject.ID,
		teacherPrincipalID, teacherAssignment.EffectiveFrom, nil,
	); !errors.Is(err, ErrTeacherSubjectAssignmentOverlap) {
		t.Fatalf("reject overlapping re-assignment for the same teacher: err=%v; want ErrTeacherSubjectAssignmentOverlap", err)
	}

	// Ending a separate subject assignment must persist its inclusive date and
	// audit event without mutating the original assignment's retained history.
	endedHistoryStart := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	var endDateSectionID int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO sections (school_id, academic_year_id, class_id, name)
		VALUES ($1, $2, $3, 'End-date') RETURNING id
	`, schoolID, year1, classUKG).Scan(&endDateSectionID); err != nil {
		t.Fatalf("create active section for end-date assignment test: %v", err)
	}
	endSubjectAssignment, err := academicRepo.CreateTeacherSubjectAssignmentWithDates(ctx, actorPrincipalID, schoolID,
		year1, endDateSectionID, subjectAltID, teacherPrincipalID, endedHistoryStart, nil)
	if err != nil || endSubjectAssignment == nil {
		t.Fatalf("create assignment for end-date test: assignment=%+v err=%v", endSubjectAssignment, err)
	}
	if err := academicRepo.EndTeacherSubjectAssignment(ctx, actorPrincipalID, schoolID, endSubjectAssignment.ID, endSubjectAssignment.EffectiveFrom); err != nil {
		t.Fatalf("end teacher subject assignment through repository: %v", err)
	}
	var storedSubjectEnd *time.Time
	if err := tx.QueryRow(ctx, `SELECT effective_to FROM teacher_subject_assignments WHERE id=$1`, endSubjectAssignment.ID).Scan(&storedSubjectEnd); err != nil ||
		storedSubjectEnd == nil || storedSubjectEnd.Format("2006-01-02") != endSubjectAssignment.EffectiveFrom.Format("2006-01-02") {
		t.Fatalf("teacher subject assignment end date was not retained: effective_to=%v err=%v", storedSubjectEnd, err)
	}
	if err := academicRepo.EndTeacherSubjectAssignment(ctx, actorPrincipalID, schoolID, endSubjectAssignment.ID, endSubjectAssignment.EffectiveFrom); err == nil {
		t.Fatal("teacher subject assignment end date was overwritten by a repeated request")
	}
	if err := academicRepo.RevokeTeacherSubjectAssignment(ctx, actorPrincipalID, schoolID, endSubjectAssignment.ID); !errors.Is(err, ErrAcademicNotFound) {
		t.Fatalf("revoke an already-ended subject assignment error = %v, want ErrAcademicNotFound", err)
	}
	var endedSubjectRevokedAt *time.Time
	if err := tx.QueryRow(ctx, `SELECT revoked_at FROM teacher_subject_assignments WHERE id=$1`, endSubjectAssignment.ID).Scan(&endedSubjectRevokedAt); err != nil || endedSubjectRevokedAt != nil {
		t.Fatalf("attempt to revoke ended subject assignment changed retained history: revoked_at=%v err=%v", endedSubjectRevokedAt, err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('test.fail_academic_assignment_audit', 'school.class_incharge_assignment.created', true)`); err != nil { t.Fatal(err) }
	if _, err := academicRepo.CreateClassInchargeAssignment(ctx, actorPrincipalID, schoolID, apiYear.ID, apiSection.ID, teacherPrincipalID); err == nil {
		t.Fatal("class in-charge assignment create succeeded despite audit failure")
	}
	var failedInchargeCount int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*)::integer FROM class_incharge_assignments WHERE school_id=$1 AND academic_year_id=$2 AND section_id=$3 AND teacher_principal_id=$4`, schoolID, apiYear.ID, apiSection.ID, teacherPrincipalID).Scan(&failedInchargeCount); err != nil || failedInchargeCount != 0 {
		t.Fatalf("class in-charge assignment survived audit failure: count=%d err=%v", failedInchargeCount, err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('test.fail_academic_assignment_audit', '', true)`); err != nil { t.Fatal(err) }
	classIncharge, err := academicRepo.CreateClassInchargeAssignment(ctx, actorPrincipalID, schoolID,
		apiYear.ID, apiSection.ID, teacherPrincipalID)
	if err != nil || classIncharge == nil || classIncharge.TeacherPrincipalID != teacherPrincipalID {
		t.Fatalf("create class in-charge assignment through repository: assignment=%+v err=%v", classIncharge, err)
	}

	// A different section's permanent in-charge can be ended without revoking
	// or rewriting the existing section assignment.
	endSection, err := academicRepo.SaveSection(ctx, actorPrincipalID, schoolID, 0, apiYear.ID, apiClass.ID, "C", 3, true)
	if err != nil || endSection == nil {
		t.Fatalf("create separate section for class in-charge end-date test: section=%+v err=%v", endSection, err)
	}
	endInchargeAssignment, err := academicRepo.CreateClassInchargeAssignment(ctx, actorPrincipalID, schoolID,
		apiYear.ID, endSection.ID, teacherPrincipalID)
	if err != nil || endInchargeAssignment == nil {
		t.Fatalf("create class in-charge assignment for end-date test: assignment=%+v err=%v", endInchargeAssignment, err)
	}
	if err := academicRepo.EndClassInchargeAssignment(ctx, actorPrincipalID, schoolID, endInchargeAssignment.ID, endInchargeAssignment.EffectiveFrom); err != nil {
		t.Fatalf("end class in-charge assignment through repository: %v", err)
	}
	var storedInchargeEnd *time.Time
	if err := tx.QueryRow(ctx, `SELECT effective_to FROM class_incharge_assignments WHERE id=$1`, endInchargeAssignment.ID).Scan(&storedInchargeEnd); err != nil ||
		storedInchargeEnd == nil || storedInchargeEnd.Format("2006-01-02") != endInchargeAssignment.EffectiveFrom.Format("2006-01-02") {
		t.Fatalf("class in-charge assignment end date was not retained: effective_to=%v err=%v", storedInchargeEnd, err)
	}
	// Permanent Class In-charge replacement closes the old range the day before
	// the successor starts and retains both assignment records.
	replaceSection, err := academicRepo.SaveSection(ctx, actorPrincipalID, schoolID, 0, apiYear.ID, apiClass.ID, "D", 4, true)
	if err != nil || replaceSection == nil { t.Fatalf("create section for in-charge replacement: section=%+v err=%v", replaceSection, err) }
	previousIncharge, err := academicRepo.CreateClassInchargeAssignment(ctx, actorPrincipalID, schoolID, apiYear.ID, replaceSection.ID, teacherPrincipalID)
	if err != nil || previousIncharge == nil { t.Fatalf("create previous in-charge: assignment=%+v err=%v", previousIncharge, err) }
	successorStart := previousIncharge.EffectiveFrom.AddDate(0,0,1)
	successor, err := academicRepo.ReplaceClassInchargeAssignment(ctx, actorPrincipalID, schoolID, previousIncharge.ID, successorTeacherPrincipalID, successorStart)
	if err != nil || successor == nil || successor.TeacherPrincipalID != successorTeacherPrincipalID { t.Fatalf("replace permanent in-charge: successor=%+v err=%v", successor, err) }
	var previousEnd *time.Time
	if err=tx.QueryRow(ctx,`SELECT effective_to FROM class_incharge_assignments WHERE id=$1`,previousIncharge.ID).Scan(&previousEnd);err!=nil || previousEnd==nil || previousEnd.Format("2006-01-02")!=previousIncharge.EffectiveFrom.Format("2006-01-02") {
		t.Fatalf("previous in-charge did not end the day before successor: end=%v err=%v",previousEnd,err)
	}
	var successorCount int
	if err=tx.QueryRow(ctx,`SELECT COUNT(*)::integer FROM class_incharge_assignments WHERE id=$1 AND effective_from=$2 AND effective_to IS NULL AND revoked_at IS NULL`,successor.ID,successorStart).Scan(&successorCount);err!=nil || successorCount!=1 {
		t.Fatalf("successor in-charge not retained with selected start: count=%d err=%v",successorCount,err)
	}
	if _,err=tx.Exec(ctx,`CREATE OR REPLACE FUNCTION public.test_fail_class_incharge_replacement_audit() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN
		IF NEW.action='school.class_incharge_assignment.created_as_replacement' THEN RAISE EXCEPTION 'forced successor audit failure'; END IF;
		RETURN NEW; END $$`);err!=nil { t.Fatalf("create replacement audit failure function: %v",err) }
	if _,err=tx.Exec(ctx,`CREATE TRIGGER trg_test_fail_class_incharge_replacement_audit BEFORE INSERT ON audit_events FOR EACH ROW EXECUTE FUNCTION public.test_fail_class_incharge_replacement_audit()`);err!=nil { t.Fatalf("create replacement audit failure trigger: %v",err) }
	rollbackSection,err:=academicRepo.SaveSection(ctx,actorPrincipalID,schoolID,0,apiYear.ID,apiClass.ID,"E",5,true)
	if err!=nil || rollbackSection==nil { t.Fatalf("create rollback section: section=%+v err=%v",rollbackSection,err) }
	rollbackPrevious,err:=academicRepo.CreateClassInchargeAssignment(ctx,actorPrincipalID,schoolID,apiYear.ID,rollbackSection.ID,teacherPrincipalID)
	if err!=nil || rollbackPrevious==nil { t.Fatalf("create rollback previous in-charge: assignment=%+v err=%v",rollbackPrevious,err) }
	if _,rollbackErr:=academicRepo.ReplaceClassInchargeAssignment(ctx,actorPrincipalID,schoolID,rollbackPrevious.ID,successorTeacherPrincipalID,rollbackPrevious.EffectiveFrom.AddDate(0,0,1));rollbackErr==nil {
		t.Fatal("class in-charge replacement succeeded despite successor audit failure")
	}
	var rollbackPreviousEnd *time.Time
	var rollbackSuccessorCount int
	if err=tx.QueryRow(ctx,`SELECT effective_to FROM class_incharge_assignments WHERE id=$1`,rollbackPrevious.ID).Scan(&rollbackPreviousEnd);err!=nil || rollbackPreviousEnd!=nil { t.Fatalf("failed replacement changed previous end date: end=%v err=%v",rollbackPreviousEnd,err) }
	if err=tx.QueryRow(ctx,`SELECT COUNT(*)::integer FROM class_incharge_assignments WHERE school_id=$1 AND academic_year_id=$2 AND section_id=$3`,schoolID,apiYear.ID,rollbackSection.ID).Scan(&rollbackSuccessorCount);err!=nil || rollbackSuccessorCount!=1 { t.Fatalf("failed replacement left successor row: count=%d err=%v",rollbackSuccessorCount,err) }
	if _,err=tx.Exec(ctx,`DROP TRIGGER trg_test_fail_class_incharge_replacement_audit ON audit_events`);err!=nil { t.Fatalf("drop replacement audit failure trigger: %v",err) }
	if _,err=tx.Exec(ctx,`DROP FUNCTION public.test_fail_class_incharge_replacement_audit()`);err!=nil { t.Fatalf("drop replacement audit failure function: %v",err) }

	classIncharges, err := academicRepo.ListClassInchargeAssignments(ctx, actorPrincipalID, schoolID, apiYear.ID)
	foundOriginalIncharge, foundEndedIncharge := false, false
	for _, assignment := range classIncharges {
		if assignment.ID == classIncharge.ID {
			foundOriginalIncharge = true
		}
		if assignment.ID == endInchargeAssignment.ID && assignment.EffectiveTo != nil {
			foundEndedIncharge = true
		}
	}
	if err != nil || len(classIncharges) != 5 || !foundOriginalIncharge || !foundEndedIncharge {
		t.Fatalf("list class in-charge assignments including retained end-date history: items=%+v err=%v", classIncharges, err)
	}
	if items, err := academicRepo.ListClassInchargeAssignments(ctx, actorPrincipalID, schoolID, foreignAcademicYearID); err != nil || len(items) != 0 {
		t.Fatalf("foreign academic year leaked into class in-charge list: items=%+v err=%v", items, err)
	}
	if _, err := academicRepo.CreateClassInchargeAssignment(ctx, actorPrincipalID, schoolID,
		foreignAcademicYearID, section2, teacherPrincipalID); err == nil {
		t.Fatal("class in-charge assignment accepted a foreign-school academic year")
	}
	if _, err := academicRepo.ListClassInchargeAssignments(ctx, actorPrincipalID, otherSchoolID, apiYear.ID); !errors.Is(err, ErrAcademicAccessDenied) {
		t.Fatalf("forged foreign-school class in-charge list error=%v; want access denied", err)
	}
	if _, err := academicRepo.CreateClassInchargeAssignment(ctx, actorPrincipalID, otherSchoolID,
		apiYear.ID, apiSection.ID, teacherPrincipalID); !errors.Is(err, ErrAcademicAccessDenied) {
		t.Fatalf("forged foreign-school class in-charge create error=%v; want access denied", err)
	}
	if err := academicRepo.RevokeClassInchargeAssignment(ctx, actorPrincipalID, otherSchoolID, classIncharge.ID); !errors.Is(err, ErrAcademicAccessDenied) {
		t.Fatalf("forged foreign-school class in-charge revoke error=%v; want access denied", err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('test.fail_academic_assignment_audit', 'school.class_incharge_assignment.revoked', true)`); err != nil { t.Fatal(err) }
	if err := academicRepo.RevokeClassInchargeAssignment(ctx, actorPrincipalID, schoolID, classIncharge.ID); err == nil {
		t.Fatal("class in-charge assignment revoke succeeded despite audit failure")
	}
	var inchargeRevokedAt *time.Time
	if err := tx.QueryRow(ctx, `SELECT revoked_at FROM class_incharge_assignments WHERE id=$1`, classIncharge.ID).Scan(&inchargeRevokedAt); err != nil || inchargeRevokedAt != nil {
		t.Fatalf("class in-charge assignment revoke survived audit failure: revoked_at=%v err=%v", inchargeRevokedAt, err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('test.fail_academic_assignment_audit', '', true)`); err != nil { t.Fatal(err) }
	if err := academicRepo.RevokeClassInchargeAssignment(ctx, actorPrincipalID, schoolID, classIncharge.ID); err != nil {
		t.Fatalf("revoke class in-charge assignment through repository: %v", err)
	}

	// Effective periods are inclusive: a successor may begin the day after
	// the previous assignment ends, while any overlapping period is rejected.
	firstIncharge, err := academicRepo.CreateClassInchargeAssignmentWithDates(ctx, actorPrincipalID, schoolID,
		apiYear.ID, apiSection.ID, teacherPrincipalID,
		time.Date(2028, 4, 1, 0, 0, 0, 0, time.UTC), func() *time.Time { v := time.Date(2028, 8, 31, 0, 0, 0, 0, time.UTC); return &v }())
	if err != nil || firstIncharge == nil || firstIncharge.EffectiveFrom.Format("2006-01-02") != "2028-04-01" ||
		firstIncharge.EffectiveTo == nil || firstIncharge.EffectiveTo.Format("2006-01-02") != "2028-08-31" {
		t.Fatalf("create dated class in-charge assignment: assignment=%+v err=%v", firstIncharge, err)
	}
	secondIncharge, err := academicRepo.CreateClassInchargeAssignmentWithDates(ctx, actorPrincipalID, schoolID,
		apiYear.ID, apiSection.ID, teacherPrincipalID,
		time.Date(2028, 9, 1, 0, 0, 0, 0, time.UTC), func() *time.Time { v := time.Date(2029, 3, 31, 0, 0, 0, 0, time.UTC); return &v }())
	if err != nil || secondIncharge == nil {
		t.Fatalf("create non-overlapping successor class in-charge assignment: assignment=%+v err=%v", secondIncharge, err)
	}
	if _, err := academicRepo.CreateClassInchargeAssignmentWithDates(ctx, actorPrincipalID, schoolID,
		apiYear.ID, apiSection.ID, teacherPrincipalID,
		time.Date(2028, 8, 31, 0, 0, 0, 0, time.UTC), func() *time.Time { v := time.Date(2028, 9, 2, 0, 0, 0, 0, time.UTC); return &v }()); !errors.Is(err, ErrClassInchargeAssignmentOverlap) {
		t.Fatalf("overlapping class in-charge period error=%v; want ErrClassInchargeAssignmentOverlap", err)
	}
	if _, err := academicRepo.CreateClassInchargeAssignmentWithDates(ctx, actorPrincipalID, schoolID,
		apiYear.ID, apiSection.ID, teacherPrincipalID,
		time.Date(2027, 3, 31, 0, 0, 0, 0, time.UTC), nil); !errors.Is(err, ErrInvalidAcademicInput) {
		t.Fatalf("out-of-year class in-charge date error=%v; want ErrInvalidAcademicInput", err)
	}
	var assignmentAuditEvents int
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*)::integer FROM audit_events
		 WHERE school_id=$1 AND actor_principal_id=$2
		   AND (
		     (resource_type='teacher_subject_assignment' AND resource_id=$3
		       AND action IN ('school.teacher_subject_assignment.created','school.teacher_subject_assignment.revoked'))
		     OR
		     (resource_type='class_incharge_assignment' AND resource_id=$4
		       AND action IN ('school.class_incharge_assignment.created','school.class_incharge_assignment.revoked'))
		   )`,
		schoolID, actorPrincipalID, fmt.Sprint(teacherAssignment.ID), fmt.Sprint(classIncharge.ID)).Scan(&assignmentAuditEvents); err != nil {
		t.Fatalf("count teacher assignment audit events: %v", err)
	}
	if assignmentAuditEvents != 4 {
		t.Fatalf("teacher subject and class in-charge audit event count=%d; want 4", assignmentAuditEvents)
	}
	if _, err := tx.Exec(ctx, `DROP TRIGGER test_fail_academic_assignment_audit ON audit_events`); err != nil { t.Fatalf("drop academic assignment audit trigger: %v", err) }
	if _, err := tx.Exec(ctx, `DROP FUNCTION test_fail_academic_assignment_audit()`); err != nil { t.Fatalf("drop academic assignment audit trigger function: %v", err) }

	// Exercise enrollment and promotion through the production repository.
	var apiStudentID int64
	if err := tx.QueryRow(ctx, `INSERT INTO students(school_id,admission_number,full_name)
		VALUES($1,$2,$3) RETURNING id`, schoolID, "API-ENROLL-"+suffix, "API Enrollment Student").Scan(&apiStudentID); err != nil {
		t.Fatalf("create API enrollment student: %v", err)
	}
	enrolledAt := time.Date(2028, 4, 1, 0, 0, 0, 0, time.UTC)
	firstAdmissionNumber := "API-ADM-FIRST-" + suffix
	apiEnrollment, err := academicRepo.CreateStudentEnrollment(ctx, actorPrincipalID, schoolID,
		apiStudentID, apiYear.ID, apiSection.ID, nil, firstAdmissionNumber, enrolledAt, enrolledAt)
	if err != nil || apiEnrollment == nil || apiEnrollment.ClassNameSnapshot != apiClass.Name ||
		apiEnrollment.SectionNameSnapshot != "B" || apiEnrollment.AdmissionNumber == nil ||
		*apiEnrollment.AdmissionNumber != firstAdmissionNumber || apiEnrollment.AdmissionDate == nil ||
		apiEnrollment.RollNumber == nil || *apiEnrollment.RollNumber != "1" {
		t.Fatalf("create enrollment through repository: enrollment=%+v err=%v", apiEnrollment, err)
	}
	if _, err := academicRepo.CreateStudentEnrollment(ctx, actorPrincipalID, schoolID,
		apiStudentID, apiYear.ID, apiSection.ID, nil, firstAdmissionNumber, enrolledAt, enrolledAt); err == nil {
		t.Fatal("expected duplicate student/year enrollment to be rejected")
	}
	nextYear, err := academicRepo.SaveAcademicYear(ctx, actorPrincipalID, schoolID, 0,
		"API Next Academic "+suffix, time.Date(2029, 4, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2030, 3, 31, 0, 0, 0, 0, time.UTC), "active", false)
	if err != nil { t.Fatalf("create next academic year for promotion: %v", err) }
	nextSection, err := academicRepo.SaveSection(ctx, actorPrincipalID, schoolID, 0,
		nextYear.ID, apiClass.ID, "C", 3, true)
	if err != nil { t.Fatalf("create next-year section for promotion: %v", err) }
	promotedAt := time.Date(2029, 4, 1, 0, 0, 0, 0, time.UTC)
	nextAdmissionNumber := "API-ADM-NEXT-" + suffix
	promoted, err := academicRepo.PromoteStudentEnrollment(ctx, actorPrincipalID, schoolID,
		apiEnrollment.ID, nextYear.ID, nextSection.ID, nil, nextAdmissionNumber, promotedAt, promotedAt)
	if err != nil || promoted == nil || promoted.AcademicYearID != nextYear.ID ||
		promoted.SectionNameSnapshot != "C" || promoted.AdmissionNumber == nil ||
		*promoted.AdmissionNumber != nextAdmissionNumber || promoted.AdmissionDate == nil ||
		promoted.RollNumber == nil || *promoted.RollNumber != "1" {
		t.Fatalf("promote enrollment through repository: enrollment=%+v err=%v", promoted, err)
	}

	// Enrollment history and lifecycle operations must use the actor's own
	// school scope, even when the supplied student/enrollment IDs are valid.
	if _, err := academicRepo.ListStudentEnrollments(ctx, actorPrincipalID, otherSchoolID, 0, apiStudentID); !errors.Is(err, ErrAcademicAccessDenied) {
		t.Fatalf("cross-school enrollment history read error = %v, want ErrAcademicAccessDenied", err)
	}
	if _, err := academicRepo.CreateStudentEnrollment(ctx, actorPrincipalID, otherSchoolID,
		apiStudentID, apiYear.ID, apiSection.ID, nil, "FOREIGN-ADM-"+suffix, enrolledAt, enrolledAt); !errors.Is(err, ErrAcademicAccessDenied) {
		t.Fatalf("cross-school enrollment create error = %v, want ErrAcademicAccessDenied", err)
	}
	if _, err := academicRepo.PromoteStudentEnrollment(ctx, actorPrincipalID, otherSchoolID,
		apiEnrollment.ID, nextYear.ID, nextSection.ID, nil, "FOREIGN-PROMO-"+suffix, promotedAt, promotedAt); !errors.Is(err, ErrAcademicAccessDenied) {
		t.Fatalf("cross-school enrollment promotion error = %v, want ErrAcademicAccessDenied", err)
	}

	var promotionAuditJSON []byte
	if err := tx.QueryRow(ctx, `SELECT metadata FROM audit_events
		WHERE action='school.student.promoted' AND actor_principal_id=$1 AND school_id=$2
		  AND metadata->>'source_enrollment_id'=$3
		ORDER BY created_at DESC LIMIT 1`, actorPrincipalID, schoolID, fmt.Sprint(apiEnrollment.ID)).Scan(&promotionAuditJSON); err != nil {
		t.Fatalf("read student promotion audit metadata: %v", err)
	}
	var promotionAudit map[string]any
	if err := json.Unmarshal(promotionAuditJSON, &promotionAudit); err != nil {
		t.Fatalf("decode student promotion audit metadata: %v", err)
	}
	if promotionAudit["has_admission_number"] != true || promotionAudit["has_admission_date"] != true {
		t.Fatalf("promotion audit presence flags = %+v; want admission number/date presence only", promotionAudit)
	}
	if _, exists := promotionAudit["admission_number"]; exists {
		t.Fatalf("promotion audit must not store the raw admission number: %+v", promotionAudit)
	}
	if _, exists := promotionAudit["admission_date"]; exists {
		t.Fatalf("promotion audit must not store the raw admission date: %+v", promotionAudit)
	}

	// A first-time admission creates the permanent student and first yearly
	// enrollment in one transaction, with no legacy student-level admission ID.
	combinedName := "Combined Admission Student " + suffix
	combinedNumber := "API-COMBINED-" + suffix
	combined, err := academicRepo.CreateStudentAdmission(ctx, actorPrincipalID, schoolID,
		combinedName, combinedNumber, apiYear.ID, apiSection.ID, nil, enrolledAt)
	if err != nil || combined == nil || combined.Student.ID <= 0 ||
		combined.Student.AdmissionNumber != combinedNumber || combined.Enrollment.StudentID != combined.Student.ID ||
		combined.Enrollment.AdmissionNumber == nil || *combined.Enrollment.AdmissionNumber != combinedNumber ||
		combined.Enrollment.RollNumber == nil || *combined.Enrollment.RollNumber != "2" {
		t.Fatalf("create combined student admission: result=%+v err=%v", combined, err)
	}

	// An explicit School Admin roll number is retained instead of auto-allocated.
	var manualStudentID int64
	if err := tx.QueryRow(ctx, `INSERT INTO students(school_id,admission_number,full_name)
		VALUES($1,$2,$3) RETURNING id`, schoolID, "API-MANUAL-"+suffix, "Manual Roll Student").Scan(&manualStudentID); err != nil {
		t.Fatalf("create manual-roll student: %v", err)
	}
	manualRoll := "M-77"
	manualAdmission := "API-MANUAL-ADM-" + suffix
	manualEnrollment, err := academicRepo.CreateStudentEnrollment(ctx, actorPrincipalID, schoolID,
		manualStudentID, nextYear.ID, nextSection.ID, &manualRoll, manualAdmission, promotedAt, promotedAt)
	if err != nil || manualEnrollment == nil || manualEnrollment.RollNumber == nil ||
		*manualEnrollment.RollNumber != manualRoll {
		t.Fatalf("preserve manual roll number override: enrollment=%+v err=%v", manualEnrollment, err)
	}
	directoryMatches, directoryTotal, err := academicRepo.ListStudents(
		ctx, actorPrincipalID, schoolID, apiYear.ID, combinedNumber, "active", 20, 0,
	)
	if err != nil || directoryTotal != 1 || len(directoryMatches) != 1 ||
		directoryMatches[0].ID != combined.Student.ID || directoryMatches[0].AdmissionNumber != combinedNumber {
		t.Fatalf("current-year student directory admission search: total=%d items=%+v err=%v",
			directoryTotal, directoryMatches, err)
	}

	// Address & Communication profile section: hierarchical locations are
	// school-owned additions, while address rows remain independently editable.
	stateName := "V17 Address State " + suffix
	state, err := academicRepo.CreateStudentLocation(ctx, actorPrincipalID, schoolID,
		nil, "IN", "state", stateName, nil)
	if err != nil || state == nil { t.Fatalf("create student address state: location=%+v err=%v", state, err) }
	district, err := academicRepo.CreateStudentLocation(ctx, actorPrincipalID, schoolID,
		&state.ID, "", "district", "V17 Address District "+suffix, nil)
	if err != nil || district == nil { t.Fatalf("create student address district: location=%+v err=%v", district, err) }
	block, err := academicRepo.CreateStudentLocation(ctx, actorPrincipalID, schoolID,
		&district.ID, "", "subdistrict", "V17 Address Block "+suffix, nil)
	if err != nil || block == nil { t.Fatalf("create student address block: location=%+v err=%v", block, err) }
	villageType := "village"
	village, err := academicRepo.CreateStudentLocation(ctx, actorPrincipalID, schoolID,
		&block.ID, "", "locality", "V17 Address Village "+suffix, &villageType)
	if err != nil || village == nil { t.Fatalf("create student address village: location=%+v err=%v", village, err) }

	stateOptions, err := academicRepo.ListStudentLocations(ctx, actorPrincipalID, schoolID, nil, "state", stateName)
	if err != nil || len(stateOptions) != 1 || stateOptions[0].ID != state.ID {
		t.Fatalf("list dependent state options: locations=%+v err=%v", stateOptions, err)
	}
	line1 := "House 12"
	area := "Main Mohalla"
	postal := "134001"
	if _, err := academicRepo.SaveStudentAddress(ctx, actorPrincipalID, schoolID, combined.Student.ID,
		"permanent", nil, nil, nil, nil, nil, nil, true); !errors.Is(err, ErrInvalidAcademicInput) {
		t.Fatalf("same-as-current without a current address error = %v, want invalid input", err)
	}
	currentAddress, err := academicRepo.SaveStudentAddress(ctx, actorPrincipalID, schoolID, combined.Student.ID,
		"current", &line1, nil, &area, nil, &postal, &village.ID, false)
	if err != nil || currentAddress == nil || currentAddress.LocationID == nil || *currentAddress.LocationID != village.ID {
		t.Fatalf("save current student address: address=%+v err=%v", currentAddress, err)
	}
	permanentAddress, err := academicRepo.SaveStudentAddress(ctx, actorPrincipalID, schoolID, combined.Student.ID,
		"permanent", nil, nil, nil, nil, nil, nil, true)
	if err != nil || permanentAddress == nil || !permanentAddress.SameAsCurrent {
		t.Fatalf("save same-as-current permanent address: address=%+v err=%v", permanentAddress, err)
	}
	addresses, err := academicRepo.ListStudentAddresses(ctx, actorPrincipalID, schoolID, combined.Student.ID)
	if err != nil || len(addresses) != 2 || addresses[0].AddressType != "current" || !addresses[1].SameAsCurrent {
		t.Fatalf("list student address section: addresses=%+v err=%v", addresses, err)
	}
	if _, err := academicRepo.DeactivateStudentLocation(ctx, actorPrincipalID, schoolID, state.ID); !errors.Is(err, ErrInvalidAcademicInput) {
		t.Fatalf("deactivate location with active descendants error = %v, want invalid input", err)
	}
	if _, err := academicRepo.DeactivateStudentLocation(ctx, actorPrincipalID, schoolID, village.ID); err != nil {
		t.Fatalf("deactivate referenced leaf location: %v", err)
	}
	if _, err := academicRepo.SaveStudentAddress(ctx, actorPrincipalID, schoolID, combined.Student.ID,
		"current", &line1, nil, &area, nil, &postal, &village.ID, false); err != nil {
		t.Fatalf("update existing address while retaining its deactivated location: %v", err)
	}

	primaryPhone := "+91 98765 43210"
	alternatePhone := "0172-555-0101"
	contactEmail := "student-" + suffix + "@example.test"
	contact, err := academicRepo.SaveStudentContactDetails(ctx, actorPrincipalID, schoolID,
		combined.Student.ID, &primaryPhone, &alternatePhone, &contactEmail)
	if err != nil || contact == nil || contact.PrimaryPhone == nil ||
		*contact.PrimaryPhone != primaryPhone || contact.EmailAddress == nil || *contact.EmailAddress != contactEmail {
		t.Fatalf("save student contact details: contact=%+v err=%v", contact, err)
	}
	loadedContact, err := academicRepo.GetStudentContactDetails(ctx, actorPrincipalID, schoolID, combined.Student.ID)
	if err != nil || loadedContact == nil || loadedContact.AlternatePhone == nil ||
		*loadedContact.AlternatePhone != alternatePhone {
		t.Fatalf("read student contact details: contact=%+v err=%v", loadedContact, err)
	}
	invalidEmail := "not-an-email"
	if _, err := academicRepo.SaveStudentContactDetails(ctx, actorPrincipalID, schoolID,
		combined.Student.ID, &primaryPhone, nil, &invalidEmail); !errors.Is(err, ErrInvalidStudentContactEmail) {
		t.Fatalf("invalid student email error = %v, want ErrInvalidStudentContactEmail", err)
	}
	var legacyAdmissionIsNull bool
	if err := tx.QueryRow(ctx, `SELECT admission_number IS NULL FROM students WHERE id=$1`,
		combined.Student.ID).Scan(&legacyAdmissionIsNull); err != nil || !legacyAdmissionIsNull {
		t.Fatalf("combined admission legacy identity is not NULL: is_null=%v err=%v", legacyAdmissionIsNull, err)
	}

	// A duplicate year-specific admission number must roll back the newly
	// inserted student as well as its failed first enrollment.
	rollbackCandidateName := "Combined Admission Rollback Candidate " + suffix
	_, err = academicRepo.CreateStudentAdmission(ctx, actorPrincipalID, schoolID,
		rollbackCandidateName, firstAdmissionNumber, apiYear.ID, apiSection.ID, nil, enrolledAt)
	if !errors.Is(err, ErrAcademicAdmissionNumberConflict) {
		t.Fatalf("duplicate combined admission error = %v, want ErrAcademicAdmissionNumberConflict", err)
	}
	var rollbackCandidateCount int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM students WHERE school_id=$1 AND full_name=$2`,
		schoolID, rollbackCandidateName).Scan(&rollbackCandidateCount); err != nil || rollbackCandidateCount != 0 {
		t.Fatalf("failed combined admission left %d student rows; want 0 (err=%v)", rollbackCandidateCount, err)
	}
	history, err := academicRepo.ListStudentEnrollments(ctx, actorPrincipalID, schoolID, 0, apiStudentID)
	if err != nil || len(history) != 2 {
		t.Fatalf("list student enrollment history: items=%+v err=%v", history, err)
	}
	var enrollmentReadAuditCount int
	var enrollmentReadAuditHasResultCount bool
	var enrollmentReadAuditLeaksStudentData bool
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*),
		       COALESCE(BOOL_OR(metadata ? 'result_count' AND metadata->>'section'='student_enrollment_history'),FALSE),
		       COALESCE(BOOL_OR(metadata::text ILIKE '%'||$3||'%' OR metadata::text ILIKE '%'||$4||'%'),FALSE)
		  FROM audit_events
		 WHERE school_id=$1 AND actor_principal_id=$2
		   AND action='school.student.enrollments.read'
		   AND resource_type='student' AND resource_id=$5
	`, schoolID, actorPrincipalID, combined.Student.FullName, firstAdmissionNumber, fmt.Sprint(apiStudentID)).Scan(
		&enrollmentReadAuditCount, &enrollmentReadAuditHasResultCount, &enrollmentReadAuditLeaksStudentData,
	); err != nil {
		t.Fatalf("read student enrollment history audit: %v", err)
	}
	if enrollmentReadAuditCount != 1 || !enrollmentReadAuditHasResultCount || enrollmentReadAuditLeaksStudentData {
		t.Fatalf("student enrollment read audit count=%d has_result_count=%v leaks_student_data=%v",
			enrollmentReadAuditCount, enrollmentReadAuditHasResultCount, enrollmentReadAuditLeaksStudentData)
	}
	var priorStatus string
	if err := tx.QueryRow(ctx, `SELECT status FROM student_enrollments WHERE id=$1`, apiEnrollment.ID).Scan(&priorStatus); err != nil || priorStatus != "promoted" {
		t.Fatalf("prior enrollment status=%q err=%v; want promoted", priorStatus, err)
	}

	// A class-in-charge assignment must not preserve attendance authority after
	// the principal's system Teacher role has been revoked.
	if _, err := tx.Exec(ctx, `
		UPDATE principal_roles SET revoked_at = NOW()
		 WHERE principal_id = $1 AND role_id = $2 AND revoked_at IS NULL
	`, teacherPrincipalID, teacherRoleID); err != nil {
		t.Fatalf("revoke Teacher role fixture: %v", err)
	}
	attendanceAllowed, err = attendanceSectionAllowed(ctx, tx, teacherPrincipalID, schoolID, section2, today)
	if err != nil {
		t.Fatalf("check attendance after Teacher role revocation: %v", err)
	}
	if attendanceAllowed {
		t.Fatal("active class-in-charge assignment retained attendance access after Teacher role revocation")
	}
	rosterAfterTeacherRoleRevocation, err := teacherAcademicRepo.ListStudentEnrollments(
		ctx, teacherPrincipalID, schoolID, year2, studentID,
	)
	if err != nil && !errors.Is(err, ErrAcademicAccessDenied) {
		t.Fatalf("unexpected roster result after Teacher role revocation: %v", err)
	}
	if err == nil && len(rosterAfterTeacherRoleRevocation) != 0 {
		t.Fatalf("revoked Teacher role retained roster access: %+v", rosterAfterTeacherRoleRevocation)
	}

	// Switching the Current Year must clear the previous flag atomically
	// without rewriting or deleting the student's historical enrollment.
	var historicalYearID, historicalSectionID int64
	var historicalStatus string
	if err := tx.QueryRow(ctx, `
		SELECT academic_year_id, section_id, status
		  FROM student_enrollments
		 WHERE id = $1
	`, apiEnrollment.ID).Scan(&historicalYearID, &historicalSectionID, &historicalStatus); err != nil {
		t.Fatalf("snapshot historical enrollment before Current Year switch: %v", err)
	}
	if historicalYearID != apiYear.ID || historicalSectionID != apiSection.ID || historicalStatus != "promoted" {
		t.Fatalf("unexpected historical enrollment before switch: year=%d section=%d status=%q",
			historicalYearID, historicalSectionID, historicalStatus)
	}

	switchYear, err := academicRepo.SaveAcademicYear(ctx, actorPrincipalID, schoolID, 0,
		"API Current Switch "+suffix, time.Date(2030, 4, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2031, 3, 31, 0, 0, 0, 0, time.UTC), "active", true)
	if err != nil || switchYear == nil || !switchYear.IsCurrent {
		t.Fatalf("create replacement Current Year through repository: year=%+v err=%v", switchYear, err)
	}
	var currentCount int
	var previousYearCurrent bool
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*) FILTER (WHERE is_current),
		       COALESCE(BOOL_OR(is_current) FILTER (WHERE id = $2), FALSE)
		  FROM academic_years
		 WHERE school_id = $1
	`, schoolID, apiYear.ID).Scan(&currentCount, &previousYearCurrent); err != nil {
		t.Fatalf("verify Current Year switch flags: %v", err)
	}
	if currentCount != 1 || previousYearCurrent {
		t.Fatalf("Current Year switch flags: current_count=%d previous_year_current=%v; want 1 and false",
			currentCount, previousYearCurrent)
	}
	var afterYearID, afterSectionID int64
	var afterStatus string
	if err := tx.QueryRow(ctx, `
		SELECT academic_year_id, section_id, status
		  FROM student_enrollments
		 WHERE id = $1
	`, apiEnrollment.ID).Scan(&afterYearID, &afterSectionID, &afterStatus); err != nil {
		t.Fatalf("read historical enrollment after Current Year switch: %v", err)
	}
	if afterYearID != historicalYearID || afterSectionID != historicalSectionID || afterStatus != historicalStatus {
		t.Fatalf("Current Year switch changed historical enrollment: before=(%d,%d,%q) after=(%d,%d,%q)",
			historicalYearID, historicalSectionID, historicalStatus,
			afterYearID, afterSectionID, afterStatus)
	}

	// A closed year is terminal: attempting to reactivate it as Current must
	// fail, and the failed operation must leave the existing Current Year intact.
	closedYear, err := academicRepo.SaveAcademicYear(ctx, actorPrincipalID, schoolID, 0,
		"API Closed Year "+suffix, time.Date(2031, 4, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2032, 3, 31, 0, 0, 0, 0, time.UTC), "closed", false)
	if err != nil || closedYear == nil {
		t.Fatalf("create closed academic year fixture: year=%+v err=%v", closedYear, err)
	}
	_, err = academicRepo.SaveAcademicYear(ctx, actorPrincipalID, schoolID, closedYear.ID,
		closedYear.Name, closedYear.StartsOn, closedYear.EndsOn, "active", true)
	if !errors.Is(err, ErrAcademicNotFound) {
		t.Fatalf("reactivate closed academic year error = %v, want ErrAcademicNotFound", err)
	}
	var currentAfterClosedAttempt int64
	if err := tx.QueryRow(ctx, `
		SELECT id FROM academic_years
		 WHERE school_id = $1 AND is_current = TRUE
	`, schoolID).Scan(&currentAfterClosedAttempt); err != nil {
		t.Fatalf("verify Current Year after rejected closed-year update: %v", err)
	}
	if currentAfterClosedAttempt != switchYear.ID {
		t.Fatalf("rejected closed-year update changed Current Year to %d; want %d",
			currentAfterClosedAttempt, switchYear.ID)
	}

	// Archiving a student must close only active enrollments, retain all
	// historical enrollment/attendance rows, and prevent new attendance marks.
	var currentEnrollmentID int64
	if err := tx.QueryRow(ctx, `
		SELECT id FROM student_enrollments
		 WHERE school_id=$1 AND student_id=$2 AND status='active'
		 LIMIT 1
	`, schoolID, apiStudentID).Scan(&currentEnrollmentID); err != nil {
		t.Fatalf("find active enrollment before student archive: %v", err)
	}
	var sourceClassID, sourceSectionID int64
	if err := tx.QueryRow(ctx, `
		SELECT class_id,section_id FROM student_enrollments WHERE id=$1 AND school_id=$2
	`, currentEnrollmentID, schoolID).Scan(&sourceClassID, &sourceSectionID); err != nil {
		t.Fatalf("load source class for inactive-promotion test: %v", err)
	}
	// Exercise the current curriculum lifecycle through the production
	// repository: first assignment, current-choice replacement, confirmed
	// subject removal and tenant isolation. This uses the active enrollment.
	var enrollmentYearID int64
	if err := tx.QueryRow(ctx, `
		SELECT academic_year_id FROM student_enrollments
		 WHERE id=$1 AND school_id=$2 AND status='active'
	`, currentEnrollmentID, schoolID).Scan(&enrollmentYearID); err != nil {
		t.Fatalf("load active enrollment year for curriculum test: %v", err)
	}
	curriculumV1, err := academicRepo.SaveSectionClassCurriculum(ctx, actorPrincipalID, schoolID,
		enrollmentYearID, sourceClassID, sourceSectionID,
		[]CurriculumOptionalGroupInput{{Name: "Electives", MinSelections: 1, MaxSelections: 1}},
		[]CurriculumSubjectInput{
			{SubjectID: subjectID},
			{SubjectID: subjectAltID, OptionalGroup: "Electives"},
		},
	)
	if err != nil || curriculumV1 == nil || curriculumV1.VersionNumber != 1 || len(curriculumV1.Subjects) != 2 {
		t.Fatalf("create first class curriculum: curriculum=%+v err=%v", curriculumV1, err)
	}
	var optionalV1ID, compulsoryV1ID int64
	for _, subject := range curriculumV1.Subjects {
		if subject.IsCompulsory {
			compulsoryV1ID = subject.ID
		} else {
			optionalV1ID = subject.ID
		}
	}
	if optionalV1ID == 0 || compulsoryV1ID == 0 {
		t.Fatal("first curriculum did not return both compulsory and optional subjects")
	}

	// A second section in the same class must have its own independent
	// current curriculum record and must never appear in the first section's
	// curriculum list.
	var isolatedSectionID int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO sections(school_id,academic_year_id,class_id,name)
		VALUES($1,$2,$3,$4) RETURNING id
	`, schoolID, enrollmentYearID, sourceClassID, "Curriculum-"+fmt.Sprint(time.Now().UnixNano())).Scan(&isolatedSectionID); err != nil {
		t.Fatalf("create isolated curriculum section: %v", err)
	}
	isolatedCurriculum, err := academicRepo.SaveSectionClassCurriculum(ctx, actorPrincipalID, schoolID,
		enrollmentYearID, sourceClassID, isolatedSectionID, nil,
		[]CurriculumSubjectInput{{SubjectID: subjectID}})
	if err != nil || isolatedCurriculum == nil || isolatedCurriculum.VersionNumber != 1 {
		t.Fatalf("create independent section curriculum: curriculum=%+v err=%v", isolatedCurriculum, err)
	}
	// V54 could leave soft-deactivated subject rows behind. V55 must clean
	// those legacy rows during an ordinary edit without asking for a second
	// removal confirmation or preserving selection history.
	var legacyInactiveSubjectID int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO class_curriculum_subjects
			(school_id,curriculum_id,subject_id,optional_group_id,is_optional,
			 subject_name_snapshot,subject_code_snapshot,is_active)
		SELECT $1,$2,id,NULL,FALSE,name,subject_code,FALSE
		  FROM subjects WHERE id=$3 AND school_id=$1
		RETURNING id
	`, schoolID, isolatedCurriculum.ID, subjectAltID).Scan(&legacyInactiveSubjectID); err != nil {
		t.Fatalf("create legacy soft-deactivated curriculum subject: %v", err)
	}
	cleanedLegacyCurriculum, err := academicRepo.SaveSectionClassCurriculum(ctx, actorPrincipalID, schoolID,
		enrollmentYearID, sourceClassID, isolatedSectionID, nil,
		[]CurriculumSubjectInput{{SubjectID: subjectID}})
	if err != nil || cleanedLegacyCurriculum == nil || len(cleanedLegacyCurriculum.Subjects) != 1 {
		t.Fatalf("edit curriculum with legacy inactive subject: curriculum=%+v err=%v", cleanedLegacyCurriculum, err)
	}
	var legacyInactiveCount, legacyActiveCount int
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*)::integer, COUNT(*) FILTER (WHERE is_active)::integer
		  FROM class_curriculum_subjects
		 WHERE id=$1 AND curriculum_id=$2
	`, legacyInactiveSubjectID, isolatedCurriculum.ID).Scan(&legacyInactiveCount, &legacyActiveCount); err != nil {
		t.Fatalf("verify legacy inactive subject history: %v", err)
	}
	if legacyInactiveCount != 1 || legacyActiveCount != 0 {
		t.Fatalf("legacy curriculum subject history retained=%d active=%d; want 1 retained and 0 active",
			legacyInactiveCount, legacyActiveCount)
	}
	firstSectionCurricula, err := academicRepo.ListSectionClassCurricula(ctx, actorPrincipalID, schoolID,
		enrollmentYearID, sourceClassID, sourceSectionID)
	if err != nil || len(firstSectionCurricula) != 1 || firstSectionCurricula[0].ID != curriculumV1.ID {
		t.Fatalf("first section curriculum isolation: curricula=%+v err=%v", firstSectionCurricula, err)
	}
	secondSectionCurricula, err := academicRepo.ListSectionClassCurricula(ctx, actorPrincipalID, schoolID,
		enrollmentYearID, sourceClassID, isolatedSectionID)
	if err != nil || len(secondSectionCurricula) != 1 || secondSectionCurricula[0].ID != isolatedCurriculum.ID {
		t.Fatalf("second section curriculum isolation: curricula=%+v err=%v", secondSectionCurricula, err)
	}
	// A principal from this school must not read or mutate curriculum data
	// through another school's tenant scope, even when supplied valid local IDs.
	if _, err := academicRepo.GetStudentEnrollmentCurriculum(ctx, actorPrincipalID, otherSchoolID, currentEnrollmentID); !errors.Is(err, ErrAcademicAccessDenied) {
		t.Fatalf("cross-school enrollment curriculum read error = %v, want ErrAcademicAccessDenied", err)
	}
	if _, err := academicRepo.SaveStudentEnrollmentSubjects(ctx, actorPrincipalID, otherSchoolID,
		currentEnrollmentID, curriculumV1.ID, []int64{optionalV1ID}); !errors.Is(err, ErrAcademicAccessDenied) {
		t.Fatalf("cross-school enrollment subject update error = %v, want ErrAcademicAccessDenied", err)
	}
	if _, err := academicRepo.SaveClassCurriculum(ctx, actorPrincipalID, otherSchoolID,
		enrollmentYearID, sourceClassID, nil, []CurriculumSubjectInput{{SubjectID: subjectID}}); !errors.Is(err, ErrAcademicAccessDenied) {
		t.Fatalf("cross-school class curriculum update error = %v, want ErrAcademicAccessDenied", err)
	}
	// Invalid student choices must be rejected before an assignment is created:
	// the optional group requires exactly one choice, compulsory subjects are
	// implicit, and duplicate IDs are not valid selections.
	for _, invalidSelection := range [][]int64{nil, {compulsoryV1ID}, {optionalV1ID, optionalV1ID}} {
		if _, err := academicRepo.SaveStudentEnrollmentSubjects(ctx, actorPrincipalID, schoolID,
			currentEnrollmentID, curriculumV1.ID, invalidSelection); !errors.Is(err, ErrInvalidAcademicInput) {
			t.Fatalf("save invalid optional subject selection %v: got %v, want ErrInvalidAcademicInput", invalidSelection, err)
		}
	}
	beforeAssignment, err := academicRepo.GetStudentEnrollmentCurriculum(ctx, actorPrincipalID, schoolID, currentEnrollmentID)
	if err != nil || beforeAssignment == nil || beforeAssignment.Assigned || beforeAssignment.Curriculum == nil ||
		beforeAssignment.Curriculum.ID != curriculumV1.ID {
		t.Fatalf("read available curriculum after rejected choices: item=%+v err=%v", beforeAssignment, err)
	}
	assignedV1, err := academicRepo.SaveStudentEnrollmentSubjects(ctx, actorPrincipalID, schoolID,
		currentEnrollmentID, curriculumV1.ID, []int64{optionalV1ID})
	if err != nil || assignedV1 == nil || !assignedV1.Assigned ||
		len(assignedV1.SelectedOptionalSubjectIDs) != 1 || assignedV1.SelectedOptionalSubjectIDs[0] != optionalV1ID {
		t.Fatalf("assign first curriculum and persist optional choice: item=%+v err=%v", assignedV1, err)
	}
	// Saving the current choice again revokes the previous active row and
	// inserts a new current row while retaining the revoked history.
	assignedV1Again, err := academicRepo.SaveStudentEnrollmentSubjects(ctx, actorPrincipalID, schoolID,
		currentEnrollmentID, curriculumV1.ID, []int64{optionalV1ID})
	if err != nil || assignedV1Again == nil {
		t.Fatalf("replace current optional choice without history: item=%+v err=%v", assignedV1Again, err)
	}
	// Removing an optional group converts its subjects to standalone optional
	// choices. Existing selected choices remain current. The empty group row
	// can be deleted because no curriculum subject row still references it.
	ungroupedCurriculum, err := academicRepo.SaveSectionClassCurriculum(ctx, actorPrincipalID, schoolID,
		enrollmentYearID, sourceClassID, sourceSectionID, nil,
		[]CurriculumSubjectInput{{SubjectID: subjectID}, {SubjectID: subjectAltID, IsOptional: true}})
	if err != nil || ungroupedCurriculum == nil || len(ungroupedCurriculum.Groups) != 0 || len(ungroupedCurriculum.Subjects) != 2 {
		t.Fatalf("remove optional group and keep standalone subject: curriculum=%+v err=%v", ungroupedCurriculum, err)
	}
	var standaloneFound bool
	for _, subject := range ungroupedCurriculum.Subjects {
		if subject.SubjectID == subjectAltID && subject.IsOptional && subject.OptionalGroupID == nil {
			standaloneFound = true
		}
	}
	if !standaloneFound {
		t.Fatalf("optional subject did not become standalone after group removal: %+v", ungroupedCurriculum.Subjects)
	}
	afterUngrouping, err := academicRepo.GetStudentEnrollmentCurriculum(ctx, actorPrincipalID, schoolID, currentEnrollmentID)
	if err != nil || afterUngrouping == nil || len(afterUngrouping.SelectedOptionalSubjectIDs) != 1 ||
		afterUngrouping.SelectedOptionalSubjectIDs[0] != optionalV1ID {
		t.Fatalf("group removal did not preserve current student choice: item=%+v err=%v", afterUngrouping, err)
	}
	var selectionRowCount, activeSelectionRowCount int
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*)::integer, COUNT(*) FILTER (WHERE s.revoked_at IS NULL)::integer
		  FROM student_enrollment_subject_selections s
		  JOIN student_enrollment_curricula ec
		    ON ec.id=s.enrollment_curriculum_id AND ec.school_id=s.school_id
		 WHERE ec.enrollment_id=$1 AND ec.school_id=$2
	`, currentEnrollmentID, schoolID).Scan(&selectionRowCount, &activeSelectionRowCount); err != nil {
		t.Fatalf("count current and historical student subject choices: %v", err)
	}
	if selectionRowCount != 2 || activeSelectionRowCount != 1 {
		t.Fatalf("student subject choice rows after replacement total=%d active=%d; want 2 total and 1 current",
			selectionRowCount, activeSelectionRowCount)
	}
	var historicalSelectionID int64
	if err := tx.QueryRow(ctx, `
		SELECT s.id
		  FROM student_enrollment_subject_selections s
		  JOIN student_enrollment_curricula ec
		    ON ec.id=s.enrollment_curriculum_id AND ec.school_id=s.school_id
		 WHERE ec.enrollment_id=$1 AND ec.school_id=$2 AND s.revoked_at IS NOT NULL
		 ORDER BY s.id LIMIT 1
	`, currentEnrollmentID, schoolID).Scan(&historicalSelectionID); err != nil {
		t.Fatalf("load revoked student choice for history guard: %v", err)
	}
	expectRejected("rewrite an existing student choice revocation", func() error {
		_, err := tx.Exec(ctx, `
			UPDATE student_enrollment_subject_selections SET revoked_at=NOW() WHERE id=$1
		`, historicalSelectionID)
		return err
	})
	expectRejected("delete student subject selection history", func() error {
		_, err := tx.Exec(ctx, `DELETE FROM student_enrollment_subject_selections WHERE id=$1`, historicalSelectionID)
		return err
	})
	// Editing updates the same section curriculum in place. Removing an
	// optional subject requires a fresh impact preview and an explicit count
	// confirmation; the subject and its student choice are permanently deleted.
	impacts, err := academicRepo.PreviewSectionCurriculumRemoval(ctx, actorPrincipalID, schoolID,
		enrollmentYearID, sourceClassID, sourceSectionID, []int64{subjectAltID})
	if err != nil || len(impacts) != 1 || impacts[0].SubjectID != subjectAltID || impacts[0].AffectedStudents != 1 {
		t.Fatalf("preview optional subject removal: impacts=%+v err=%v", impacts, err)
	}
	updatedWithoutConfirmation, err := academicRepo.SaveSectionClassCurriculum(ctx, actorPrincipalID, schoolID,
		enrollmentYearID, sourceClassID, sourceSectionID, nil,
		[]CurriculumSubjectInput{{SubjectID: subjectID}})
	if updatedWithoutConfirmation != nil || !errors.Is(err, ErrCurriculumRemovalConfirmationRequired) {
		t.Fatalf("remove selected subject without confirmation: curriculum=%+v err=%v", updatedWithoutConfirmation, err)
	}
	updatedWithStaleConfirmation, err := academicRepo.SaveSectionClassCurriculumWithConfirmations(ctx, actorPrincipalID, schoolID,
		enrollmentYearID, sourceClassID, sourceSectionID, nil,
		[]CurriculumSubjectInput{{SubjectID: subjectID}},
		[]CurriculumRemovalConfirmation{{SubjectID: subjectAltID, AffectedStudents: 0, StudentIDs: []int64{}}})
	if updatedWithStaleConfirmation != nil || !errors.Is(err, ErrCurriculumRemovalImpactChanged) {
		t.Fatalf("remove selected subject with stale count: curriculum=%+v err=%v", updatedWithStaleConfirmation, err)
	}
	updatedCurriculum, err := academicRepo.SaveSectionClassCurriculumWithConfirmations(ctx, actorPrincipalID, schoolID,
		enrollmentYearID, sourceClassID, sourceSectionID, nil,
		[]CurriculumSubjectInput{{SubjectID: subjectID}},
		[]CurriculumRemovalConfirmation{{SubjectID: subjectAltID, AffectedStudents: 1, StudentIDs: []int64{apiStudentID}}})
	if err != nil || updatedCurriculum == nil || updatedCurriculum.ID != curriculumV1.ID ||
		updatedCurriculum.VersionNumber != curriculumV1.VersionNumber || len(updatedCurriculum.Subjects) != 1 ||
		updatedCurriculum.Subjects[0].SubjectID != subjectID {
		t.Fatalf("update existing curriculum in place: curriculum=%+v err=%v", updatedCurriculum, err)
	}
	afterRemoval, err := academicRepo.GetStudentEnrollmentCurriculum(ctx, actorPrincipalID, schoolID, currentEnrollmentID)
	if err != nil || afterRemoval == nil || !afterRemoval.Assigned ||
		afterRemoval.Curriculum == nil || afterRemoval.Curriculum.ID != curriculumV1.ID ||
		len(afterRemoval.Curriculum.Subjects) != 1 || len(afterRemoval.SelectedOptionalSubjectIDs) != 0 {
		t.Fatalf("student curriculum after confirmed subject removal: item=%+v err=%v", afterRemoval, err)
	}
	var removedSubjectCount, activeRemovedSubjectCount, removedSelectionCount, activeRemovedSelectionCount int
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*)::integer, COUNT(*) FILTER (WHERE is_active)::integer
		  FROM class_curriculum_subjects WHERE id=$1 AND curriculum_id=$2
	`, optionalV1ID, curriculumV1.ID).Scan(&removedSubjectCount, &activeRemovedSubjectCount); err != nil {
		t.Fatalf("check soft-deactivated curriculum subject history: %v", err)
	}
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*)::integer, COUNT(*) FILTER (WHERE revoked_at IS NULL)::integer
		  FROM student_enrollment_subject_selections WHERE school_id=$1 AND curriculum_subject_id=$2
	`, schoolID, optionalV1ID).Scan(&removedSelectionCount, &activeRemovedSelectionCount); err != nil {
		t.Fatalf("check revoked student subject selection history: %v", err)
	}
	if removedSubjectCount != 1 || activeRemovedSubjectCount != 0 ||
		removedSelectionCount != 2 || activeRemovedSelectionCount != 0 {
		t.Fatalf("confirmed removal history subjects=%d active_subjects=%d selections=%d active_selections=%d; want 1/0 and 2/0",
			removedSubjectCount, activeRemovedSubjectCount, removedSelectionCount, activeRemovedSelectionCount)
	}
	var removalAuditCount int
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*)::integer
		  FROM audit_events
		 WHERE school_id=$1 AND actor_principal_id=$2
		   AND action='school.class_curriculum.updated'
		   AND resource_type='class_curriculum' AND resource_id=$3
		   AND metadata->>'removed_subject_count'='1'
	`, schoolID, actorPrincipalID, fmt.Sprint(curriculumV1.ID)).Scan(&removalAuditCount); err != nil {
		t.Fatalf("read confirmed curriculum-removal audit: %v", err)
	}
	if removalAuditCount != 1 {
		t.Fatalf("confirmed curriculum-removal audit count = %d, want 1", removalAuditCount)
	}

	var promotionSectionID int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO sections(school_id,academic_year_id,class_id,name)
		VALUES($1,$2,$3,$4) RETURNING id
	`, schoolID, switchYear.ID, sourceClassID, "Archive Boundary "+suffix).Scan(&promotionSectionID); err != nil {
		t.Fatalf("create destination section for inactive-promotion test: %v", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE students SET status='inactive' WHERE id=$1 AND school_id=$2`, apiStudentID, schoolID); err != nil {
		t.Fatalf("mark student inactive for promotion-boundary test: %v", err)
	}
	promotionDate := time.Date(2030, 4, 1, 0, 0, 0, 0, time.UTC)
	if _, err := academicRepo.PromoteStudentEnrollment(ctx, actorPrincipalID, schoolID, currentEnrollmentID,
		switchYear.ID, promotionSectionID, nil, "INACTIVE-PROMOTION-"+suffix, promotionDate, promotionDate); !errors.Is(err, ErrAcademicNotFound) {
		t.Fatalf("promote inactive student error = %v, want ErrAcademicNotFound", err)
	}
	var sourceEnrollmentStatus string
	if err := tx.QueryRow(ctx, `SELECT status FROM student_enrollments WHERE id=$1`, currentEnrollmentID).Scan(&sourceEnrollmentStatus); err != nil || sourceEnrollmentStatus != "active" {
		t.Fatalf("inactive promotion changed source enrollment status to %q; err=%v", sourceEnrollmentStatus, err)
	}
	if _, err := tx.Exec(ctx, `UPDATE students SET status='active' WHERE id=$1 AND school_id=$2`, apiStudentID, schoolID); err != nil {
		t.Fatalf("restore student active after promotion-boundary test: %v", err)
	}
	archivedStudent, err := academicRepo.ArchiveStudent(ctx, actorPrincipalID, schoolID, apiStudentID)
	if err != nil || archivedStudent == nil || archivedStudent.Status != "archived" {
		t.Fatalf("archive student with enrollment history: student=%+v err=%v", archivedStudent, err)
	}
	var activeEnrollmentCount, withdrawnEnrollmentCount, retainedHistoryCount int
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*) FILTER (WHERE status='active'),
		       COUNT(*) FILTER (WHERE status='withdrawn'),
		       COUNT(*)
		  FROM student_enrollments
		 WHERE school_id=$1 AND student_id=$2
	`, schoolID, apiStudentID).Scan(&activeEnrollmentCount, &withdrawnEnrollmentCount, &retainedHistoryCount); err != nil {
		t.Fatalf("inspect enrollments after archive: %v", err)
	}
	if activeEnrollmentCount != 0 || withdrawnEnrollmentCount != 1 || retainedHistoryCount != 2 {
		t.Fatalf("archive enrollment lifecycle: active=%d withdrawn=%d retained=%d; want 0,1,2",
			activeEnrollmentCount, withdrawnEnrollmentCount, retainedHistoryCount)
	}
	if _, err := attendanceRepo.MarkAttendance(ctx, actorPrincipalID, schoolID, currentEnrollmentID,
		attendanceDay, "present", nil); !errors.Is(err, ErrAttendanceNotFound) {
		t.Fatalf("mark attendance for archived student error = %v, want ErrAttendanceNotFound", err)
	}

	// Section deactivation requires an exact dependency preview. A dependency
	// added after preview invalidates the confirmation; the refreshed preview
	// then allows an atomic, audited inactivation without deleting enrollment.
	initialImpact, err := academicRepo.PreviewSectionDeactivation(ctx, actorPrincipalID, schoolID, promotionSectionID)
	if err != nil || initialImpact == nil || initialImpact.ImpactFingerprint == "" || initialImpact.ActiveEnrollmentCount != 0 {
		t.Fatalf("preview empty section deactivation: impact=%+v err=%v", initialImpact, err)
	}
	var deactivationStudentID int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO students(school_id,admission_number,full_name)
		VALUES($1,$2,$3) RETURNING id
	`, schoolID, "DEACTIVATE-"+suffix, "Section Deactivation Student").Scan(&deactivationStudentID); err != nil {
		t.Fatalf("create student after section impact preview: %v", err)
	}
	var deactivationEnrollmentID int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO student_enrollments
			(school_id,student_id,academic_year_id,class_id,section_id,admission_number,admission_date,enrolled_at)
		VALUES($1,$2,$3,$4,$5,$6,public.school_local_date($1,statement_timestamp()),public.school_local_date($1,statement_timestamp())) RETURNING id
	`, schoolID, deactivationStudentID, switchYear.ID, sourceClassID, promotionSectionID, "DEACTIVATE-ENR-"+suffix).Scan(&deactivationEnrollmentID); err != nil {
		t.Fatalf("create enrollment after section impact preview: %v", err)
	}
	staleSectionSave, err := academicRepo.SaveSectionWithDeactivationConfirmation(ctx, actorPrincipalID, schoolID,
		promotionSectionID, switchYear.ID, sourceClassID, "Archive Boundary "+suffix, nil, 0, initialImpact.ImpactFingerprint)
	if staleSectionSave != nil || !errors.Is(err, ErrAcademicImpactChanged) {
		t.Fatalf("save section with stale dependency preview: section=%+v err=%v", staleSectionSave, err)
	}
	refreshedImpact, err := academicRepo.PreviewSectionDeactivation(ctx, actorPrincipalID, schoolID, promotionSectionID)
	if err != nil || refreshedImpact == nil || refreshedImpact.ActiveEnrollmentCount != 1 ||
		len(refreshedImpact.AffectedStudents) != 1 || refreshedImpact.AffectedStudents[0].StudentID != deactivationStudentID {
		t.Fatalf("refresh section impact after new enrollment: impact=%+v err=%v", refreshedImpact, err)
	}
	deactivatedSection, err := academicRepo.SaveSectionWithDeactivationConfirmation(ctx, actorPrincipalID, schoolID,
		promotionSectionID, switchYear.ID, sourceClassID, "Archive Boundary "+suffix, nil, 0, refreshedImpact.ImpactFingerprint)
	if err != nil || deactivatedSection == nil || deactivatedSection.IsActive {
		t.Fatalf("confirm section deactivation with current impact: section=%+v err=%v", deactivatedSection, err)
	}
	var retainedEnrollmentCount, deactivationAuditCount int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*)::integer FROM student_enrollments WHERE id=$1 AND status='active'`, deactivationEnrollmentID).Scan(&retainedEnrollmentCount); err != nil {
		t.Fatalf("verify active enrollment retained after section deactivation: %v", err)
	}
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*)::integer FROM audit_events
		WHERE school_id=$1 AND actor_principal_id=$2 AND action='school.section.deactivated'
		  AND resource_type='section' AND resource_id=$3
	`, schoolID, actorPrincipalID, fmt.Sprint(promotionSectionID)).Scan(&deactivationAuditCount); err != nil {
		t.Fatalf("verify section deactivation audit event: %v", err)
	}
	if retainedEnrollmentCount != 1 || deactivationAuditCount != 1 {
		t.Fatalf("section deactivation retention/audit: active enrollments=%d audit events=%d; want 1 and 1", retainedEnrollmentCount, deactivationAuditCount)
	}

	// Class deactivation snapshots every section and dependent academic record.
	// A new section after preview makes the old fingerprint stale; refreshed
	// confirmation deactivates only the class and retains the section.
	var deactivationClassID int64
	if err := tx.QueryRow(ctx, `INSERT INTO classes(school_id,name,display_order) VALUES($1,$2,50) RETURNING id`,
		schoolID,"Class Deactivation "+suffix).Scan(&deactivationClassID); err != nil {
		t.Fatalf("create class deactivation fixture: %v",err)
	}
	classImpact,err:=academicRepo.PreviewClassDeactivation(ctx,actorPrincipalID,schoolID,deactivationClassID)
	if err!=nil||classImpact==nil||classImpact.ImpactFingerprint==""||classImpact.ActiveSectionCount!=0 {
		t.Fatalf("preview empty class deactivation: impact=%+v err=%v",classImpact,err)
	}
	var retainedSectionID int64
	if err:=tx.QueryRow(ctx,`INSERT INTO sections(school_id,academic_year_id,class_id,name)
		VALUES($1,$2,$3,'A') RETURNING id`,schoolID,switchYear.ID,deactivationClassID).Scan(&retainedSectionID);err!=nil {
		t.Fatalf("create section after class impact preview: %v",err)
	}
	staleClassSave,err:=academicRepo.SaveClassWithDeactivationConfirmation(ctx,actorPrincipalID,schoolID,
		deactivationClassID,"Class Deactivation "+suffix,50,classImpact.ImpactFingerprint)
	if staleClassSave!=nil||!errors.Is(err,ErrAcademicImpactChanged) {
		t.Fatalf("save class with stale dependency preview: class=%+v err=%v",staleClassSave,err)
	}
	refreshedClassImpact,err:=academicRepo.PreviewClassDeactivation(ctx,actorPrincipalID,schoolID,deactivationClassID)
	if err!=nil||refreshedClassImpact==nil||refreshedClassImpact.ActiveSectionCount!=1 {
		t.Fatalf("refresh class impact after new section: impact=%+v err=%v",refreshedClassImpact,err)
	}
	deactivatedClass,err:=academicRepo.SaveClassWithDeactivationConfirmation(ctx,actorPrincipalID,schoolID,
		deactivationClassID,"Class Deactivation "+suffix,50,refreshedClassImpact.ImpactFingerprint)
	if err!=nil||deactivatedClass==nil||deactivatedClass.IsActive {
		t.Fatalf("confirm class deactivation with current impact: class=%+v err=%v",deactivatedClass,err)
	}
	var retainedSectionCount,classAuditCount int
	if err:=tx.QueryRow(ctx,`SELECT COUNT(*)::integer FROM sections WHERE id=$1 AND is_active=TRUE`,retainedSectionID).Scan(&retainedSectionCount);err!=nil {
		t.Fatalf("verify section retained after class deactivation: %v",err)
	}
	if err:=tx.QueryRow(ctx,`SELECT COUNT(*)::integer FROM audit_events
		WHERE school_id=$1 AND actor_principal_id=$2 AND action='school.class.deactivated'
		AND resource_type='class' AND resource_id=$3`,schoolID,actorPrincipalID,fmt.Sprint(deactivationClassID)).Scan(&classAuditCount);err!=nil {
		t.Fatalf("verify class deactivation audit event: %v",err)
	}
	if retainedSectionCount!=1||classAuditCount!=1 {
		t.Fatalf("class deactivation retention/audit: active sections=%d audit events=%d; want 1 and 1",retainedSectionCount,classAuditCount)
	}

	// Subject deactivation must review curriculum references and active student
	// choices, reject a stale assignment snapshot, and retain curriculum rows.
	var preservedSubjectCode string
	if err:=tx.QueryRow(ctx, `SELECT subject_code FROM subjects WHERE id=$1 AND school_id=$2`,subjectID,schoolID).Scan(&preservedSubjectCode);err!=nil{t.Fatalf("load subject code before deactivation: %v",err)}
	if _,err:=academicRepo.SaveSubject(ctx,actorPrincipalID,schoolID,subjectID,"Mathematics",&preservedSubjectCode,false);!errors.Is(err,ErrSubjectDeactivationConfirmationRequired) {
		t.Fatalf("direct subject deactivation without preview returned %v, want confirmation required",err)
	}
	subjectImpact,err:=academicRepo.PreviewSubjectDeactivation(ctx,actorPrincipalID,schoolID,subjectID)
	if err!=nil||subjectImpact==nil||subjectImpact.ImpactFingerprint==""||subjectImpact.CurriculumSubjectCount==0 {
		t.Fatalf("preview subject deactivation: impact=%+v err=%v",subjectImpact,err)
	}
	if _,err:=tx.Exec(ctx,`UPDATE subjects SET name=$3 WHERE school_id=$1 AND id=$2`,schoolID,subjectID,"Mathematics Changed "+suffix);err!=nil {
		t.Fatalf("change subject identity after dependency preview: %v",err)
	}
	staleSubjectSave,err:=academicRepo.SaveSubjectWithDeactivationConfirmation(ctx,actorPrincipalID,schoolID,
		subjectID,"Mathematics",&preservedSubjectCode,subjectImpact.ImpactFingerprint)
	if staleSubjectSave!=nil||!errors.Is(err,ErrAcademicImpactChanged) {
		t.Fatalf("save subject with stale dependency preview: subject=%+v err=%v",staleSubjectSave,err)
	}
	refreshedSubjectImpact,err:=academicRepo.PreviewSubjectDeactivation(ctx,actorPrincipalID,schoolID,subjectID)
	if err!=nil||refreshedSubjectImpact==nil||refreshedSubjectImpact.CurriculumSubjectCount==0 {
		t.Fatalf("refresh subject dependency preview: impact=%+v err=%v",refreshedSubjectImpact,err)
	}
	deactivatedSubject,err:=academicRepo.SaveSubjectWithDeactivationConfirmation(ctx,actorPrincipalID,schoolID,
		subjectID,"Mathematics",&preservedSubjectCode,refreshedSubjectImpact.ImpactFingerprint)
	if err!=nil||deactivatedSubject==nil||deactivatedSubject.IsActive {
		t.Fatalf("confirm subject deactivation with current impact: subject=%+v err=%v",deactivatedSubject,err)
	}
	var retainedCurriculumSubjectCount,subjectAuditCount int
	if err:=tx.QueryRow(ctx,`SELECT COUNT(*)::integer FROM class_curriculum_subjects WHERE school_id=$1 AND subject_id=$2`,schoolID,subjectID).Scan(&retainedCurriculumSubjectCount);err!=nil {
		t.Fatalf("verify curriculum subject retained after deactivation: %v",err)
	}
	if err:=tx.QueryRow(ctx,`SELECT COUNT(*)::integer FROM audit_events
		WHERE school_id=$1 AND actor_principal_id=$2 AND action='school.subject.deactivated'
		AND resource_type='subject' AND resource_id=$3`,schoolID,actorPrincipalID,fmt.Sprint(subjectID)).Scan(&subjectAuditCount);err!=nil {
		t.Fatalf("verify subject deactivation audit event: %v",err)
	}
	if retainedCurriculumSubjectCount==0||subjectAuditCount!=1 {
		t.Fatalf("subject deactivation retention/audit: curriculum references=%d audit events=%d; want retained references and one audit",retainedCurriculumSubjectCount,subjectAuditCount)
	}
	// Existing students keep their current curriculum snapshot, but a new
	// enrollment cannot be assigned a curriculum that still references the
	// now-inactive master subject.
	var futureStudentID,futureEnrollmentID int64
	if err:=tx.QueryRow(ctx, `INSERT INTO students(school_id,admission_number,full_name)
		VALUES($1,$2,'Future Subject Assignment Student') RETURNING id`,schoolID,"FUTURE-SUBJECT-"+suffix).Scan(&futureStudentID);err!=nil {
		t.Fatalf("create future subject assignment student: %v",err)
	}
	if err:=tx.QueryRow(ctx, `INSERT INTO student_enrollments
		(school_id,student_id,academic_year_id,class_id,section_id,roll_number,admission_number,admission_date,enrolled_at)
		VALUES($1,$2,$3,$4,$5,'98',$6,DATE '2026-04-01',public.school_local_date($1,statement_timestamp())) RETURNING id`,
		schoolID,futureStudentID,enrollmentYearID,sourceClassID,sourceSectionID,"FUTURE-ENR-"+suffix).Scan(&futureEnrollmentID);err!=nil {
		t.Fatalf("create future subject assignment enrollment: %v",err)
	}
	if _,err:=academicRepo.SaveStudentEnrollmentSubjects(ctx,actorPrincipalID,schoolID,futureEnrollmentID,curriculumV1.ID,nil);!errors.Is(err,ErrInactiveSubjectInCurriculum) {
		t.Fatalf("assign curriculum containing inactive master subject returned %v, want inactive subject conflict",err)
	}
	if _,err:=academicRepo.CreateTeacherSubjectAssignment(ctx,actorPrincipalID,schoolID,year2,section2,subjectID,teacherPrincipalID);!errors.Is(err,ErrInactiveSubjectAssignment) {
		t.Fatalf("create teacher assignment for inactive subject returned %v, want inactive subject conflict",err)
	}

}
