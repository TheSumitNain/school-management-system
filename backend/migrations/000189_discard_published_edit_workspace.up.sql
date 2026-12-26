-- V189: close/discard an actor-owned Published-edit workspace without touching its source.
DO $v189_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V189 must run as school_owner; current_user=%',current_user;
  END IF;
  IF to_regprocedure('public.read_timetable_published_edit_workspace(bigint,bigint,uuid)') IS NULL THEN
    RAISE EXCEPTION 'V189 requires V188 opaque workspace reader';
  END IF;
END;
$v189_owner_check$;

CREATE FUNCTION public.discard_timetable_published_edit_workspace(
  p_actor_principal_id BIGINT,
  p_school_id BIGINT,
  p_workspace_id UUID
)
RETURNS TABLE(workspace_state TEXT,closed_at TIMESTAMPTZ)
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v189_discard$
DECLARE
  v_workspace public.timetable_published_edit_workspaces%ROWTYPE;
  v_closed_at TIMESTAMPTZ;
  v_next_state TEXT;
BEGIN
  IF p_actor_principal_id IS NULL OR p_actor_principal_id<=0
     OR p_school_id IS NULL OR p_school_id<=0 OR p_workspace_id IS NULL THEN
    RAISE EXCEPTION 'invalid Published edit workspace discard input' USING ERRCODE='23514';
  END IF;
  IF NOT EXISTS (
    SELECT 1 FROM public.users u JOIN public.schools s ON s.id=u.school_id
     WHERE u.principal_id=p_actor_principal_id AND u.school_id=p_school_id
       AND u.status='active' AND s.status='active'
  ) THEN
    RAISE EXCEPTION 'Published edit workspace actor is not active in this school' USING ERRCODE='42501';
  END IF;

  PERFORM pg_catalog.pg_advisory_xact_lock(
    pg_catalog.hashtextextended('school-schedule-write:'||p_school_id::TEXT,0)
  );

  SELECT w.* INTO v_workspace
    FROM public.timetable_published_edit_workspaces w
   WHERE w.id=p_workspace_id AND w.school_id=p_school_id
     AND w.editor_principal_id=p_actor_principal_id
   FOR UPDATE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'Published edit workspace not found' USING ERRCODE='P0002';
  END IF;

  IF v_workspace.state='applied' THEN
    RAISE EXCEPTION 'an applied Published edit workspace cannot be discarded' USING ERRCODE='55000';
  END IF;
  IF v_workspace.state IN ('discarded','expired') THEN
    RETURN QUERY SELECT v_workspace.state,v_workspace.closed_at;
    RETURN;
  END IF;
  IF v_workspace.state<>'editing' THEN
    RAISE EXCEPTION 'Published edit workspace is not editable' USING ERRCODE='55000';
  END IF;

  IF EXISTS (SELECT 1 FROM public.timetable_publications p
              WHERE p.school_id=p_school_id AND p.timetable_version_id=v_workspace.child_version_id)
     OR EXISTS (SELECT 1 FROM public.timetable_publication_schedules s
                 WHERE s.school_id=p_school_id AND s.timetable_version_id=v_workspace.child_version_id)
     OR EXISTS (SELECT 1 FROM public.timetable_version_archives a
                 WHERE a.school_id=p_school_id AND a.timetable_version_id=v_workspace.child_version_id)
     OR EXISTS (SELECT 1 FROM public.timetable_publication_alerts a
                 WHERE a.school_id=p_school_id AND a.timetable_version_id=v_workspace.child_version_id)
     OR EXISTS (
       SELECT 1 FROM public.timetable_entries e
       JOIN public.staff_substitutions ss
         ON ss.timetable_entry_id=e.id AND ss.school_id=e.school_id
       WHERE e.school_id=p_school_id AND e.timetable_version_id=v_workspace.child_version_id
     ) THEN
    RAISE EXCEPTION 'workspace child has operational history and cannot be discarded' USING ERRCODE='55000';
  END IF;

  -- Remove only the uncommitted child content. Keep the child version and
  -- workspace tombstone so the opaque identifier cannot later expose a draft.
  DELETE FROM public.timetable_entries
   WHERE school_id=p_school_id AND academic_year_id=v_workspace.academic_year_id
     AND timetable_version_id=v_workspace.child_version_id;
  DELETE FROM public.timetable_periods p
   USING public.timetable_timing_sets ts
   WHERE ts.id=p.timing_set_id AND ts.school_id=p.school_id
     AND ts.academic_year_id=p.academic_year_id
     AND ts.school_id=p_school_id
     AND ts.academic_year_id=v_workspace.academic_year_id
     AND ts.timetable_version_id=v_workspace.child_version_id;
  DELETE FROM public.timetable_version_weekdays
   WHERE school_id=p_school_id AND academic_year_id=v_workspace.academic_year_id
     AND timetable_version_id=v_workspace.child_version_id;
  DELETE FROM public.timetable_timing_sets
   WHERE school_id=p_school_id AND academic_year_id=v_workspace.academic_year_id
     AND timetable_version_id=v_workspace.child_version_id;

  v_next_state:=CASE WHEN v_workspace.expires_at<=statement_timestamp() THEN 'expired' ELSE 'discarded' END;
  v_closed_at:=statement_timestamp();
  UPDATE public.timetable_published_edit_workspaces AS w
     SET state=v_next_state,closed_at=v_closed_at,updated_at=v_closed_at
   WHERE w.id=p_workspace_id AND w.school_id=p_school_id
  RETURNING w.state,w.closed_at INTO workspace_state,closed_at;

  INSERT INTO public.audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
  VALUES(p_actor_principal_id,p_school_id,'school.timetable.published_edit_workspace.closed',
         'timetable_edit_workspace',p_workspace_id::TEXT,'success',
         jsonb_build_object('state',workspace_state,'source_version_id',v_workspace.source_version_id,
                            'child_version_id',v_workspace.child_version_id));

  RETURN NEXT;
