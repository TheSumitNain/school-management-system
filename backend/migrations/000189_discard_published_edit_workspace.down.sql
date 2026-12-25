-- V189 rollback removes only the workspace discard entry point.
DO $v189_down_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V189 down migration must run as school_owner; current_user=%',current_user;
  END IF;
END;
$v189_down_check$;
DROP FUNCTION public.discard_timetable_published_edit_workspace(BIGINT,BIGINT,UUID);
