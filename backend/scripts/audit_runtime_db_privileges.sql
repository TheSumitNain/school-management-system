-- Runtime database privilege audit (read-only).
-- Run against a disposable or approved target database:
--   psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -v runtime_role=school_runtime -f backend/scripts/audit_runtime_db_privileges.sql
-- This script does not create roles, grant/revoke privileges, or mutate data.

\if :{?runtime_role}
\else
  \echo 'ERROR: supply -v runtime_role=<database_role>'
  \quit 2
\endif

\echo '=== Actual connected session identity (capture from this exact connection) ==='
SELECT current_database() AS database_name,
       session_user,
       current_user,
       current_setting('role') AS active_role_setting,
       current_setting('search_path') AS search_path,
       current_schema() AS current_schema,
       current_setting('application_name', true) AS application_name,
       current_timestamp AS captured_at;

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
       pg_catalog.has_function_privilege(:'runtime_role', fn.oid, 'EXECUTE') AS role_has_execute_acl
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


\echo '=== Current database privileges and ownership ==='
SELECT d.datname AS database_name,
       pg_catalog.pg_get_userbyid(d.datdba) AS database_owner,
       pg_catalog.has_database_privilege(:'runtime_role', d.oid, 'CONNECT') AS can_connect,
       pg_catalog.has_database_privilege(:'runtime_role', d.oid, 'CREATE') AS can_create,
       pg_catalog.has_database_privilege(:'runtime_role', d.oid, 'TEMP') AS can_temp,
       d.datacl AS database_acl
FROM pg_catalog.pg_database d
WHERE d.datname = current_database();

\echo '=== Column-level effective privileges ==='
SELECT n.nspname AS schema_name,
       c.relname AS relation_name,
       a.attname AS column_name,
       pg_catalog.has_column_privilege(:'runtime_role', c.oid, a.attnum, 'SELECT') AS can_select,
       pg_catalog.has_column_privilege(:'runtime_role', c.oid, a.attnum, 'INSERT') AS can_insert,
       pg_catalog.has_column_privilege(:'runtime_role', c.oid, a.attnum, 'UPDATE') AS can_update,
       pg_catalog.has_column_privilege(:'runtime_role', c.oid, a.attnum, 'REFERENCES') AS can_references
FROM pg_catalog.pg_attribute a
JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
WHERE a.attnum > 0
  AND NOT a.attisdropped
  AND c.relkind IN ('r','p','v','m','f')
  AND n.nspname NOT IN ('pg_catalog','information_schema')
  AND n.nspname NOT LIKE 'pg_toast%'
ORDER BY n.nspname, c.relname, a.attnum;

\echo '=== Schema ownership and effective schema privileges ==='
SELECT n.nspname AS schema_name,
       pg_catalog.pg_get_userbyid(n.nspowner) AS owner,
       (n.nspowner = (SELECT oid FROM pg_catalog.pg_roles WHERE rolname = :'runtime_role')) AS directly_owned_by_runtime,
       pg_catalog.has_schema_privilege(:'runtime_role', n.oid, 'USAGE') AS can_usage,
       pg_catalog.has_schema_privilege(:'runtime_role', n.oid, 'CREATE') AS can_create
FROM pg_catalog.pg_namespace n
WHERE n.nspname NOT LIKE 'pg_temp_%'
  AND n.nspname NOT LIKE 'pg_toast_temp_%'
  AND n.nspname NOT IN ('information_schema')
ORDER BY n.nspname;

