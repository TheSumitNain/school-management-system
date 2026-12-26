-- V163 rollback: remove only the publisher's helper execution grant.
DO $v163_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V163 down must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v163_owner_check$;

DO $v163_revoke$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname='school_timetable_publisher') THEN
    REVOKE EXECUTE ON FUNCTION public.get_timetable_academic_year_bounds(BIGINT,BIGINT)
      FROM school_timetable_publisher;
  END IF;
END;
$v163_revoke$;
