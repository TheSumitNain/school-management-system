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

	"github.com/jackc/pgx/v5"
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
	var pgErr *pgx.PgError
	if !errors.As(err,&pgErr) || pgErr.Code!="42501" {
		t.Errorf("%s failed with %v; expected PostgreSQL insufficient_privilege (42501)",label,err)
	}
}

func envOrDefault(key,fallback string) string {
	if value:=strings.TrimSpace(os.Getenv(key));value!="" { return value }
	return fallback
}

var _ = fmt.Sprintf
