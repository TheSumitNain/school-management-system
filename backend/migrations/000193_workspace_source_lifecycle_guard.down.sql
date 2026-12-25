-- V193 rollback removes only the active workspace-source predicate.
DO $v193_down_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V193 down migration must run as school_owner; current_user=%',current_user;
  END IF;
END;
$v193_down_check$;
DROP FUNCTION public.has_active_timetable_published_edit_workspace_source(BIGINT,BIGINT,BIGINT);
