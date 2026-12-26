-- V166 rollback: restore the V165 direct-call boundary. No data is modified.
DO $v166_owner_check$ BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V166 down migration must run as school_owner; current_user=%', current_user;
  END IF;
END; $v166_owner_check$;

DROP FUNCTION IF EXISTS public.delete_school_timetable_version_with_audit(BIGINT, BIGINT, BIGINT);
