-- Read-only, fail-closed audit for the dedicated timetable publisher login.
-- Run on a disposable CI database or separately approved deployment target:
--   psql "$DATABASE_URL" -v ON_ERROR_STOP=1 \
--     -v publisher_role=school_timetable_publisher \
--     -v runtime_role=school_runtime \
--     -f backend/scripts/audit_timetable_publisher_db_privileges.sql
-- This script never provisions roles, changes ACLs, or mutates application data.

\set ON_ERROR_STOP on
\if :{?publisher_role}
\else
  \echo 'ERROR: supply -v publisher_role=<dedicated_publisher_role>'
  \quit 2
\endif
\if :{?runtime_role}
\else
  \echo 'ERROR: supply -v runtime_role=<runtime_role>'
  \quit 2
\endif

SELECT set_config('app.audit_publisher_role', :'publisher_role', FALSE);
SELECT set_config('app.audit_runtime_role', :'runtime_role', FALSE);

DO $publisher_audit$
DECLARE
  v_publisher TEXT := current_setting('app.audit_publisher_role');
  v_runtime TEXT := current_setting('app.audit_runtime_role');
  v_publisher_oid OID;
  v_runtime_oid OID;
  v_function OID;
BEGIN
  SELECT oid INTO v_publisher_oid FROM pg_catalog.pg_roles WHERE rolname=v_publisher;
  SELECT oid INTO v_runtime_oid FROM pg_catalog.pg_roles WHERE rolname=v_runtime;
  IF v_publisher_oid IS NULL OR v_runtime_oid IS NULL THEN
    RAISE EXCEPTION 'publisher/runtime role is missing';
  END IF;
  IF session_user <> v_publisher OR current_user <> v_publisher THEN
    RAISE EXCEPTION 'audit must execute as publisher login; session_user=%, current_user=%', session_user, current_user;
  END IF;

  IF EXISTS (
    SELECT 1 FROM pg_catalog.pg_roles
     WHERE oid=v_publisher_oid
       AND (NOT rolcanlogin OR rolsuper OR rolinherit OR rolcreaterole OR rolcreatedb OR rolreplication OR rolbypassrls)
  ) THEN
    RAISE EXCEPTION 'publisher role has a prohibited elevated role attribute';
  END IF;
  IF EXISTS (SELECT 1 FROM pg_catalog.pg_auth_members WHERE member=v_publisher_oid) THEN
    RAISE EXCEPTION 'publisher role has role memberships; expected a standalone login';
  END IF;
  IF pg_catalog.has_schema_privilege(v_publisher,'public','CREATE')
     OR pg_catalog.has_database_privilege(v_publisher,current_database(),'CREATE') THEN
    RAISE EXCEPTION 'publisher role has schema/database CREATE privileges';
  END IF;
  -- PostgreSQL grants TEMP to PUBLIC by default. This audit deliberately does
  -- not revoke that database-wide default; publication SECURITY DEFINER
  -- functions use a fixed search_path and fully-qualified application objects.

  IF pg_catalog.has_table_privilege(v_publisher,'public.timetable_publication_signing_keys','SELECT')
     OR pg_catalog.has_table_privilege(v_publisher,'public.timetable_publication_signing_keys','INSERT')
     OR pg_catalog.has_table_privilege(v_publisher,'public.timetable_publication_signing_keys','UPDATE')
     OR pg_catalog.has_table_privilege(v_publisher,'public.timetable_publication_signing_keys','DELETE')
     OR pg_catalog.has_table_privilege(v_publisher,'public.timetable_publication_assertion_nonces','SELECT')
     OR pg_catalog.has_table_privilege(v_publisher,'public.timetable_publication_assertion_nonces','INSERT')
     OR pg_catalog.has_table_privilege(v_publisher,'public.timetable_publication_assertion_nonces','UPDATE')
     OR pg_catalog.has_table_privilege(v_publisher,'public.timetable_publication_assertion_nonces','DELETE') THEN
    RAISE EXCEPTION 'publisher role has direct access to signing-key or nonce ledger tables';
  END IF;

  IF EXISTS (
    SELECT 1
      FROM pg_catalog.pg_class c
      JOIN pg_catalog.pg_namespace n ON n.oid=c.relnamespace
     WHERE n.nspname='public' AND c.relkind IN ('r','p','v','m','f')
       AND (
         pg_catalog.has_table_privilege(v_publisher,c.oid,'INSERT')
         OR pg_catalog.has_table_privilege(v_publisher,c.oid,'UPDATE')
         OR pg_catalog.has_table_privilege(v_publisher,c.oid,'DELETE')
         OR pg_catalog.has_table_privilege(v_publisher,c.oid,'TRUNCATE')
       )
  ) THEN
    RAISE EXCEPTION 'publisher role has direct table-level DML privileges';
  END IF;

  v_function := pg_catalog.to_regprocedure(
    'public.publish_timetable_version(bigint,bigint,bigint,bigint,date,text,bigint,text,bytea,bytea,timestamp with time zone,bytea)'
  );
  IF v_function IS NULL
     OR NOT pg_catalog.has_function_privilege(v_publisher,v_function,'EXECUTE')
     OR pg_catalog.has_function_privilege(v_runtime,v_function,'EXECUTE') THEN
    RAISE EXCEPTION 'publication wrapper must be executable by publisher and denied to runtime';
  END IF;

  v_function := pg_catalog.to_regprocedure(
    'public.consume_timetable_publication_assertion(text,bytea,bytea,timestamp with time zone,bytea,bigint,bigint,bigint,bigint,date,text,bigint)'
  );
  IF v_function IS NULL OR pg_catalog.has_function_privilege(v_publisher,v_function,'EXECUTE') THEN
    RAISE EXCEPTION 'publisher must not execute assertion-consumption helper directly';
  END IF;

  v_function := pg_catalog.to_regprocedure(
    'public.publish_timetable_version_unverified(bigint,bigint,bigint,bigint,date,text,bigint)'
  );
  IF v_function IS NULL
     OR pg_catalog.has_function_privilege(v_publisher,v_function,'EXECUTE')
     OR pg_catalog.has_function_privilege(v_runtime,v_function,'EXECUTE') THEN
    RAISE EXCEPTION 'unverified publication function must be inaccessible to publisher and runtime';
  END IF;

  IF NOT pg_catalog.has_column_privilege(v_publisher,'public.users','username','SELECT')
     OR pg_catalog.has_column_privilege(v_publisher,'public.users','password_hash','SELECT')
     OR pg_catalog.has_column_privilege(v_publisher,'public.timetable_entries','teacher_principal_id','SELECT')
     OR pg_catalog.has_column_privilege(v_publisher,'public.timetable_entries','teacher_principal_id','UPDATE') THEN
    RAISE EXCEPTION 'publisher least-privilege column-read boundary is invalid';
  END IF;
END;
$publisher_audit$;

SELECT current_database() AS database_name,
       session_user,
       current_user,
       :'publisher_role' AS audited_publisher_role,
       :'runtime_role' AS compared_runtime_role,
       'PASS: publisher identity is standalone, non-elevated, read-only except the SECURITY DEFINER publication wrapper' AS audit_result;
