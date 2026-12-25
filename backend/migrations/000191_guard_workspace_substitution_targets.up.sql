-- V191: explicitly reject substitution records targeting private workspace-child entries.
DO $v191_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V191 must run as school_owner; current_user=%',current_user;
  END IF;
  IF to_regprocedure('public.is_timetable_published_edit_workspace_child(bigint,bigint,bigint)') IS NULL
     OR to_regclass('public.staff_substitutions') IS NULL THEN
    RAISE EXCEPTION 'V191 requires V186 workspace predicate and staff substitution storage';
  END IF;
END;
$v191_owner_check$;

CREATE FUNCTION public.guard_staff_substitution_workspace_target()
RETURNS trigger
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v191_substitution_guard$
DECLARE
  v_year_id BIGINT;
  v_version_id BIGINT;
BEGIN
  SELECT e.academic_year_id,e.timetable_version_id
    INTO v_year_id,v_version_id
    FROM public.timetable_entries e
   WHERE e.id=NEW.timetable_entry_id AND e.school_id=NEW.school_id;
  IF FOUND AND v_version_id IS NOT NULL
     AND public.is_timetable_published_edit_workspace_child(NEW.school_id,v_year_id,v_version_id) THEN
    RAISE EXCEPTION 'Published edit workspace child cannot be a staff substitution target'
      USING ERRCODE='55000';
  END IF;
  RETURN NEW;
END;
$v191_substitution_guard$;

ALTER FUNCTION public.guard_staff_substitution_workspace_target() OWNER TO school_owner;
ALTER FUNCTION public.guard_staff_substitution_workspace_target() SECURITY DEFINER;
ALTER FUNCTION public.guard_staff_substitution_workspace_target() SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.guard_staff_substitution_workspace_target() FROM PUBLIC,school_runtime,school_timetable_publisher;

CREATE TRIGGER trg_guard_staff_substitution_workspace_target
BEFORE INSERT OR UPDATE OF school_id,timetable_entry_id
ON public.staff_substitutions
FOR EACH ROW EXECUTE FUNCTION public.guard_staff_substitution_workspace_target();

DO $v191_assert$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_trigger t
     WHERE t.tgrelid='public.staff_substitutions'::regclass
       AND t.tgname='trg_guard_staff_substitution_workspace_target'
       AND NOT t.tgisinternal AND t.tgenabled='O'
  ) OR has_function_privilege('school_runtime','public.guard_staff_substitution_workspace_target()','EXECUTE')
     OR has_function_privilege('school_timetable_publisher','public.guard_staff_substitution_workspace_target()','EXECUTE') THEN
    RAISE EXCEPTION 'V191 workspace substitution target guard assertions failed';
  END IF;
END;
$v191_assert$;

COMMENT ON FUNCTION public.guard_staff_substitution_workspace_target() IS
'Prevents staff substitution rows from targeting any recurring timetable entry owned by a Published-edit workspace, including expired or closed workspaces.';
