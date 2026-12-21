-- V157 rollback restores the ability to create independently scoped timetable drafts.
DO $v157_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V157 rollback must run as school_owner; current_user=%',current_user;
  END IF;
END;
$v157_owner_check$;
DROP TRIGGER IF EXISTS trg_timetable_version_school_wide_scope_guard ON public.timetable_versions;
DROP FUNCTION public.enforce_v157_school_wide_timetable_scope();
