-- V200 down removes only the dedicated deferred-status withdrawal path.
DO $v200_down_guard$
BEGIN
  IF current_user<>'school_owner' THEN
    RAISE EXCEPTION 'V200 down must run as school_owner; current_user=%',current_user;
  END IF;
  IF EXISTS (SELECT 1 FROM public.timetable_published_edit_workspaces WHERE state='applied') THEN
    RAISE EXCEPTION 'V200 rollback blocked after a workspace Apply may have used deferred source withdrawal';
  END IF;
END;
$v200_down_guard$;
DROP FUNCTION IF EXISTS public.withdraw_timetable_publication_for_workspace_apply(TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA,BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT,UUID,BIGINT);
