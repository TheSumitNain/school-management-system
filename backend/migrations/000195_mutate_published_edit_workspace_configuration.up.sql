-- V195: opaque workspace timing-set and weekday mutations with revision fencing.
DO $v195_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V195 must run as school_owner; current_user=%',current_user;
  END IF;
  IF to_regclass('public.timetable_published_edit_workspaces') IS NULL
     OR to_regclass('public.timetable_timing_sets') IS NULL
     OR to_regclass('public.timetable_version_weekdays') IS NULL THEN
    RAISE EXCEPTION 'V195 requires the timetable workspace and configuration foundations';
  END IF;
END;
$v195_owner_check$;

CREATE FUNCTION public.mutate_timetable_published_edit_workspace_configuration(
  p_actor_principal_id BIGINT,
  p_school_id BIGINT,
  p_workspace_id UUID,
  p_expected_revision BIGINT,
  p_operation TEXT,
  p_timing_set_id BIGINT,
  p_name TEXT,
  p_sort_order INTEGER,
  p_iso_weekday SMALLINT,
  p_day_state TEXT,
  p_weekday_timing_set_id BIGINT
)
RETURNS TABLE(item JSONB,content_revision BIGINT)
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v195_mutate$
DECLARE
  v_workspace public.timetable_published_edit_workspaces%ROWTYPE;
  v_item JSONB;
  v_revision BIGINT;
  v_mask SMALLINT;
  v_set_id BIGINT;
  v_existing_weekday_timing_set_id BIGINT;