END;
$v189_discard$;

ALTER FUNCTION public.discard_timetable_published_edit_workspace(BIGINT,BIGINT,UUID) OWNER TO school_owner;
ALTER FUNCTION public.discard_timetable_published_edit_workspace(BIGINT,BIGINT,UUID) SECURITY DEFINER;
ALTER FUNCTION public.discard_timetable_published_edit_workspace(BIGINT,BIGINT,UUID) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.discard_timetable_published_edit_workspace(BIGINT,BIGINT,UUID) FROM PUBLIC,school_timetable_publisher;
GRANT EXECUTE ON FUNCTION public.discard_timetable_published_edit_workspace(BIGINT,BIGINT,UUID) TO school_runtime;

DO $v189_assert$
BEGIN
  IF NOT has_function_privilege('school_runtime','public.discard_timetable_published_edit_workspace(bigint,bigint,uuid)','EXECUTE')
     OR has_function_privilege('school_timetable_publisher','public.discard_timetable_published_edit_workspace(bigint,bigint,uuid)','EXECUTE')
     OR has_table_privilege('school_runtime','public.timetable_published_edit_workspaces','UPDATE')
     OR has_table_privilege('school_runtime','public.timetable_published_edit_workspaces','DELETE')
     OR (SELECT p.prosecdef AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
           AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%'
           FROM pg_catalog.pg_proc p
          WHERE p.oid='public.discard_timetable_published_edit_workspace(bigint,bigint,uuid)'::regprocedure) IS DISTINCT FROM TRUE THEN
    RAISE EXCEPTION 'V189 workspace discard security assertions failed';
  END IF;
END;
$v189_assert$;

COMMENT ON FUNCTION public.discard_timetable_published_edit_workspace(BIGINT,BIGINT,UUID) IS
'Actor-bound, school-mutex-serialized workspace discard/expiry. It verifies no publication, schedule, archive or substitution history, deletes only child-owned draft content, retains the hidden child version and workspace tombstone, and never changes the Published source.';
