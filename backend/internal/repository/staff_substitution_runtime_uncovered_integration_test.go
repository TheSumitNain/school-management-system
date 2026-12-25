package repository

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// TestStaffSubstitutionRuntimeRoleCanMarkAndListUncoveredPostgresIntegration
// proves the date-effective substitution and uncovered workflow through the
// restricted API login. It covers legacy fallback, active published entries,
// superseded and draft entries, candidate selection, cover history and the
// V135 database trigger. Fixture writes use the privileged disposable setup
// connection; operational reads/writes execute as school_runtime.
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

	// Record the pre-test runtime grants so cleanup removes only privileges
	// introduced by this fixture and preserves the migration's baseline ACL.
	selectTables := []string{
		"auth_principals", "users", "schools", "principal_roles", "roles",
		"role_permissions", "permissions", "role_permission_delegations",
		"user_permission_overrides", "staff_profiles", "staff_substitution_uncovered_periods",
		"timetable_entries", "academic_years", "teacher_subject_assignments",
		"staff_leave_requests", "staff_substitutions",
	}
	insertTables := []string{"staff_substitution_uncovered_periods", "staff_substitutions", "audit_events"}
	baselineSelect := make(map[string]bool, len(selectTables))
	baselineInsert := make(map[string]bool, len(insertTables))
	for _, table := range selectTables {
		var granted bool
		if err := setupPool.QueryRow(ctx, `SELECT has_table_privilege('school_runtime', 'public.' || $1, 'SELECT')`, table).Scan(&granted); err != nil {
			t.Fatalf("inspect baseline runtime SELECT on %s: %v", table, err)
		}
		baselineSelect[table] = granted
	}
	for _, table := range insertTables {
		var granted bool
		if err := setupPool.QueryRow(ctx, `SELECT has_table_privilege('school_runtime', 'public.' || $1, 'INSERT')`, table).Scan(&granted); err != nil {
			t.Fatalf("inspect baseline runtime INSERT on %s: %v", table, err)
		}
		baselineInsert[table] = granted
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanupCancel()
		cleanupTx, beginErr := setupPool.Begin(cleanupCtx)
		if beginErr != nil {
			t.Errorf("begin uncovered runtime grant cleanup: %v", beginErr)
			return
		}
		if _, roleErr := cleanupTx.Exec(cleanupCtx, `SET LOCAL ROLE school_owner`); roleErr != nil {
			t.Errorf("assume school_owner for uncovered runtime grant cleanup: %v", roleErr)
			_ = cleanupTx.Rollback(cleanupCtx)
			return
		}
		for _, table := range selectTables {
			if baselineSelect[table] {
				continue
			}
			if _, revokeErr := cleanupTx.Exec(cleanupCtx, fmt.Sprintf("REVOKE SELECT ON TABLE public.%s FROM school_runtime", table)); revokeErr != nil {
				t.Errorf("revoke uncovered runtime SELECT on %s: %v", table, revokeErr)
			}
		}
		for _, table := range insertTables {
			if baselineInsert[table] {
				continue
			}
			if _, revokeErr := cleanupTx.Exec(cleanupCtx, fmt.Sprintf("REVOKE INSERT ON TABLE public.%s FROM school_runtime", table)); revokeErr != nil {
				t.Errorf("revoke uncovered runtime INSERT on %s: %v", table, revokeErr)
			}
		}
		if err := cleanupTx.Commit(cleanupCtx); err != nil {
			t.Errorf("commit uncovered runtime grant cleanup: %v", err)
		}
	})
	// These grants are deliberately confined to the disposable integration DB.
	// The setup and cleanup use the same owner role so later privilege audits
	// observe the original runtime boundary.
	grantTx, err := setupPool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin uncovered runtime privilege fixture: %v", err)
	}
	defer func() { _ = grantTx.Rollback(context.Background()) }()
	if _, err := grantTx.Exec(ctx, `SET LOCAL ROLE school_owner`); err != nil {
		t.Fatalf("assume school_owner for uncovered runtime privilege fixture: %v", err)
	}
	if _, err := grantTx.Exec(ctx, `GRANT SELECT ON TABLE
		auth_principals,users,schools,principal_roles,roles,role_permissions,
		permissions,role_permission_delegations,user_permission_overrides,
		staff_profiles,staff_substitution_uncovered_periods
		TO school_runtime`); err != nil {
		t.Fatalf("grant disposable runtime authorization/history read surface: %v", err)
	}
	if _, err := grantTx.Exec(ctx, `GRANT INSERT ON TABLE staff_substitution_uncovered_periods TO school_runtime`); err != nil {
		t.Fatalf("grant disposable runtime uncovered-decision insert: %v", err)
	}
	if _, err := grantTx.Exec(ctx, `GRANT SELECT ON TABLE
		timetable_entries,academic_years,teacher_subject_assignments,
		staff_leave_requests,staff_substitutions TO school_runtime`); err != nil {
		t.Fatalf("grant disposable runtime substitution resolver read surface: %v", err)
	}
	if _, err := grantTx.Exec(ctx, `GRANT INSERT ON TABLE staff_substitutions,audit_events TO school_runtime`); err != nil {
		t.Fatalf("grant disposable runtime substitution create surface: %v", err)
	}
	if err := grantTx.Commit(ctx); err != nil {
		t.Fatalf("commit uncovered runtime privilege fixture: %v", err)
	}

	var canInsert, canUpdate, canDelete, canTruncate bool
	if err := setupPool.QueryRow(ctx, `SELECT
		has_table_privilege('school_runtime','public.staff_substitutions','INSERT'),
		has_table_privilege('school_runtime','public.staff_substitutions','UPDATE'),
		has_table_privilege('school_runtime','public.staff_substitutions','DELETE'),
		has_table_privilege('school_runtime','public.staff_substitutions','TRUNCATE')`).Scan(
		&canInsert,&canUpdate,&canDelete,&canTruncate); err != nil {
		t.Fatalf("inspect disposable runtime substitution create grants: %v", err)
	}
	if !canInsert || canUpdate || canDelete || canTruncate {
		t.Fatalf("runtime substitution create grants must be INSERT-only: insert=%v update=%v delete=%v truncate=%v",
			canInsert,canUpdate,canDelete,canTruncate)
	}
	var periodTableSelect bool
	var periodColumnGrants [5]bool
	if err := setupPool.QueryRow(ctx, `SELECT
		has_table_privilege('school_runtime','public.timetable_periods','SELECT'),
		has_column_privilege('school_runtime','public.timetable_periods','id','SELECT'),
		has_column_privilege('school_runtime','public.timetable_periods','school_id','SELECT'),
		has_column_privilege('school_runtime','public.timetable_periods','academic_year_id','SELECT'),
		has_column_privilege('school_runtime','public.timetable_periods','starts_at','SELECT'),
		has_column_privilege('school_runtime','public.timetable_periods','ends_at','SELECT')`).Scan(
		&periodTableSelect,&periodColumnGrants[0],&periodColumnGrants[1],&periodColumnGrants[2],&periodColumnGrants[3],&periodColumnGrants[4]); err != nil {
		t.Fatalf("inspect V135 period-column privileges: %v", err)
	}
	if periodTableSelect || !periodColumnGrants[0] || !periodColumnGrants[1] ||
		!periodColumnGrants[2] || !periodColumnGrants[3] || !periodColumnGrants[4] {
		t.Fatalf("V135 runtime period access must be limited to five required columns: table_select=%v columns=%v",
			periodTableSelect,periodColumnGrants)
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
	var teacherID, substituteID int64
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

	if err := tx.QueryRow(ctx, `INSERT INTO users(school_id,username,password_hash,status)
		VALUES($1,$2,'integration-test-password-hash','active') RETURNING principal_id`,
		schoolID, fmt.Sprintf("rs-%x", suffix)).Scan(&substituteID); err != nil {
		t.Fatalf("create fixture substitute principal: %v", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO staff_profiles
		(principal_id,school_id,employee_code,full_name,designation,mobile_number,staff_type)
		VALUES($1,$2,$3,'Runtime Uncovered Substitute','Teacher','9876543211','teaching')`,
		substituteID, schoolID, fmt.Sprintf("RUS-%d", suffix)); err != nil {
		t.Fatalf("create fixture substitute profile: %v", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO principal_roles(principal_id,role_id,assigned_by)
		VALUES($1,$2,$3)`, substituteID, teacherRoleID, actorID); err != nil {
		t.Fatalf("assign fixture substitute Teacher role: %v", err)
	}

	var yearID, classID, sectionID, subjectID, periodID, assignmentID, substituteAssignmentID, entryID int64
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

	if err := tx.QueryRow(ctx, `INSERT INTO teacher_subject_assignments
		(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id,effective_from)
		VALUES($1,$2,$3,$4,$5,$6,DATE '2026-04-01') RETURNING id`,
		schoolID, yearID, sectionID, subjectID, substituteID, actorID).Scan(&substituteAssignmentID); err != nil {
		t.Fatalf("create fixture substitute teacher-subject assignment: %v", err)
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

	publicationRepo := newTimetablePublicationIntegrationRepository(t, ctx, setupPool)
	publishedEntryID, _ := createRuntimeSubstitutionVersionedEntry(t, ctx, publicationRepo, setupPool,
		actorID, schoolID, yearID, sectionID, subjectID, teacherID, assignmentID,
		"Runtime Published Cover Entry", "10:00", coverDate, "2027-01-10", true)
	draftEntryID, _ := createRuntimeSubstitutionVersionedEntry(t, ctx, publicationRepo, setupPool,
		actorID, schoolID, yearID, sectionID, subjectID, teacherID, assignmentID,
		"Runtime Draft Cover Entry", "12:00", coverDate, "2027-03-31", false)
	successorDate := "2027-01-11"
	successorEntryID, _ := createRuntimeSubstitutionVersionedEntry(t, ctx, publicationRepo, setupPool,
		actorID, schoolID, yearID, sectionID, subjectID, teacherID, assignmentID,
		"Runtime Successor Cover Entry", "11:00", successorDate, "2027-03-31", true)
	assertRuntimeTriggerRejected(t,ctx,runtimePool,fmt.Sprintf(
		`INSERT INTO public.staff_substitution_uncovered_periods
			(school_id,timetable_entry_id,cover_date,reason,recorded_by_principal_id)
			VALUES(%d,%d,DATE '%s','Direct mutex bypass probe',%d)`,
			schoolID,entryID,coverDate,actorID),
		"direct runtime uncovered INSERT without school mutex","55000")
	if _, err := repo.ListStaffSubstitutionCandidates(ctx, actorID, schoolID, entryID, 0, coverDate); !errors.Is(err, ErrStaffSubstitutionNotFound) {
		t.Fatalf("legacy entry superseded by a selected publication should not be a candidate target: %v", err)
	}
	if _, err := repo.ListStaffSubstitutionCandidates(ctx, actorID, schoolID, draftEntryID, 0, coverDate); !errors.Is(err, ErrStaffSubstitutionNotFound) {
		t.Fatalf("draft version entry should not be a candidate target: %v", err)
	}
	candidates, err := repo.ListStaffSubstitutionCandidates(ctx, actorID, schoolID, publishedEntryID, 0, coverDate)
	if err != nil { t.Fatalf("list candidates for active published lesson: %v", err) }
	if len(candidates) != 1 || candidates[0].PrincipalID != substituteID {
		t.Fatalf("active published lesson should expose only the eligible substitute: %+v", candidates)
	}
	if _, err := repo.MarkStaffSubstitutionUncovered(ctx, actorID, schoolID, entryID, coverDate, "Superseded legacy lesson"); !errors.Is(err, ErrInvalidStaffSubstitution) {
		t.Fatalf("superseded legacy entry should not be marked uncovered: %v", err)
	}
	if _, err := repo.MarkStaffSubstitutionUncovered(ctx, actorID, schoolID, draftEntryID, coverDate, "Draft lesson"); !errors.Is(err, ErrInvalidStaffSubstitution) {
		t.Fatalf("draft version entry should not be marked uncovered: %v", err)
	}

	// A runtime session holding the established schedule mutex must still be
	// rejected by V135 when it attempts to write an uncovered decision for a
	// draft version row. This exercises the database trigger, not just Go checks.
	draftTx, err := runtimePool.Begin(ctx)
	if err != nil { t.Fatalf("begin direct draft uncovered probe: %v", err) }
	if err := lockSchoolScheduleWrite(ctx, draftTx, schoolID); err != nil {
		_ = draftTx.Rollback(ctx)
		t.Fatalf("lock schedule for direct draft uncovered probe: %v", err)
	}
	_, directDraftErr := draftTx.Exec(ctx, `INSERT INTO public.staff_substitution_uncovered_periods
		(school_id,timetable_entry_id,cover_date,reason,recorded_by_principal_id)
		VALUES($1,$2,$3::date,'Direct draft version probe',$4)`,
		schoolID, draftEntryID, coverDate, actorID)
	_ = draftTx.Rollback(ctx)
	requirePostgresSQLState(t, directDraftErr, "23514")

	created, err := repo.MarkStaffSubstitutionUncovered(ctx, actorID, schoolID, publishedEntryID, coverDate, "No eligible substitute available")
	if err != nil {
		t.Fatalf("mark active published lesson uncovered as restricted runtime: %v", err)
	}
	if created == nil || created.ID <= 0 || created.Status != "open" ||
		created.TimetableEntryID != publishedEntryID || created.CoverDate != coverDate ||
		created.OriginalTeacherPrincipalID != teacherID || created.OriginalTeacherName != "Runtime Uncovered Teacher" {
		t.Fatalf("restricted runtime returned unexpected uncovered decision: %+v", created)
	}
	if _, err := repo.CreateStaffSubstitution(ctx, actorID, schoolID, publishedEntryID, teacherID, substituteID,
		coverDate, nil, "Cover active published timetable lesson"); err != nil {
		t.Fatalf("create substitution for active published lesson: %v", err)
	}
	remainingCandidates, err := repo.ListStaffSubstitutionCandidates(ctx, actorID, schoolID, publishedEntryID, 0, coverDate)
	if err != nil {
		t.Fatalf("list candidates after assigning the active cover: %v", err)
	}
	if len(remainingCandidates) != 0 {
		t.Fatalf("candidate list should be empty after the only eligible teacher receives the active cover: %+v", remainingCandidates)
	}
	if _, err := repo.CreateStaffSubstitution(ctx, actorID, schoolID, publishedEntryID, teacherID, substituteID,
		successorDate, nil, "Stale published lesson"); !errors.Is(err, ErrStaffSubstitutionNotFound) {
		t.Fatalf("superseded published entry should not accept a future cover: %v", err)
	}
	if _, err := repo.ListStaffSubstitutionCandidates(ctx, actorID, schoolID, publishedEntryID, 0, successorDate); !errors.Is(err, ErrStaffSubstitutionNotFound) {
		t.Fatalf("superseded published entry should not be a future candidate target: %v", err)
	}
	if _, err := repo.ListStaffSubstitutionCandidates(ctx, actorID, schoolID, successorEntryID, 0, successorDate); err != nil {
		t.Fatalf("successor publication should be the candidate target on its effective date: %v", err)
	}
	covers, err := repo.ListMyTimetableSubstitutionCovers(ctx, substituteID, schoolID, yearID, 1, 50)
	if err != nil { t.Fatalf("list published-entry cover for substitute: %v", err) }
	if covers.Total != 1 || len(covers.Items) != 1 || covers.Items[0].TimetableEntryID != publishedEntryID {
		t.Fatalf("cover history must resolve against the cover's own date after successor publication: %+v", covers)
	}

	page, err := repo.ListStaffSubstitutionUncoveredPage(ctx, actorID, schoolID, coverDate, coverDate, 1, 50)
	if err != nil {
		t.Fatalf("list uncovered history as restricted runtime: %v", err)
	}
	if page.Total != 1 || len(page.Items) != 1 || page.Items[0].ID != created.ID || page.Items[0].Status != "resolved" {
		t.Fatalf("restricted runtime should read its resolved uncovered history: %+v", page)
	}

	if _, err := repo.MarkStaffSubstitutionUncovered(ctx, actorID, schoolID, publishedEntryID, coverDate, "Duplicate resolved declaration"); !errors.Is(err, ErrStaffSubstitutionUncoveredConflict) {
		t.Fatalf("duplicate uncovered declaration error=%v; want ErrStaffSubstitutionUncoveredConflict", err)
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

func createRuntimeSubstitutionVersionedEntry(
	t *testing.T,
	ctx context.Context,
	repo *AcademicRepository,
	pool *pgxpool.Pool,
	actorID, schoolID, yearID, sectionID, subjectID, teacherID, assignmentID int64,
	name, periodStart, effectiveFrom, endDate string,
	publish bool,
) (int64, int64) {
	t.Helper()
	version, err := repo.CreateTimetableVersion(ctx, actorID, schoolID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID: yearID, ScopeType: "school_default", DayScopeType: "all_week",
		WeekdayMask: 127, Priority: 0, Name: name,
		StartDate: &effectiveFrom, EndDate: &endDate,
	})
	if err != nil { t.Fatalf("create %s version: %v", name, err) }
	timingSet, err := repo.CreateTimetableTimingSet(ctx, actorID, schoolID, yearID, version.ID, name+" timings", 1)
	if err != nil { t.Fatalf("create %s timing set: %v", name, err) }
	for weekday := 1; weekday <= 7; weekday++ {
		state := "non_working"
		var timingSetID *int64
		if weekday == 1 {
			state = "working"
			id := timingSet.ID
			timingSetID = &id
		}
		if _, err := repo.SetTimetableVersionWeekday(ctx, actorID, schoolID, yearID, version.ID, weekday, state, timingSetID); err != nil {
			t.Fatalf("configure %s weekday %d: %v", name, weekday, err)
		}
	}
	var periodID int64
	if err := pool.QueryRow(ctx, `INSERT INTO public.timetable_periods
		(school_id,academic_year_id,timing_set_id,period_number,name,starts_at,ends_at)
		VALUES($1,$2,$3,1,$4,$5::time,($5::time + INTERVAL '40 minutes')) RETURNING id`,
		schoolID, yearID, timingSet.ID, name+" period", periodStart).Scan(&periodID); err != nil {
		t.Fatalf("create %s timing-set period: %v", name, err)
	}
	var entryID int64
	if err := pool.QueryRow(ctx, `INSERT INTO public.timetable_entries
		(school_id,academic_year_id,timetable_version_id,section_id,subject_id,teacher_principal_id,
		 teacher_subject_assignment_id,period_id,day_of_week,room,created_by_principal_id,updated_by_principal_id)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,1,'Runtime Versioned Room',$9,$9) RETURNING id`,
		schoolID, yearID, version.ID, sectionID, subjectID, teacherID, assignmentID, periodID, actorID).Scan(&entryID); err != nil {
		t.Fatalf("create %s versioned timetable entry: %v", name, err)
	}
	if publish {
		if _, err := repo.PublishTimetableVersion(ctx, actorID, schoolID, version.ID,
			PublishTimetableVersionInput{EffectiveFrom: effectiveFrom, Reason: "Operational substitution integration fixture"}); err != nil {
			t.Fatalf("publish %s version: %v", name, err)
		}
	}
	return entryID, version.ID
}
