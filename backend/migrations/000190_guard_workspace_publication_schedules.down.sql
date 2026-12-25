-- V190 rollback removes only the schedule-child guard.
DO $v190_down_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V190 down migration must run as school_owner; current_user=%',current_user;
  END IF;
END;
$v190_down_check$;
DROP TRIGGER trg_guard_timetable_workspace_publication_schedule ON public.timetable_publication_schedules;
DROP FUNCTION public.guard_timetable_workspace_publication_schedule();
