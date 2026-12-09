-- Runtime database privilege audit (read-only).
-- Run against a disposable or approved target database:
--   psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -v runtime_role=school_runtime -f backend/scripts/audit_runtime_db_privileges.sql
-- This script does not create roles, grant/revoke privileges, or mutate data.

\if :{?runtime_role}
\else
  \echo 'ERROR: supply -v runtime_role=<database_role>'
  \quit 2
\endif

\echo '=== Runtime role attributes ==='
SELECT rolname, rolsuper, rolinherit, rolcreaterole, rolcreatedb,
       rolcanlogin, rolreplication, rolbypassrls
FROM pg_catalog.pg_roles
WHERE rolname = :'runtime_role';

\echo '=== Role memberships (direct grants) ==='
SELECT member.rolname AS member_role,
       granted.rolname AS granted_role,
       am.admin_option,
       am.inherit_option,
       am.set_option
FROM pg_catalog.pg_auth_members am
JOIN pg_catalog.pg_roles member ON member.oid = am.member
JOIN pg_catalog.pg_roles granted ON granted.oid = am.roleid
WHERE member.rolname = :'runtime_role'
ORDER BY granted.rolname;

\echo '=== Schema privileges ==='
SELECT n.nspname AS schema_name,
       pg_catalog.pg_get_userbyid(n.nspowner) AS owner,
       pg_catalog.has_schema_privilege(:'runtime_role', n.oid, 'USAGE') AS can_usage,
       pg_catalog.has_schema_privilege(:'runtime_role', n.oid, 'CREATE') AS can_create
FROM pg_catalog.pg_namespace n
WHERE n.nspname NOT LIKE 'pg_temp_%'
  AND n.nspname NOT LIKE 'pg_toast_temp_%'
  AND n.nspname NOT IN ('information_schema')
ORDER BY n.nspname;

\echo '=== Table, partition, view and foreign-table effective privileges ==='
SELECT n.nspname AS schema_name,
       c.relname AS object_name,
       CASE c.relkind WHEN 'r' THEN 'table' WHEN 'p' THEN 'partitioned_table'
         WHEN 'v' THEN 'view' WHEN 'm' THEN 'materialized_view'
         WHEN 'f' THEN 'foreign_table' ELSE c.relkind::text END AS object_type,
       pg_catalog.pg_get_userbyid(c.relowner) AS owner,
       c.relrowsecurity AS row_security_enabled,
       c.relforcerowsecurity AS row_security_forced,
       pg_catalog.has_table_privilege(:'runtime_role', c.oid, 'SELECT') AS can_select,
       pg_catalog.has_table_privilege(:'runtime_role', c.oid, 'INSERT') AS can_insert,
       pg_catalog.has_table_privilege(:'runtime_role', c.oid, 'UPDATE') AS can_update,
       pg_catalog.has_table_privilege(:'runtime_role', c.oid, 'DELETE') AS can_delete,
       pg_catalog.has_table_privilege(:'runtime_role', c.oid, 'TRUNCATE') AS can_truncate,
       pg_catalog.has_table_privilege(:'runtime_role', c.oid, 'REFERENCES') AS can_references,
       pg_catalog.has_table_privilege(:'runtime_role', c.oid, 'TRIGGER') AS can_trigger
FROM pg_catalog.pg_class c
JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
WHERE c.relkind IN ('r','p','v','m','f')
  AND n.nspname NOT IN ('pg_catalog','information_schema')
  AND n.nspname NOT LIKE 'pg_toast%'
ORDER BY n.nspname, c.relname;

\echo '=== Sequence effective privileges ==='
SELECT n.nspname AS schema_name,
       c.relname AS sequence_name,
       pg_catalog.pg_get_userbyid(c.relowner) AS owner,
       pg_catalog.has_sequence_privilege(:'runtime_role', c.oid, 'USAGE') AS can_usage,
       pg_catalog.has_sequence_privilege(:'runtime_role', c.oid, 'SELECT') AS can_select,
       pg_catalog.has_sequence_privilege(:'runtime_role', c.oid, 'UPDATE') AS can_update
