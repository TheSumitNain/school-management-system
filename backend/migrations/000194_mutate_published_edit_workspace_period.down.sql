-- V194 rollback removes only workspace period mutation.
DO $v194_down_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V194 down migration must run as school_owner; current_user=%',current_user;
  END IF;
  IF EXISTS (SELECT 1 FROM public.timetable_published_edit_workspaces) THEN
    RAISE EXCEPTION 'V194 rollback blocked while Published edit workspace records exist';
  END IF;
END;
$v194_down_check$;
DROP FUNCTION public.mutate_timetable_published_edit_workspace_period(BIGINT,BIGINT,UUID,BIGINT,TEXT,BIGINT,BIGINT,INTEGER,TEXT,TEXT,TEXT,BOOLEAN);
