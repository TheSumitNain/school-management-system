-- V187: open a private Published-edit workspace without mutating the source publication.
DO $v187_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V187 must run as school_owner; current_user=%',current_user;
  END IF;
  IF to_regclass('public.timetable_published_edit_workspaces') IS NULL
     OR to_regprocedure('public.is_timetable_published_edit_workspace_child(bigint,bigint,bigint)') IS NULL THEN
    RAISE EXCEPTION 'V187 requires V185/V186 workspace foundation';
  END IF;
END;
$v187_owner_check$;

CREATE FUNCTION public.open_timetable_published_edit_workspace(
  p_actor_principal_id BIGINT,
  p_school_id BIGINT,
  p_academic_year_id BIGINT,
  p_source_version_id BIGINT
)
RETURNS TABLE(
  workspace_id UUID,
  child_version_id BIGINT,
  source_publication_id BIGINT,
  source_lifecycle_head_event_id BIGINT,
  content_revision BIGINT,
  expires_at TIMESTAMPTZ
)
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v187_open$
DECLARE
  v_source public.timetable_versions%ROWTYPE;
  v_child public.timetable_versions%ROWTYPE;
  v_publication_id BIGINT;
  v_head_id BIGINT;
  v_head_publication_id BIGINT;
  v_head_type TEXT;
  v_workspace_id UUID;
  v_expires_at TIMESTAMPTZ;
  v_set RECORD;
  v_period RECORD;
  v_new_set_id BIGINT;
  v_new_period_id BIGINT;
  v_set_map JSONB := '{}'::JSONB;
  v_period_map JSONB := '{}'::JSONB;
  v_source_set_count BIGINT;
  v_source_period_count BIGINT;
  v_source_entry_count BIGINT;
  v_child_set_count BIGINT;
  v_child_period_count BIGINT;
  v_child_entry_count BIGINT;
  v_existing RECORD;
