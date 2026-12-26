-- V157: prevent creation or editing of independently scoped timetable drafts.
DO $v157_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V157 must run as school_owner; current_user=%',current_user;
  END IF;
END;
$v157_owner_check$;

CREATE OR REPLACE FUNCTION public.enforce_v157_school_wide_timetable_scope()
RETURNS TRIGGER
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v157_scope$
BEGIN
  IF NEW.scope_type IS DISTINCT FROM 'school_default' OR NEW.section_id IS NOT NULL
     OR NEW.day_scope_type IS DISTINCT FROM 'all_week' OR NEW.weekday_mask IS DISTINCT FROM 127 THEN
    RAISE EXCEPTION 'only School Default + All Week timetable versions are supported; include every class and section in one school-wide timetable'
      USING ERRCODE='23514';
  END IF;
  RETURN NEW;
END;
$v157_scope$;

ALTER FUNCTION public.enforce_v157_school_wide_timetable_scope() OWNER TO school_owner;
ALTER FUNCTION public.enforce_v157_school_wide_timetable_scope() SECURITY DEFINER;
ALTER FUNCTION public.enforce_v157_school_wide_timetable_scope() SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.enforce_v157_school_wide_timetable_scope() FROM PUBLIC,school_runtime,school_timetable_publisher;

DROP TRIGGER IF EXISTS trg_timetable_version_school_wide_scope_guard ON public.timetable_versions;
CREATE TRIGGER trg_timetable_version_school_wide_scope_guard
BEFORE INSERT OR UPDATE OF scope_type,section_id,day_scope_type,weekday_mask
ON public.timetable_versions
FOR EACH ROW EXECUTE FUNCTION public.enforce_v157_school_wide_timetable_scope();

DO $v157_assert$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_proc p
     WHERE p.oid='public.enforce_v157_school_wide_timetable_scope()'::regprocedure
       AND p.prosecdef AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
       AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%'
  ) THEN
    RAISE EXCEPTION 'V157 timetable scope guard security boundary is invalid';
  END IF;
  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_trigger t
     WHERE t.tgrelid='public.timetable_versions'::regclass
       AND t.tgname='trg_timetable_version_school_wide_scope_guard'
       AND NOT t.tgisinternal
  ) THEN
    RAISE EXCEPTION 'V157 timetable scope guard trigger is missing';
  END IF;
END;
$v157_assert$;

COMMENT ON FUNCTION public.enforce_v157_school_wide_timetable_scope() IS
'V157: only School Default + All Week timetable versions are supported; all classes and sections belong inside the same version. Existing legacy drafts are not rewritten and must be explicitly converted when edited.';
