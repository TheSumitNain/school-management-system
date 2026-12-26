-- V143 rollback: remove the pending-schedule scope/date guard.
DO $v143_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V143 rollback must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v143_owner_check$;

DROP TRIGGER IF EXISTS trg_timetable_publication_schedule_scope_date_guard
  ON public.timetable_publication_schedules;
DROP FUNCTION IF EXISTS public.reject_conflicting_timetable_publication_schedule();
