-- V192 rollback restores the generic writer definitions only when no workspace tombstones exist.
DO $v192_down_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V192 down migration must run as school_owner; current_user=%',current_user;
  END IF;
  IF EXISTS (SELECT 1 FROM public.timetable_published_edit_workspaces) THEN
    RAISE EXCEPTION 'V192 rollback blocked while Published edit workspace records exist';
  END IF;
END;
$v192_down_check$;

DO $v192_restore$
DECLARE
  v_signature TEXT;
  v_definition TEXT;
  v_updated TEXT;
  v_guard TEXT;
  v_original TEXT;
BEGIN
  FOREACH v_signature IN ARRAY ARRAY[
    'public.update_timetable_version_draft(bigint,bigint,bigint,bigint,text,bigint,text,smallint,integer,text)',
    'public.create_timetable_timing_set(bigint,bigint,bigint,bigint,text,integer)',
    'public.update_timetable_timing_set(bigint,bigint,bigint,bigint,bigint,text,integer)',
    'public.set_timetable_version_weekday(bigint,bigint,bigint,bigint,smallint,text,bigint)'
  ] LOOP
    v_definition:=pg_catalog.pg_get_functiondef(v_signature::regprocedure);
    IF v_signature LIKE '%update_timetable_version_draft%' THEN
      v_guard:=$guard$  IF public.is_timetable_published_edit_workspace_child(p_school_id,p_academic_year_id,p_timetable_version_id) THEN
    RAISE EXCEPTION 'generic timetable metadata update cannot target a Published edit workspace child' USING ERRCODE='55000';
  END IF;
  $guard$;
      v_original:='';
    ELSIF v_signature LIKE '%create_timetable_timing_set%' OR v_signature LIKE '%update_timetable_timing_set%' THEN
      v_guard:=$guard$  IF public.is_timetable_published_edit_workspace_child(p_school_id,p_academic_year_id,p_version_id) THEN
    RAISE EXCEPTION 'generic timing-set mutation cannot target a Published edit workspace child' USING ERRCODE='55000';
  END IF;$guard$;
      v_original:='';
    ELSE
      v_guard:=$guard$  IF public.is_timetable_published_edit_workspace_child(p_school_id,p_academic_year_id,p_version_id) THEN
    RAISE EXCEPTION 'generic weekday mutation cannot target a Published edit workspace child' USING ERRCODE='55000';
  END IF;$guard$;
      v_original:='';
    END IF;
    v_updated:=replace(v_definition,v_guard,v_original);
    IF v_updated=v_definition THEN
      RAISE EXCEPTION 'V192 rollback could not remove workspace guard from %',v_signature;
    END IF;
    EXECUTE v_updated;
  END LOOP;
END;
$v192_restore$;
