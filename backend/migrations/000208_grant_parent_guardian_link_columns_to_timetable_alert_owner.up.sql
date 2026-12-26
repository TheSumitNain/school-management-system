BEGIN;

-- parent_guardian_links is a legacy postgres-owned table. The V206
-- SECURITY DEFINER recipient-filter routines are owned by school_owner.
-- A DBA must pre-provision only the columns those routines read:
--   GRANT SELECT (principal_id, guardian_id, school_id, revoked_at)
--     ON TABLE public.parent_guardian_links TO school_owner;
-- Do not grant direct access to school_runtime or school_timetable_publisher.
DO $v208_assert$
DECLARE
  v_column TEXT;
BEGIN
  FOREACH v_column IN ARRAY ARRAY[
    'principal_id',
    'guardian_id',
    'school_id',
    'revoked_at'
  ] LOOP
    IF NOT pg_catalog.has_column_privilege(
      'school_owner',
      'public.parent_guardian_links',
      v_column,
      'SELECT'
    ) THEN
      RAISE EXCEPTION
        'V208 requires DBA pre-provisioning: school_owner needs SELECT on parent_guardian_links.%', v_column;
    END IF;

    IF pg_catalog.has_column_privilege(
      'school_runtime',
      'public.parent_guardian_links',
      v_column,
      'SELECT'
    ) OR pg_catalog.has_column_privilege(
      'school_timetable_publisher',
      'public.parent_guardian_links',
      v_column,
      'SELECT'
    ) THEN
      RAISE EXCEPTION
        'V208 least-privilege violation: runtime/publisher must not have SELECT on parent_guardian_links.%', v_column;
    END IF;
  END LOOP;
END
$v208_assert$;

COMMIT;