BEGIN
  IF p_actor_principal_id IS NULL OR p_actor_principal_id<=0
     OR p_school_id IS NULL OR p_school_id<=0
     OR p_academic_year_id IS NULL OR p_academic_year_id<=0
     OR p_source_version_id IS NULL OR p_source_version_id<=0 THEN
    RAISE EXCEPTION 'invalid Published edit workspace input' USING ERRCODE='23514';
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

  SELECT v.* INTO v_source
    FROM public.timetable_versions v
   WHERE v.id=p_source_version_id
     AND v.school_id=p_school_id
     AND v.academic_year_id=p_academic_year_id
   FOR UPDATE;
  IF NOT FOUND OR v_source.status<>'published' THEN
    RAISE EXCEPTION 'only the currently Published timetable can be edited in a workspace' USING ERRCODE='55000';
  END IF;
  IF v_source.start_date IS NULL OR v_source.end_date IS NULL OR v_source.end_date<v_source.start_date THEN
    RAISE EXCEPTION 'Published timetable has no valid configured date range' USING ERRCODE='55000';
  END IF;

  SELECT p.id INTO v_publication_id
    FROM public.timetable_publications p
   WHERE p.school_id=p_school_id
     AND p.academic_year_id=p_academic_year_id
     AND p.timetable_version_id=p_source_version_id
     AND NOT EXISTS (
       SELECT 1 FROM public.timetable_publication_lifecycle_events withdrawn
        WHERE withdrawn.school_id=p.school_id
          AND withdrawn.publication_id=p.id
          AND withdrawn.event_type='withdrawn'
     )
   ORDER BY p.id DESC
   LIMIT 1
   FOR UPDATE;
  IF v_publication_id IS NULL THEN
    RAISE EXCEPTION 'Published timetable has no active publication episode' USING ERRCODE='55000';
  END IF;

  SELECT e.id,e.publication_id,e.event_type
    INTO v_head_id,v_head_publication_id,v_head_type
    FROM public.timetable_publication_lifecycle_events e
   WHERE e.school_id=p_school_id
     AND NOT EXISTS (
       SELECT 1 FROM public.timetable_publication_lifecycle_events successor
        WHERE successor.school_id=e.school_id
          AND successor.predecessor_event_id=e.id
     )
   FOR UPDATE;
  IF v_head_id IS NULL OR v_head_publication_id<>v_publication_id OR v_head_type<>'published' THEN
    RAISE EXCEPTION 'Published timetable is no longer the current lifecycle head; reload before editing' USING ERRCODE='40001';
  END IF;

  IF EXISTS (
    SELECT 1 FROM public.timetable_publication_schedules s
     WHERE s.school_id=p_school_id
       AND s.academic_year_id=p_academic_year_id
       AND s.timetable_version_id=p_source_version_id
       AND s.status IN ('scheduled','processing')
  ) THEN
    RAISE EXCEPTION 'cancel the pending Auto-publish schedule before editing this Published timetable' USING ERRCODE='55000';
  END IF;

  SELECT w.id,w.child_version_id,w.source_publication_id,w.source_lifecycle_head_event_id,
         w.content_revision,w.expires_at,w.editor_principal_id
    INTO v_existing
    FROM public.timetable_published_edit_workspaces w
   WHERE w.school_id=p_school_id
     AND w.source_publication_id=v_publication_id
     AND w.state='editing'
   FOR UPDATE;
  IF FOUND THEN
    IF v_existing.editor_principal_id<>p_actor_principal_id THEN
      RAISE EXCEPTION 'this Published timetable already has an active edit workspace' USING ERRCODE='55000';
    END IF;
    IF v_existing.expires_at<=statement_timestamp() THEN
      RAISE EXCEPTION 'this Published timetable edit workspace has expired; close it before opening a new workspace' USING ERRCODE='55000';
    END IF;
    RETURN QUERY SELECT v_existing.id,v_existing.child_version_id,v_existing.source_publication_id,
                        v_existing.source_lifecycle_head_event_id,v_existing.content_revision,v_existing.expires_at;
    RETURN;
  END IF;

  SELECT * INTO v_child FROM public.create_timetable_version_draft(
    p_actor_principal_id,p_school_id,p_academic_year_id,
    v_source.scope_type,v_source.section_id,v_source.day_scope_type,
    v_source.weekday_mask,v_source.priority,v_source.name,
    v_source.start_date,v_source.end_date,FALSE
  );
  UPDATE public.timetable_versions
     SET source_version_id=p_source_version_id,auto_publish=FALSE
   WHERE id=v_child.id AND school_id=p_school_id
  RETURNING * INTO v_child;

  FOR v_set IN
    SELECT ts.* FROM public.timetable_timing_sets ts
     WHERE ts.school_id=p_school_id AND ts.academic_year_id=p_academic_year_id
       AND ts.timetable_version_id=p_source_version_id
     ORDER BY ts.sort_order,ts.id
  LOOP
    INSERT INTO public.timetable_timing_sets
      (school_id,academic_year_id,timetable_version_id,name,sort_order,created_by_principal_id)
    VALUES(p_school_id,p_academic_year_id,v_child.id,v_set.name,v_set.sort_order,p_actor_principal_id)
    RETURNING id INTO v_new_set_id;
    v_set_map:=pg_catalog.jsonb_set(v_set_map,ARRAY[v_set.id::TEXT],pg_catalog.to_jsonb(v_new_set_id),TRUE);
  END LOOP;

  UPDATE public.timetable_version_weekdays target
     SET day_state=source.day_state,
         timing_set_id=CASE WHEN source.timing_set_id IS NULL THEN NULL
                            ELSE (v_set_map->>source.timing_set_id::TEXT)::BIGINT END,
         updated_by_principal_id=p_actor_principal_id,
         updated_at=statement_timestamp()
    FROM public.timetable_version_weekdays source
   WHERE source.school_id=p_school_id
     AND source.academic_year_id=p_academic_year_id
     AND source.timetable_version_id=p_source_version_id
     AND target.school_id=p_school_id
     AND target.academic_year_id=p_academic_year_id
     AND target.timetable_version_id=v_child.id
     AND target.iso_weekday=source.iso_weekday;

  FOR v_period IN
    SELECT p.* FROM public.timetable_periods p
      JOIN public.timetable_timing_sets ts ON ts.id=p.timing_set_id
     WHERE ts.school_id=p_school_id AND ts.academic_year_id=p_academic_year_id
       AND ts.timetable_version_id=p_source_version_id
     ORDER BY p.timing_set_id,p.period_number,p.id
  LOOP
    v_new_set_id:=(v_set_map->>v_period.timing_set_id::TEXT)::BIGINT;
    IF v_new_set_id IS NULL THEN
      RAISE EXCEPTION 'source period has no matching timing set; workspace copy was blocked' USING ERRCODE='55000';
    END IF;
    INSERT INTO public.timetable_periods
      (school_id,academic_year_id,period_number,name,starts_at,ends_at,is_break,timing_set_id)
    VALUES(p_school_id,p_academic_year_id,v_period.period_number,v_period.name,
           v_period.starts_at,v_period.ends_at,v_period.is_break,v_new_set_id)
    RETURNING id INTO v_new_period_id;
    v_period_map:=pg_catalog.jsonb_set(v_period_map,ARRAY[v_period.id::TEXT],pg_catalog.to_jsonb(v_new_period_id),TRUE);
  END LOOP;

  INSERT INTO public.timetable_entries
    (school_id,academic_year_id,section_id,subject_id,teacher_principal_id,
     teacher_subject_assignment_id,period_id,day_of_week,room,
     created_by_principal_id,updated_by_principal_id,timetable_version_id)
  SELECT e.school_id,e.academic_year_id,e.section_id,e.subject_id,e.teacher_principal_id,
         e.teacher_subject_assignment_id,(v_period_map->>e.period_id::TEXT)::BIGINT,
         e.day_of_week,e.room,p_actor_principal_id,p_actor_principal_id,v_child.id
    FROM public.timetable_entries e
   WHERE e.school_id=p_school_id AND e.academic_year_id=p_academic_year_id
     AND e.timetable_version_id=p_source_version_id
     AND v_period_map->>e.period_id::TEXT IS NOT NULL
   ORDER BY e.id;

  SELECT count(*) INTO v_source_set_count FROM public.timetable_timing_sets
   WHERE school_id=p_school_id AND academic_year_id=p_academic_year_id AND timetable_version_id=p_source_version_id;
  SELECT count(*) INTO v_source_period_count FROM public.timetable_periods p
    JOIN public.timetable_timing_sets ts ON ts.id=p.timing_set_id
   WHERE ts.school_id=p_school_id AND ts.academic_year_id=p_academic_year_id AND ts.timetable_version_id=p_source_version_id;
  SELECT count(*) INTO v_source_entry_count FROM public.timetable_entries
   WHERE school_id=p_school_id AND academic_year_id=p_academic_year_id AND timetable_version_id=p_source_version_id;
  SELECT count(*) INTO v_child_set_count FROM public.timetable_timing_sets
   WHERE school_id=p_school_id AND academic_year_id=p_academic_year_id AND timetable_version_id=v_child.id;
  SELECT count(*) INTO v_child_period_count FROM public.timetable_periods p
    JOIN public.timetable_timing_sets ts ON ts.id=p.timing_set_id
   WHERE ts.school_id=p_school_id AND ts.academic_year_id=p_academic_year_id AND ts.timetable_version_id=v_child.id;
  SELECT count(*) INTO v_child_entry_count FROM public.timetable_entries
   WHERE school_id=p_school_id AND academic_year_id=p_academic_year_id AND timetable_version_id=v_child.id;

  IF v_source_set_count<>v_child_set_count
     OR v_source_period_count<>v_child_period_count
     OR v_source_entry_count<>v_child_entry_count
     OR (SELECT count(*) FROM public.timetable_version_weekdays
          WHERE school_id=p_school_id AND academic_year_id=p_academic_year_id AND timetable_version_id=p_source_version_id)
        <> (SELECT count(*) FROM public.timetable_version_weekdays
          WHERE school_id=p_school_id AND academic_year_id=p_academic_year_id AND timetable_version_id=v_child.id) THEN
    RAISE EXCEPTION 'Published edit workspace copy verification failed; source remains unchanged' USING ERRCODE='55000';
  END IF;

  v_workspace_id:=gen_random_uuid();
  v_expires_at:=statement_timestamp()+INTERVAL '7 days';
  INSERT INTO public.timetable_published_edit_workspaces(
    id,school_id,academic_year_id,source_version_id,source_publication_id,
    source_lifecycle_head_event_id,child_version_id,editor_principal_id,
    state,content_revision,expires_at
  ) VALUES(
    v_workspace_id,p_school_id,p_academic_year_id,p_source_version_id,v_publication_id,
    v_head_id,v_child.id,p_actor_principal_id,'editing',1,v_expires_at
  );

  INSERT INTO public.audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
  VALUES(p_actor_principal_id,p_school_id,'school.timetable.published_edit_workspace.opened',
         'timetable_edit_workspace',v_workspace_id::TEXT,'success',
         jsonb_build_object('source_version_id',p_source_version_id,'source_publication_id',v_publication_id,
                            'child_revision_number',v_child.revision_number,
                            'copied_timing_sets',v_child_set_count,'copied_periods',v_child_period_count,
                            'copied_allocations',v_child_entry_count,'expires_at',v_expires_at));

  RETURN QUERY SELECT v_workspace_id,v_child.id,v_publication_id,v_head_id,1::BIGINT,v_expires_at;