BEGIN
  IF p_actor_principal_id IS NULL OR p_actor_principal_id<=0
     OR p_school_id IS NULL OR p_school_id<=0 OR p_workspace_id IS NULL
     OR p_expected_revision IS NULL OR p_expected_revision<=0
     OR p_operation IS NULL OR p_operation NOT IN
       ('timing_set_create','timing_set_update','timing_set_delete','weekday_set') THEN
    RAISE EXCEPTION 'invalid workspace configuration mutation input' USING ERRCODE='23514';
  END IF;
  IF NOT EXISTS (
    SELECT 1 FROM public.users u JOIN public.schools s ON s.id=u.school_id
     WHERE u.principal_id=p_actor_principal_id AND u.school_id=p_school_id
       AND u.status='active' AND s.status='active'
  ) THEN
    RAISE EXCEPTION 'workspace editor is not active in this school' USING ERRCODE='42501';
  END IF;

  PERFORM pg_catalog.pg_advisory_xact_lock(
    pg_catalog.hashtextextended('school-schedule-write:'||p_school_id::TEXT,0)
  );
  PERFORM pg_catalog.pg_advisory_xact_lock(
    pg_catalog.hashtextextended(
      p_school_id::TEXT||':'||
      (SELECT w.academic_year_id::TEXT FROM public.timetable_published_edit_workspaces w
        WHERE w.id=p_workspace_id AND w.school_id=p_school_id),0)
  );

  SELECT w.* INTO v_workspace
    FROM public.timetable_published_edit_workspaces w
   WHERE w.id=p_workspace_id AND w.school_id=p_school_id
     AND w.editor_principal_id=p_actor_principal_id
   FOR UPDATE;
  IF NOT FOUND THEN RAISE EXCEPTION 'Published edit workspace not found' USING ERRCODE='P0002'; END IF;
  IF v_workspace.state<>'editing' OR v_workspace.expires_at<=statement_timestamp() THEN
    RAISE EXCEPTION 'Published edit workspace is not editable or has expired' USING ERRCODE='55000';
  END IF;
  IF v_workspace.content_revision<>p_expected_revision THEN
    RAISE EXCEPTION 'workspace content changed; reload before saving' USING ERRCODE='40001';
  END IF;
  SELECT v.weekday_mask INTO v_mask FROM public.timetable_versions v
   WHERE v.id=v_workspace.child_version_id AND v.school_id=p_school_id
     AND v.academic_year_id=v_workspace.academic_year_id AND v.status='draft'
   FOR UPDATE;
  IF NOT FOUND THEN RAISE EXCEPTION 'workspace child is unavailable' USING ERRCODE='55000'; END IF;

  IF p_operation='timing_set_create' THEN
    IF NULLIF(pg_catalog.btrim(p_name),'') IS NULL OR pg_catalog.char_length(p_name)>80
       OR p_sort_order IS NULL OR p_sort_order<=0 THEN
      RAISE EXCEPTION 'invalid timing set name or display order' USING ERRCODE='23514';
    END IF;
    INSERT INTO public.timetable_timing_sets
      (school_id,academic_year_id,timetable_version_id,name,sort_order,created_by_principal_id)
    VALUES(p_school_id,v_workspace.academic_year_id,v_workspace.child_version_id,
           pg_catalog.btrim(p_name),p_sort_order,p_actor_principal_id)
    RETURNING id INTO v_set_id;
  ELSIF p_operation='timing_set_update' THEN
    IF p_timing_set_id IS NULL OR p_timing_set_id<=0
       OR NULLIF(pg_catalog.btrim(p_name),'') IS NULL OR pg_catalog.char_length(p_name)>80
       OR p_sort_order IS NULL OR p_sort_order<=0 THEN
      RAISE EXCEPTION 'invalid timing set update input' USING ERRCODE='23514';
    END IF;
    UPDATE public.timetable_timing_sets ts
       SET name=pg_catalog.btrim(p_name),sort_order=p_sort_order
     WHERE ts.id=p_timing_set_id AND ts.school_id=p_school_id
       AND ts.academic_year_id=v_workspace.academic_year_id
       AND ts.timetable_version_id=v_workspace.child_version_id
    RETURNING ts.id INTO v_set_id;
    IF NOT FOUND THEN RAISE EXCEPTION 'workspace timing set not found' USING ERRCODE='P0002'; END IF;
  ELSIF p_operation='timing_set_delete' THEN
    IF p_timing_set_id IS NULL OR p_timing_set_id<=0 THEN
      RAISE EXCEPTION 'timing set ID is required for delete' USING ERRCODE='23514';
    END IF;
    PERFORM 1 FROM public.timetable_timing_sets ts
     WHERE ts.id=p_timing_set_id AND ts.school_id=p_school_id
       AND ts.academic_year_id=v_workspace.academic_year_id
       AND ts.timetable_version_id=v_workspace.child_version_id FOR UPDATE;
    IF NOT FOUND THEN RAISE EXCEPTION 'workspace timing set not found' USING ERRCODE='P0002'; END IF;
    IF EXISTS(SELECT 1 FROM public.timetable_periods p
      WHERE p.school_id=p_school_id AND p.academic_year_id=v_workspace.academic_year_id
        AND p.timing_set_id=p_timing_set_id)
       OR EXISTS(SELECT 1 FROM public.timetable_version_weekdays wd
      WHERE wd.school_id=p_school_id AND wd.academic_year_id=v_workspace.academic_year_id
        AND wd.timetable_version_id=v_workspace.child_version_id
        AND wd.timing_set_id=p_timing_set_id) THEN
      RAISE EXCEPTION 'timing set is still used by periods or working weekdays' USING ERRCODE='23503';
    END IF;
    DELETE FROM public.timetable_timing_sets
     WHERE id=p_timing_set_id AND school_id=p_school_id;
    v_set_id:=p_timing_set_id;
  ELSE
    IF p_iso_weekday IS NULL OR p_iso_weekday NOT BETWEEN 1 AND 7
       OR p_day_state IS NULL OR p_day_state NOT IN ('working','non_working') THEN
      RAISE EXCEPTION 'invalid workspace weekday state' USING ERRCODE='23514';
    END IF;
    IF ((v_mask::INTEGER & (1 << (p_iso_weekday-1)))=0) THEN
      RAISE EXCEPTION 'weekday is outside the timetable version scope' USING ERRCODE='23514';
    END IF;
    IF p_day_state='working' THEN
      IF p_weekday_timing_set_id IS NULL OR p_weekday_timing_set_id<=0
         OR NOT EXISTS(SELECT 1 FROM public.timetable_timing_sets ts
           WHERE ts.id=p_weekday_timing_set_id AND ts.school_id=p_school_id
             AND ts.academic_year_id=v_workspace.academic_year_id
             AND ts.timetable_version_id=v_workspace.child_version_id) THEN
        RAISE EXCEPTION 'working weekday requires a timing set from this workspace' USING ERRCODE='23514';
      END IF;
    ELSIF p_weekday_timing_set_id IS NOT NULL THEN
      RAISE EXCEPTION 'non-working weekday cannot reference a timing set' USING ERRCODE='23514';
    END IF;
    SELECT wd.timing_set_id INTO v_existing_weekday_timing_set_id
      FROM public.timetable_version_weekdays wd
     WHERE wd.school_id=p_school_id AND wd.academic_year_id=v_workspace.academic_year_id
       AND wd.timetable_version_id=v_workspace.child_version_id
       AND wd.iso_weekday=p_iso_weekday
     FOR UPDATE;
    IF NOT FOUND THEN RAISE EXCEPTION 'workspace weekday row not found' USING ERRCODE='P0002'; END IF;
    IF EXISTS(SELECT 1 FROM public.timetable_entries e
      WHERE e.school_id=p_school_id AND e.academic_year_id=v_workspace.academic_year_id
        AND e.timetable_version_id=v_workspace.child_version_id AND e.day_of_week=p_iso_weekday)
       AND (p_day_state<>'working'
         OR p_weekday_timing_set_id IS DISTINCT FROM v_existing_weekday_timing_set_id) THEN
      RAISE EXCEPTION 'weekday configuration cannot change while timetable allocations use its current timing set'
        USING ERRCODE='55000';
    END IF;
    UPDATE public.timetable_version_weekdays wd
       SET day_state=p_day_state,timing_set_id=p_weekday_timing_set_id,
           updated_by_principal_id=p_actor_principal_id,updated_at=statement_timestamp()
     WHERE wd.school_id=p_school_id AND wd.academic_year_id=v_workspace.academic_year_id
       AND wd.timetable_version_id=v_workspace.child_version_id
       AND wd.iso_weekday=p_iso_weekday;
    IF NOT FOUND THEN RAISE EXCEPTION 'workspace weekday row not found' USING ERRCODE='P0002'; END IF;
  END IF;

  IF p_operation LIKE 'timing_set_%' AND p_operation<>'timing_set_delete' THEN
    SELECT jsonb_build_object('id',ts.id,'school_id',ts.school_id,
      'academic_year_id',ts.academic_year_id,'timetable_version_id',ts.timetable_version_id,
      'name',ts.name,'sort_order',ts.sort_order,
      'created_by_principal_id',ts.created_by_principal_id,'created_at',ts.created_at)
      INTO v_item FROM public.timetable_timing_sets ts
     WHERE ts.id=v_set_id AND ts.school_id=p_school_id;
  ELSIF p_operation='weekday_set' THEN
    SELECT jsonb_build_object('school_id',wd.school_id,'academic_year_id',wd.academic_year_id,
      'timetable_version_id',wd.timetable_version_id,'iso_weekday',wd.iso_weekday,
      'day_state',wd.day_state,'timing_set_id',wd.timing_set_id,
      'updated_by_principal_id',wd.updated_by_principal_id,'updated_at',wd.updated_at)
      INTO v_item FROM public.timetable_version_weekdays wd
     WHERE wd.school_id=p_school_id AND wd.academic_year_id=v_workspace.academic_year_id
       AND wd.timetable_version_id=v_workspace.child_version_id
       AND wd.iso_weekday=p_iso_weekday;
  END IF;

  UPDATE public.timetable_published_edit_workspaces w
     SET content_revision=w.content_revision+1,updated_at=statement_timestamp()
   WHERE w.id=p_workspace_id AND w.school_id=p_school_id
  RETURNING w.content_revision INTO v_revision;

  INSERT INTO public.audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
  VALUES(p_actor_principal_id,p_school_id,'school.timetable.published_edit_workspace.'||p_operation,
         'timetable_edit_workspace',p_workspace_id::TEXT,'success',
         jsonb_build_object('timing_set_id',v_set_id,'iso_weekday',p_iso_weekday,
           'day_state',p_day_state,'expected_revision',p_expected_revision,'content_revision',v_revision));

  RETURN QUERY SELECT v_item,v_revision;
