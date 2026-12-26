-- V195 rollback: remove only the workspace configuration mutation entry point.
DO $v195_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V195 down must run as school_owner; current_user=%',current_user;
  END IF;
  IF EXISTS(SELECT 1 FROM public.timetable_published_edit_workspaces) THEN
    RAISE EXCEPTION 'V195 cannot be rolled back while workspace records exist';
  END IF;
END;
$v195_owner_check$;

DROP FUNCTION public.mutate_timetable_published_edit_workspace_configuration(
  BIGINT,BIGINT,UUID,BIGINT,TEXT,BIGINT,TEXT,INTEGER,SMALLINT,TEXT,BIGINT
);
