-- V149 rollback removes only the Auto-publish schedule synchronization.
DO $v149_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V149 rollback must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v149_owner_check$;
DROP TRIGGER IF EXISTS trg_timetable_version_auto_publish_schedule_sync ON public.timetable_versions;
DROP FUNCTION IF EXISTS public.sync_timetable_version_auto_publish_schedule();
