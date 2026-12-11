package repository

import (
	"context"
	"errors"
	"net"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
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
