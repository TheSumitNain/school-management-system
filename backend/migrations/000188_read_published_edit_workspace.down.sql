-- V188 rollback removes only the opaque workspace snapshot reader.
DO $v188_down_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V188 down migration must run as school_owner; current_user=%',current_user;
  END IF;
  IF EXISTS (SELECT 1 FROM public.timetable_published_edit_workspaces) THEN
    RAISE EXCEPTION 'V188 rollback blocked while Published edit workspace records exist';
  END IF;
END;
$v188_down_check$;
DROP FUNCTION public.read_timetable_published_edit_workspace(BIGINT,BIGINT,UUID);
