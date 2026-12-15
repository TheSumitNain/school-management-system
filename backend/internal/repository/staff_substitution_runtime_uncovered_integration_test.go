package repository

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

// TestStaffSubstitutionRuntimeRoleCanMarkAndListUncoveredPostgresIntegration
// proves the explicit uncovered-decision workflow through the restricted API
// login. Fixture writes and assertions use the privileged setup connection;
// only MarkStaffSubstitutionUncovered and ListStaffSubstitutionUncoveredPage
// execute as school_runtime.
func TestStaffSubstitutionRuntimeRoleCanMarkAndListUncoveredPostgresIntegration(t *testing.T) {
	if testing.Short() || envOrDefault("RUN_POSTGRES_INTEGRATION_TESTS", "") != "1" {
		t.Skip("set RUN_POSTGRES_INTEGRATION_TESTS=1 to run PostgreSQL integration tests")
	}
	runtimeUser := envOrDefault("STAFF_SUBSTITUTION_RUNTIME_DB_USER", "")
	runtimePassword := envOrDefault("STAFF_SUBSTITUTION_RUNTIME_DB_PASSWORD", "")
	if runtimeUser != "school_runtime" || runtimePassword == "" {
		t.Skip("uncovered runtime proof requires the disposable school_runtime credentials")
	}

	_, setupPool, actorUserID := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var actorID, schoolID, adminRoleID, teacherRoleID int64
	if err := setupPool.QueryRow(ctx, `SELECT principal_id,school_id FROM users WHERE id=$1`, actorUserID).Scan(&actorID, &schoolID); err != nil {
		t.Fatalf("load privileged actor fixture: %v", err)
	}
	if err := setupPool.QueryRow(ctx, `SELECT id FROM roles WHERE school_id=$1 AND role_key='school_admin' AND is_system AND scope_type='school' AND principal_type='staff'`, schoolID).Scan(&adminRoleID); err != nil {
		t.Fatalf("load School Admin role: %v", err)
	}
	if err := setupPool.QueryRow(ctx, `SELECT id FROM roles WHERE school_id=$1 AND role_key='teacher' AND is_system AND scope_type='school' AND principal_type='staff'`, schoolID).Scan(&teacherRoleID); err != nil {
		t.Fatalf("load Teacher role: %v", err)
	}

	// These grants are deliberately confined to the disposable integration DB.
	// They express the candidate minimum for this read/insert workflow; this
	// test does not change deployment grants or any persistent database.
	if _, err := setupPool.Exec(ctx, `GRANT SELECT ON TABLE
		auth_principals,users,schools,principal_roles,roles,role_permissions,
		permissions,role_permission_delegations,user_permission_overrides,
		staff_profiles,staff_substitution_uncovered_periods
		TO school_runtime`); err != nil {
		t.Fatalf("grant disposable runtime authorization/history read surface: %v", err)
	}
	if _, err := setupPool.Exec(ctx, `GRANT INSERT ON TABLE staff_substitution_uncovered_periods TO school_runtime`); err != nil {
		t.Fatalf("grant disposable runtime uncovered-decision insert: %v", err)
	}

	// The School Admin assignment is a privileged fixture seed. Disable triggers
	// only for this single insert, then restore normal trigger execution before
	// creating users, auth principals, staff profiles, or timetable fixtures.
	roleTx, err := setupPool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin privileged School Admin fixture: %v", err)
	}
	if _, err := roleTx.Exec(ctx, `SET LOCAL session_replication_role=replica`); err != nil {
		_ = roleTx.Rollback(ctx)
		t.Fatalf("enable fixture-only role assignment bypass: %v", err)
	}
	if _, err := roleTx.Exec(ctx, `INSERT INTO principal_roles(principal_id,role_id,assigned_by) VALUES($1,$2,$1)`, actorID, adminRoleID); err != nil {
		_ = roleTx.Rollback(ctx)
		t.Fatalf("assign fixture School Admin role: %v", err)
	}
	if err := roleTx.Commit(ctx); err != nil {
		t.Fatalf("commit privileged School Admin fixture: %v", err)
	}

	tx, err := setupPool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin uncovered timetable fixture: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Keep the generated username within the database 3–32 character guard.
	suffix := time.Now().UnixNano()
	var teacherID int64
	if err := tx.QueryRow(ctx, `INSERT INTO users(school_id,username,password_hash,status)
		VALUES($1,$2,'integration-test-password-hash','active') RETURNING principal_id`,
		schoolID, fmt.Sprintf("ru-%x", suffix)).Scan(&teacherID); err != nil {
		t.Fatalf("create fixture teacher principal: %v", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO staff_profiles
		(principal_id,school_id,employee_code,full_name,designation,mobile_number,staff_type)
		VALUES($1,$2,$3,'Runtime Uncovered Teacher','Teacher','9876543210','teaching')`,
		teacherID, schoolID, fmt.Sprintf("RUT-%d", suffix)); err != nil {
		t.Fatalf("create fixture teacher profile: %v", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO principal_roles(principal_id,role_id,assigned_by)
		VALUES($1,$2,$3)`, teacherID, teacherRoleID, actorID); err != nil {
		t.Fatalf("assign fixture Teacher role: %v", err)
	}

	var yearID, classID, sectionID, subjectID, periodID, assignmentID, entryID int64
	if err := tx.QueryRow(ctx, `INSERT INTO academic_years(school_id,name,starts_on,ends_on,status)
		VALUES($1,$2,DATE '2026-04-01',DATE '2027-03-31','active') RETURNING id`,
		schoolID, fmt.Sprintf("Runtime Uncovered AY %d", suffix)).Scan(&yearID); err != nil {
		t.Fatalf("create fixture Academic Year: %v", err)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO classes(school_id,name) VALUES($1,$2) RETURNING id`,
		schoolID, fmt.Sprintf("Runtime Uncovered Class %d", suffix)).Scan(&classID); err != nil {
		t.Fatalf("create fixture class: %v", err)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO sections(school_id,academic_year_id,class_id,name)
		VALUES($1,$2,$3,'A') RETURNING id`, schoolID, yearID, classID).Scan(&sectionID); err != nil {
		t.Fatalf("create fixture section: %v", err)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO subjects(school_id,name) VALUES($1,$2) RETURNING id`,
		schoolID, fmt.Sprintf("Runtime Uncovered Subject %d", suffix)).Scan(&subjectID); err != nil {
		t.Fatalf("create fixture subject: %v", err)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO timetable_periods
		(school_id,academic_year_id,period_number,name,starts_at,ends_at)
		VALUES($1,$2,1,'Runtime Period 1',TIME '09:00',TIME '09:40') RETURNING id`,
		schoolID, yearID).Scan(&periodID); err != nil {
		t.Fatalf("create fixture period: %v", err)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO teacher_subject_assignments
		(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id,effective_from)
		VALUES($1,$2,$3,$4,$5,$6,DATE '2026-04-01') RETURNING id`,
		schoolID, yearID, sectionID, subjectID, teacherID, actorID).Scan(&assignmentID); err != nil {
		t.Fatalf("create fixture teacher-subject assignment: %v", err)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO timetable_entries
		(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,
		 teacher_subject_assignment_id,period_id,day_of_week,room,created_by_principal_id,updated_by_principal_id)
		VALUES($1,$2,$3,$4,$5,$6,$7,1,'Runtime Room',$8,$8) RETURNING id`,
		schoolID, yearID, sectionID, subjectID, teacherID, assignmentID, periodID, actorID).Scan(&entryID); err != nil {
		t.Fatalf("create fixture recurring timetable entry: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit privileged uncovered fixture: %v", err)
	}
	ctx = integrationSchoolCalendarContextForSchool(t, ctx, setupPool, schoolID)

	runtimePool := newStaffSubstitutionRuntimePool(t, runtimeUser, runtimePassword)
	defer runtimePool.Close()
	var sessionUser, currentUser string
	if err := runtimePool.QueryRow(ctx, `SELECT session_user,current_user`).Scan(&sessionUser, &currentUser); err != nil {
		t.Fatalf("inspect restricted runtime identity: %v", err)
	}
	if sessionUser != "school_runtime" || currentUser != "school_runtime" {
		t.Fatalf("uncovered workflow is not using school_runtime: session_user=%q current_user=%q", sessionUser, currentUser)
	}

	repo := NewAcademicRepository(runtimePool)
	const coverDate = "2027-01-04" // Monday, inside the fixture Academic Year.
	assertRuntimeTriggerRejected(t,ctx,runtimePool,fmt.Sprintf(
		`INSERT INTO public.staff_substitution_uncovered_periods
			(school_id,timetable_entry_id,cover_date,reason,recorded_by_principal_id)
			VALUES(%d,%d,DATE '%s','Direct mutex bypass probe',%d)`,
			schoolID,entryID,coverDate,actorID),
		"direct runtime uncovered INSERT without school mutex","55000")
	created, err := repo.MarkStaffSubstitutionUncovered(ctx, actorID, schoolID, entryID, coverDate, "No eligible substitute available")
	if err != nil {
		t.Fatalf("mark lesson uncovered as restricted runtime: %v", err)
	}
	if created == nil || created.ID <= 0 || created.Status != "open" ||
		created.TimetableEntryID != entryID || created.CoverDate != coverDate ||
		created.OriginalTeacherPrincipalID != teacherID || created.OriginalTeacherName != "Runtime Uncovered Teacher" {
		t.Fatalf("restricted runtime returned unexpected uncovered decision: %+v", created)
	}

	page, err := repo.ListStaffSubstitutionUncoveredPage(ctx, actorID, schoolID, coverDate, coverDate, 1, 50)
	if err != nil {
		t.Fatalf("list uncovered history as restricted runtime: %v", err)
	}
	if page.Total != 1 || len(page.Items) != 1 || page.Items[0].ID != created.ID || page.Items[0].Status != "open" {
		t.Fatalf("restricted runtime should read exactly its tenant's uncovered decision: %+v", page)
	}

	if _, err := repo.MarkStaffSubstitutionUncovered(ctx, actorID, schoolID, entryID, coverDate, "Duplicate open declaration"); !errors.Is(err, ErrStaffSubstitutionUncoveredConflict) {
		t.Fatalf("duplicate open declaration error=%v; want ErrStaffSubstitutionUncoveredConflict", err)
	}
	var markedAuditCount int
	if err := setupPool.QueryRow(ctx, `SELECT count(*) FROM audit_events
		WHERE school_id=$1 AND resource_type='staff_substitution_uncovered_period'
		  AND resource_id=$2 AND action='staff.substitution.uncovered.marked'`,
		schoolID, fmt.Sprint(created.ID)).Scan(&markedAuditCount); err != nil {
		t.Fatalf("verify uncovered audit event: %v", err)
	}
	if markedAuditCount != 1 {
		t.Fatalf("successful restricted-runtime uncovered decision must write exactly one audit event, got %d", markedAuditCount)
	}

	// The application role may insert a new decision, but must not rewrite or
	// delete an existing decision or its append-only audit record.
	assertRuntimeStatementDenied(t, ctx, runtimePool, `UPDATE public.staff_substitution_uncovered_periods SET reason=reason WHERE false`, "UPDATE uncovered history")
	assertRuntimeStatementDenied(t, ctx, runtimePool, `DELETE FROM public.staff_substitution_uncovered_periods WHERE false`, "DELETE uncovered history")
	assertRuntimeStatementDenied(t, ctx, runtimePool, `UPDATE public.audit_events SET outcome=outcome WHERE false`, "UPDATE audit history")
	assertRuntimeStatementDenied(t, ctx, runtimePool, `DELETE FROM public.audit_events WHERE false`, "DELETE audit history")
	assertRuntimeStatementDenied(t, ctx, runtimePool, `TRUNCATE TABLE public.audit_events`, "TRUNCATE audit history")
}
