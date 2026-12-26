-- V198 down refuses to erase the durable result of any completed Apply.
DO $v198_down_guard$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V198 down must run as school_owner; current_user=%',current_user;
  END IF;
  IF EXISTS (SELECT 1 FROM public.timetable_published_edit_workspaces WHERE state='applied') THEN
    RAISE EXCEPTION 'V198 rollback blocked: applied workspace lifecycle results exist';
  END IF;
END;
$v198_down_guard$;
DROP FUNCTION IF EXISTS public.read_timetable_published_edit_workspace_apply_result(BIGINT,BIGINT,UUID,BIGINT);
DROP FUNCTION IF EXISTS public.complete_timetable_published_edit_workspace_apply(BIGINT,BIGINT,UUID,BIGINT,BIGINT,BIGINT,DATE);
ALTER TABLE public.timetable_published_edit_workspaces
  DROP CONSTRAINT IF EXISTS ck_timetable_edit_workspace_apply_result,
  DROP CONSTRAINT IF EXISTS fk_timetable_edit_workspace_successor_publication,
  DROP CONSTRAINT IF EXISTS fk_timetable_edit_workspace_applied_withdrawal,
  DROP COLUMN IF EXISTS applied_effective_date,
  DROP COLUMN IF EXISTS successor_publication_id,
  DROP COLUMN IF EXISTS applied_withdrawal_event_id;