\echo '=== Transitive role membership and SET ROLE reachability ==='
WITH RECURSIVE membership_paths AS (
    SELECT am.member AS origin_oid,
           am.roleid AS reached_oid,
           ARRAY[am.member, am.roleid]::oid[] AS oid_path,
           ARRAY[member.rolname, granted.rolname]::text[] AS role_path,
           am.inherit_option AS inherits_privileges,
           am.set_option AS can_set_role,
           1 AS depth
    FROM pg_catalog.pg_auth_members am
    JOIN pg_catalog.pg_roles member ON member.oid = am.member
    JOIN pg_catalog.pg_roles granted ON granted.oid = am.roleid
    WHERE member.rolname = :'runtime_role'
  UNION ALL
    SELECT mp.origin_oid,
           am.roleid,
           mp.oid_path || am.roleid,
           mp.role_path || granted.rolname,
           mp.inherits_privileges AND am.inherit_option,
           mp.can_set_role AND am.set_option,
           mp.depth + 1
    FROM membership_paths mp
    JOIN pg_catalog.pg_auth_members am ON am.member = mp.reached_oid
    JOIN pg_catalog.pg_roles granted ON granted.oid = am.roleid
    WHERE NOT am.roleid = ANY(mp.oid_path)
      AND mp.depth < 32
)
SELECT role_path,
       depth,
       inherits_privileges AS inherited_privilege_path,
       can_set_role AS set_role_path_reachable
FROM membership_paths
ORDER BY depth, role_path;



\echo '=== Timetable publication SECURITY DEFINER boundary (read-only drift checks) ==='
WITH target AS (
    SELECT pg_catalog.to_regprocedure(
        'public.publish_timetable_version_with_lifecycle(bigint,bigint,bigint,bigint,date,text,bigint,text,bytea,bytea,timestamp with time zone,bytea)'
    ) AS function_oid
),
publication_function AS (
    SELECT p.*,
           EXISTS (
               SELECT 1
               FROM pg_catalog.aclexplode(
                   COALESCE(p.proacl, pg_catalog.acldefault('f', p.proowner))
               ) acl
               WHERE acl.grantee = 0
                 AND acl.privilege_type = 'EXECUTE'
           ) AS public_can_execute
    FROM target t
    LEFT JOIN pg_catalog.pg_proc p ON p.oid = t.function_oid
)
SELECT :'runtime_role' AS audited_role,
       COALESCE(pg_catalog.pg_get_userbyid(proowner), '<function not installed>') AS function_owner,
       COALESCE(prosecdef, FALSE) AS security_definer,
       COALESCE(proconfig @> ARRAY['search_path=pg_catalog, public']::text[], FALSE) AS pinned_search_path,
       COALESCE(public_can_execute, FALSE) AS public_can_execute,
       COALESCE(pg_catalog.has_function_privilege(:'runtime_role', oid, 'EXECUTE'), FALSE) AS runtime_can_execute,
       CASE
         WHEN oid IS NULL THEN 'NOT_INSTALLED'
         WHEN NOT prosecdef THEN 'REVIEW_REQUIRED: publication function is not SECURITY DEFINER'
         WHEN pg_catalog.pg_get_userbyid(proowner) <> 'school_owner'
           THEN 'REVIEW_REQUIRED: publication function owner is not school_owner'
         WHEN NOT (proconfig @> ARRAY['search_path=pg_catalog, public']::text[])
           THEN 'REVIEW_REQUIRED: publication function search_path is not pinned'
         WHEN public_can_execute THEN 'REVIEW_REQUIRED: PUBLIC can execute publication function'
         WHEN pg_catalog.has_function_privilege(:'runtime_role', oid, 'EXECUTE')
           THEN 'REVIEW_REQUIRED: audited role can directly invoke publication SECURITY DEFINER function'
         ELSE 'RESTRICTED: owner, SECURITY DEFINER, search_path, PUBLIC ACL and audited-role boundary verified'
       END AS publication_security_boundary
FROM publication_function;



\echo '=== Timetable publication SECURITY DEFINER owner attributes ==='
WITH publication_owner AS (
    SELECT pg_catalog.pg_get_userbyid(p.proowner) AS role_name
    FROM pg_catalog.pg_proc p
    WHERE p.oid = pg_catalog.to_regprocedure(
        'public.publish_timetable_version_with_lifecycle(bigint,bigint,bigint,bigint,date,text,bigint,text,bytea,bytea,timestamp with time zone,bytea)'
    )
)
SELECT po.role_name AS definer_role,
       r.rolsuper,
       r.rolinherit,
       r.rolcreaterole,
       r.rolcreatedb,
       r.rolcanlogin,
       r.rolreplication,
       r.rolbypassrls
