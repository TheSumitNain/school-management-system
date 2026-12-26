-- V177 rollback removes only the withdrawal side-effect trigger. Existing
-- cancellation rows and audit events remain append-only and are never restored.
DO $v177_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V177 down must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v177_owner_check$;

DROP TRIGGER IF EXISTS trg_cancel_future_staff_substitutions_on_timetable_withdrawal
  ON public.timetable_publication_lifecycle_events;
DROP FUNCTION IF EXISTS public.cancel_future_staff_substitutions_on_timetable_withdrawal();

