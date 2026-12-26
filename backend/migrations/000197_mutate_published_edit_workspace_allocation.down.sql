-- V197 down: remove only the workspace allocation mutation entry point.
DO $v197_down_guard$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V197 down must run as school_owner; current_user=%',current_user;
  END IF;
END;
$v197_down_guard$;
DROP FUNCTION IF EXISTS public.mutate_timetable_published_edit_workspace_allocation(BIGINT,BIGINT,UUID,BIGINT,TEXT,BIGINT,BIGINT,BIGINT,BIGINT,BIGINT,BIGINT,SMALLINT,TEXT);
