DO $v118_down_preflight$
BEGIN
  IF EXISTS (SELECT 1 FROM public.timetable_entries WHERE timetable_version_id IS NOT NULL) THEN
    RAISE EXCEPTION 'V118 rollback refused: versioned timetable entries exist; preserve version ownership and use a forward migration';
  END IF;
END;
$v118_down_preflight$;

DROP TRIGGER IF EXISTS trg_ac_v118_validate_timetable_entry_version_scope ON public.timetable_entries;
DROP FUNCTION IF EXISTS public.guard_v118_timetable_entry_version_scope();
