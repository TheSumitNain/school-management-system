-- V163: allow the dedicated publisher to read academic-year bounds through
-- the narrow SECURITY DEFINER helper used by the publication impact recheck.
DO $v163_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V163 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v163_owner_check$;

DO $v163_grant$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname='school_timetable_publisher') THEN
    GRANT EXECUTE ON FUNCTION public.get_timetable_academic_year_bounds(BIGINT,BIGINT)
      TO school_timetable_publisher;
  END IF;
END;
$v163_grant$;

DO $v163_assert$
BEGIN
  IF NOT has_function_privilege('school_owner',
       'public.get_timetable_academic_year_bounds(bigint,bigint)','EXECUTE') THEN
    RAISE EXCEPTION 'V163 owner must retain academic-year bounds helper execution';
  END IF;
  IF EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname='school_runtime')
     AND NOT has_function_privilege('school_runtime',
       'public.get_timetable_academic_year_bounds(bigint,bigint)','EXECUTE') THEN
    RAISE EXCEPTION 'V163 must preserve runtime academic-year bounds helper execution';
  END IF;
  IF EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname='school_timetable_publisher')
     AND NOT has_function_privilege('school_timetable_publisher',
       'public.get_timetable_academic_year_bounds(bigint,bigint)','EXECUTE') THEN
    RAISE EXCEPTION 'V163 publisher academic-year bounds EXECUTE grant is missing';
  END IF;
  IF has_table_privilege('school_timetable_publisher','public.academic_years','SELECT')
     OR has_table_privilege('school_timetable_publisher','public.academic_years','UPDATE') THEN
    RAISE EXCEPTION 'V163 must not grant direct academic_years access to publisher';
  END IF;
END;
$v163_assert$;

COMMENT ON FUNCTION public.get_timetable_academic_year_bounds(BIGINT,BIGINT) IS
'Returns non-closed academic-year bounds through a narrow SECURITY DEFINER read; runtime and the dedicated timetable publisher receive EXECUTE only.';