FROM publication_owner po
JOIN pg_catalog.pg_roles r ON r.rolname = po.role_name;

\echo '=== Publication definer role membership and SET ROLE reachability ==='
WITH RECURSIVE publication_owner AS (
    SELECT p.proowner AS owner_oid,
           pg_catalog.pg_get_userbyid(p.proowner) AS role_name
    FROM pg_catalog.pg_proc p
    WHERE p.oid = pg_catalog.to_regprocedure(
        'public.publish_timetable_version_with_lifecycle(bigint,bigint,bigint,bigint,date,text,bigint,text,bytea,bytea,timestamp with time zone,bytea)'
    )
), membership_paths AS (
    SELECT am.member AS origin_oid,
           am.roleid AS reached_oid,
           ARRAY[am.member, am.roleid]::oid[] AS oid_path,
           ARRAY[member.rolname, granted.rolname]::text[] AS role_path,
           am.inherit_option AS inherits_privileges,
           am.set_option AS can_set_role,
           1 AS depth
    FROM publication_owner po
    JOIN pg_catalog.pg_auth_members am ON am.member = po.owner_oid
    JOIN pg_catalog.pg_roles member ON member.oid = am.member
    JOIN pg_catalog.pg_roles granted ON granted.oid = am.roleid
  UNION ALL
    SELECT mp.origin_oid,
           am.roleid,
           mp.oid_path || am.roleid,
           mp.role_path || granted.rolname,
           mp.inherits_privileges AND am.inherit_option,
           mp.can_set_role AND am.set_option,
           mp.depth + 1
    FROM membership_paths mp
    JOIN pg_catalog.pg_auth_members am ON am.member = mp.reached_oid
    JOIN pg_catalog.pg_roles granted ON granted.oid = am.roleid
    WHERE NOT am.roleid = ANY(mp.oid_path)
      AND mp.depth < 32
)
SELECT po.role_name AS definer_role,
       mp.role_path,
       mp.depth,
       mp.inherits_privileges AS inherited_privilege_path,
       mp.can_set_role AS set_role_path_reachable
FROM publication_owner po
LEFT JOIN membership_paths mp ON TRUE
ORDER BY mp.depth NULLS FIRST, mp.role_path;

\echo '=== Timetable publication table RLS catalog state ==='
SELECT n.nspname AS schema_name,
       c.relname AS table_name,
       pg_catalog.pg_get_userbyid(c.relowner) AS table_owner,
       c.relrowsecurity AS row_security_enabled,
       c.relforcerowsecurity AS row_security_forced,
       pg_catalog.has_table_privilege(
           pg_catalog.pg_get_userbyid(p.proowner), c.oid, 'SELECT'
       ) AS definer_can_select,
       pg_catalog.has_table_privilege(
           pg_catalog.pg_get_userbyid(p.proowner), c.oid, 'INSERT'
       ) AS definer_can_insert,
       pg_catalog.has_table_privilege(
           pg_catalog.pg_get_userbyid(p.proowner), c.oid, 'UPDATE'
       ) AS definer_can_update,
       pg_catalog.has_table_privilege(
           pg_catalog.pg_get_userbyid(p.proowner), c.oid, 'DELETE'
       ) AS definer_can_delete
FROM pg_catalog.pg_class c
JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
JOIN pg_catalog.pg_proc p ON p.oid = pg_catalog.to_regprocedure(
    'public.publish_timetable_version_with_lifecycle(bigint,bigint,bigint,bigint,date,text,bigint,text,bytea,bytea,timestamp with time zone,bytea)'
)
WHERE n.nspname = 'public'
  AND c.relname IN ('timetable_versions', 'timetable_publications', 'timetable_publication_signing_keys', 'timetable_publication_assertion_nonces')
ORDER BY c.relname;

\echo '=== Timetable publication table RLS policies ==='
SELECT schemaname, tablename, policyname, permissive, roles,
       cmd, qual, with_check
