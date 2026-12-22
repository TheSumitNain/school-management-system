package repository

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"school-management-system/internal/models"
	"school-management-system/internal/schooltime"
)

// TestStaffSubstitutionRuntimeRoleBoundaryPostgresIntegration proves the API
// runtime login is distinct from the migration owner and cannot mutate
// append-only audit history or perform schema/ownership operations. This is
// intentionally a security-boundary test, not yet a successful workflow test.
func TestStaffSubstitutionRuntimeRoleBoundaryPostgresIntegration(t *testing.T) {
	if os.Getenv("RUN_POSTGRES_INTEGRATION_TESTS") != "1" {
		t.Skip("set RUN_POSTGRES_INTEGRATION_TESTS=1 to run PostgreSQL integration tests")
	}
	user := strings.TrimSpace(os.Getenv("STAFF_SUBSTITUTION_RUNTIME_DB_USER"))
	password := os.Getenv("STAFF_SUBSTITUTION_RUNTIME_DB_PASSWORD")
	if user == "" || password == "" {
		t.Skip("set STAFF_SUBSTITUTION_RUNTIME_DB_USER and STAFF_SUBSTITUTION_RUNTIME_DB_PASSWORD for restricted runtime-role proof")
	}
	host := envOrDefault("DB_HOST", "127.0.0.1")
	port := envOrDefault("DB_PORT", "5432")
	name := envOrDefault("DB_NAME", "school_management_test")
	if name != "school_management_test" {
		t.Fatalf("unsafe runtime-role test database %q; expected school_management_test", name)
	}
	u := &url.URL{Scheme:"postgres", User:url.UserPassword(user,password), Host:net.JoinHostPort(host,port), Path:"/"+name}
	q:=u.Query()
	q.Set("sslmode",envOrDefault("DB_SSLMODE","disable"))
	u.RawQuery=q.Encode()

	ctx,cancel:=context.WithTimeout(context.Background(),20*time.Second)
	defer cancel()
	pool,err:=pgxpool.New(ctx,u.String())
	if err!=nil { t.Fatalf("connect using restricted runtime identity: %v",err) }
	defer pool.Close()
	if err=pool.Ping(ctx);err!=nil { t.Fatalf("ping restricted runtime database: %v",err) }

	var sessionUser,currentUser string
	var isSuper,isCreateDB,isCreateRole,isLogin bool
	var canDBCreate,canSchemaCreate,canSchemaUsage,ownerMember,ownerSet bool
	if err=pool.QueryRow(ctx, `SELECT session_user,current_user,
		r.rolsuper,r.rolcreatedb,r.rolcreaterole,r.rolcanlogin,
		has_database_privilege(current_user,current_database(),'CREATE'),
		has_schema_privilege(current_user,'public','CREATE'),
		has_schema_privilege(current_user,'public','USAGE'),
		pg_has_role(current_user,'school_owner','MEMBER'),
		pg_has_role(current_user,'school_owner','SET')
		FROM pg_roles r WHERE r.rolname=current_user`).Scan(
		&sessionUser,&currentUser,&isSuper,&isCreateDB,&isCreateRole,&isLogin,
		&canDBCreate,&canSchemaCreate,&canSchemaUsage,&ownerMember,&ownerSet);err!=nil {
		t.Fatalf("inspect runtime role identity and effective privileges: %v",err)
	}
	if sessionUser!=user || currentUser!=user {
		t.Fatalf("runtime identity mismatch: session_user=%q current_user=%q expected=%q",sessionUser,currentUser,user)
	}
	if isSuper || isCreateDB || isCreateRole || !isLogin {
		t.Fatalf("runtime role must be LOGIN, NOSUPERUSER, NOCREATEDB, NOCREATEROLE: super=%v createdb=%v createrole=%v login=%v",isSuper,isCreateDB,isCreateRole,isLogin)
	}
	if canDBCreate || canSchemaCreate || !canSchemaUsage || ownerMember || ownerSet {
		t.Fatalf("runtime role boundary mismatch: db_create=%v schema_create=%v schema_usage=%v owner_member=%v owner_set=%v",canDBCreate,canSchemaCreate,canSchemaUsage,ownerMember,ownerSet)
	}
	var ownedObjects int
	if err=pool.QueryRow(ctx,`SELECT
		(SELECT count(*) FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace
		 WHERE n.nspname='public' AND c.relowner=(SELECT oid FROM pg_roles WHERE rolname=current_user))
		+
		(SELECT count(*) FROM pg_proc p JOIN pg_namespace n ON n.oid=p.pronamespace
		 WHERE n.nspname='public' AND p.proowner=(SELECT oid FROM pg_roles WHERE rolname=current_user))`).Scan(&ownedObjects);err!=nil {
		t.Fatalf("inspect runtime-owned application objects: %v",err)
	}
	if ownedObjects!=0 { t.Fatalf("runtime role owns %d public application objects; expected none",ownedObjects) }

	assertRuntimeStatementDenied(t,ctx,pool,`INSERT INTO public.audit_events DEFAULT VALUES`,"INSERT audit_events before workflow grant")
	assertRuntimeStatementDenied(t,ctx,pool,`UPDATE public.audit_events SET outcome=outcome WHERE false`,"UPDATE audit_events")
	assertRuntimeStatementDenied(t,ctx,pool,`DELETE FROM public.audit_events WHERE false`,"DELETE audit_events")
	assertRuntimeStatementDenied(t,ctx,pool,`TRUNCATE TABLE public.audit_events`,"TRUNCATE audit_events")
	assertRuntimeStatementDenied(t,ctx,pool,`CREATE TABLE public.runtime_role_must_not_create(id bigint)`,"CREATE in public schema")
	conn,err:=pool.Acquire(ctx)
	if err!=nil { t.Fatalf("acquire runtime connection for SET ROLE assertion: %v",err) }
	defer conn.Release()
	if _,err=conn.Exec(ctx,`SET ROLE school_owner`);err==nil {
		_,_=conn.Exec(ctx,`RESET ROLE`)
		t.Fatal("runtime login unexpectedly reached migration owner through SET ROLE")
	}
}

func assertRuntimeTriggerRejected(t *testing.T,ctx context.Context,pool *pgxpool.Pool,statement,label,expectedCode string) {
	t.Helper()
	_,err:=pool.Exec(ctx,statement)
	if err==nil { t.Errorf("%s unexpectedly succeeded",label); return }
	var pgErr *pgconn.PgError
	if !errors.As(err,&pgErr)||pgErr.Code!=expectedCode {
		t.Errorf("%s failed with %v; expected PostgreSQL SQLSTATE %s",label,err,expectedCode)
	}
}

func assertRuntimeConstraintRejected(t *testing.T,ctx context.Context,pool *pgxpool.Pool,statement,label,expectedCode,expectedConstraint string) {
	t.Helper()
	_,err:=pool.Exec(ctx,statement)
	if err==nil { t.Errorf("%s unexpectedly succeeded",label); return }
	var pgErr *pgconn.PgError
	if !errors.As(err,&pgErr)||pgErr.Code!=expectedCode||pgErr.ConstraintName!=expectedConstraint {
		t.Errorf("%s failed with %v; expected SQLSTATE %s constraint %s",label,err,expectedCode,expectedConstraint)
	}
}

func assertRuntimeStatementDenied(t *testing.T,ctx context.Context,pool *pgxpool.Pool,statement,label string) {
	t.Helper()
	tx,err:=pool.Begin(ctx)
	if err!=nil { t.Fatalf("begin %s denial assertion: %v",label,err) }
	defer func(){ _=tx.Rollback(ctx) }()
	_,err=tx.Exec(ctx,statement)
	if err==nil { t.Errorf("%s unexpectedly succeeded for restricted runtime role",label); return }
	var pgErr *pgconn.PgError
	if !errors.As(err,&pgErr) || pgErr.Code!="42501" {
		t.Errorf("%s failed with %v; expected PostgreSQL insufficient_privilege (42501)",label,err)
	}
}

func registerRuntimeSelectGrantCleanup(t *testing.T, pool *pgxpool.Pool, tables []string) {
	t.Helper()
	baseline := make(map[string]bool, len(tables))
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for _, table := range tables {
		var granted bool
		if err := pool.QueryRow(ctx, `SELECT has_table_privilege('school_runtime', 'public.' || $1, 'SELECT')`, table).Scan(&granted); err != nil {
			t.Fatalf("inspect baseline school_runtime SELECT on %s: %v", table, err)
		}
		baseline[table] = granted
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanupCancel()
		tx, err := pool.Begin(cleanupCtx)
		if err != nil {
			t.Errorf("begin school_runtime SELECT cleanup: %v", err)
			return
		}
		if _, err := tx.Exec(cleanupCtx, `SET LOCAL ROLE school_owner`); err != nil {
			t.Errorf("assume school_owner for school_runtime SELECT cleanup: %v", err)
			_ = tx.Rollback(cleanupCtx)
			return
		}
		for _, table := range tables {
			if baseline[table] {
				continue
			}
			if _, err := tx.Exec(cleanupCtx, fmt.Sprintf("REVOKE SELECT ON TABLE public.%s FROM school_runtime", table)); err != nil {
				t.Errorf("revoke temporary school_runtime SELECT on %s: %v", table, err)
			}
		}
		if err := tx.Commit(cleanupCtx); err != nil {
			t.Errorf("commit school_runtime SELECT cleanup: %v", err)
		}
	})
}

func envOrDefault(key,fallback string) string {
	if value:=strings.TrimSpace(os.Getenv(key));value!="" { return value }
	return fallback
}



