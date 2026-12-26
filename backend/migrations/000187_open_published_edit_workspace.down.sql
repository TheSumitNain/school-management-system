-- V187 rollback removes only the workspace-opening entry point.
DO $v187_down_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V187 down migration must run as school_owner; current_user=%',current_user;
  END IF;
END;
$v187_down_check$;
DROP FUNCTION public.open_timetable_published_edit_workspace(BIGINT,BIGINT,BIGINT,BIGINT);
