BEGIN;

-- guardians, student_guardians and students are legacy postgres-owned
-- tables. The V206 SECURITY DEFINER recipient-filter routines are owned
-- by school_owner and read only the columns listed below.
-- A DBA must pre-provision these exact column privileges:
--   GRANT SELECT (id, school_id, status, parent_portal_enabled_at)
--     ON TABLE public.guardians TO school_owner;
--   GRANT SELECT (guardian_id, school_id, student_id, revoked_at)
--     ON TABLE public.student_guardians TO school_owner;
--   GRANT SELECT (id, school_id, status)
--     ON TABLE public.students TO school_owner;
-- Do not grant direct access to school_runtime or school_timetable_publisher.

DO $v209_assert$
DECLARE
  v_item RECORD;
BEGIN
  FOR v_item IN
    SELECT *
    FROM (VALUES
      ('guardians', 'id'),
      ('guardians', 'school_id'),
      ('guardians', 'status'),
      ('guardians', 'parent_portal_enabled_at'),
      ('student_guardians', 'guardian_id'),
      ('student_guardians', 'school_id'),
      ('student_guardians', 'student_id'),
      ('student_guardians', 'revoked_at'),
      ('students', 'id'),
      ('students', 'school_id'),
      ('students', 'status')
    ) AS required_columns(table_name, column_name)
  LOOP
    IF NOT pg_catalog.has_column_privilege(
      'school_owner',
      'public.' || v_item.table_name,
      v_item.column_name,
      'SELECT'
    ) THEN
      RAISE EXCEPTION
        'V209 requires DBA pre-provisioning: school_owner needs SELECT on %.%',
        v_item.table_name, v_item.column_name;
    END IF;

    IF pg_catalog.has_column_privilege(
      'school_runtime',
      'public.' || v_item.table_name,
      v_item.column_name,
      'SELECT'
    ) OR pg_catalog.has_column_privilege(
      'school_timetable_publisher',
      'public.' || v_item.table_name,
      v_item.column_name,
      'SELECT'
    ) THEN
      RAISE EXCEPTION
        'V209 least-privilege violation: runtime/publisher must not have SELECT on %.%',
        v_item.table_name, v_item.column_name;
    END IF;
  END LOOP;
END
$v209_assert$;

COMMIT;
