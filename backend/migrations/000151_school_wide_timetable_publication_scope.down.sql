-- V151 rollback: remove only the school-wide publication scope guard.
DO $v151_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V151 rollback must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v151_owner_check$;

DROP TRIGGER IF EXISTS trg_guard_school_wide_timetable_publication ON public.timetable_publications;
DROP FUNCTION IF EXISTS public.guard_school_wide_timetable_publication();
