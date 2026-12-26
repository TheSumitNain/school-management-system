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
  IF EXISTS (
    SELECT 1 FROM pg_catalog.pg_auth_members
     WHERE member=v_publisher_oid OR roleid=v_publisher_oid
  ) THEN
    RAISE EXCEPTION 'publisher role has role memberships in either direction; expected a standalone login';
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
         OR pg_catalog.has_table_privilege(v_publisher,c.oid,'REFERENCES')
         OR pg_catalog.has_table_privilege(v_publisher,c.oid,'TRIGGER')
       )
  ) THEN
    RAISE EXCEPTION 'publisher role has direct table mutation, trigger, or reference privileges';
  END IF;

  IF EXISTS (
    SELECT 1
      FROM pg_catalog.pg_class c
      JOIN pg_catalog.pg_namespace n ON n.oid=c.relnamespace
     WHERE n.nspname='public' AND c.relkind='S'
       AND (
         pg_catalog.has_sequence_privilege(v_publisher,c.oid,'USAGE')
         OR pg_catalog.has_sequence_privilege(v_publisher,c.oid,'SELECT')
         OR pg_catalog.has_sequence_privilege(v_publisher,c.oid,'UPDATE')
       )
  ) THEN
    RAISE EXCEPTION 'publisher role has direct sequence privileges; publication writes must remain inside the SECURITY DEFINER wrapper';
  END IF;

  v_function := pg_catalog.to_regprocedure(
    'public.publish_timetable_version_with_lifecycle(bigint,bigint,bigint,bigint,date,text,bigint,text,bytea,bytea,timestamp with time zone,bytea)'
  );
  IF v_function IS NULL
     OR NOT pg_catalog.has_function_privilege(v_publisher,v_function,'EXECUTE')
     OR pg_catalog.has_function_privilege(v_runtime,v_function,'EXECUTE') THEN
    RAISE EXCEPTION 'signed lifecycle publication wrapper ACL is invalid (function_exists=%, publisher_execute=%, runtime_execute=%)',
      v_function IS NOT NULL,
      CASE WHEN v_function IS NULL THEN FALSE ELSE pg_catalog.has_function_privilege(v_publisher,v_function,'EXECUTE') END,
      CASE WHEN v_function IS NULL THEN FALSE ELSE pg_catalog.has_function_privilege(v_runtime,v_function,'EXECUTE') END;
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

  -- Enforce the complete SELECT allowlist, not a handful of representative
  -- columns. This detects both missing grants and accidental extra exposure.
  IF EXISTS (
    WITH expected(table_name,column_name) AS (
      VALUES
        ('auth_principals','id'),('auth_principals','principal_type'),('auth_principals','status'),
        ('users','principal_id'),('users','school_id'),('users','username'),('users','status'),
        ('schools','id'),('schools','timezone'),('schools','status'),
        ('principal_roles','principal_id'),('principal_roles','role_id'),('principal_roles','revoked_at'),
        ('roles','id'),('roles','school_id'),('roles','scope_type'),('roles','principal_type'),('roles','role_key'),('roles','is_system'),
        ('role_permissions','role_id'),('role_permissions','permission_id'),('role_permissions','delegation_id'),
        ('permissions','id'),('permissions','permission_key'),('permissions','is_active'),
        ('role_permission_delegations','id'),('role_permission_delegations','school_id'),('role_permission_delegations','permission_id'),('role_permission_delegations','can_assign_to_roles'),('role_permission_delegations','can_override_users'),('role_permission_delegations','revoked_at'),
        ('staff_profiles','principal_id'),('staff_profiles','school_id'),('staff_profiles','staff_type'),('staff_profiles','employment_status'),('staff_profiles','employment_end_date'),
        ('user_permission_overrides','principal_id'),('user_permission_overrides','school_id'),('user_permission_overrides','permission_id'),('user_permission_overrides','effect'),('user_permission_overrides','delegation_id'),
        ('academic_years','id'),('academic_years','school_id'),('academic_years','starts_on'),('academic_years','ends_on'),('academic_years','status'),
        ('timetable_versions','id'),('timetable_versions','school_id'),('timetable_versions','academic_year_id'),('timetable_versions','scope_type'),('timetable_versions','section_id'),('timetable_versions','day_scope_type'),('timetable_versions','weekday_mask'),('timetable_versions','priority'),('timetable_versions','name'),('timetable_versions','revision_number'),('timetable_versions','status'),('timetable_versions','legacy_compatibility'),('timetable_versions','source_version_id'),('timetable_versions','created_by_principal_id'),('timetable_versions','updated_by_principal_id'),('timetable_versions','created_at'),('timetable_versions','updated_at'),('timetable_versions','start_date'),('timetable_versions','end_date'),('timetable_versions','auto_publish'),('timetable_versions','school_start_at'),('timetable_versions','school_end_at'),
        ('timetable_publications','id'),('timetable_publications','school_id'),('timetable_publications','academic_year_id'),('timetable_publications','scope_type'),('timetable_publications','section_id'),('timetable_publications','day_scope_type'),('timetable_publications','weekday_mask'),('timetable_publications','priority'),('timetable_publications','timetable_version_id'),('timetable_publications','effective_from'),('timetable_publications','supersedes_publication_id'),
        ('timetable_publication_school_lineage','publication_id'),('timetable_publication_school_lineage','school_id'),('timetable_publication_school_lineage','predecessor_publication_id'),('timetable_publication_school_lineage','effective_from'),('timetable_publication_school_lineage','created_at'),
        ('sections','id'),('sections','school_id'),('sections','academic_year_id'),('sections','display_order'),('sections','name'),('sections','class_id'),
        ('classes','id'),('classes','school_id'),('classes','name'),
        ('subjects','id'),('subjects','school_id'),('subjects','name'),
        ('timetable_periods','id'),('timetable_periods','school_id'),('timetable_periods','academic_year_id'),('timetable_periods','period_number'),('timetable_periods','name'),('timetable_periods','starts_at'),('timetable_periods','ends_at'),
        ('timetable_entries','id'),('timetable_entries','school_id'),('timetable_entries','academic_year_id'),('timetable_entries','section_id'),('timetable_entries','subject_id'),('timetable_entries','teacher_principal_id'),('timetable_entries','teacher_subject_assignment_id'),('timetable_entries','period_id'),('timetable_entries','day_of_week'),('timetable_entries','room'),('timetable_entries','created_by_principal_id'),('timetable_entries','updated_by_principal_id'),('timetable_entries','created_at'),('timetable_entries','updated_at'),('timetable_entries','timetable_version_id'),
        ('teacher_subject_assignments','id'),('teacher_subject_assignments','school_id'),('teacher_subject_assignments','academic_year_id'),('teacher_subject_assignments','section_id'),('teacher_subject_assignments','subject_id'),('teacher_subject_assignments','teacher_principal_id'),('teacher_subject_assignments','revoked_at'),('teacher_subject_assignments','effective_from'),('teacher_subject_assignments','effective_to'),
        ('staff_substitutions','id'),('staff_substitutions','school_id'),('staff_substitutions','timetable_entry_id'),('staff_substitutions','cover_date'),('staff_substitutions','status'),
        ('staff_substitution_uncovered_periods','id'),('staff_substitution_uncovered_periods','school_id'),('staff_substitution_uncovered_periods','timetable_entry_id'),('staff_substitution_uncovered_periods','cover_date'),('staff_substitution_uncovered_periods','status')
    ),
    actual_columns AS (
      SELECT c.oid AS relation_oid, c.relname AS table_name, a.attname AS column_name
        FROM pg_catalog.pg_class c
        JOIN pg_catalog.pg_namespace n ON n.oid=c.relnamespace
        JOIN pg_catalog.pg_attribute a ON a.attrelid=c.oid
       WHERE n.nspname='public' AND c.relkind IN ('r','p','v','m','f')
         AND a.attnum>0 AND NOT a.attisdropped
    )
    SELECT 1 FROM actual_columns a
    LEFT JOIN expected e USING (table_name,column_name)
    WHERE pg_catalog.has_column_privilege(v_publisher,a.relation_oid,a.column_name,'SELECT')
      IS DISTINCT FROM (e.table_name IS NOT NULL)
  ) OR EXISTS (
    WITH expected(table_name,column_name) AS (
      VALUES
        ('auth_principals','id'),('auth_principals','principal_type'),('auth_principals','status'),
        ('users','principal_id'),('users','school_id'),('users','username'),('users','status'),
        ('schools','id'),('schools','timezone'),('schools','status'),
        ('principal_roles','principal_id'),('principal_roles','role_id'),('principal_roles','revoked_at'),
        ('roles','id'),('roles','school_id'),('roles','scope_type'),('roles','principal_type'),('roles','role_key'),('roles','is_system'),
        ('role_permissions','role_id'),('role_permissions','permission_id'),('role_permissions','delegation_id'),
        ('permissions','id'),('permissions','permission_key'),('permissions','is_active'),
        ('role_permission_delegations','id'),('role_permission_delegations','school_id'),('role_permission_delegations','permission_id'),('role_permission_delegations','can_assign_to_roles'),('role_permission_delegations','can_override_users'),('role_permission_delegations','revoked_at'),
        ('staff_profiles','principal_id'),('staff_profiles','school_id'),('staff_profiles','staff_type'),('staff_profiles','employment_status'),('staff_profiles','employment_end_date'),
        ('user_permission_overrides','principal_id'),('user_permission_overrides','school_id'),('user_permission_overrides','permission_id'),('user_permission_overrides','effect'),('user_permission_overrides','delegation_id'),
        ('academic_years','id'),('academic_years','school_id'),('academic_years','starts_on'),('academic_years','ends_on'),('academic_years','status'),
        ('timetable_versions','id'),('timetable_versions','school_id'),('timetable_versions','academic_year_id'),('timetable_versions','scope_type'),('timetable_versions','section_id'),('timetable_versions','day_scope_type'),('timetable_versions','weekday_mask'),('timetable_versions','priority'),('timetable_versions','name'),('timetable_versions','revision_number'),('timetable_versions','status'),('timetable_versions','legacy_compatibility'),('timetable_versions','source_version_id'),('timetable_versions','created_by_principal_id'),('timetable_versions','updated_by_principal_id'),('timetable_versions','created_at'),('timetable_versions','updated_at'),('timetable_versions','start_date'),('timetable_versions','end_date'),('timetable_versions','auto_publish'),('timetable_versions','school_start_at'),('timetable_versions','school_end_at'),
        ('timetable_publications','id'),('timetable_publications','school_id'),('timetable_publications','academic_year_id'),('timetable_publications','scope_type'),('timetable_publications','section_id'),('timetable_publications','day_scope_type'),('timetable_publications','weekday_mask'),('timetable_publications','priority'),('timetable_publications','timetable_version_id'),('timetable_publications','effective_from'),('timetable_publications','supersedes_publication_id'),
        ('timetable_publication_school_lineage','publication_id'),('timetable_publication_school_lineage','school_id'),('timetable_publication_school_lineage','predecessor_publication_id'),('timetable_publication_school_lineage','effective_from'),('timetable_publication_school_lineage','created_at'),
        ('sections','id'),('sections','school_id'),('sections','academic_year_id'),('sections','display_order'),('sections','name'),('sections','class_id'),
        ('classes','id'),('classes','school_id'),('classes','name'),
        ('subjects','id'),('subjects','school_id'),('subjects','name'),
        ('timetable_periods','id'),('timetable_periods','school_id'),('timetable_periods','academic_year_id'),('timetable_periods','period_number'),('timetable_periods','name'),('timetable_periods','starts_at'),('timetable_periods','ends_at'),
        ('timetable_entries','id'),('timetable_entries','school_id'),('timetable_entries','academic_year_id'),('timetable_entries','section_id'),('timetable_entries','subject_id'),('timetable_entries','teacher_principal_id'),('timetable_entries','teacher_subject_assignment_id'),('timetable_entries','period_id'),('timetable_entries','day_of_week'),('timetable_entries','room'),('timetable_entries','created_by_principal_id'),('timetable_entries','updated_by_principal_id'),('timetable_entries','created_at'),('timetable_entries','updated_at'),('timetable_entries','timetable_version_id'),
        ('teacher_subject_assignments','id'),('teacher_subject_assignments','school_id'),('teacher_subject_assignments','academic_year_id'),('teacher_subject_assignments','section_id'),('teacher_subject_assignments','subject_id'),('teacher_subject_assignments','teacher_principal_id'),('teacher_subject_assignments','revoked_at'),('teacher_subject_assignments','effective_from'),('teacher_subject_assignments','effective_to'),
        ('staff_substitutions','id'),('staff_substitutions','school_id'),('staff_substitutions','timetable_entry_id'),('staff_substitutions','cover_date'),('staff_substitutions','status'),
        ('staff_substitution_uncovered_periods','id'),('staff_substitution_uncovered_periods','school_id'),('staff_substitution_uncovered_periods','timetable_entry_id'),('staff_substitution_uncovered_periods','cover_date'),('staff_substitution_uncovered_periods','status')
    )
    SELECT 1 FROM expected e
    WHERE NOT EXISTS (
      SELECT 1 FROM pg_catalog.pg_class c
      JOIN pg_catalog.pg_namespace n ON n.oid=c.relnamespace
      JOIN pg_catalog.pg_attribute a ON a.attrelid=c.oid
      WHERE n.nspname='public' AND c.relname=e.table_name
        AND a.attname=e.column_name AND a.attnum>0 AND NOT a.attisdropped
    )
  ) THEN
    RAISE EXCEPTION 'publisher effective SELECT privileges do not exactly match the approved column allowlist';
  END IF;
  -- Column-level grants are independent of table-level grants in PostgreSQL.
  -- Check every live column so an UPDATE/INSERT/REFERENCES grant cannot hide
  -- outside the narrow SELECT allowlist.
  IF EXISTS (
    SELECT 1
      FROM pg_catalog.pg_class c
      JOIN pg_catalog.pg_namespace n ON n.oid=c.relnamespace
      JOIN pg_catalog.pg_attribute a ON a.attrelid=c.oid
     WHERE n.nspname='public' AND c.relkind IN ('r','p','v','m','f')
       AND a.attnum>0 AND NOT a.attisdropped
       AND (
         pg_catalog.has_column_privilege(v_publisher,c.oid,a.attname,'INSERT')
         OR pg_catalog.has_column_privilege(v_publisher,c.oid,a.attname,'UPDATE')
         OR pg_catalog.has_column_privilege(v_publisher,c.oid,a.attname,'REFERENCES')
       )
  ) THEN
    RAISE EXCEPTION 'publisher role has direct column-level mutation or reference privileges';
  END IF;
END;
$publisher_audit$;

SELECT current_database() AS database_name,
       session_user,
       current_user,
       :'publisher_role' AS audited_publisher_role,
       :'runtime_role' AS compared_runtime_role,
       'PASS: publisher identity is standalone, non-elevated, read-only except the SECURITY DEFINER publication wrapper' AS audit_result;