END;
$v187_open$;

ALTER FUNCTION public.open_timetable_published_edit_workspace(BIGINT,BIGINT,BIGINT,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.open_timetable_published_edit_workspace(BIGINT,BIGINT,BIGINT,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.open_timetable_published_edit_workspace(BIGINT,BIGINT,BIGINT,BIGINT) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.open_timetable_published_edit_workspace(BIGINT,BIGINT,BIGINT,BIGINT) FROM PUBLIC,school_timetable_publisher;
GRANT EXECUTE ON FUNCTION public.open_timetable_published_edit_workspace(BIGINT,BIGINT,BIGINT,BIGINT) TO school_runtime;

DO $v187_assert$
DECLARE v_ok BOOLEAN;
BEGIN
  SELECT p.prosecdef AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
         AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%'
    INTO v_ok FROM pg_catalog.pg_proc p
   WHERE p.oid='public.open_timetable_published_edit_workspace(bigint,bigint,bigint,bigint)'::regprocedure;
  IF v_ok IS DISTINCT FROM TRUE
     OR NOT has_function_privilege('school_runtime','public.open_timetable_published_edit_workspace(bigint,bigint,bigint,bigint)','EXECUTE')
     OR has_function_privilege('school_timetable_publisher','public.open_timetable_published_edit_workspace(bigint,bigint,bigint,bigint)','EXECUTE')
     OR has_table_privilege('school_runtime','public.timetable_published_edit_workspaces','SELECT') THEN
    RAISE EXCEPTION 'V187 Published-edit workspace opening security assertions failed';
  END IF;
END;
$v187_assert$;

COMMENT ON FUNCTION public.open_timetable_published_edit_workspace(BIGINT,BIGINT,BIGINT,BIGINT) IS
'Opens or resumes an actor-bound opaque workspace for the current Published lifecycle head. Copies the exact configured date range, seven weekdays, timing sets, periods and allocations to new child-owned IDs; never withdraws, edits or archives the Published source and never creates Auto-publish schedules.';