// TestStaffSubstitutionRuntimeRoleCanListPostgresIntegration proves the
// restricted login can execute the real authorization and list repository
// path. Fixture creation and assertions stay on the privileged setup pool;
// only ListStaffSubstitutions is executed through the school_runtime pool.
func TestStaffSubstitutionRuntimeRoleCanListPostgresIntegration(t *testing.T) {
	if os.Getenv("RUN_POSTGRES_INTEGRATION_TESTS") != "1" {
		t.Skip("set RUN_POSTGRES_INTEGRATION_TESTS=1 to run PostgreSQL integration tests")
	}
	runtimeUser := strings.TrimSpace(os.Getenv("STAFF_SUBSTITUTION_RUNTIME_DB_USER"))
	runtimePassword := os.Getenv("STAFF_SUBSTITUTION_RUNTIME_DB_PASSWORD")
	if runtimeUser != "school_runtime" {
		t.Skip("restricted list proof requires the disposable school_runtime login")
	}
	if runtimePassword == "" {
		t.Skip("set STAFF_SUBSTITUTION_RUNTIME_DB_USER and STAFF_SUBSTITUTION_RUNTIME_DB_PASSWORD for restricted runtime-role proof")
	}

	_, setupPool, userID := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	var principalID, schoolID, adminRoleID int64
	if err := setupPool.QueryRow(ctx, `SELECT principal_id, school_id FROM users WHERE id=$1`, userID).Scan(&principalID, &schoolID); err != nil {
		t.Fatalf("load privileged fixture identity: %v", err)
	}
	if err := setupPool.QueryRow(ctx, `SELECT id FROM roles WHERE school_id=$1 AND role_key='school_admin' AND is_system=TRUE AND scope_type='school' AND principal_type='staff'`, schoolID).Scan(&adminRoleID); err != nil {
		t.Fatalf("load fixture School Admin role: %v", err)
	}

	registerRuntimeSelectGrantCleanup(t, setupPool, []string{"auth_principals", "users", "schools", "principal_roles", "roles", "role_permissions", "permissions", "role_permission_delegations", "user_permission_overrides", "staff_profiles", "staff_substitutions"})
	// Grant only the read surface used by authorizeAcademic/loadEffectivePermissions
	// and ListStaffSubstitutions. This is applied to the disposable integration DB
	// by the privileged setup connection, never to a persistent environment.
	if _, err := setupPool.Exec(ctx, `GRANT SELECT ON TABLE
		auth_principals, users, schools, principal_roles, roles, role_permissions,
		permissions, role_permission_delegations, user_permission_overrides,
		staff_profiles, staff_substitutions
		TO school_runtime`); err != nil {
		t.Fatalf("grant disposable runtime list read surface: %v", err)
	}
	// This is a disposable test fixture only. The application role-assignment
	// trigger correctly requires a Platform Admin for School Admin grants; the
	// fixture is seeded by the privileged test administrator, never by runtime.
	tx, err := setupPool.Begin(ctx)
	if err != nil { t.Fatalf("begin privileged role fixture: %v", err) }
	if _, err := tx.Exec(ctx, `SET LOCAL session_replication_role = replica`); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatalf("enable fixture-only trigger bypass: %v", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO principal_roles(principal_id,role_id,assigned_by) VALUES($1,$2,$1)`, principalID, adminRoleID); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatalf("seed fixture School Admin role: %v", err)
	}
	if err := tx.Commit(ctx); err != nil { t.Fatalf("commit privileged role fixture: %v", err) }

	runtimePool := newStaffSubstitutionRuntimePool(t, runtimeUser, runtimePassword)
	defer runtimePool.Close()

	var sessionUser, currentUser string
	if err := runtimePool.QueryRow(ctx, `SELECT session_user,current_user`).Scan(&sessionUser, &currentUser); err != nil {
		t.Fatalf("inspect restricted runtime session: %v", err)
	}
	if sessionUser != runtimeUser || currentUser != runtimeUser {
		t.Fatalf("repository pool is not using restricted identity: session_user=%q current_user=%q expected=%q", sessionUser, currentUser, runtimeUser)
	}

	repo := NewAcademicRepository(runtimePool)
	items, err := repo.ListStaffSubstitutions(ctx, principalID, schoolID, "2026-04-01", "2027-03-31", 0)
	if err != nil {
		t.Fatalf("list staff substitutions using restricted runtime identity: %v", err)
	}
	if len(items) != 0 {
		t.Fatalf("new fixture school should have no substitutions, got %d", len(items))
	}

	// A valid School Admin from this tenant must not use the same runtime
	// repository path to read another tenant's substitutions.
	var otherSchoolID int64
	if err := setupPool.QueryRow(ctx, `INSERT INTO schools(name,code,status)
		VALUES($1,$2,'active') RETURNING id`,
		"Runtime isolation school", "RTISO-"+strings.TrimSpace(time.Now().Format("150405.000000000"))).Scan(&otherSchoolID); err != nil {
		t.Fatalf("create second disposable tenant: %v", err)
	}
	if _, err := repo.ListStaffSubstitutions(ctx, principalID, otherSchoolID, "2026-04-01", "2027-03-31", 0); !errors.Is(err, ErrStaffSubstitutionAccessDenied) {
		t.Fatalf("runtime list must reject a different tenant before reading its rows; got %v", err)
	}
}

func newStaffSubstitutionRuntimePool(t *testing.T, user, password string) *pgxpool.Pool {
	t.Helper()
	host := envOrDefault("DB_HOST", "127.0.0.1")
	port := envOrDefault("DB_PORT", "5432")
	name := envOrDefault("DB_NAME", "school_management_test")
	if name != "school_management_test" {
		t.Fatalf("unsafe runtime-role test database %q; expected school_management_test", name)
	}
	u := &url.URL{Scheme: "postgres", User: url.UserPassword(user, password), Host: net.JoinHostPort(host, port), Path: "/" + name}
	q := u.Query()
	q.Set("sslmode", envOrDefault("DB_SSLMODE", "disable"))
	u.RawQuery = q.Encode()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, u.String())
	if err != nil {
		t.Fatalf("connect restricted runtime pool: %v", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		t.Fatalf("ping restricted runtime pool: %v", err)
	}
	return pool
}


// TestStaffSubstitutionRuntimeRoleListsNonEmptyPostgresIntegration proves the
// restricted login can read a real, trigger-validated substitution row. All
// fixture writes use the privileged setup pool; only the list operation uses
// the restricted runtime pool.
func TestStaffSubstitutionRuntimeRoleListsNonEmptyPostgresIntegration(t *testing.T) {
	if os.Getenv("RUN_POSTGRES_INTEGRATION_TESTS") != "1" {
		t.Skip("set RUN_POSTGRES_INTEGRATION_TESTS=1 to run PostgreSQL integration tests")
	}
	runtimeUser := strings.TrimSpace(os.Getenv("STAFF_SUBSTITUTION_RUNTIME_DB_USER"))
	runtimePassword := os.Getenv("STAFF_SUBSTITUTION_RUNTIME_DB_PASSWORD")
	if runtimeUser != "school_runtime" || runtimePassword == "" {
		t.Skip("non-empty runtime list proof requires the disposable school_runtime credentials")
	}

	_, setupPool, actorUserID := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var actorID, schoolID, adminRoleID, teacherRoleID int64
	if err := setupPool.QueryRow(ctx, `SELECT principal_id,school_id FROM users WHERE id=$1`, actorUserID).Scan(&actorID,&schoolID); err != nil {
		t.Fatalf("load privileged actor fixture: %v", err)
	}
	if err := setupPool.QueryRow(ctx, `SELECT id FROM roles WHERE school_id=$1 AND role_key='school_admin' AND is_system AND scope_type='school' AND principal_type='staff'`,schoolID).Scan(&adminRoleID); err != nil {
		t.Fatalf("load School Admin role: %v",err)
	}
	if err := setupPool.QueryRow(ctx, `SELECT id FROM roles WHERE school_id=$1 AND role_key='teacher' AND is_system AND scope_type='school' AND principal_type='staff'`,schoolID).Scan(&teacherRoleID); err != nil {
		t.Fatalf("load Teacher role: %v",err)
	}
	registerRuntimeSelectGrantCleanup(t, setupPool, []string{"auth_principals", "users", "schools", "principal_roles", "roles", "role_permissions", "permissions", "role_permission_delegations", "user_permission_overrides", "staff_profiles", "staff_substitutions"})
	if _,err:=setupPool.Exec(ctx,`GRANT SELECT ON TABLE auth_principals,users,schools,principal_roles,roles,role_permissions,permissions,role_permission_delegations,user_permission_overrides,staff_profiles,staff_substitutions TO school_runtime`);err!=nil {
		t.Fatalf("grant disposable runtime list read surface: %v",err)
	}

	tx,err:=setupPool.Begin(ctx)
	if err!=nil { t.Fatalf("begin privileged non-empty fixture: %v",err) }
	defer func(){ _=tx.Rollback(ctx) }()
	if _,err=tx.Exec(ctx,`SET LOCAL session_replication_role=replica`);err!=nil { t.Fatalf("enable fixture-only School Admin assignment bypass: %v",err) }
	if _,err=tx.Exec(ctx,`INSERT INTO principal_roles(principal_id,role_id,assigned_by) VALUES($1,$2,$1)`,actorID,adminRoleID);err!=nil { t.Fatalf("assign fixture School Admin role: %v",err) }
	if err=tx.Commit(ctx);err!=nil { t.Fatalf("commit School Admin fixture: %v",err) }

	tx,err=setupPool.Begin(ctx)
	if err!=nil { t.Fatalf("begin timetable/substitution fixture: %v",err) }
	defer func(){ _=tx.Rollback(ctx) }()
	suffix:=time.Now().UnixNano()
	var originalID,substituteID,replacementID int64
	for _,staff:=range []struct{username,code,name string; target *int64}{
		{fmt.Sprintf("rt-orig-%d",suffix),fmt.Sprintf("RTO-%d",suffix),"Runtime Original Teacher",&originalID},
		{fmt.Sprintf("rt-sub-%d",suffix),fmt.Sprintf("RTS-%d",suffix),"Runtime Substitute Teacher",&substituteID},
		{fmt.Sprintf("rt-repl-%d",suffix),fmt.Sprintf("RTR-%d",suffix),"Runtime Replacement Teacher",&replacementID},
	} {
		if err=tx.QueryRow(ctx,`INSERT INTO users(school_id,username,password_hash,status) VALUES($1,$2,'integration-test-password-hash','active') RETURNING principal_id`,schoolID,staff.username).Scan(staff.target);err!=nil { t.Fatalf("create %s user: %v",staff.name,err) }
		if _,err=tx.Exec(ctx,`INSERT INTO staff_profiles(principal_id,school_id,employee_code,full_name,designation,mobile_number,staff_type) VALUES($1,$2,$3,$4,'Teacher','9876543210','teaching')`,*staff.target,schoolID,staff.code,staff.name);err!=nil { t.Fatalf("create %s profile: %v",staff.name,err) }
		if _,err=tx.Exec(ctx,`INSERT INTO principal_roles(principal_id,role_id,assigned_by) VALUES($1,$2,$3)`,*staff.target,teacherRoleID,actorID);err!=nil { t.Fatalf("assign Teacher role to %s: %v",staff.name,err) }
	}
	var yearID,classID,sectionID,subjectID,periodID,assignmentID,entryID int64
	if err=tx.QueryRow(ctx,`INSERT INTO academic_years(school_id,name,starts_on,ends_on,status) VALUES($1,$2,DATE '2026-04-01',DATE '2027-03-31','active') RETURNING id`,schoolID,fmt.Sprintf("Runtime AY %d",suffix)).Scan(&yearID);err!=nil { t.Fatalf("create academic year: %v",err) }
	if err=tx.QueryRow(ctx,`INSERT INTO classes(school_id,name) VALUES($1,$2) RETURNING id`,schoolID,fmt.Sprintf("Runtime Class %d",suffix)).Scan(&classID);err!=nil { t.Fatalf("create class: %v",err) }
	if err=tx.QueryRow(ctx,`INSERT INTO sections(school_id,academic_year_id,class_id,name) VALUES($1,$2,$3,'A') RETURNING id`,schoolID,yearID,classID).Scan(&sectionID);err!=nil { t.Fatalf("create section: %v",err) }
	if err=tx.QueryRow(ctx,`INSERT INTO subjects(school_id,name) VALUES($1,$2) RETURNING id`,schoolID,fmt.Sprintf("Runtime Subject %d",suffix)).Scan(&subjectID);err!=nil { t.Fatalf("create subject: %v",err) }
	if err=tx.QueryRow(ctx,`INSERT INTO timetable_periods(school_id,academic_year_id,period_number,name,starts_at,ends_at) VALUES($1,$2,1,'Runtime Period 1',TIME '09:00',TIME '09:40') RETURNING id`,schoolID,yearID).Scan(&periodID);err!=nil { t.Fatalf("create timetable period: %v",err) }
	if err=tx.QueryRow(ctx,`INSERT INTO teacher_subject_assignments(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id,effective_from) VALUES($1,$2,$3,$4,$5,$6,DATE '2026-04-01') RETURNING id`,schoolID,yearID,sectionID,subjectID,originalID,actorID).Scan(&assignmentID);err!=nil { t.Fatalf("assign original teacher: %v",err) }
	if _,err=tx.Exec(ctx,`INSERT INTO teacher_subject_assignments(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id,effective_from) VALUES($1,$2,$3,$4,$5,$6,DATE '2026-04-01')`,schoolID,yearID,sectionID,subjectID,substituteID,actorID);err!=nil { t.Fatalf("assign substitute teacher: %v",err) }
	if _,err=tx.Exec(ctx,`INSERT INTO teacher_subject_assignments(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id,effective_from) VALUES($1,$2,$3,$4,$5,$6,DATE '2026-04-01')`,schoolID,yearID,sectionID,subjectID,replacementID,actorID);err!=nil { t.Fatalf("assign replacement teacher: %v",err) }
	if err=tx.QueryRow(ctx,`INSERT INTO timetable_entries(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,teacher_subject_assignment_id,period_id,day_of_week,room,created_by_principal_id,updated_by_principal_id) VALUES($1,$2,$3,$4,$5,$6,$7,1,'Runtime Room',$8,$8) RETURNING id`,schoolID,yearID,sectionID,subjectID,originalID,assignmentID,periodID,actorID).Scan(&entryID);err!=nil { t.Fatalf("create recurring timetable entry: %v",err) }
	var substitutionID int64
	if err=tx.QueryRow(ctx,`INSERT INTO staff_substitutions(school_id,timetable_entry_id,period_id,cover_date,original_teacher_principal_id,substitute_teacher_principal_id,reason,created_by_principal_id) VALUES($1,$2,$3,DATE '2027-01-04',$4,$5,'Runtime non-empty visibility fixture',$6) RETURNING id`,schoolID,entryID,periodID,originalID,substituteID,actorID).Scan(&substitutionID);err!=nil { t.Fatalf("create trigger-validated substitution row: %v",err) }
	if err=tx.Commit(ctx);err!=nil { t.Fatalf("commit non-empty substitution fixture: %v",err) }

	runtimePool:=newStaffSubstitutionRuntimePool(t,runtimeUser,runtimePassword)
	defer runtimePool.Close()
	var sessionUser,currentUser string
	if err=runtimePool.QueryRow(ctx,`SELECT session_user,current_user`).Scan(&sessionUser,&currentUser);err!=nil { t.Fatalf("inspect runtime identity: %v",err) }
	if sessionUser!="school_runtime"||currentUser!="school_runtime" { t.Fatalf("unexpected runtime identity session_user=%q current_user=%q",sessionUser,currentUser) }
	var canExecuteV109 bool
	if err=runtimePool.QueryRow(ctx,`SELECT has_function_privilege(current_user,
		'public.guard_v109_staff_substitution_employment_period_update()','EXECUTE')`).Scan(&canExecuteV109);err!=nil {
		t.Fatalf("inspect trigger-only V109 function execution privilege: %v",err)
	}
	if canExecuteV109 {
		t.Fatal("school_runtime must not directly execute the trigger-only V109 SECURITY DEFINER function")
	}
	var canExecuteV110 bool
	if err=runtimePool.QueryRow(ctx,`SELECT has_function_privilege(current_user,
		'public.guard_v110_staff_substitution_joining_date()','EXECUTE')`).Scan(&canExecuteV110);err!=nil {
		t.Fatalf("inspect trigger-only V110 function execution privilege: %v",err)
	}
	if canExecuteV110 {
		t.Fatal("school_runtime must not directly execute the trigger-only V110 SECURITY DEFINER function")
	}

	triggerFunctions:=[]string{
		"lock_v61_staff_substitution_slot",
		"validate_v60_staff_substitution",
		"validate_v62_substitute_principal",
		"guard_v105_staff_substitution_uncovered_period",
		"audit_v105_staff_substitution_uncovered_period",
		"resolve_v105_staff_substitution_uncovered_period",
		"guard_v106_staff_substitution_employment_end_date",
		"guard_v107_staff_substitution_effective_leave_end",
		"guard_v109_staff_substitution_employment_period_update",
		"guard_v110_staff_substitution_joining_date",
		"guard_v117_timetable_schedule_mutex",
		"guard_v117_published_timetable_content",
	}
	for _,functionName:=range triggerFunctions {
		var isSecurityDefiner bool
		var functionOwner,configuration string
		if err=runtimePool.QueryRow(ctx,`SELECT p.prosecdef,pg_get_userbyid(p.proowner),COALESCE(array_to_string(p.proconfig,','),'')
			FROM pg_proc p JOIN pg_namespace n ON n.oid=p.pronamespace
			WHERE n.nspname='public' AND p.proname=$1`,functionName).Scan(&isSecurityDefiner,&functionOwner,&configuration);err!=nil {
			t.Fatalf("inspect protected trigger function %s: %v",functionName,err)
		}
		if !isSecurityDefiner||functionOwner!="school_owner"||!strings.Contains(configuration,"search_path=pg_catalog, public") {
			t.Fatalf("trigger function %s has unsafe execution boundary: security_definer=%v owner=%q config=%q",functionName,isSecurityDefiner,functionOwner,configuration)
		}
	}
	// The substitution runtime fixture must not have table-level or
	// column-level DML on authoritative school, academic and schedule source
	// relations. Include the period catalog and every timetable foreign-key
	// source, not only the relations read by the candidate query. Table-level
	// checks alone miss column grants, so inspect both surfaces.
	for _,table:=range []string{
		"schools","academic_years","classes","sections","subjects","timetable_periods",
		"timetable_versions","timetable_timing_sets","timetable_version_weekdays","timetable_publications",
		"timetable_entries","staff_profiles","users","teacher_subject_assignments",
		"class_incharge_assignments","auth_principals","principal_roles","staff_leave_requests",
	} {
		var canInsert,canUpdate,canDelete,canTruncate bool
		if err=runtimePool.QueryRow(ctx,`SELECT
			has_table_privilege(current_user,$1,'INSERT'),
			has_table_privilege(current_user,$1,'UPDATE'),
			has_table_privilege(current_user,$1,'DELETE'),
			has_table_privilege(current_user,$1,'TRUNCATE')`,table).Scan(
			&canInsert,&canUpdate,&canDelete,&canTruncate);err!=nil {
			t.Fatalf("inspect runtime table DML privileges on %s: %v",table,err)
		}
		if canInsert||canUpdate||canDelete||canTruncate {
			t.Fatalf("school_runtime unexpectedly has table DML on authoritative source %s: insert=%v update=%v delete=%v truncate=%v",table,canInsert,canUpdate,canDelete,canTruncate)
		}
		var columnDML int
		if err=runtimePool.QueryRow(ctx,`SELECT count(*)
			FROM pg_catalog.pg_attribute a
			WHERE a.attrelid=pg_catalog.to_regclass('public.' || $1)
			  AND a.attnum>0 AND NOT a.attisdropped
			  AND (
			    pg_catalog.has_column_privilege(current_user,a.attrelid,a.attnum,'INSERT')
			    OR pg_catalog.has_column_privilege(current_user,a.attrelid,a.attnum,'UPDATE')
			  )`,table).Scan(&columnDML);err!=nil {
			t.Fatalf("inspect runtime column DML privileges on %s: %v",table,err)
		}
		if columnDML!=0 {
			t.Fatalf("school_runtime unexpectedly has %d column-level INSERT/UPDATE grants on authoritative source %s",columnDML,table)
		}
	}
	for _,table:=range []string{"staff_substitution_uncovered_periods","audit_events","staff_substitutions"} {
		var canUpdate bool
		if err=runtimePool.QueryRow(ctx,`SELECT has_table_privilege(current_user,$1,'UPDATE')`,table).Scan(&canUpdate);err!=nil { t.Fatalf("inspect runtime UPDATE privilege on %s: %v",table,err) }
		if canUpdate { t.Fatalf("school_runtime unexpectedly has table-level UPDATE on protected workflow table %s",table) }
	}
	for _,column:=range []string{"school_id","timetable_entry_id","period_id","cover_date","original_teacher_principal_id","substitute_teacher_principal_id","reason","created_by_principal_id"} {
		var canUpdate bool
		if err=runtimePool.QueryRow(ctx,`SELECT has_column_privilege(current_user,'public.staff_substitutions',$1,'UPDATE')`,column).Scan(&canUpdate);err!=nil { t.Fatalf("inspect runtime UPDATE privilege on immutable staff_substitutions.%s: %v",column,err) }
		if canUpdate { t.Fatalf("school_runtime unexpectedly has UPDATE on immutable staff_substitutions.%s",column) }
	}
	items,err:=NewAcademicRepository(runtimePool).ListStaffSubstitutions(ctx,actorID,schoolID,"2027-01-04","2027-01-04",0)
	if err!=nil { t.Fatalf("list non-empty substitutions as restricted runtime: %v",err) }
	if len(items)!=1||items[0].ID!=substitutionID||items[0].OriginalTeacherPrincipalID!=originalID||items[0].SubstituteTeacherPrincipalID!=substituteID||items[0].Status!="active" {
		t.Fatalf("runtime should return exactly the trigger-validated tenant row; got %+v",items)
	}
}


func TestStaffSubstitutionRuntimeRoleCanCreatePostgresIntegration(t *testing.T) {
	if os.Getenv("RUN_POSTGRES_INTEGRATION_TESTS") != "1" {
		t.Skip("set RUN_POSTGRES_INTEGRATION_TESTS=1 to run PostgreSQL integration tests")
	}
	runtimeUser := strings.TrimSpace(os.Getenv("STAFF_SUBSTITUTION_RUNTIME_DB_USER"))
	runtimePassword := os.Getenv("STAFF_SUBSTITUTION_RUNTIME_DB_PASSWORD")
	if runtimeUser != "school_runtime" || runtimePassword == "" {
		t.Skip("non-empty runtime list proof requires the disposable school_runtime credentials")
	}

	_, setupPool, actorUserID := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var actorID, schoolID, adminRoleID, teacherRoleID int64
	if err := setupPool.QueryRow(ctx, `SELECT principal_id,school_id FROM users WHERE id=$1`, actorUserID).Scan(&actorID,&schoolID); err != nil {
		t.Fatalf("load privileged actor fixture: %v", err)
	}
	if err := setupPool.QueryRow(ctx, `SELECT id FROM roles WHERE school_id=$1 AND role_key='school_admin' AND is_system AND scope_type='school' AND principal_type='staff'`,schoolID).Scan(&adminRoleID); err != nil {
		t.Fatalf("load School Admin role: %v",err)
	}
	if err := setupPool.QueryRow(ctx, `SELECT id FROM roles WHERE school_id=$1 AND role_key='teacher' AND is_system AND scope_type='school' AND principal_type='staff'`,schoolID).Scan(&teacherRoleID); err != nil {
		t.Fatalf("load Teacher role: %v",err)
	}
	grantTx, grantBeginErr := setupPool.Begin(ctx)
	if grantBeginErr != nil {
		t.Fatalf("begin disposable runtime privilege fixture: %v", grantBeginErr)
	}
	defer func() { _ = grantTx.Rollback(context.Background()) }()
	if _, roleErr := grantTx.Exec(ctx, `SET LOCAL ROLE school_owner`); roleErr != nil {
		t.Fatalf("assume school_owner for disposable runtime privilege fixture: %v", roleErr)
	}
	if _, err := grantTx.Exec(ctx, `GRANT SELECT ON TABLE auth_principals,users,schools,principal_roles,roles,role_permissions,permissions,role_permission_delegations,user_permission_overrides,staff_profiles,staff_substitutions,timetable_entries,academic_years,teacher_subject_assignments,staff_leave_requests TO school_runtime`); err != nil {
		t.Fatalf("grant disposable runtime list read surface: %v", err)
	}
	if _, grantErr := grantTx.Exec(ctx, `GRANT INSERT ON TABLE staff_substitutions,audit_events TO school_runtime`); grantErr != nil {
		t.Fatalf("grant disposable runtime create write surface: %v", grantErr)
	}
	if _, grantErr := grantTx.Exec(ctx, `GRANT UPDATE(status,cancelled_by_principal_id,cancelled_at,updated_at) ON TABLE staff_substitutions TO school_runtime`); grantErr != nil {
		t.Fatalf("grant disposable runtime cancellation columns: %v", grantErr)
	}
	if err := grantTx.Commit(ctx); err != nil {
		t.Fatalf("commit disposable runtime privilege fixture: %v", err)
	}

	// This integration test temporarily provisions the disposable runtime login.
	// Always remove its grants before later tests inspect the baseline role boundary.
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanupCancel()
		cleanupTx, beginErr := setupPool.Begin(cleanupCtx)
		if beginErr != nil {
			t.Errorf("begin disposable runtime grant cleanup: %v", beginErr)
		} else {
			if _, roleErr := cleanupTx.Exec(cleanupCtx, `SET LOCAL ROLE school_owner`); roleErr != nil {
				t.Errorf("assume school_owner for disposable runtime grant cleanup: %v", roleErr)
				_ = cleanupTx.Rollback(cleanupCtx)
			} else {
				if _, cleanupErr := cleanupTx.Exec(cleanupCtx, `REVOKE SELECT ON TABLE auth_principals,users,schools,principal_roles,roles,role_permissions,permissions,role_permission_delegations,user_permission_overrides,staff_profiles,staff_substitutions,timetable_entries,academic_years,teacher_subject_assignments,staff_leave_requests FROM school_runtime`); cleanupErr != nil {
					t.Errorf("revoke disposable runtime SELECT grants: %v", cleanupErr)
				}
				if _, cleanupErr := cleanupTx.Exec(cleanupCtx, `REVOKE INSERT ON TABLE staff_substitutions,audit_events FROM school_runtime`); cleanupErr != nil {
					t.Errorf("revoke disposable runtime INSERT grants: %v", cleanupErr)
				}
				if _, cleanupErr := cleanupTx.Exec(cleanupCtx, `REVOKE UPDATE(status,cancelled_by_principal_id,cancelled_at,updated_at) ON TABLE staff_substitutions FROM school_runtime`); cleanupErr != nil {
					t.Errorf("revoke disposable runtime UPDATE grants: %v", cleanupErr)
				}
				if commitErr := cleanupTx.Commit(cleanupCtx); commitErr != nil {
					t.Errorf("commit disposable runtime grant cleanup: %v", commitErr)
				}
			}
		}
		var academicYearSelect, substitutionSelect, substitutionInsert, substitutionUpdate bool
		if verifyErr := setupPool.QueryRow(cleanupCtx, `SELECT
			has_table_privilege('school_runtime','public.academic_years','SELECT'),
			has_table_privilege('school_runtime','public.staff_substitutions','SELECT'),
			has_table_privilege('school_runtime','public.staff_substitutions','INSERT'),
			has_column_privilege('school_runtime','public.staff_substitutions','status','UPDATE')`).Scan(
			&academicYearSelect, &substitutionSelect, &substitutionInsert, &substitutionUpdate); verifyErr != nil {
			t.Errorf("verify disposable runtime grant cleanup: %v", verifyErr)
		} else if academicYearSelect || substitutionSelect || substitutionInsert || substitutionUpdate {
			t.Errorf("disposable runtime grants remain after cleanup: academic_years_select=%v substitutions_select=%v substitutions_insert=%v substitutions_status_update=%v",
				academicYearSelect, substitutionSelect, substitutionInsert, substitutionUpdate)
		}
	})


	tx,err:=setupPool.Begin(ctx)
	if err!=nil { t.Fatalf("begin privileged non-empty fixture: %v",err) }
	defer func(){ _=tx.Rollback(ctx) }()
	if _,err=tx.Exec(ctx,`SET LOCAL session_replication_role=replica`);err!=nil { t.Fatalf("enable fixture-only School Admin assignment bypass: %v",err) }
	if _,err=tx.Exec(ctx,`INSERT INTO principal_roles(principal_id,role_id,assigned_by) VALUES($1,$2,$1)`,actorID,adminRoleID);err!=nil { t.Fatalf("assign fixture School Admin role: %v",err) }
	if err=tx.Commit(ctx);err!=nil { t.Fatalf("commit School Admin fixture: %v",err) }

	tx,err=setupPool.Begin(ctx)
	if err!=nil { t.Fatalf("begin timetable/substitution fixture: %v",err) }
	defer func(){ _=tx.Rollback(ctx) }()
	suffix:=time.Now().UnixNano()
	var originalID,substituteID,replacementID int64
	for _,staff:=range []struct{username,code,name string; target *int64}{
		{fmt.Sprintf("rt-orig-%d",suffix),fmt.Sprintf("RTO-%d",suffix),"Runtime Original Teacher",&originalID},
		{fmt.Sprintf("rt-sub-%d",suffix),fmt.Sprintf("RTS-%d",suffix),"Runtime Substitute Teacher",&substituteID},
		{fmt.Sprintf("rt-repl-%d",suffix),fmt.Sprintf("RTR-%d",suffix),"Runtime Replacement Teacher",&replacementID},
	} {
		if err=tx.QueryRow(ctx,`INSERT INTO users(school_id,username,password_hash,status) VALUES($1,$2,'integration-test-password-hash','active') RETURNING principal_id`,schoolID,staff.username).Scan(staff.target);err!=nil { t.Fatalf("create %s user: %v",staff.name,err) }
		if _,err=tx.Exec(ctx,`INSERT INTO staff_profiles(principal_id,school_id,employee_code,full_name,designation,mobile_number,staff_type) VALUES($1,$2,$3,$4,'Teacher','9876543210','teaching')`,*staff.target,schoolID,staff.code,staff.name);err!=nil { t.Fatalf("create %s profile: %v",staff.name,err) }
		if _,err=tx.Exec(ctx,`INSERT INTO principal_roles(principal_id,role_id,assigned_by) VALUES($1,$2,$3)`,*staff.target,teacherRoleID,actorID);err!=nil { t.Fatalf("assign Teacher role to %s: %v",staff.name,err) }
	}
	var yearID,classID,sectionID,subjectID,periodID,assignmentID,entryID int64
	if err=tx.QueryRow(ctx,`INSERT INTO academic_years(school_id,name,starts_on,ends_on,status) VALUES($1,$2,DATE '2026-04-01',DATE '2027-03-31','active') RETURNING id`,schoolID,fmt.Sprintf("Runtime AY %d",suffix)).Scan(&yearID);err!=nil { t.Fatalf("create academic year: %v",err) }
	if err=tx.QueryRow(ctx,`INSERT INTO classes(school_id,name) VALUES($1,$2) RETURNING id`,schoolID,fmt.Sprintf("Runtime Class %d",suffix)).Scan(&classID);err!=nil { t.Fatalf("create class: %v",err) }
	if err=tx.QueryRow(ctx,`INSERT INTO sections(school_id,academic_year_id,class_id,name) VALUES($1,$2,$3,'A') RETURNING id`,schoolID,yearID,classID).Scan(&sectionID);err!=nil { t.Fatalf("create section: %v",err) }
	if err=tx.QueryRow(ctx,`INSERT INTO subjects(school_id,name) VALUES($1,$2) RETURNING id`,schoolID,fmt.Sprintf("Runtime Subject %d",suffix)).Scan(&subjectID);err!=nil { t.Fatalf("create subject: %v",err) }
	if err=tx.QueryRow(ctx,`INSERT INTO timetable_periods(school_id,academic_year_id,period_number,name,starts_at,ends_at) VALUES($1,$2,1,'Runtime Period 1',TIME '09:00',TIME '09:40') RETURNING id`,schoolID,yearID).Scan(&periodID);err!=nil { t.Fatalf("create timetable period: %v",err) }
	if err=tx.QueryRow(ctx,`INSERT INTO teacher_subject_assignments(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id,effective_from) VALUES($1,$2,$3,$4,$5,$6,DATE '2026-04-01') RETURNING id`,schoolID,yearID,sectionID,subjectID,originalID,actorID).Scan(&assignmentID);err!=nil { t.Fatalf("assign original teacher: %v",err) }
	if _,err=tx.Exec(ctx,`INSERT INTO teacher_subject_assignments(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id,effective_from) VALUES($1,$2,$3,$4,$5,$6,DATE '2026-04-01')`,schoolID,yearID,sectionID,subjectID,substituteID,actorID);err!=nil { t.Fatalf("assign substitute teacher: %v",err) }
	if _,err=tx.Exec(ctx,`INSERT INTO teacher_subject_assignments(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id,effective_from) VALUES($1,$2,$3,$4,$5,$6,DATE '2026-04-01')`,schoolID,yearID,sectionID,subjectID,replacementID,actorID);err!=nil { t.Fatalf("assign replacement teacher: %v",err) }
	if err=tx.QueryRow(ctx,`INSERT INTO timetable_entries(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,teacher_subject_assignment_id,period_id,day_of_week,room,created_by_principal_id,updated_by_principal_id) VALUES($1,$2,$3,$4,$5,$6,$7,1,'Runtime Room',$8,$8) RETURNING id`,schoolID,yearID,sectionID,subjectID,originalID,assignmentID,periodID,actorID).Scan(&entryID);err!=nil { t.Fatalf("create recurring timetable entry: %v",err) }

	if err=tx.Commit(ctx);err!=nil { t.Fatalf("commit timetable/create fixture: %v",err) }

	runtimePool:=newStaffSubstitutionRuntimePool(t,runtimeUser,runtimePassword)
	defer runtimePool.Close()
	var sessionUser,currentUser string
	if err=runtimePool.QueryRow(ctx,`SELECT session_user,current_user`).Scan(&sessionUser,&currentUser);err!=nil { t.Fatalf("inspect runtime identity: %v",err) }
	if sessionUser!="school_runtime"||currentUser!="school_runtime" { t.Fatalf("unexpected runtime identity session_user=%q current_user=%q",sessionUser,currentUser) }

	// Runtime may update only lifecycle columns. These statements must fail
	// even when their WHERE clauses match no rows, because privilege checks
	// are independent of fixture contents.
	assertRuntimeStatementDenied(t,ctx,runtimePool,`UPDATE public.staff_substitutions SET reason=reason WHERE false`,"UPDATE protected substitution reason")
	assertRuntimeStatementDenied(t,ctx,runtimePool,`UPDATE public.staff_substitutions SET substitute_teacher_principal_id=substitute_teacher_principal_id WHERE false`,"UPDATE protected substitution teacher")
	assertRuntimeStatementDenied(t,ctx,runtimePool,`DELETE FROM public.staff_substitutions WHERE false`,"DELETE staff_substitutions")
	assertRuntimeStatementDenied(t,ctx,runtimePool,`UPDATE public.audit_events SET outcome=outcome WHERE false`,"UPDATE audit_events")
	assertRuntimeStatementDenied(t,ctx,runtimePool,`DELETE FROM public.audit_events WHERE false`,"DELETE audit_events")
	assertRuntimeStatementDenied(t,ctx,runtimePool,`TRUNCATE TABLE public.audit_events`,"TRUNCATE audit_events")
	assertRuntimeStatementDenied(t,ctx,runtimePool,`UPDATE public.staff_profiles SET employment_end_date=employment_end_date WHERE false`,"UPDATE protected staff employment dates")
	assertRuntimeStatementDenied(t,ctx,runtimePool,`UPDATE public.staff_leave_requests SET status=status WHERE false`,"UPDATE protected staff leave lifecycle")
	assertRuntimeStatementDenied(t,ctx,runtimePool,`UPDATE public.timetable_entries SET room=room WHERE false`,"UPDATE protected recurring timetable")
	assertRuntimeStatementDenied(t,ctx,runtimePool,`UPDATE public.teacher_subject_assignments SET revoked_at=revoked_at WHERE false`,"UPDATE protected teacher assignments")
	assertRuntimeStatementDenied(t,ctx,runtimePool,`INSERT INTO public.class_incharge_assignments(school_id,academic_year_id,section_id,teacher_principal_id,assigned_by_principal_id,effective_from) VALUES(1,1,1,1,1,DATE '2026-04-01')`,"INSERT protected class in-charge assignments")
	assertRuntimeStatementDenied(t,ctx,runtimePool,`UPDATE public.class_incharge_assignments SET revoked_at=revoked_at WHERE false`,"UPDATE protected class in-charge assignments")
	assertRuntimeStatementDenied(t,ctx,runtimePool,`DELETE FROM public.class_incharge_assignments WHERE false`,"DELETE protected class in-charge assignments")
	assertRuntimeStatementDenied(t,ctx,runtimePool,`TRUNCATE TABLE public.class_incharge_assignments`,"TRUNCATE protected class in-charge assignments")

	var schoolTimezone string
	if err=setupPool.QueryRow(ctx,`SELECT timezone FROM schools WHERE id=$1`,schoolID).Scan(&schoolTimezone);err!=nil { t.Fatalf("load authenticated fixture school timezone: %v",err) }
	calendar,err:=schooltime.NewCalendar(schoolTimezone)
	if err!=nil { t.Fatalf("construct authenticated school calendar: %v",err) }
	calendarCtx,err:=schooltime.WithCalendar(ctx,calendar)
	if err!=nil { t.Fatalf("attach authenticated school calendar: %v",err) }

	// Isolate candidate lookup from lifecycle writes: temporarily remove the
	// create/cancel grants from this already-provisioned runtime fixture. The
	// candidate query must succeed with its SELECT surface alone.
	if _,err=setupPool.Exec(ctx,`REVOKE INSERT ON TABLE staff_substitutions,audit_events FROM school_runtime`);err!=nil {
		t.Fatalf("remove lifecycle INSERT grants before candidate-only proof: %v",err)
	}
	if _,err=setupPool.Exec(ctx,`REVOKE UPDATE(status,cancelled_by_principal_id,cancelled_at,updated_at) ON TABLE staff_substitutions FROM school_runtime`);err!=nil {
		t.Fatalf("remove lifecycle UPDATE grants before candidate-only proof: %v",err)
	}
	var canInsertSubstitution,canInsertAudit,canUpdateLifecycle bool
	if err=runtimePool.QueryRow(ctx,`SELECT
		has_table_privilege(current_user,'public.staff_substitutions','INSERT'),
		has_table_privilege(current_user,'public.audit_events','INSERT'),
		has_column_privilege(current_user,'public.staff_substitutions','status','UPDATE')`).Scan(
		&canInsertSubstitution,&canInsertAudit,&canUpdateLifecycle);err!=nil {
		t.Fatalf("inspect candidate-only runtime write privileges: %v",err)
	}
	if canInsertSubstitution||canInsertAudit||canUpdateLifecycle {
		t.Fatalf("candidate-only runtime still has lifecycle writes: substitution_insert=%v audit_insert=%v lifecycle_update=%v",
			canInsertSubstitution,canInsertAudit,canUpdateLifecycle)
	}

	// Prove the actual candidate-availability query through school_runtime.
	// Its SELECT surface includes Academic Year bounds, live assignments,
	// employment/login state, approved leave and existing cover workload.
	candidates,candidateErr:=NewAcademicRepository(runtimePool).ListStaffSubstitutionCandidates(
		ctx,actorID,schoolID,entryID,0,"2027-01-04",
	)
	if candidateErr!=nil { t.Fatalf("list eligible candidates as SELECT-only restricted runtime: %v",candidateErr) }
	candidateIDs:=map[int64]bool{}
	for _,candidate:=range candidates { candidateIDs[candidate.PrincipalID]=true }
	if len(candidates)!=2||!candidateIDs[substituteID]||!candidateIDs[replacementID] {
		t.Fatalf("SELECT-only runtime candidate query should return both eligible teachers, got %+v",candidates)
	}

	// Restore only the lifecycle privileges required by the following create,
	// cancel and replace assertions; keep the SELECT-only candidate proof above
	// independently meaningful.
	if _,err=setupPool.Exec(ctx,`GRANT INSERT ON TABLE staff_substitutions,audit_events TO school_runtime`);err!=nil {
		t.Fatalf("restore lifecycle INSERT grants after candidate-only proof: %v",err)
	}

	// Create and approve a canonical full-day leave for the original teacher.
	// The linked request proves V60/V107 validate the approved effective date
	// while the substitution is created through the restricted runtime login.
	var leaveTypeID int64
	if err=setupPool.QueryRow(ctx,`SELECT id FROM staff_leave_types WHERE school_id=$1 AND system_code='CL' AND is_active=TRUE`,schoolID).Scan(&leaveTypeID);err!=nil {
		t.Fatalf("load canonical Casual Leave mapping for substitution fixture: %v",err)
	}
	leaveRepo:=NewStaffLeaveRepository(setupPool)
	// Seed a legacy-approved leave spanning yesterday through the cover date,
	// then partially cancel it. Its immutable end_date still includes the
	// cover date, but generated effective_end_date must not.
	todayText,err:=calendar.TodayDateAt(time.Now().UTC())
	if err!=nil { t.Fatalf("resolve school-local date for partial leave fixture: %v",err) }
	todayDate,err:=time.Parse("2006-01-02",todayText)
	if err!=nil { t.Fatalf("parse school-local date: %v",err) }
	partialStart:=todayDate.AddDate(0,0,-1).Format("2006-01-02")
	var partialLeaveID int64
	if err=setupPool.QueryRow(ctx,`INSERT INTO staff_leave_requests
		(school_id,staff_principal_id,leave_type_id,system_leave_type_id,start_date,end_date,duration_type,reason,status,decided_by_principal_id,decided_at,created_by_principal_id)
		VALUES($1,$2,$3,(SELECT system_leave_type_id FROM staff_leave_types WHERE id=$3 AND school_id=$1),$4,DATE '2027-01-04','full_day','Partial cancellation V107 fixture','approved',$5,NOW(),$5)
		RETURNING id`,schoolID,originalID,leaveTypeID,partialStart,actorID).Scan(&partialLeaveID);err!=nil {
		t.Fatalf("seed approved leave spanning cover date for partial-cancellation guard: %v",err)
	}
	if leaveErr:=leaveRepo.Cancel(calendarCtx,actorID,schoolID,partialLeaveID,"Release future dates after today");leaveErr!=nil {
		t.Fatalf("partially cancel approved original-teacher leave fixture: %v",leaveErr)
	}
	var partialStatus string
	var partialEffectiveEnd string
	if err=setupPool.QueryRow(ctx,`SELECT status,effective_end_date::text FROM staff_leave_requests WHERE id=$1 AND school_id=$2`,partialLeaveID,schoolID).Scan(&partialStatus,&partialEffectiveEnd);err!=nil {
		t.Fatalf("read partially cancelled leave fixture: %v",err)
	}
	if partialStatus!="approved"||partialEffectiveEnd!=partialStart {
		t.Fatalf("partial cancellation state status=%q effective_end=%q; want approved through %s",partialStatus,partialEffectiveEnd,partialStart)
	}
	rejected,partialErr:=NewAcademicRepository(runtimePool).CreateStaffSubstitution(
		calendarCtx,actorID,schoolID,entryID,originalID,substituteID,"2027-01-04",&partialLeaveID,"Must reject shortened approved leave",
	)
	if !errors.Is(partialErr,ErrInvalidStaffSubstitution)||rejected!=nil {
		t.Fatalf("runtime substitution against shortened effective leave returned item=%+v err=%v; want ErrInvalidStaffSubstitution",rejected,partialErr)
	}
	var rejectedRows,rejectedAudit int
	if err=setupPool.QueryRow(ctx,`SELECT count(*) FROM staff_substitutions WHERE school_id=$1 AND timetable_entry_id=$2 AND cover_date=DATE '2027-01-04'`,schoolID,entryID).Scan(&rejectedRows);err!=nil {
		t.Fatalf("count substitution rows after V107 rejection: %v",err)
	}
	if err=setupPool.QueryRow(ctx,`SELECT count(*) FROM audit_events WHERE school_id=$1 AND resource_type='staff_substitution' AND action='staff.substitution.assigned' AND metadata->>'cover_date'='2027-01-04'`,schoolID).Scan(&rejectedAudit);err!=nil {
		t.Fatalf("count assignment audit after V107 rejection: %v",err)
	}
	if rejectedRows!=0||rejectedAudit!=0 {
		t.Fatalf("V107 rejection left partial substitution state: rows=%d audits=%d; want zero",rejectedRows,rejectedAudit)
	}
	leaveRequest,leaveErr:=leaveRepo.CreateRequest(calendarCtx,actorID,schoolID,StaffLeaveRequest{
		StaffPrincipalID:originalID,LeaveTypeID:leaveTypeID,StartDate:"2027-01-04",EndDate:"2027-01-04",
		DurationType:"full_day",Reason:"Approved leave linked to restricted runtime substitution",
	})
	if leaveErr!=nil { t.Fatalf("create original-teacher leave request fixture: %v",leaveErr) }
	if leaveErr=leaveRepo.Decide(calendarCtx,actorID,schoolID,leaveRequest.ID,true,nil);leaveErr!=nil {
		t.Fatalf("approve original-teacher leave request fixture: %v",leaveErr)
	}
	approvedLeaveID:=leaveRequest.ID

	// V110 validates joining-date lower bounds at the database boundary for
	// both teacher roles. A replacement teacher whose joining date is after
	// the cover date must not be accepted even if its candidate list is stale.
	for _,joiningProbe:=range []struct{name string; principalID,originalTeacherID,substituteTeacherID int64}{
		{name:"original teacher",principalID:originalID,originalTeacherID:originalID,substituteTeacherID:substituteID},
		{name:"substitute teacher",principalID:substituteID,originalTeacherID:originalID,substituteTeacherID:substituteID},
	} {
		var originalJoiningDate string
		if err=setupPool.QueryRow(ctx,`SELECT COALESCE(joining_date::text,'') FROM staff_profiles
			WHERE school_id=$1 AND principal_id=$2`,schoolID,joiningProbe.principalID).Scan(&originalJoiningDate);err!=nil {
			t.Fatalf("load %s joining date for V110 probe: %v",joiningProbe.name,err)
		}
		if _,err=setupPool.Exec(ctx,`UPDATE staff_profiles SET joining_date=DATE '2027-01-05'
			WHERE school_id=$1 AND principal_id=$2`,schoolID,joiningProbe.principalID);err!=nil {
			t.Fatalf("set future joining date for %s V110 probe: %v",joiningProbe.name,err)
		}
		invalidJoiningSubstitution,joiningErr:=NewAcademicRepository(runtimePool).CreateStaffSubstitution(
			calendarCtx,actorID,schoolID,entryID,joiningProbe.originalTeacherID,joiningProbe.substituteTeacherID,"2027-01-04",&approvedLeaveID,
			"Must reject substitution before teacher joining date",
		)
		if !errors.Is(joiningErr,ErrInvalidStaffSubstitution)||invalidJoiningSubstitution!=nil {
			t.Fatalf("V110 %s boundary returned item=%+v err=%v; want ErrInvalidStaffSubstitution",
				joiningProbe.name,invalidJoiningSubstitution,joiningErr)
		}
		if _,err=setupPool.Exec(ctx,`UPDATE staff_profiles SET joining_date=NULLIF($3,'')::date
			WHERE school_id=$1 AND principal_id=$2`,schoolID,joiningProbe.principalID,originalJoiningDate);err!=nil {
			t.Fatalf("restore %s joining date after V110 probe: %v",joiningProbe.name,err)
		}
		var joiningRows,joiningAudits int
		if err=setupPool.QueryRow(ctx,`SELECT count(*) FROM staff_substitutions
			WHERE school_id=$1 AND timetable_entry_id=$2 AND cover_date=DATE '2027-01-04'`,
			schoolID,entryID).Scan(&joiningRows);err!=nil {
			t.Fatalf("verify %s V110 rejected substitution rows: %v",joiningProbe.name,err)
		}
		if err=setupPool.QueryRow(ctx,`SELECT count(*) FROM audit_events
			WHERE school_id=$1 AND resource_type='staff_substitution'
			AND action='staff.substitution.assigned' AND metadata->>'cover_date'='2027-01-04'`,
			schoolID).Scan(&joiningAudits);err!=nil {
			t.Fatalf("verify %s V110 rejected assignment audits: %v",joiningProbe.name,err)
		}
		if joiningRows!=0||joiningAudits!=0 {
			t.Fatalf("V110 %s rejection left state: rows=%d audits=%d; want zero",
				joiningProbe.name,joiningRows,joiningAudits)
		}
	}

	// V106 checks the inclusive employment end date for both teachers at the
	// database boundary. A date after either teacher's last working day must
	// fail without leaving a substitution or assignment audit event.
	for _,employmentProbe:=range []struct{name string; principalID int64}{
		{name:"original teacher",principalID:originalID},
		{name:"substitute teacher",principalID:substituteID},
	} {
		if _,err=setupPool.Exec(ctx,`UPDATE staff_profiles SET employment_end_date=DATE '2027-01-03',employment_end_reason='relieved'
			WHERE school_id=$1 AND principal_id=$2`,schoolID,employmentProbe.principalID);err!=nil {
			t.Fatalf("set %s final working date for V106 probe: %v",employmentProbe.name,err)
		}
		invalidEmploymentSubstitution,employmentErr:=NewAcademicRepository(runtimePool).CreateStaffSubstitution(
			calendarCtx,actorID,schoolID,entryID,originalID,substituteID,"2027-01-04",&approvedLeaveID,
			"Must reject substitution after employment end date",
		)
		if !errors.Is(employmentErr,ErrInvalidStaffSubstitution)||invalidEmploymentSubstitution!=nil {
			t.Fatalf("V106 %s boundary returned item=%+v err=%v; want ErrInvalidStaffSubstitution",
				employmentProbe.name,invalidEmploymentSubstitution,employmentErr)
		}
		if _,err=setupPool.Exec(ctx,`UPDATE staff_profiles SET employment_end_date=NULL,employment_end_reason=NULL
			WHERE school_id=$1 AND principal_id=$2`,schoolID,employmentProbe.principalID);err!=nil {
			t.Fatalf("restore %s employment end date after V106 probe: %v",employmentProbe.name,err)
		}
		var employmentRows,employmentAudits int
		if err=setupPool.QueryRow(ctx,`SELECT count(*) FROM staff_substitutions
			WHERE school_id=$1 AND timetable_entry_id=$2 AND cover_date=DATE '2027-01-04'`,
			schoolID,entryID).Scan(&employmentRows);err!=nil {
			t.Fatalf("verify %s V106 rejected substitution rows: %v",employmentProbe.name,err)
		}
		if err=setupPool.QueryRow(ctx,`SELECT count(*) FROM audit_events
			WHERE school_id=$1 AND resource_type='staff_substitution'
			AND action='staff.substitution.assigned' AND metadata->>'cover_date'='2027-01-04'`,
			schoolID).Scan(&employmentAudits);err!=nil {
			t.Fatalf("verify %s V106 rejected assignment audits: %v",employmentProbe.name,err)
		}
		if employmentRows!=0||employmentAudits!=0 {
			t.Fatalf("V106 %s rejection left state: rows=%d audits=%d; want zero",
				employmentProbe.name,employmentRows,employmentAudits)
		}
	}
	// Seed an explicit uncovered decision before assignment creation. The
	// V105 AFTER INSERT trigger must resolve it atomically under school_runtime.
	var uncoveredID int64
	if err=setupPool.QueryRow(ctx,`INSERT INTO staff_substitution_uncovered_periods
		(school_id,timetable_entry_id,cover_date,reason,recorded_by_principal_id)
		VALUES($1,$2,DATE '2027-01-04','Runtime resolver integration fixture',$3) RETURNING id`,
		schoolID,entryID,actorID).Scan(&uncoveredID);err!=nil {
		t.Fatalf("create trigger-validated uncovered-period fixture: %v",err)
	}
	// Joining date is inclusive too: both teachers may begin employment
	// on the exact cover date and the restricted-runtime Create must succeed.
	for _,principalID:=range []int64{originalID,substituteID} {
		if _,err=setupPool.Exec(ctx,`UPDATE staff_profiles SET joining_date=DATE '2027-01-04'
			WHERE school_id=$1 AND principal_id=$2`,schoolID,principalID);err!=nil {
			t.Fatalf("set inclusive joining date for principal %d: %v",principalID,err)
		}
	}
	// The final working date is inclusive for both teachers: a cover on the
	// exact employment_end_date must still be accepted by V106.
	for _,principalID:=range []int64{originalID,substituteID} {
		if _,err=setupPool.Exec(ctx,`UPDATE staff_profiles SET employment_end_date=DATE '2027-01-04',employment_end_reason='relieved'
			WHERE school_id=$1 AND principal_id=$2`,schoolID,principalID);err!=nil {
			t.Fatalf("set inclusive final working date for principal %d: %v",principalID,err)
		}
	}
	// Direct runtime SQL must not bypass the repository's outer school mutex.
	// The trigger rejects the statement before V60/V61's inner row/slot locks.
	assertRuntimeTriggerRejected(t,ctx,runtimePool,fmt.Sprintf(
		`INSERT INTO public.staff_substitutions
			(school_id,timetable_entry_id,period_id,cover_date,original_teacher_principal_id,
			 substitute_teacher_principal_id,reason,created_by_principal_id)
			VALUES(%d,%d,%d,DATE '2027-01-04',%d,%d,'Direct mutex bypass probe',%d)`,
			schoolID,entryID,periodID,originalID,substituteID,actorID),
		"direct runtime substitution INSERT without school mutex","55000")

	created,err:=NewAcademicRepository(runtimePool).CreateStaffSubstitution(
		calendarCtx,actorID,schoolID,entryID,originalID,substituteID,"2027-01-04",&approvedLeaveID,"Restricted runtime positive create",
	)
	if err!=nil { t.Fatalf("create substitution as restricted runtime: %v",err) }
	if created==nil||created.ID<=0||created.TimetableEntryID!=entryID||created.OriginalTeacherPrincipalID!=originalID||created.SubstituteTeacherPrincipalID!=substituteID||created.Status!="active" {
		t.Fatalf("restricted runtime create returned unexpected substitution: %+v",created)
	}

	// Create is a pure INSERT lifecycle operation: prove the runtime login
	// succeeded without any UPDATE privilege on staff_substitutions.
	var createHasLifecycleUpdate bool
	if err=runtimePool.QueryRow(ctx,`SELECT has_table_privilege(current_user,'public.staff_substitutions','UPDATE')`).Scan(&createHasLifecycleUpdate);err!=nil {
		t.Fatalf("inspect create-only substitution UPDATE privilege: %v",err)
	}
	if createHasLifecycleUpdate {
		t.Fatal("school_runtime unexpectedly has staff_substitutions UPDATE during the create-only proof")
	}
	// V109 is the inverse of V106: once an active cover exists, neither
	// teacher's employment dates may be edited so the cover falls outside them.
	for _,employmentProbe:=range []struct{name string; principalID int64}{
		{name:"original teacher",principalID:originalID},
		{name:"substitute teacher",principalID:substituteID},
	} {
		assertRuntimeConstraintRejected(t,ctx,setupPool,fmt.Sprintf(
			`UPDATE public.staff_profiles SET employment_end_date=DATE '2027-01-03',employment_end_reason='relieved'
			 WHERE school_id=%d AND principal_id=%d`,schoolID,employmentProbe.principalID),
			"shorten "+employmentProbe.name+" employment beyond active substitution","23514","staff_principal_active_substitutions_check")
		assertRuntimeConstraintRejected(t,ctx,setupPool,fmt.Sprintf(
			`UPDATE public.staff_profiles SET joining_date=DATE '2027-01-05'
			 WHERE school_id=%d AND principal_id=%d`,schoolID,employmentProbe.principalID),
			"move "+employmentProbe.name+" joining date after active substitution","23514","staff_principal_active_substitutions_check")
		var retainedEndDate string
		if err=setupPool.QueryRow(ctx,`SELECT COALESCE(employment_end_date::text,'')
			FROM staff_profiles WHERE school_id=$1 AND principal_id=$2`,
			schoolID,employmentProbe.principalID).Scan(&retainedEndDate);err!=nil {
			t.Fatalf("verify %s employment period after rejected V109 updates: %v",employmentProbe.name,err)
		}
		if retainedEndDate!="2027-01-04" {
			t.Fatalf("V109 rejected updates changed %s final working date to %q",employmentProbe.name,retainedEndDate)
		}
	}

	// The profile repository must preserve its stable domain error mapping for
	// the same database guard, not leak a raw PostgreSQL error to the handler.
	var substituteProfile models.StaffProfile
	if err=setupPool.QueryRow(ctx,`SELECT staff_type,employee_code,full_name,designation,mobile_number,
		COALESCE(email,''),joining_date,employment_end_date,COALESCE(employment_end_reason,''),employment_status
		FROM staff_profiles WHERE school_id=$1 AND principal_id=$2`,schoolID,substituteID).Scan(
		&substituteProfile.StaffType,&substituteProfile.EmployeeCode,&substituteProfile.FullName,
		&substituteProfile.Designation,&substituteProfile.MobileNumber,&substituteProfile.Email,
		&substituteProfile.JoiningDate,&substituteProfile.EmploymentEndDate,
		&substituteProfile.EmploymentEndReason,&substituteProfile.EmploymentStatus);err!=nil {
		t.Fatalf("load substitute profile for repository V109 mapping: %v",err)
	}
	var substituteUserID int64
	if err=setupPool.QueryRow(ctx,`SELECT id FROM users WHERE school_id=$1 AND principal_id=$2`,
		schoolID,substituteID).Scan(&substituteUserID);err!=nil {
		t.Fatalf("resolve substitute user ID for profile audit rollback assertion: %v",err)
	}
	var profileAuditBefore int
	if err=setupPool.QueryRow(ctx,`SELECT count(*) FROM audit_events
		WHERE school_id=$1 AND resource_type='staff_user' AND resource_id=$2 AND action='staff.profile.updated'`,
		schoolID,fmt.Sprint(substituteUserID)).Scan(&profileAuditBefore);err!=nil {
		t.Fatalf("count profile audit before rejected V109 update: %v",err)
	}

	// V109 uses an inclusive final working date: moving either teacher's
	// end date to the exact cover date remains valid.
	for _,principalID:=range []int64{originalID,substituteID} {
		if _,err=setupPool.Exec(ctx,`UPDATE public.staff_profiles
			SET employment_end_date=DATE '2027-01-05',employment_end_reason='relieved'
			WHERE school_id=$1 AND principal_id=$2`,schoolID,principalID);err!=nil {
			t.Fatalf("extend employment end date before inclusive V109 boundary for principal %d: %v",principalID,err)
		}
		if _,err=setupPool.Exec(ctx,`UPDATE public.staff_profiles
			SET employment_end_date=DATE '2027-01-04',employment_end_reason='relieved'
			WHERE school_id=$1 AND principal_id=$2`,schoolID,principalID);err!=nil {
			t.Fatalf("V109 must accept inclusive cover-date employment end for principal %d: %v",principalID,err)
		}
	}
	// Keep the profile-level date-range CHECK valid so the repository
	// operation reaches V109's active-substitution guard rather than failing
	// earlier on employment_end_date < joining_date.
	repositoryProbeJoiningDate:=time.Date(2026,time.April,1,0,0,0,0,time.UTC)
	substituteProfile.JoiningDate=&repositoryProbeJoiningDate
	earlierEmploymentEnd:=time.Date(2027,time.January,3,0,0,0,0,time.UTC)
	substituteProfile.EmploymentEndDate=&earlierEmploymentEnd
	substituteProfile.EmploymentEndReason="relieved"
	if _,profileErr:=NewUserRepository(setupPool).UpdateStaffProfile(
		calendarCtx,actorID,schoolID,substituteID,substituteProfile,
	);!errors.Is(profileErr,ErrStaffProfileHasActiveSubstitutions) {
		t.Fatalf("profile repository V109 error=%v; want ErrStaffProfileHasActiveSubstitutions",profileErr)
	}
	var profileAuditAfter int
	if err=setupPool.QueryRow(ctx,`SELECT count(*) FROM audit_events
		WHERE school_id=$1 AND resource_type='staff_user' AND resource_id=$2 AND action='staff.profile.updated'`,
		schoolID,fmt.Sprint(substituteUserID)).Scan(&profileAuditAfter);err!=nil {
		t.Fatalf("count profile audit after rejected V109 update: %v",err)
	}
	if profileAuditAfter!=profileAuditBefore {
		t.Fatalf("rejected V109 profile update wrote an audit event: before=%d after=%d",profileAuditBefore,profileAuditAfter)
	}

	// Exercise the remaining V109 branches directly: original-teacher final
	// date, and joining-date lower bounds for both teachers. The repository
	// probe above already covers substitute-teacher final-date mapping.
	assertRuntimeTriggerRejected(t,ctx,setupPool,fmt.Sprintf(
		`UPDATE public.staff_profiles SET employment_end_date=DATE '2027-01-03',
		 employment_end_reason='relieved' WHERE school_id=%d AND principal_id=%d`,
		schoolID,originalID),"shorten original teacher employment across active cover","23514")
	assertRuntimeTriggerRejected(t,ctx,setupPool,fmt.Sprintf(
		`UPDATE public.staff_profiles SET joining_date=DATE '2027-01-05'
		 WHERE school_id=%d AND principal_id=%d`,
		schoolID,originalID),"move original teacher joining date after active cover","23514")
	assertRuntimeTriggerRejected(t,ctx,setupPool,fmt.Sprintf(
		`UPDATE public.staff_profiles SET joining_date=DATE '2027-01-05'
		 WHERE school_id=%d AND principal_id=%d`,
		schoolID,substituteID),"move substitute teacher joining date after active cover","23514")
	var auditCount int
	if err=setupPool.QueryRow(ctx,`SELECT count(*) FROM audit_events WHERE school_id=$1 AND actor_principal_id=$2 AND action='staff.substitution.assigned' AND resource_type='staff_substitution' AND resource_id=$3`,schoolID,actorID,fmt.Sprint(created.ID)).Scan(&auditCount);err!=nil { t.Fatalf("verify create audit event: %v",err) }
	if auditCount!=1 { t.Fatalf("successful restricted create must write exactly one assignment audit event, got %d",auditCount) }

	// An active substitution already covers this exact lesson/date. V105 must
	// reject a second uncovered declaration rather than record a false gap.
	assertRuntimeTriggerRejected(t,ctx,setupPool,fmt.Sprintf(
		`INSERT INTO public.staff_substitution_uncovered_periods
		 (school_id,timetable_entry_id,cover_date,reason,recorded_by_principal_id)
		 VALUES(%d,%d,DATE '2027-01-04','Already covered lesson must not be marked uncovered',%d)`,
		schoolID,entryID,actorID),
		"mark an already-covered lesson as uncovered","23505")
	var duplicateUncoveredRows,duplicateUncoveredAudits int
	if err=setupPool.QueryRow(ctx,`SELECT count(*) FROM staff_substitution_uncovered_periods
		WHERE school_id=$1 AND timetable_entry_id=$2 AND cover_date=DATE '2027-01-04'
		AND reason='Already covered lesson must not be marked uncovered'`,schoolID,entryID).Scan(&duplicateUncoveredRows);err!=nil {
		t.Fatalf("verify active-coverage uncovered rejection row count: %v",err)
	}
	if err=setupPool.QueryRow(ctx,`SELECT count(*) FROM audit_events
		WHERE school_id=$1 AND resource_type='staff_substitution_uncovered_period'
		AND action='staff.substitution.uncovered.marked'
		AND metadata->>'reason'='Already covered lesson must not be marked uncovered'`,schoolID).Scan(&duplicateUncoveredAudits);err!=nil {
		t.Fatalf("verify active-coverage uncovered rejection audit count: %v",err)
	}
	if duplicateUncoveredRows!=0||duplicateUncoveredAudits!=0 {
		t.Fatalf("active-coverage rejection left false uncovered state: rows=%d audits=%d",duplicateUncoveredRows,duplicateUncoveredAudits)
	}

	// New uncovered decisions must begin open; callers cannot insert a
	// pre-resolved record that bypasses the explicit lifecycle transition.
	assertRuntimeTriggerRejected(t,ctx,setupPool,fmt.Sprintf(
		`INSERT INTO public.staff_substitution_uncovered_periods
		 (school_id,timetable_entry_id,cover_date,reason,status,recorded_by_principal_id,
		  resolved_by_principal_id,resolved_at,resolved_substitution_id)
		 VALUES(%d,%d,DATE '2027-01-04','Pre-resolved decision must be rejected','resolved',%d,%d,NOW(),%d)`,
		schoolID,entryID,actorID,actorID,created.ID),
		"insert uncovered decision already resolved","23514")
	var preResolvedRows,preResolvedAudits int
	if err=setupPool.QueryRow(ctx,`SELECT count(*) FROM staff_substitution_uncovered_periods
		WHERE school_id=$1 AND timetable_entry_id=$2
		AND reason='Pre-resolved decision must be rejected'`,schoolID,entryID).Scan(&preResolvedRows);err!=nil {
		t.Fatalf("verify pre-resolved uncovered row rejection: %v",err)
	}
	if err=setupPool.QueryRow(ctx,`SELECT count(*) FROM audit_events
		WHERE school_id=$1 AND resource_type='staff_substitution_uncovered_period'
		AND action='staff.substitution.uncovered.marked'
		AND metadata->>'reason'='Pre-resolved decision must be rejected'`,schoolID).Scan(&preResolvedAudits);err!=nil {
		t.Fatalf("verify pre-resolved uncovered audit rejection: %v",err)
	}
	if preResolvedRows!=0||preResolvedAudits!=0 {
		t.Fatalf("pre-resolved insert rejection left state: rows=%d audits=%d",preResolvedRows,preResolvedAudits)
	}

	// The recurring lesson is Monday. A Tuesday uncovered declaration must
	// fail weekday validation even though it remains inside the same Academic Year.
	assertRuntimeTriggerRejected(t,ctx,setupPool,fmt.Sprintf(
		`INSERT INTO public.staff_substitution_uncovered_periods
		 (school_id,timetable_entry_id,cover_date,reason,recorded_by_principal_id)
		 VALUES(%d,%d,DATE '2027-01-05','Wrong weekday uncovered fixture',%d)`,
		schoolID,entryID,actorID),
		"mark recurring lesson uncovered on a different weekday","23514")
	var wrongWeekdayRows,wrongWeekdayAudits int
	if err=setupPool.QueryRow(ctx,`SELECT count(*) FROM staff_substitution_uncovered_periods
		WHERE school_id=$1 AND timetable_entry_id=$2 AND cover_date=DATE '2027-01-05'`,schoolID,entryID).Scan(&wrongWeekdayRows);err!=nil {
		t.Fatalf("verify wrong-weekday uncovered row rejection: %v",err)
	}
	if err=setupPool.QueryRow(ctx,`SELECT count(*) FROM audit_events
		WHERE school_id=$1 AND resource_type='staff_substitution_uncovered_period'
		AND action='staff.substitution.uncovered.marked'
		AND metadata->>'reason'='Wrong weekday uncovered fixture'`,schoolID).Scan(&wrongWeekdayAudits);err!=nil {
		t.Fatalf("verify wrong-weekday uncovered audit rejection: %v",err)
	}
	if wrongWeekdayRows!=0||wrongWeekdayAudits!=0 {
		t.Fatalf("wrong-weekday rejection left state: rows=%d audits=%d",wrongWeekdayRows,wrongWeekdayAudits)
	}

	// A date may match the lesson weekday but still be ineligible when its
	// Academic Year is closed. Toggle only this disposable fixture year.
	if _,err=setupPool.Exec(ctx,`UPDATE academic_years SET status='closed' WHERE id=$1 AND school_id=$2`,yearID,schoolID);err!=nil {
		t.Fatalf("close disposable Academic Year for V105 guard: %v",err)
	}
	assertRuntimeTriggerRejected(t,ctx,setupPool,fmt.Sprintf(
		`INSERT INTO public.staff_substitution_uncovered_periods
		 (school_id,timetable_entry_id,cover_date,reason,recorded_by_principal_id)
		 VALUES(%d,%d,DATE '2027-01-04','Closed Academic Year uncovered fixture',%d)`,
		schoolID,entryID,actorID),
		"mark uncovered lesson inside a closed Academic Year","23514")
	if _,err=setupPool.Exec(ctx,`UPDATE academic_years SET status='active' WHERE id=$1 AND school_id=$2`,yearID,schoolID);err!=nil {
		t.Fatalf("restore disposable Academic Year after V105 guard: %v",err)
	}
	var closedYearRows,closedYearAudits int
	if err=setupPool.QueryRow(ctx,`SELECT count(*) FROM staff_substitution_uncovered_periods
		WHERE school_id=$1 AND timetable_entry_id=$2
		AND reason='Closed Academic Year uncovered fixture'`,schoolID,entryID).Scan(&closedYearRows);err!=nil {
		t.Fatalf("verify closed-year uncovered row rejection: %v",err)
	}
	if err=setupPool.QueryRow(ctx,`SELECT count(*) FROM audit_events
		WHERE school_id=$1 AND resource_type='staff_substitution_uncovered_period'
		AND action='staff.substitution.uncovered.marked'
		AND metadata->>'reason'='Closed Academic Year uncovered fixture'`,schoolID).Scan(&closedYearAudits);err!=nil {
		t.Fatalf("verify closed-year uncovered audit rejection: %v",err)
	}
	if closedYearRows!=0||closedYearAudits!=0 {
		t.Fatalf("closed-year rejection left state: rows=%d audits=%d",closedYearRows,closedYearAudits)
	}

	// 2027-04-05 is also Monday, but falls after the fixture Academic Year's
	// 2027-03-31 end date. The date-range half of the same V105 guard must reject it.
	assertRuntimeTriggerRejected(t,ctx,setupPool,fmt.Sprintf(
		`INSERT INTO public.staff_substitution_uncovered_periods
		 (school_id,timetable_entry_id,cover_date,reason,recorded_by_principal_id)
		 VALUES(%d,%d,DATE '2027-04-05','Outside Academic Year uncovered fixture',%d)`,
		schoolID,entryID,actorID),
		"mark uncovered lesson outside Academic Year date range","23514")
	var outsideYearRows,outsideYearAudits int
	if err=setupPool.QueryRow(ctx,`SELECT count(*) FROM staff_substitution_uncovered_periods
		WHERE school_id=$1 AND timetable_entry_id=$2
		AND reason='Outside Academic Year uncovered fixture'`,schoolID,entryID).Scan(&outsideYearRows);err!=nil {
		t.Fatalf("verify out-of-year uncovered row rejection: %v",err)
	}
	if err=setupPool.QueryRow(ctx,`SELECT count(*) FROM audit_events
		WHERE school_id=$1 AND resource_type='staff_substitution_uncovered_period'
		AND action='staff.substitution.uncovered.marked'
		AND metadata->>'reason'='Outside Academic Year uncovered fixture'`,schoolID).Scan(&outsideYearAudits);err!=nil {
		t.Fatalf("verify out-of-year uncovered audit rejection: %v",err)
	}
	if outsideYearRows!=0||outsideYearAudits!=0 {
		t.Fatalf("out-of-year rejection left state: rows=%d audits=%d",outsideYearRows,outsideYearAudits)
	}

	var uncoveredStatus string
	var resolvedSubstitutionID *int64
	if err=setupPool.QueryRow(ctx,`SELECT status,resolved_substitution_id FROM staff_substitution_uncovered_periods WHERE id=$1 AND school_id=$2`,uncoveredID,schoolID).Scan(&uncoveredStatus,&resolvedSubstitutionID);err!=nil {
		t.Fatalf("verify V105 uncovered-period resolution: %v",err)
	}
	if uncoveredStatus!="resolved"||resolvedSubstitutionID==nil||*resolvedSubstitutionID!=created.ID {
		t.Fatalf("runtime assignment must resolve exact uncovered decision: status=%q resolved_substitution_id=%v created_id=%d",uncoveredStatus,resolvedSubstitutionID,created.ID)
	}
	var uncoveredAuditCount int
	if err=setupPool.QueryRow(ctx,`SELECT count(*) FROM audit_events WHERE school_id=$1 AND resource_type='staff_substitution_uncovered_period' AND resource_id=$2 AND action IN ('staff.substitution.uncovered.marked','staff.substitution.uncovered.resolved')`,schoolID,fmt.Sprint(uncoveredID)).Scan(&uncoveredAuditCount);err!=nil {
		t.Fatalf("verify uncovered-period lifecycle audit events: %v",err)
	}
	if uncoveredAuditCount!=2 { t.Fatalf("uncovered decision must write marked+resolved audit events, got %d",uncoveredAuditCount) }

	// V105 must not resolve a decision using an active substitution for a
	// different cover date, even when the timetable lesson and school match.
	var mismatchedUncoveredID int64
	if err=setupPool.QueryRow(ctx,`INSERT INTO staff_substitution_uncovered_periods
		(school_id,timetable_entry_id,cover_date,reason,recorded_by_principal_id)
		VALUES($1,$2,DATE '2027-01-11','Mismatched substitution link fixture',$3) RETURNING id`,
		schoolID,entryID,actorID).Scan(&mismatchedUncoveredID);err!=nil {
		t.Fatalf("create mismatched-date uncovered decision fixture: %v",err)
	}
	assertRuntimeTriggerRejected(t,ctx,setupPool,fmt.Sprintf(
		`UPDATE public.staff_substitution_uncovered_periods
		 SET status='resolved',resolved_by_principal_id=%d,resolved_at=NOW(),resolved_substitution_id=%d
		 WHERE id=%d`,actorID,created.ID,mismatchedUncoveredID),
		"resolve uncovered decision with substitution from a different cover date","23514")
	var mismatchedStatus string
	var mismatchedResolver,mismatchedSubstitution *int64
	var mismatchedResolvedAt *time.Time
	if err=setupPool.QueryRow(ctx,`SELECT status,resolved_by_principal_id,resolved_at,resolved_substitution_id
		FROM staff_substitution_uncovered_periods WHERE id=$1 AND school_id=$2`,
		mismatchedUncoveredID,schoolID).Scan(&mismatchedStatus,&mismatchedResolver,&mismatchedResolvedAt,&mismatchedSubstitution);err!=nil {
		t.Fatalf("verify rejected mismatched-date resolution: %v",err)
	}
	if mismatchedStatus!="open"||mismatchedResolver!=nil||mismatchedResolvedAt!=nil||mismatchedSubstitution!=nil {
		t.Fatalf("wrong-date link rejection changed uncovered decision: status=%q resolver=%v resolved_at=%v substitution=%v",
			mismatchedStatus,mismatchedResolver,mismatchedResolvedAt,mismatchedSubstitution)
	}
	var mismatchedAuditCount int
	if err=setupPool.QueryRow(ctx,`SELECT count(*) FROM audit_events
		WHERE school_id=$1 AND resource_type='staff_substitution_uncovered_period' AND resource_id=$2
		AND action IN ('staff.substitution.uncovered.marked','staff.substitution.uncovered.resolved')`,
		schoolID,fmt.Sprint(mismatchedUncoveredID)).Scan(&mismatchedAuditCount);err!=nil {
		t.Fatalf("verify mismatched-date uncovered audit events: %v",err)
	}
	if mismatchedAuditCount!=1 {
		t.Fatalf("rejected wrong-date resolution must retain only its marked event; got %d audit events",mismatchedAuditCount)
	}

	// The partial unique index allows only one open decision for a lesson/date.
	// The first Jan 11 decision remains open after the rejected wrong-date link.
	assertRuntimeTriggerRejected(t,ctx,setupPool,fmt.Sprintf(
		`INSERT INTO public.staff_substitution_uncovered_periods
		 (school_id,timetable_entry_id,cover_date,reason,recorded_by_principal_id)
		 VALUES(%d,%d,DATE '2027-01-11','Duplicate open decision fixture',%d)`,
		schoolID,entryID,actorID),
		"insert a second open uncovered decision for the same lesson/date","23505")
	var duplicateOpenRows,duplicateOpenAudits int
	if err=setupPool.QueryRow(ctx,`SELECT count(*) FROM staff_substitution_uncovered_periods
		WHERE school_id=$1 AND timetable_entry_id=$2 AND cover_date=DATE '2027-01-11' AND status='open'`,
		schoolID,entryID).Scan(&duplicateOpenRows);err!=nil {
		t.Fatalf("verify duplicate open uncovered decision row count: %v",err)
	}
	if err=setupPool.QueryRow(ctx,`SELECT count(*) FROM audit_events
		WHERE school_id=$1 AND resource_type='staff_substitution_uncovered_period'
		AND action='staff.substitution.uncovered.marked'
		AND metadata->>'reason'='Duplicate open decision fixture'`,schoolID).Scan(&duplicateOpenAudits);err!=nil {
		t.Fatalf("verify duplicate open uncovered decision audit count: %v",err)
	}
	if duplicateOpenRows!=1||duplicateOpenAudits!=0 {
		t.Fatalf("duplicate open decision rejection changed state: open_rows=%d duplicate_audits=%d; want 1,0",
			duplicateOpenRows,duplicateOpenAudits)
	}

	// V105 permits only the single open-to-resolved transition. Once resolved,
	// the decision's reason and lifecycle state are immutable and deletion is
	// prohibited. Use the privileged setup connection so these assertions reach
	// the trigger guard rather than stopping at school_runtime's missing UPDATE.
	assertRuntimeTriggerRejected(t,ctx,setupPool,fmt.Sprintf(
		`UPDATE public.staff_substitution_uncovered_periods SET reason='rewritten history' WHERE id=%d`,uncoveredID),
		"mutate resolved uncovered reason","23514")

	assertRuntimeTriggerRejected(t,ctx,setupPool,fmt.Sprintf(
		`UPDATE public.staff_substitution_uncovered_periods
		 SET class_name_snapshot='Tampered Class',section_name_snapshot='Tampered Section',
		     subject_name_snapshot='Tampered Subject',original_teacher_name_snapshot='Tampered Teacher',
		     period_number_snapshot=99,period_name_snapshot='Tampered Period',
		     period_starts_at_snapshot=TIME '10:00',period_ends_at_snapshot=TIME '10:40',
		     room_snapshot='Tampered Room'
		 WHERE id=%d`,uncoveredID),
		"mutate resolved uncovered timetable snapshots","23514")
	var snapshotClass,snapshotSection,snapshotSubject,snapshotTeacher string
	var snapshotPeriodNumber int
	var snapshotPeriod,snapshotStart,snapshotEnd string
	var snapshotRoom *string
	if err=setupPool.QueryRow(ctx,`SELECT class_name_snapshot,section_name_snapshot,subject_name_snapshot,
		original_teacher_name_snapshot,period_number_snapshot,period_name_snapshot,
		period_starts_at_snapshot::text,period_ends_at_snapshot::text,room_snapshot
		FROM staff_substitution_uncovered_periods WHERE id=$1 AND school_id=$2`,uncoveredID,schoolID).Scan(
		&snapshotClass,&snapshotSection,&snapshotSubject,&snapshotTeacher,&snapshotPeriodNumber,
		&snapshotPeriod,&snapshotStart,&snapshotEnd,&snapshotRoom);err!=nil {
		t.Fatalf("verify immutable uncovered timetable snapshots: %v",err)
	}
	if snapshotClass!=fmt.Sprintf("Runtime Class %d",suffix)||snapshotSection!="A"||
		snapshotSubject!=fmt.Sprintf("Runtime Subject %d",suffix)||snapshotTeacher!="Runtime Original Teacher"||
		snapshotPeriodNumber!=1||snapshotPeriod!="Runtime Period 1"||
		snapshotStart!="09:00:00"||snapshotEnd!="09:40:00"||snapshotRoom==nil||*snapshotRoom!="Runtime Room" {
		t.Fatalf("rejected snapshot mutation changed stored timetable context: class=%q section=%q subject=%q teacher=%q period=%d/%q time=%s-%s room=%v",
			snapshotClass,snapshotSection,snapshotSubject,snapshotTeacher,snapshotPeriodNumber,snapshotPeriod,snapshotStart,snapshotEnd,snapshotRoom)
	}
	assertRuntimeTriggerRejected(t,ctx,setupPool,fmt.Sprintf(
		`UPDATE public.staff_substitution_uncovered_periods SET status='open',resolved_by_principal_id=NULL,resolved_at=NULL,resolved_substitution_id=NULL WHERE id=%d`,uncoveredID),
		"reopen resolved uncovered decision","23514")
	assertRuntimeTriggerRejected(t,ctx,setupPool,fmt.Sprintf(
		`DELETE FROM public.staff_substitution_uncovered_periods WHERE id=%d`,uncoveredID),
		"delete resolved uncovered decision","23514")
	var unchangedUncoveredStatus,unchangedUncoveredReason string
	if err=setupPool.QueryRow(ctx,`SELECT status,reason FROM staff_substitution_uncovered_periods WHERE id=$1 AND school_id=$2`,uncoveredID,schoolID).Scan(&unchangedUncoveredStatus,&unchangedUncoveredReason);err!=nil {
		t.Fatalf("verify rejected V105 history mutations: %v",err)
	}
	if unchangedUncoveredStatus!="resolved"||unchangedUncoveredReason!="Runtime resolver integration fixture" {
		t.Fatalf("rejected V105 history mutations changed the decision: status=%q reason=%q",unchangedUncoveredStatus,unchangedUncoveredReason)
	}
	var unchangedUncoveredAuditCount int
	if err=setupPool.QueryRow(ctx,`SELECT count(*) FROM audit_events WHERE school_id=$1 AND resource_type='staff_substitution_uncovered_period' AND resource_id=$2`,schoolID,fmt.Sprint(uncoveredID)).Scan(&unchangedUncoveredAuditCount);err!=nil {
		t.Fatalf("verify V105 history mutation audit count: %v",err)
	}
	if unchangedUncoveredAuditCount!=2 { t.Fatalf("rejected V105 history mutations must not add audit events; got %d",unchangedUncoveredAuditCount) }

	// Earlier Create-boundary probes deliberately move both teachers' joining
	// dates to the cover date (2027-01-04). Once all active substitutions have
	// been cancelled, restore the disposable profiles to the fixture Academic
	// Year start so a previous-Monday historical row is still employment-valid.
	for _,principalID:=range []int64{originalID,substituteID} {
		if _,err=setupPool.Exec(ctx,`UPDATE staff_profiles SET joining_date=DATE '2026-04-01'
			WHERE school_id=$1 AND principal_id=$2`,schoolID,principalID);err!=nil {
			t.Fatalf("restore %s joining date for historical lifecycle fixture, principal %d: %v",
				"Academic Year",principalID,err)
		}
	}

	// Cancellation and replacement are the only paths that need the narrow
	// lifecycle UPDATE columns. Grant them only after successful create.
	if _,err=setupPool.Exec(ctx,`GRANT UPDATE(status,cancelled_by_principal_id,cancelled_at,updated_at) ON TABLE staff_substitutions TO school_runtime`);err!=nil {
		t.Fatalf("grant narrow lifecycle UPDATE columns before cancel/replace: %v",err)
	}

	// Seed a valid, previous-Monday row through the privileged fixture pool.
	// The runtime lifecycle methods must reject historical coverage and leave
	// both its active status and audit history unchanged.
	historicalTodayText,err:=calendar.TodayDateAt(time.Now().UTC())
	if err!=nil { t.Fatalf("resolve school-local date for historical fixture: %v",err) }
	historicalTodayDate,err:=time.Parse("2006-01-02",historicalTodayText)
	if err!=nil { t.Fatalf("parse school-local date %q: %v",historicalTodayText,err) }
	daysSinceMonday:=(int(historicalTodayDate.Weekday())+6)%7
	if daysSinceMonday==0 { daysSinceMonday=7 }
	pastCoverDate:=historicalTodayDate.AddDate(0,0,-daysSinceMonday)
	if pastCoverDate.Before(time.Date(2026,4,1,0,0,0,0,historicalTodayDate.Location())) {
		t.Fatalf("previous Monday %s is outside the disposable 2026-27 academic-year fixture",pastCoverDate.Format("2006-01-02"))
	}
	var pastSubstitutionID int64
	if err=setupPool.QueryRow(ctx,`INSERT INTO staff_substitutions
		(school_id,timetable_entry_id,period_id,cover_date,original_teacher_principal_id,substitute_teacher_principal_id,reason,created_by_principal_id)
		VALUES($1,$2,$3,$4::date,$5,$6,'Historical runtime lifecycle fixture',$7) RETURNING id`,
		schoolID,entryID,periodID,pastCoverDate.Format("2006-01-02"),originalID,substituteID,actorID).Scan(&pastSubstitutionID);err!=nil {
		t.Fatalf("create trigger-validated historical substitution fixture: %v",err)
	}
	if err=NewAcademicRepository(runtimePool).CancelStaffSubstitution(calendarCtx,actorID,schoolID,pastSubstitutionID);!errors.Is(err,ErrStaffSubstitutionNotCancellable) {
		t.Fatalf("restricted runtime historical cancellation error=%v, want ErrStaffSubstitutionNotCancellable",err)
	}
	if _,err=NewAcademicRepository(runtimePool).ReplaceStaffSubstitution(calendarCtx,actorID,schoolID,pastSubstitutionID,replacementID,"Historical replacement probe");!errors.Is(err,ErrStaffSubstitutionNotCancellable) {
		t.Fatalf("restricted runtime historical replacement error=%v, want ErrStaffSubstitutionNotCancellable",err)
	}
	var pastStatus string
	if err=setupPool.QueryRow(ctx,`SELECT status FROM staff_substitutions WHERE id=$1 AND school_id=$2`,pastSubstitutionID,schoolID).Scan(&pastStatus);err!=nil {
		t.Fatalf("verify historical substitution status: %v",err)
	}
	if pastStatus!="active" { t.Fatalf("historical lifecycle attempts changed status to %q",pastStatus) }
	var pastAuditCount int
	if err=setupPool.QueryRow(ctx,`SELECT count(*) FROM audit_events WHERE school_id=$1 AND resource_type='staff_substitution' AND resource_id=$2`,schoolID,fmt.Sprint(pastSubstitutionID)).Scan(&pastAuditCount);err!=nil {
		t.Fatalf("verify historical lifecycle audit count: %v",err)
	}
	if pastAuditCount!=0 { t.Fatalf("rejected historical lifecycle attempts must not write audit events, got %d",pastAuditCount) }
	var secondTenantID int64
	if err=setupPool.QueryRow(ctx,`INSERT INTO schools(name,code,status) VALUES($1,$2,'active') RETURNING id`,"Runtime lifecycle isolation school",fmt.Sprintf("RTLISO-%d",suffix)).Scan(&secondTenantID);err!=nil { t.Fatalf("create disposable isolation tenant: %v",err) }
	if err=NewAcademicRepository(runtimePool).CancelStaffSubstitution(calendarCtx,actorID,secondTenantID,created.ID);!errors.Is(err,ErrStaffSubstitutionAccessDenied) { t.Fatalf("cross-tenant cancel error=%v",err) }
	if _,err=NewAcademicRepository(runtimePool).ReplaceStaffSubstitution(calendarCtx,actorID,secondTenantID,created.ID,replacementID,"Cross-tenant probe");!errors.Is(err,ErrStaffSubstitutionAccessDenied) { t.Fatalf("cross-tenant replace error=%v",err) }
	var unchangedStatus string
	if err=setupPool.QueryRow(ctx,`SELECT status FROM staff_substitutions WHERE id=$1 AND school_id=$2`,created.ID,schoolID).Scan(&unchangedStatus);err!=nil { t.Fatalf("verify tenant isolation status: %v",err) }
	if unchangedStatus!="active" { t.Fatalf("cross-tenant lifecycle attempts changed status to %q",unchangedStatus) }
	var unchangedAuditCount int
	if err=setupPool.QueryRow(ctx,`SELECT count(*) FROM audit_events WHERE school_id=$1 AND actor_principal_id=$2 AND action='staff.substitution.assigned' AND resource_type='staff_substitution' AND resource_id=$3`,schoolID,actorID,fmt.Sprint(created.ID)).Scan(&unchangedAuditCount);err!=nil { t.Fatalf("verify tenant isolation audit: %v",err) }
	if unchangedAuditCount!=1 { t.Fatalf("cross-tenant lifecycle attempts added audit events: %d",unchangedAuditCount) }


	// Force the replacement INSERT trigger to reject a non-teacher principal.
	// The preceding cancellation UPDATE and cancellation audit must roll back.
	_,rollbackErr:=NewAcademicRepository(runtimePool).ReplaceStaffSubstitution(calendarCtx,actorID,schoolID,created.ID,actorID,"Rejected replacement rollback probe")
	if rollbackErr==nil { t.Fatal("replacement with a non-teacher principal unexpectedly succeeded") }
	var rollbackStatus string
	if err=setupPool.QueryRow(ctx,`SELECT status FROM staff_substitutions WHERE id=$1 AND school_id=$2`,created.ID,schoolID).Scan(&rollbackStatus);err!=nil { t.Fatalf("verify rollback original substitution status: %v",err) }
	if rollbackStatus!="active" { t.Fatalf("failed replacement must roll back old-row cancellation; status=%q",rollbackStatus) }
	var rollbackRows,rollbackAuditCount int
	if err=setupPool.QueryRow(ctx,`SELECT count(*) FROM staff_substitutions WHERE school_id=$1 AND timetable_entry_id=$2 AND cover_date=DATE '2027-01-04'`,schoolID,entryID).Scan(&rollbackRows);err!=nil { t.Fatalf("verify rollback substitution row count: %v",err) }
	if err=setupPool.QueryRow(ctx,`SELECT count(*) FROM audit_events WHERE school_id=$1 AND actor_principal_id=$2 AND resource_type='staff_substitution' AND action IN ('staff.substitution.assigned','staff.substitution.cancelled') AND resource_id=$3`,schoolID,actorID,fmt.Sprint(created.ID)).Scan(&rollbackAuditCount);err!=nil { t.Fatalf("verify rollback audit count: %v",err) }
	if rollbackRows!=1||rollbackAuditCount!=1 { t.Fatalf("failed replacement must leave one active row and its original assignment audit only; rows=%d audit=%d",rollbackRows,rollbackAuditCount) }

	// Replace is the only lifecycle mutation that cancels an existing row and inserts a new row.
	// Assert the exact least-privilege write boundary before exercising its transaction.
	var replaceHasSubstitutionInsert,replaceHasAuditInsert,replaceHasTableUpdate bool
	var replaceHasDelete,replaceHasTruncate bool
	if err=runtimePool.QueryRow(ctx,`SELECT
		has_table_privilege(current_user,'public.staff_substitutions','INSERT'),
		has_table_privilege(current_user,'public.audit_events','INSERT'),
		has_table_privilege(current_user,'public.staff_substitutions','UPDATE'),
		has_table_privilege(current_user,'public.staff_substitutions','DELETE'),
		has_table_privilege(current_user,'public.staff_substitutions','TRUNCATE')`).Scan(
		&replaceHasSubstitutionInsert,&replaceHasAuditInsert,&replaceHasTableUpdate,
		&replaceHasDelete,&replaceHasTruncate);err!=nil {
		t.Fatalf("inspect Replace runtime table privileges: %v",err)
	}
	if !replaceHasSubstitutionInsert||!replaceHasAuditInsert||replaceHasTableUpdate||replaceHasDelete||replaceHasTruncate {
		t.Fatalf("unexpected Replace runtime table privileges: substitution_insert=%v audit_insert=%v table_update=%v delete=%v truncate=%v",replaceHasSubstitutionInsert,replaceHasAuditInsert,replaceHasTableUpdate,replaceHasDelete,replaceHasTruncate)
	}
	for _,column:=range []string{"status","cancelled_by_principal_id","cancelled_at","updated_at"} {
		var canUpdate bool
		if err=runtimePool.QueryRow(ctx,`SELECT has_column_privilege(current_user,'public.staff_substitutions',$1,'UPDATE')`,column).Scan(&canUpdate);err!=nil { t.Fatalf("inspect Replace lifecycle UPDATE privilege on %s: %v",column,err) }
		if !canUpdate { t.Fatalf("Replace requires lifecycle UPDATE privilege on staff_substitutions.%s",column) }
	}
	for _,column:=range []string{"school_id","timetable_entry_id","period_id","cover_date","original_teacher_principal_id","substitute_teacher_principal_id","approved_leave_request_id","reason","created_by_principal_id"} {
		var canUpdate bool
		if err=runtimePool.QueryRow(ctx,`SELECT has_column_privilege(current_user,'public.staff_substitutions',$1,'UPDATE')`,column).Scan(&canUpdate);err!=nil { t.Fatalf("inspect Replace immutable-column UPDATE privilege on %s: %v",column,err) }
		if canUpdate { t.Fatalf("Replace runtime unexpectedly has UPDATE on immutable staff_substitutions.%s",column) }
	}

	assertRuntimeTriggerRejected(t,ctx,runtimePool,fmt.Sprintf(
		`UPDATE public.staff_substitutions
			SET status='cancelled',cancelled_by_principal_id=%d,cancelled_at=now(),updated_at=now()
			WHERE school_id=%d AND id=%d`,actorID,schoolID,created.ID),
		"direct runtime lifecycle UPDATE without school mutex (narrow column grants reach V115 trigger)","55000")

	replacement,err:=NewAcademicRepository(runtimePool).ReplaceStaffSubstitution(calendarCtx,actorID,schoolID,created.ID,replacementID,"Restricted runtime replacement")
	if err!=nil { t.Fatalf("replace substitution as restricted runtime: %v",err) }
	if replacement==nil||replacement.ID<=0||replacement.ID==created.ID||replacement.SubstituteTeacherPrincipalID!=replacementID||replacement.Status!="active" {
		t.Fatalf("restricted runtime replacement returned unexpected row: %+v",replacement)
	}
	var oldStatus string
	if err=setupPool.QueryRow(ctx,`SELECT status FROM staff_substitutions WHERE id=$1 AND school_id=$2`,created.ID,schoolID).Scan(&oldStatus);err!=nil { t.Fatalf("verify replaced substitution status: %v",err) }
	if oldStatus!="cancelled" { t.Fatalf("replaced substitution status=%q, want cancelled",oldStatus) }
	var replaceCancelAuditCount,replaceAssignAuditCount int
	if err=setupPool.QueryRow(ctx,`SELECT count(*) FROM audit_events WHERE school_id=$1 AND actor_principal_id=$2
		AND resource_type='staff_substitution' AND resource_id=$3 AND action='staff.substitution.cancelled'
		AND outcome='success' AND metadata->>'reason'='replaced' AND metadata->>'replacement_workflow'='true'`,
		schoolID,actorID,fmt.Sprint(created.ID)).Scan(&replaceCancelAuditCount);err!=nil { t.Fatalf("verify Replace cancellation audit event: %v",err) }
	if err=setupPool.QueryRow(ctx,`SELECT count(*) FROM audit_events WHERE school_id=$1 AND actor_principal_id=$2
		AND resource_type='staff_substitution' AND resource_id=$3 AND action='staff.substitution.assigned'
		AND outcome='success' AND metadata->>'replaces_substitution_id'=$4`,
		schoolID,actorID,fmt.Sprint(replacement.ID),fmt.Sprint(created.ID)).Scan(&replaceAssignAuditCount);err!=nil { t.Fatalf("verify Replace assignment audit event: %v",err) }
	if replaceCancelAuditCount!=1||replaceAssignAuditCount!=1 { t.Fatalf("successful Replace must write exactly one cancellation and one assignment audit event; got cancel=%d assign=%d",replaceCancelAuditCount,replaceAssignAuditCount) }

	// Cancellation must not depend on permission to create another
	// substitution. Keep audit INSERT and narrow lifecycle UPDATE, but revoke
	// staff_substitutions INSERT before exercising the real Cancel path.
	if _,err=setupPool.Exec(ctx,`REVOKE INSERT ON TABLE staff_substitutions FROM school_runtime`);err!=nil {
		t.Fatalf("revoke substitution INSERT before cancel-only proof: %v",err)
	}
	var cancelHasSubstitutionInsert,cancelHasAuditInsert,cancelHasTableUpdate bool
	var cancelHasDelete,cancelHasTruncate bool
	if err=runtimePool.QueryRow(ctx,`SELECT
		has_table_privilege(current_user,'public.staff_substitutions','INSERT'),
		has_table_privilege(current_user,'public.audit_events','INSERT'),
		has_table_privilege(current_user,'public.staff_substitutions','UPDATE'),
		has_table_privilege(current_user,'public.staff_substitutions','DELETE'),
		has_table_privilege(current_user,'public.staff_substitutions','TRUNCATE')`).Scan(
		&cancelHasSubstitutionInsert,&cancelHasAuditInsert,&cancelHasTableUpdate,
		&cancelHasDelete,&cancelHasTruncate);err!=nil {
		t.Fatalf("inspect cancel-only runtime table privileges: %v",err)
	}
	if cancelHasSubstitutionInsert||!cancelHasAuditInsert||cancelHasTableUpdate||cancelHasDelete||cancelHasTruncate {
		t.Fatalf("unexpected cancel-only runtime table privileges: substitution_insert=%v audit_insert=%v table_update=%v delete=%v truncate=%v",
			cancelHasSubstitutionInsert,cancelHasAuditInsert,cancelHasTableUpdate,cancelHasDelete,cancelHasTruncate)
	}
	for _,column:=range []string{"status","cancelled_by_principal_id","cancelled_at","updated_at"} {
		var canUpdate bool
		if err=runtimePool.QueryRow(ctx,`SELECT has_column_privilege(current_user,'public.staff_substitutions',$1,'UPDATE')`,column).Scan(&canUpdate);err!=nil {
			t.Fatalf("inspect Cancel lifecycle UPDATE privilege on %s: %v",column,err)
		}
		if !canUpdate { t.Fatalf("Cancel requires lifecycle UPDATE privilege on staff_substitutions.%s",column) }
	}
	for _,column:=range []string{"school_id","timetable_entry_id","period_id","cover_date","original_teacher_principal_id","substitute_teacher_principal_id","approved_leave_request_id","reason","created_by_principal_id"} {
		var canUpdate bool
		if err=runtimePool.QueryRow(ctx,`SELECT has_column_privilege(current_user,'public.staff_substitutions',$1,'UPDATE')`,column).Scan(&canUpdate);err!=nil {
			t.Fatalf("inspect Cancel immutable-column UPDATE privilege on %s: %v",column,err)
		}
		if canUpdate { t.Fatalf("Cancel runtime unexpectedly has UPDATE on immutable staff_substitutions.%s",column) }
	}
	if err=NewAcademicRepository(runtimePool).CancelStaffSubstitution(calendarCtx,actorID,schoolID,replacement.ID);err!=nil {
		t.Fatalf("cancel replacement without substitution INSERT privilege: %v",err)
	}
	var cancelAuditCount int
	if err=setupPool.QueryRow(ctx,`SELECT count(*) FROM audit_events
		WHERE school_id=$1 AND actor_principal_id=$2 AND resource_type='staff_substitution'
		AND resource_id=$3 AND action='staff.substitution.cancelled' AND outcome='success'`,
		schoolID,actorID,fmt.Sprint(replacement.ID)).Scan(&cancelAuditCount);err!=nil {
		t.Fatalf("verify cancel-only audit event: %v",err)
	}
	if cancelAuditCount!=1 {
		t.Fatalf("successful cancel without substitution INSERT must write exactly one cancellation audit event, got %d",cancelAuditCount)
	}
	var finalStatus string
	if err=setupPool.QueryRow(ctx,`SELECT status FROM staff_substitutions WHERE id=$1 AND school_id=$2`,replacement.ID,schoolID).Scan(&finalStatus);err!=nil { t.Fatalf("verify cancelled replacement status: %v",err) }
	if finalStatus!="cancelled" { t.Fatalf("replacement status=%q, want cancelled",finalStatus) }

	// V60 history is append-only even for the privileged owner: a cancelled
	// row cannot be reactivated or deleted to resurrect/rewrite a cover.
	assertRuntimeTriggerRejected(t,ctx,setupPool,fmt.Sprintf(
		`UPDATE public.staff_substitutions
		 SET status='active',cancelled_by_principal_id=NULL,cancelled_at=NULL
		 WHERE school_id=%d AND id=%d`,schoolID,replacement.ID),
		"reactivate cancelled substitution history","23514")
	assertRuntimeTriggerRejected(t,ctx,setupPool,fmt.Sprintf(
		`DELETE FROM public.staff_substitutions WHERE school_id=%d AND id=%d`,schoolID,replacement.ID),
		"delete cancelled substitution history","23514")
	var retainedCancelledStatus string
	if err=setupPool.QueryRow(ctx,`SELECT status FROM staff_substitutions WHERE school_id=$1 AND id=$2`,
		schoolID,replacement.ID).Scan(&retainedCancelledStatus);err!=nil {
		t.Fatalf("verify terminal substitution history after rejected mutation: %v",err)
	}
	if retainedCancelledStatus!="cancelled" {
		t.Fatalf("V60 rejected terminal-history mutations left status %q",retainedCancelledStatus)
	}

	// Once both lifecycle rows are cancelled, the employment end date may be
	// shortened: V109 protects active covers, not completed history.
	for _,principalID:=range []int64{originalID,substituteID} {
		if _,err=setupPool.Exec(ctx,`UPDATE staff_profiles
			SET employment_end_date=DATE '2027-01-03',employment_end_reason='relieved'
			WHERE school_id=$1 AND principal_id=$2`,schoolID,principalID);err!=nil {
			t.Fatalf("V109 should allow shortening employment after covers are cancelled for principal %d: %v",principalID,err)
		}
		if _,err=setupPool.Exec(ctx,`UPDATE staff_profiles
			SET employment_end_date=DATE '2027-01-04',employment_end_reason='relieved'
			WHERE school_id=$1 AND principal_id=$2`,schoolID,principalID);err!=nil {
			t.Fatalf("restore employment end date after cancelled-history boundary probe for principal %d: %v",principalID,err)
		}
	}
	var lifecycleAuditCount int
	if err=setupPool.QueryRow(ctx,`SELECT count(*) FROM audit_events WHERE school_id=$1 AND actor_principal_id=$2 AND resource_type='staff_substitution' AND action IN ('staff.substitution.assigned','staff.substitution.cancelled') AND resource_id IN ($3,$4)`,schoolID,actorID,fmt.Sprint(created.ID),fmt.Sprint(replacement.ID)).Scan(&lifecycleAuditCount);err!=nil { t.Fatalf("verify lifecycle audit events: %v",err) }
	if lifecycleAuditCount!=4 { t.Fatalf("create/replace/cancel lifecycle should emit four audit events, got %d",lifecycleAuditCount) }

	// Repeated cancellation must be rejected without a second audit event.
	if err=NewAcademicRepository(runtimePool).CancelStaffSubstitution(calendarCtx,actorID,schoolID,replacement.ID);!errors.Is(err,ErrStaffSubstitutionNotFound) {
		t.Fatalf("repeated cancellation error=%v, want ErrStaffSubstitutionNotFound",err)
	}
	// Replacing a row that is no longer active must not create another row or audit.
	if _,err=NewAcademicRepository(runtimePool).ReplaceStaffSubstitution(calendarCtx,actorID,schoolID,replacement.ID,substituteID,"Repeated replacement");!errors.Is(err,ErrStaffSubstitutionNotFound) {
		t.Fatalf("replacement of cancelled row error=%v, want ErrStaffSubstitutionNotFound",err)
	}
	var finalSubstitutionCount,finalLifecycleAuditCount int
	if err=setupPool.QueryRow(ctx,`SELECT count(*) FROM staff_substitutions WHERE school_id=$1 AND timetable_entry_id=$2 AND cover_date=DATE '2027-01-04'`,schoolID,entryID).Scan(&finalSubstitutionCount);err!=nil { t.Fatalf("verify no duplicate replacement row: %v",err) }
	if err=setupPool.QueryRow(ctx,`SELECT count(*) FROM audit_events WHERE school_id=$1 AND actor_principal_id=$2 AND resource_type='staff_substitution' AND action IN ('staff.substitution.assigned','staff.substitution.cancelled') AND resource_id IN ($3,$4)`,schoolID,actorID,fmt.Sprint(created.ID),fmt.Sprint(replacement.ID)).Scan(&finalLifecycleAuditCount);err!=nil { t.Fatalf("verify no duplicate lifecycle audit: %v",err) }
	if finalSubstitutionCount!=2 { t.Fatalf("create/replace lifecycle should leave exactly two rows, got %d",finalSubstitutionCount) }
	if finalLifecycleAuditCount!=4 { t.Fatalf("rejected repeat lifecycle operations must not add audit events; got %d",finalLifecycleAuditCount) }

	// Revoke the School Admin role through the privileged assertion pool, then
	// prove the already-authenticated runtime connection re-evaluates live RBAC
	// instead of continuing to use a previously authorized permission snapshot.
	if _,err=setupPool.Exec(ctx,`UPDATE principal_roles SET revoked_at=NOW()
		WHERE principal_id=$1 AND role_id=$2 AND revoked_at IS NULL`,actorID,adminRoleID);err!=nil {
		t.Fatalf("revoke fixture School Admin role: %v",err)
	}
	if _,err=NewAcademicRepository(runtimePool).ListStaffSubstitutions(calendarCtx,actorID,schoolID,"2027-01-04","2027-01-04",0);!errors.Is(err,ErrStaffSubstitutionAccessDenied) {
		t.Fatalf("restricted runtime list after live School Admin role revocation error=%v, want ErrStaffSubstitutionAccessDenied",err)
	}
}

// The same fixture also proves historical Cancel/Replace rejection, cross-tenant
// denial, replacement rollback, narrow lifecycle writes, and audit immutability.
// TestStaffSubstitutionRuntimeRoleCanCreatePostgresIntegration proves a real
// CreateStaffSubstitution succeeds through a separate school_runtime connection.
// Only the privileged setup pool creates fixtures/grants and verifies audit output.

// TestStaffSubstitutionRuntimeCreateRequiresAuthenticatedCalendarPostgresIntegration
// proves the restricted runtime create path fails closed before timezone/timetable
// SQL when the authenticated school calendar is absent from context.
func TestStaffSubstitutionRuntimeCreateRequiresAuthenticatedCalendarPostgresIntegration(t *testing.T) {
	if os.Getenv("RUN_POSTGRES_INTEGRATION_TESTS") != "1" {
		t.Skip("set RUN_POSTGRES_INTEGRATION_TESTS=1 to run PostgreSQL integration tests")
	}
	runtimeUser := strings.TrimSpace(os.Getenv("STAFF_SUBSTITUTION_RUNTIME_DB_USER"))
	runtimePassword := os.Getenv("STAFF_SUBSTITUTION_RUNTIME_DB_PASSWORD")
	if runtimeUser != "school_runtime" || runtimePassword == "" {
		t.Skip("calendar-context proof requires the disposable school_runtime credentials")
	}

	_, setupPool, actorUserID := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var actorID, schoolID, adminRoleID int64
	if err := setupPool.QueryRow(ctx, `SELECT principal_id,school_id FROM users WHERE id=$1`, actorUserID).Scan(&actorID, &schoolID); err != nil {
		t.Fatalf("load privileged actor fixture: %v", err)
	}
	if err := setupPool.QueryRow(ctx, `SELECT id FROM roles WHERE school_id=$1 AND role_key='school_admin' AND is_system AND scope_type='school' AND principal_type='staff'`, schoolID).Scan(&adminRoleID); err != nil {
		t.Fatalf("load School Admin role: %v", err)
	}
	registerRuntimeSelectGrantCleanup(t, setupPool, []string{"auth_principals", "users", "schools", "principal_roles", "roles", "role_permissions", "permissions", "role_permission_delegations", "user_permission_overrides", "staff_profiles"})
	if _, err := setupPool.Exec(ctx, `GRANT SELECT ON TABLE auth_principals,users,schools,principal_roles,roles,role_permissions,permissions,role_permission_delegations,user_permission_overrides,staff_profiles TO school_runtime`); err != nil {
		t.Fatalf("grant disposable authorization read surface: %v", err)
	}
	fixtureTx, err := setupPool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin privileged School Admin fixture: %v", err)
	}
	defer func() { _ = fixtureTx.Rollback(ctx) }()
	if _, err := fixtureTx.Exec(ctx, `SET LOCAL session_replication_role=replica`); err != nil {
		t.Fatalf("enable fixture-only role-assignment bypass: %v", err)
	}
	if _, err := fixtureTx.Exec(ctx, `INSERT INTO principal_roles(principal_id,role_id,assigned_by) VALUES($1,$2,$1)`, actorID, adminRoleID); err != nil {
		t.Fatalf("assign fixture School Admin role: %v", err)
	}
	if err := fixtureTx.Commit(ctx); err != nil {
		t.Fatalf("commit School Admin fixture: %v", err)
	}

	runtimePool := newStaffSubstitutionRuntimePool(t, runtimeUser, runtimePassword)
	defer runtimePool.Close()
	var sessionUser, currentUser string
	if err := runtimePool.QueryRow(ctx, `SELECT session_user,current_user`).Scan(&sessionUser, &currentUser); err != nil {
		t.Fatalf("inspect restricted runtime identity: %v", err)
	}
	if sessionUser != "school_runtime" || currentUser != "school_runtime" {
		t.Fatalf("unexpected runtime identity session_user=%q current_user=%q", sessionUser, currentUser)
	}

	_, err = NewAcademicRepository(runtimePool).CreateStaffSubstitution(
		ctx, actorID, schoolID, 1, 1, 2, "2027-01-04", nil, "missing authenticated calendar",
	)
	if !errors.Is(err, ErrSchoolTimezoneNotConfigured) {
		t.Fatalf("CreateStaffSubstitution without authenticated calendar error = %v; want ErrSchoolTimezoneNotConfigured", err)
	}
}
