-- V196 down: remove only the workspace metadata mutation entry point.
DO $v196_down_guard$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V196 down must run as school_owner; current_user=%',current_user;
  END IF;
END;
$v196_down_guard$;

DROP FUNCTION IF EXISTS public.mutate_timetable_published_edit_workspace_metadata(BIGINT,BIGINT,UUID,BIGINT,TEXT,DATE,DATE);
