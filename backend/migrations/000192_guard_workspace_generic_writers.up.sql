-- V192: make workspace-child isolation authoritative inside generic SECURITY DEFINER writers.
DO $v192_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V192 must run as school_owner; current_user=%',current_user;
  END IF;
  IF to_regprocedure('public.is_timetable_published_edit_workspace_child(bigint,bigint,bigint)') IS NULL THEN
    RAISE EXCEPTION 'V192 requires V186 workspace-child predicate';
  END IF;
END;
$v192_owner_check$;

DO $v192_patch$
DECLARE
  v_sig REGPROCEDURE;
  v_definition TEXT;
  v_updated TEXT;
  v_anchor TEXT;
  v_replacement TEXT;
  v_signatures TEXT[] := ARRAY[
    'public.update_timetable_version_draft(bigint,bigint,bigint,bigint,text,bigint,text,smallint,integer,text)',
    'public.create_timetable_timing_set(bigint,bigint,bigint,bigint,text,integer)',
    'public.update_timetable_timing_set(bigint,bigint,bigint,bigint,bigint,text,integer)',
    'public.set_timetable_version_weekday(bigint,bigint,bigint,bigint,smallint,text,bigint)'
  ];
  v_signature TEXT;
BEGIN
  FOREACH v_signature IN ARRAY v_signatures LOOP
    v_sig:=v_signature::regprocedure;
    v_definition:=pg_catalog.pg_get_functiondef(v_sig);
    IF v_signature LIKE '%update_timetable_version_draft%' THEN
      v_anchor:=$anchor$  IF v_version\.status <> 'draft' THEN[[:space:]]*$anchor$;
      v_replacement:=$replacement$  IF public.is_timetable_published_edit_workspace_child(p_school_id,p_academic_year_id,p_timetable_version_id) THEN
    RAISE EXCEPTION 'generic timetable metadata update cannot target a Published edit workspace child' USING ERRCODE='55000';
  END IF;
  IF v_version.status <> 'draft' THEN $replacement$;
    ELSIF v_signature LIKE '%create_timetable_timing_set%' THEN
      v_anchor:=$anchor$  IF NOT FOUND THEN RAISE EXCEPTION 'draft timetable version not found' USING ERRCODE='23503'; END IF;$anchor$;
      v_replacement:=$replacement$  IF NOT FOUND THEN RAISE EXCEPTION 'draft timetable version not found' USING ERRCODE='23503'; END IF;
  IF public.is_timetable_published_edit_workspace_child(p_school_id,p_academic_year_id,p_version_id) THEN
    RAISE EXCEPTION 'generic timing-set mutation cannot target a Published edit workspace child' USING ERRCODE='55000';
  END IF;$replacement$;
    ELSIF v_signature LIKE '%update_timetable_timing_set%' THEN
      v_anchor:=$anchor$[[:space:]]+IF NOT FOUND THEN[[:space:]]+RAISE EXCEPTION 'draft timetable version not found' USING ERRCODE[[:space:]]*=[[:space:]]*'23503';[[:space:]]+END IF;$anchor$;
      v_replacement:=$replacement$  IF NOT FOUND THEN
    RAISE EXCEPTION 'draft timetable version not found' USING ERRCODE = '23503';
  END IF;
  IF public.is_timetable_published_edit_workspace_child(p_school_id,p_academic_year_id,p_version_id) THEN
    RAISE EXCEPTION 'generic timing-set mutation cannot target a Published edit workspace child' USING ERRCODE='55000';
  END IF;$replacement$;
    ELSE
      v_anchor:=$anchor$  IF NOT FOUND THEN RAISE EXCEPTION 'draft timetable version not found' USING ERRCODE='23503'; END IF;$anchor$;
      v_replacement:=$replacement$  IF NOT FOUND THEN RAISE EXCEPTION 'draft timetable version not found' USING ERRCODE='23503'; END IF;
  IF public.is_timetable_published_edit_workspace_child(p_school_id,p_academic_year_id,p_version_id) THEN
    RAISE EXCEPTION 'generic weekday mutation cannot target a Published edit workspace child' USING ERRCODE='55000';
  END IF;$replacement$;
    END IF;
    v_updated:=pg_catalog.regexp_replace(v_definition,v_anchor,v_replacement,'g');
    IF v_updated=v_definition THEN
      RAISE EXCEPTION 'V192 could not add workspace-child guard to %',v_signature;
    END IF;
    EXECUTE v_updated;
  END LOOP;
END;
$v192_patch$;

DO $v192_assert$
DECLARE
  v_signature TEXT;
  v_definition TEXT;
BEGIN
  FOREACH v_signature IN ARRAY ARRAY[
    'public.update_timetable_version_draft(bigint,bigint,bigint,bigint,text,bigint,text,smallint,integer,text)',
    'public.create_timetable_timing_set(bigint,bigint,bigint,bigint,text,integer)',
    'public.update_timetable_timing_set(bigint,bigint,bigint,bigint,bigint,text,integer)',
    'public.set_timetable_version_weekday(bigint,bigint,bigint,bigint,smallint,text,bigint)'
  ] LOOP
    v_definition:=pg_catalog.pg_get_functiondef(v_signature::regprocedure);
    IF position('is_timetable_published_edit_workspace_child' IN v_definition)=0
       OR NOT (SELECT p.prosecdef AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
                     AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%'
                 FROM pg_catalog.pg_proc p WHERE p.oid=v_signature::regprocedure) THEN
      RAISE EXCEPTION 'V192 generic writer isolation assertion failed for %',v_signature;
    END IF;
  END LOOP;
END;
$v192_assert$;
