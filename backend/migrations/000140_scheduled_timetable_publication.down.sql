-- V140 rollback: remove scheduled timetable publication support.
DO $v140_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V140 rollback must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v140_owner_check$;

DROP FUNCTION IF EXISTS public.fail_timetable_publication_schedule(BIGINT,UUID,TEXT);
DROP FUNCTION IF EXISTS public.complete_timetable_publication_schedule(BIGINT,UUID,BIGINT);
DROP FUNCTION IF EXISTS public.claim_due_timetable_publication_schedules(INTEGER);
DROP FUNCTION IF EXISTS public.list_timetable_publication_schedules(BIGINT,BIGINT);
DROP FUNCTION IF EXISTS public.schedule_timetable_version_publication(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT);
DROP TABLE IF EXISTS public.timetable_publication_schedules;
