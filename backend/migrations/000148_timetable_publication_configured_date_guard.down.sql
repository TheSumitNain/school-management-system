-- V148 rollback removes only the publication date-range guard.
DO $v148_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V148 rollback must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v148_owner_check$;
DROP TRIGGER IF EXISTS trg_timetable_publication_configured_date_range ON public.timetable_publications;
DROP FUNCTION IF EXISTS public.enforce_timetable_publication_configured_date_range();
