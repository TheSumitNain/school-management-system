-- V160: expose academic-year bounds to runtime through a narrow owner-owned function.
DO $v160_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V160 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v160_owner_check$;

CREATE OR REPLACE FUNCTION public.get_timetable_academic_year_bounds(
  p_academic_year_id BIGINT,
  p_school_id BIGINT
)
RETURNS TABLE(starts_on DATE, ends_on_exclusive DATE)
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $v160_bounds$
  SELECT ay.starts_on, ay.ends_on + 1
    FROM public.academic_years ay
   WHERE ay.id = p_academic_year_id
     AND ay.school_id = p_school_id
     AND ay.status <> 'closed';
$v160_bounds$;

ALTER FUNCTION public.get_timetable_academic_year_bounds(BIGINT,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.get_timetable_academic_year_bounds(BIGINT,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.get_timetable_academic_year_bounds(BIGINT,BIGINT) SET search_path = pg_catalog, public;
REVOKE ALL ON FUNCTION public.get_timetable_academic_year_bounds(BIGINT,BIGINT) FROM PUBLIC;

DO $v160_grants$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'school_runtime') THEN
    GRANT EXECUTE ON FUNCTION public.get_timetable_academic_year_bounds(BIGINT,BIGINT) TO school_runtime;
  END IF;
END;
$v160_grants$;

DO $v160_assert$
DECLARE
  v_ok BOOLEAN;
BEGIN
  SELECT p.prosecdef
         AND pg_catalog.pg_get_userbyid(p.proowner) = 'school_owner'
         AND COALESCE(array_to_string(p.proconfig, ','), '') LIKE '%search_path=pg_catalog, public%'
    INTO v_ok
    FROM pg_catalog.pg_proc p
    JOIN pg_catalog.pg_namespace n ON n.oid = p.pronamespace
   WHERE n.nspname = 'public'
     AND p.proname = 'get_timetable_academic_year_bounds'
     AND p.pronargs = 2;
  IF NOT COALESCE(v_ok, FALSE) THEN
    RAISE EXCEPTION 'V160 academic-year bounds function must be school_owner SECURITY DEFINER with fixed search_path';
  END IF;
  IF EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'school_runtime')
     AND NOT has_function_privilege('school_runtime',
       'public.get_timetable_academic_year_bounds(bigint,bigint)', 'EXECUTE') THEN
    RAISE EXCEPTION 'V160 school_runtime EXECUTE grant is missing';
  END IF;
  IF has_table_privilege('school_runtime', 'public.academic_years', 'SELECT') THEN
    RAISE EXCEPTION 'V160 must not grant direct academic_years SELECT to school_runtime';
  END IF;
END;
$v160_assert$;

COMMENT ON FUNCTION public.get_timetable_academic_year_bounds(BIGINT,BIGINT) IS
'Returns the non-closed academic-year date bounds through a narrow SECURITY DEFINER read; runtime receives EXECUTE only.';
