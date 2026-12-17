package repository

import (
	"context"
	"strings"
	"testing"
)

func TestTimezoneGuardsUseSecuredSchoolRowLockV103PostgresIntegration(t *testing.T) {
	_, pool, _ := newPostgresIntegrationRepository(t)
	ctx := context.Background()

	checks := []struct {
		name, signature string
	}{
		{"staff attendance date guard", "public.validate_staff_attendance_date()"},
		{"student attendance date guard", "public.validate_v20_attendance_record()"},
		{"student birth date guard", "public.validate_student_birth_date_school_timezone()"},
		{"student physical date guard", "public.validate_student_physical_date_school_timezone()"},
		{"weekly timetable assignment guard", "public.guard_v88_timetable_assignment_effective_range()"},
		{"future substitution dependency guard", "public.guard_v93_teacher_assignment_future_substitutions()"},
		{"teacher-subject assignment date default", "public.validate_v87_teacher_subject_assignment_dates()"},
		{"class in-charge assignment date default", "public.validate_v89_class_incharge_effective_dates()"},
	}
	for _, check := range checks {
		t.Run(check.name, func(t *testing.T) {
			var definition string
			if err := pool.QueryRow(ctx, `SELECT pg_get_functiondef($1::regprocedure)`, check.signature).Scan(&definition); err != nil {
				t.Fatalf("read %s: %v", check.name, err)
			}
			if !strings.Contains(definition, "school_local_date") || !strings.Contains(definition, "lock_school_timezone_row") || strings.Contains(definition, "FOR SHARE") || strings.Contains(definition, "Asia/Kolkata") {
				t.Fatalf("%s must use the secured school-row lock helper and resolve the affected school's configured timezone, got %q", check.name, definition)
			}
		})
	}

	var lockDefinition, lockConfig, ownerRole string
	var securityDefiner, publicExecute, runtimeExecute, runtimeUpdate, ownerIsSchoolOwner bool
	if err := pool.QueryRow(ctx, `
		SELECT pg_get_functiondef(p.oid), p.proconfig::text, p.prosecdef, pg_get_userbyid(p.proowner),
		       COALESCE((
		           SELECT bool_or(a.grantee = 0 AND a.privilege_type = 'EXECUTE')
		             FROM aclexplode(p.proacl) a
		       ), FALSE),
		       CASE WHEN EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'school_runtime')
		            THEN has_function_privilege('school_runtime', p.oid, 'EXECUTE')
		            ELSE TRUE
		       END,
		       CASE WHEN EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'school_runtime')
		            THEN has_table_privilege('school_runtime', 'public.schools', 'UPDATE')
		            ELSE FALSE
		       END,
		       CASE WHEN EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'school_runtime')
		            THEN pg_get_userbyid(p.proowner) = 'school_owner'
		            ELSE TRUE
		       END
		FROM pg_proc p
		WHERE p.oid = 'public.lock_school_timezone_row(bigint)'::regprocedure
	`).Scan(&lockDefinition, &lockConfig, &securityDefiner, &ownerRole, &publicExecute, &runtimeExecute, &runtimeUpdate, &ownerIsSchoolOwner); err != nil {
		t.Fatalf("read secured school timezone lock helper: %v", err)
	}
	if !securityDefiner || !strings.Contains(lockDefinition, "FOR SHARE") || !strings.Contains(lockConfig, "search_path=pg_catalog, public") || publicExecute || !runtimeExecute || runtimeUpdate || !ownerIsSchoolOwner {
		t.Fatalf("school timezone lock helper must be SECURITY DEFINER with a fixed search_path and FOR SHARE lock, definition=%q config=%q security_definer=%v public_execute=%v runtime_execute=%v runtime_update=%v owner=%q owner_is_school_owner=%v", lockDefinition, lockConfig, securityDefiner, publicExecute, runtimeExecute, runtimeUpdate, ownerRole, ownerIsSchoolOwner)
	}
}