FROM pg_catalog.pg_policies
WHERE schemaname = 'public'
  AND tablename IN ('timetable_versions', 'timetable_publications', 'timetable_publication_signing_keys', 'timetable_publication_assertion_nonces')
ORDER BY tablename, policyname;


\echo '=== Dedicated timetable publisher execution boundary ==='
SELECT r.rolname AS audited_role,
       pg_catalog.has_function_privilege(
         r.rolname,
         'public.publish_timetable_version_with_lifecycle(bigint,bigint,bigint,bigint,date,text,bigint,text,bytea,bytea,timestamp with time zone,bytea)',
         'EXECUTE'
       ) AS can_execute_signed_publication,
       pg_catalog.has_function_privilege(
         r.rolname,
         'public.publish_timetable_version_unverified(bigint,bigint,bigint,bigint,date,text,bigint)',
         'EXECUTE'
       ) AS can_execute_unverified_writer,
       pg_catalog.has_function_privilege(
         r.rolname,
         'public.consume_timetable_publication_assertion(text,bytea,bytea,timestamp with time zone,bytea,bigint,bigint,bigint,bigint,date,text,bigint)',
         'EXECUTE'
       ) AS can_execute_assertion_verifier,
       pg_catalog.has_table_privilege(r.rolname,'public.timetable_publication_signing_keys','SELECT') AS can_read_key_registry,
       pg_catalog.has_table_privilege(r.rolname,'public.timetable_publication_assertion_nonces','SELECT') AS can_read_nonce_ledger,
       pg_catalog.has_table_privilege(r.rolname,'public.timetable_publication_assertion_nonces','INSERT') AS can_insert_nonce_ledger
FROM pg_catalog.pg_roles r
WHERE r.rolname IN (:'runtime_role','school_timetable_publisher')
ORDER BY r.rolname;


\echo '=== Dedicated publisher role attributes (read-only) ==='
SELECT rolname, rolsuper, rolinherit, rolcreaterole, rolcreatedb,
       rolcanlogin, rolreplication, rolbypassrls
FROM pg_catalog.pg_roles
WHERE rolname='school_timetable_publisher';

\echo '=== Dedicated publisher direct role memberships (read-only) ==='
SELECT member.rolname AS member_role, granted.rolname AS granted_role,
       am.admin_option, am.inherit_option, am.set_option
FROM pg_catalog.pg_auth_members am
JOIN pg_catalog.pg_roles member ON member.oid=am.member
JOIN pg_catalog.pg_roles granted ON granted.oid=am.roleid
WHERE member.rolname='school_timetable_publisher'
ORDER BY granted.rolname;

\echo '=== Dedicated publisher transitive membership and SET ROLE reachability (read-only) ==='
WITH RECURSIVE publisher AS (
  SELECT oid FROM pg_catalog.pg_roles WHERE rolname='school_timetable_publisher'
), paths AS (
  SELECT am.member AS origin_oid, am.roleid AS reached_oid,
         ARRAY[am.member,am.roleid]::oid[] AS oid_path,
         ARRAY[member.rolname,granted.rolname]::text[] AS role_path,
         am.inherit_option AS inherits_privileges,
         am.set_option AS can_set_role, 1 AS depth
  FROM publisher p
  JOIN pg_catalog.pg_auth_members am ON am.member=p.oid
  JOIN pg_catalog.pg_roles member ON member.oid=am.member
  JOIN pg_catalog.pg_roles granted ON granted.oid=am.roleid
  UNION ALL
  SELECT paths.origin_oid,am.roleid,paths.oid_path||am.roleid,
         paths.role_path||granted.rolname,
         paths.inherits_privileges AND am.inherit_option,
         paths.can_set_role AND am.set_option,paths.depth+1
  FROM paths
  JOIN pg_catalog.pg_auth_members am ON am.member=paths.reached_oid
  JOIN pg_catalog.pg_roles granted ON granted.oid=am.roleid
  WHERE NOT am.roleid=ANY(paths.oid_path) AND paths.depth<32
)
SELECT role_path,depth,inherits_privileges AS inherited_privilege_path,
       can_set_role AS set_role_path_reachable