FROM pg_catalog.pg_class c
JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
WHERE c.relkind = 'S'
  AND n.nspname NOT IN ('pg_catalog','information_schema')
ORDER BY n.nspname, c.relname;

\echo '=== Function and procedure execution privileges ==='
SELECT n.nspname AS schema_name,
       p.proname AS routine_name,
       pg_catalog.pg_get_function_identity_arguments(p.oid) AS identity_arguments,
       CASE p.prokind WHEN 'p' THEN 'procedure' ELSE 'function' END AS routine_type,
       pg_catalog.pg_get_userbyid(p.proowner) AS owner,
       p.prosecdef AS security_definer,
       p.proconfig AS function_settings,
       pg_catalog.has_function_privilege(:'runtime_role', p.oid, 'EXECUTE') AS can_execute
FROM pg_catalog.pg_proc p
JOIN pg_catalog.pg_namespace n ON n.oid = p.pronamespace
WHERE n.nspname NOT IN ('pg_catalog','information_schema')
ORDER BY n.nspname, p.proname, identity_arguments;

\echo '=== Trigger-to-function execution inventory ==='
SELECT tn.nspname AS table_schema,
       t.relname AS table_name,
       tr.tgname AS trigger_name,
       pg_catalog.pg_get_triggerdef(tr.oid, true) AS trigger_definition,
       fnn.nspname AS function_schema,
       fn.proname AS function_name,
       pg_catalog.pg_get_userbyid(fn.proowner) AS function_owner,
       fn.prosecdef AS security_definer,
       fn.proconfig AS function_settings,
       pg_catalog.has_function_privilege(:'runtime_role', fn.oid, 'EXECUTE') AS runtime_can_execute_function
FROM pg_catalog.pg_trigger tr
JOIN pg_catalog.pg_class t ON t.oid = tr.tgrelid
JOIN pg_catalog.pg_namespace tn ON tn.oid = t.relnamespace
JOIN pg_catalog.pg_proc fn ON fn.oid = tr.tgfoid
JOIN pg_catalog.pg_namespace fnn ON fnn.oid = fn.pronamespace
WHERE NOT tr.tgisinternal
  AND tn.nspname NOT IN ('pg_catalog','information_schema')
ORDER BY tn.nspname, t.relname, tr.tgname;

\echo '=== Row-level security policies ==='
SELECT schemaname, tablename, policyname, permissive, roles,
       cmd, qual, with_check
FROM pg_catalog.pg_policies
WHERE schemaname NOT IN ('pg_catalog','information_schema')
ORDER BY schemaname, tablename, policyname;

\echo '=== Default privileges ==='
SELECT pg_catalog.pg_get_userbyid(d.defaclrole) AS grantor,
       COALESCE(n.nspname, '<all schemas>') AS schema_name,
       d.defaclobjtype AS object_type,
       x.grantee,
       x.privilege_type,
       x.is_grantable
FROM pg_catalog.pg_default_acl d
LEFT JOIN pg_catalog.pg_namespace n ON n.oid = d.defaclnamespace
CROSS JOIN LATERAL pg_catalog.aclexplode(d.defaclacl) x
WHERE x.grantee = (SELECT oid FROM pg_catalog.pg_roles WHERE rolname = :'runtime_role')
   OR x.grantee = 0
ORDER BY grantor, schema_name, object_type, privilege_type;

\echo '=== Objects owned by runtime role (ownership implies elevated control) ==='
SELECT n.nspname AS schema_name,
       c.relname AS object_name,
       c.relkind AS object_kind
FROM pg_catalog.pg_class c
JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
WHERE c.relowner = (SELECT oid FROM pg_catalog.pg_roles WHERE rolname = :'runtime_role')
UNION ALL
SELECT n.nspname, p.proname || '(' || pg_catalog.pg_get_function_identity_arguments(p.oid) || ')', 'routine'
FROM pg_catalog.pg_proc p
JOIN pg_catalog.pg_namespace n ON n.oid = p.pronamespace
WHERE p.proowner = (SELECT oid FROM pg_catalog.pg_roles WHERE rolname = :'runtime_role')
ORDER BY 1,2,3;
