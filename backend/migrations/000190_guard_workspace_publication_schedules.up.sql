-- V190: make workspace children ineligible for every schedule-table insertion or retarget.
DO $v190_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V190 must run as school_owner; current_user=%',current_user;
  END IF;
  IF to_regprocedure('public.is_timetable_published_edit_workspace_child(bigint,bigint,bigint)') IS NULL
     OR to_regclass('public.timetable_publication_schedules') IS NULL THEN
    RAISE EXCEPTION 'V190 requires V186 workspace predicate and V140 schedules';
  END IF;
  IF EXISTS (
    SELECT 1 FROM public.timetable_publication_schedules s
    JOIN public.timetable_published_edit_workspaces w
      ON w.school_id=s.school_id AND w.academic_year_id=s.academic_year_id
     AND w.child_version_id=s.timetable_version_id
  ) THEN
    RAISE EXCEPTION 'V190 blocked: a workspace child already has a publication schedule';
  END IF;
END;
$v190_owner_check$;

CREATE FUNCTION public.guard_timetable_workspace_publication_schedule()
RETURNS trigger
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v190_schedule_guard$
BEGIN
  IF NEW.timetable_version_id IS NOT NULL
     AND public.is_timetable_published_edit_workspace_child(
       NEW.school_id,NEW.academic_year_id,NEW.timetable_version_id
     ) THEN
    RAISE EXCEPTION 'Published edit workspace child cannot be scheduled for publication'
      USING ERRCODE='55000';
  END IF;
  RETURN NEW;
END;
$v190_schedule_guard$;

ALTER FUNCTION public.guard_timetable_workspace_publication_schedule() OWNER TO school_owner;
ALTER FUNCTION public.guard_timetable_workspace_publication_schedule() SECURITY DEFINER;
ALTER FUNCTION public.guard_timetable_workspace_publication_schedule() SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.guard_timetable_workspace_publication_schedule() FROM PUBLIC,school_runtime,school_timetable_publisher;

CREATE TRIGGER trg_guard_timetable_workspace_publication_schedule
BEFORE INSERT OR UPDATE OF school_id,academic_year_id,timetable_version_id
ON public.timetable_publication_schedules
FOR EACH ROW EXECUTE FUNCTION public.guard_timetable_workspace_publication_schedule();

DO $v190_assert$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_trigger t
     WHERE t.tgrelid='public.timetable_publication_schedules'::regclass
       AND t.tgname='trg_guard_timetable_workspace_publication_schedule'
       AND NOT t.tgisinternal AND t.tgenabled='O'
  ) OR has_function_privilege('school_runtime','public.guard_timetable_workspace_publication_schedule()','EXECUTE')
     OR has_function_privilege('school_timetable_publisher','public.guard_timetable_workspace_publication_schedule()','EXECUTE') THEN
    RAISE EXCEPTION 'V190 workspace schedule trigger security assertions failed';
  END IF;
END;
$v190_assert$;

COMMENT ON FUNCTION public.guard_timetable_workspace_publication_schedule() IS
'Rejects schedule insertion or retargeting for any version linked to a Published-edit workspace, including expired or closed workspaces.';
