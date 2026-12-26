-- V152 rollback removes only the additive global lineage layer.
DO $v152_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V152 rollback must run as school_owner; current_user=%',current_user;
  END IF;
END;
$v152_owner_check$;

DROP TRIGGER IF EXISTS trg_guard_timetable_publication_school_lineage_append_only
  ON public.timetable_publication_school_lineage;
DROP FUNCTION IF EXISTS public.reject_timetable_publication_school_lineage_mutation();
DROP TABLE IF EXISTS public.timetable_publication_school_lineage;
