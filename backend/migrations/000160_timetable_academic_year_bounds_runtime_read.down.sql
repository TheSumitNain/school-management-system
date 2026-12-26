-- V160 rollback: remove the narrow academic-year bounds read function.
DO $v160_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V160 down must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v160_owner_check$;

REVOKE ALL ON FUNCTION public.get_timetable_academic_year_bounds(BIGINT,BIGINT) FROM PUBLIC;
DO $v160_runtime_revoke$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'school_runtime') THEN
    REVOKE EXECUTE ON FUNCTION public.get_timetable_academic_year_bounds(BIGINT,BIGINT) FROM school_runtime;
  END IF;
END;
$v160_runtime_revoke$;
DROP FUNCTION public.get_timetable_academic_year_bounds(BIGINT,BIGINT);
