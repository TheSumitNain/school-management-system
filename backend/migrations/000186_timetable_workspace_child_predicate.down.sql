-- V186 rollback removes only the narrow runtime predicate.
DO $v186_down_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V186 down migration must run as school_owner; current_user=%',current_user;
  END IF;
  IF EXISTS (SELECT 1 FROM public.timetable_published_edit_workspaces) THEN
    RAISE EXCEPTION 'V186 rollback blocked while Published edit workspace records exist';
  END IF;
END;
$v186_down_check$;
DROP FUNCTION public.is_timetable_published_edit_workspace_child(BIGINT,BIGINT,BIGINT);
