-- V142 rollback: remove the audited schedule-cancellation entry point.
DO $v142_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V142 rollback must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v142_owner_check$;

DROP FUNCTION IF EXISTS public.cancel_timetable_publication_schedule(BIGINT,BIGINT,BIGINT);