FROM paths
ORDER BY depth,role_path;

\echo '=== Dedicated publisher schema create boundary (read-only) ==='
SELECT n.nspname AS schema_name,
       pg_catalog.has_schema_privilege('school_timetable_publisher',n.oid,'USAGE') AS can_usage,
       pg_catalog.has_schema_privilege('school_timetable_publisher',n.oid,'CREATE') AS can_create
FROM pg_catalog.pg_namespace n
WHERE n.nspname='public';

\echo '=== Dedicated publisher effective table DML boundary (read-only) ==='
SELECT c.relname AS table_name,
       pg_catalog.has_table_privilege('school_timetable_publisher',c.oid,'SELECT') AS table_select,
       pg_catalog.has_table_privilege('school_timetable_publisher',c.oid,'INSERT') AS can_insert,
       pg_catalog.has_table_privilege('school_timetable_publisher',c.oid,'UPDATE') AS can_update,
       pg_catalog.has_table_privilege('school_timetable_publisher',c.oid,'DELETE') AS can_delete,
       pg_catalog.has_table_privilege('school_timetable_publisher',c.oid,'TRUNCATE') AS can_truncate,
       pg_catalog.has_table_privilege('school_timetable_publisher',c.oid,'REFERENCES') AS can_references,
       pg_catalog.has_table_privilege('school_timetable_publisher',c.oid,'TRIGGER') AS can_trigger
FROM pg_catalog.pg_class c
JOIN pg_catalog.pg_namespace n ON n.oid=c.relnamespace
WHERE n.nspname='public' AND c.relkind IN ('r','p','v','m','f')
ORDER BY c.relname;

\echo '=== Dedicated publisher column-level SELECT grants (read-only) ==='
SELECT table_name,column_name,privilege_type,grantor,grantee
FROM information_schema.column_privileges
WHERE table_schema='public' AND grantee='school_timetable_publisher'
ORDER BY table_name,column_name,privilege_type;

\echo '=== Dedicated publisher effective sequence privileges (read-only) ==='
SELECT c.relname AS sequence_name,
       pg_catalog.has_sequence_privilege('school_timetable_publisher',c.oid,'USAGE') AS can_usage,
       pg_catalog.has_sequence_privilege('school_timetable_publisher',c.oid,'SELECT') AS can_select,
       pg_catalog.has_sequence_privilege('school_timetable_publisher',c.oid,'UPDATE') AS can_update
FROM pg_catalog.pg_class c
JOIN pg_catalog.pg_namespace n ON n.oid=c.relnamespace
WHERE n.nspname='public' AND c.relkind='S'
ORDER BY c.relname;

\echo '=== Dedicated publisher function execution boundary (read-only) ==='
SELECT p.oid::regprocedure AS function_signature,
       pg_catalog.pg_get_userbyid(p.proowner) AS function_owner,
       p.prosecdef AS security_definer,
       pg_catalog.has_function_privilege('school_timetable_publisher',p.oid,'EXECUTE') AS publisher_can_execute,
       pg_catalog.has_function_privilege('school_runtime',p.oid,'EXECUTE') AS runtime_can_execute,
       EXISTS (
         SELECT 1 FROM pg_catalog.aclexplode(COALESCE(p.proacl,pg_catalog.acldefault('f',p.proowner))) acl
         WHERE acl.grantee=0 AND acl.privilege_type='EXECUTE'
       ) AS public_can_execute
FROM pg_catalog.pg_proc p
JOIN pg_catalog.pg_namespace n ON n.oid=p.pronamespace
WHERE n.nspname='public'
  AND p.proname IN (
    'publish_timetable_version',
    'publish_timetable_version_unverified',
    'consume_timetable_publication_assertion',
    'lock_school_timezone_row',
    'get_timetable_version_readiness'
  )
ORDER BY p.proname,p.oid::regprocedure::text;
