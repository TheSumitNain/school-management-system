-- Restore the V171 reader boundary: runtime only.
DO $v183_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V183 down migration must run as school_owner; current_user=%',current_user;
  END IF;
END;
$v183_owner_check$;

REVOKE ALL ON FUNCTION public.read_timetable_publication_lifecycle_snapshot(BIGINT)
  FROM school_timetable_publisher;