END;
$v195_mutate$;

ALTER FUNCTION public.mutate_timetable_published_edit_workspace_configuration(BIGINT,BIGINT,UUID,BIGINT,TEXT,BIGINT,TEXT,INTEGER,SMALLINT,TEXT,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.mutate_timetable_published_edit_workspace_configuration(BIGINT,BIGINT,UUID,BIGINT,TEXT,BIGINT,TEXT,INTEGER,SMALLINT,TEXT,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.mutate_timetable_published_edit_workspace_configuration(BIGINT,BIGINT,UUID,BIGINT,TEXT,BIGINT,TEXT,INTEGER,SMALLINT,TEXT,BIGINT) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.mutate_timetable_published_edit_workspace_configuration(BIGINT,BIGINT,UUID,BIGINT,TEXT,BIGINT,TEXT,INTEGER,SMALLINT,TEXT,BIGINT) FROM PUBLIC,school_timetable_publisher;
GRANT EXECUTE ON FUNCTION public.mutate_timetable_published_edit_workspace_configuration(BIGINT,BIGINT,UUID,BIGINT,TEXT,BIGINT,TEXT,INTEGER,SMALLINT,TEXT,BIGINT) TO school_runtime;

DO $v195_assert$
BEGIN
  IF NOT has_function_privilege('school_runtime','public.mutate_timetable_published_edit_workspace_configuration(bigint,bigint,uuid,bigint,text,bigint,text,integer,smallint,text,bigint)','EXECUTE')
     OR has_function_privilege('school_timetable_publisher','public.mutate_timetable_published_edit_workspace_configuration(bigint,bigint,uuid,bigint,text,bigint,text,integer,smallint,text,bigint)','EXECUTE')
     OR has_table_privilege('school_runtime','public.timetable_published_edit_workspaces','SELECT')
     OR (SELECT p.prosecdef AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
           AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%'
           FROM pg_catalog.pg_proc p
          WHERE p.oid='public.mutate_timetable_published_edit_workspace_configuration(bigint,bigint,uuid,bigint,text,bigint,text,integer,smallint,text,bigint)'::regprocedure) IS DISTINCT FROM TRUE THEN
    RAISE EXCEPTION 'V195 workspace configuration mutation security assertions failed';
  END IF;
END;
$v195_assert$;
