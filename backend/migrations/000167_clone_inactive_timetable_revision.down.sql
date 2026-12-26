-- V167 rollback: remove the inactive-publication clone entry point.
DO $v167_owner_check$ BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V167 down migration must run as school_owner; current_user=%', current_user;
  END IF;
END; $v167_owner_check$;
DROP FUNCTION public.create_timetable_revision_from_inactive(BIGINT,BIGINT,BIGINT);
