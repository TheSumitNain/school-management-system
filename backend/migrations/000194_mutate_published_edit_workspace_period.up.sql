-- V194: workspace-scoped period create/update/delete with optimistic revision fencing.
DO $v194_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V194 must run as school_owner; current_user=%',current_user;
  END IF;
  IF to_regclass('public.timetable_published_edit_workspaces') IS NULL
     OR to_regprocedure('public.is_timetable_published_edit_workspace_child(bigint,bigint,bigint)') IS NULL THEN
    RAISE EXCEPTION 'V194 requires V185/V186 workspace foundation';
  END IF;
END;
$v194_owner_check$;

CREATE FUNCTION public.mutate_timetable_published_edit_workspace_period(
  p_actor_principal_id BIGINT,
  p_school_id BIGINT,
  p_workspace_id UUID,
  p_expected_revision BIGINT,
  p_operation TEXT,
  p_period_id BIGINT,
  p_timing_set_id BIGINT,
  p_period_number INTEGER,
  p_name TEXT,
  p_starts_at TEXT,
  p_ends_at TEXT,
  p_is_break BOOLEAN
)
RETURNS TABLE(period JSONB,content_revision BIGINT)
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v194_mutate$
DECLARE
  v_workspace public.timetable_published_edit_workspaces%ROWTYPE;
  v_period_id BIGINT;
  v_revision BIGINT;
  v_period JSONB;
  v_in_use BOOLEAN;
  v_starts_at TIME;
  v_ends_at TIME;
BEGIN
  IF p_actor_principal_id IS NULL OR p_actor_principal_id<=0
     OR p_school_id IS NULL OR p_school_id<=0 OR p_workspace_id IS NULL
     OR p_expected_revision IS NULL OR p_expected_revision<=0
     OR p_operation IS NULL OR p_operation NOT IN ('create','update','delete') THEN
    RAISE EXCEPTION 'invalid workspace period mutation input' USING ERRCODE='23514';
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
    pg_catalog.hashtextextended('timetable-periods:'||p_school_id::TEXT||':'||
      (SELECT w.academic_year_id::TEXT FROM public.timetable_published_edit_workspaces w
        WHERE w.id=p_workspace_id AND w.school_id=p_school_id),0)
  );

  SELECT w.* INTO v_workspace
    FROM public.timetable_published_edit_workspaces w
   WHERE w.id=p_workspace_id AND w.school_id=p_school_id
     AND w.editor_principal_id=p_actor_principal_id
   FOR UPDATE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'Published edit workspace not found' USING ERRCODE='P0002';
  END IF;
  IF v_workspace.state<>'editing' OR v_workspace.expires_at<=statement_timestamp() THEN
    RAISE EXCEPTION 'Published edit workspace is not editable or has expired' USING ERRCODE='55000';
  END IF;
  IF v_workspace.content_revision<>p_expected_revision THEN
    RAISE EXCEPTION 'workspace content changed; reload before saving' USING ERRCODE='40001';
  END IF;
  IF NOT EXISTS (
    SELECT 1 FROM public.timetable_versions v
     WHERE v.id=v_workspace.child_version_id AND v.school_id=p_school_id
       AND v.academic_year_id=v_workspace.academic_year_id AND v.status='draft'
  ) THEN
    RAISE EXCEPTION 'workspace child is unavailable' USING ERRCODE='55000';
  END IF;

  IF p_operation='delete' THEN
    IF p_period_id IS NULL OR p_period_id<=0 THEN
      RAISE EXCEPTION 'period ID is required for delete' USING ERRCODE='23514';
    END IF;
    SELECT p.id INTO v_period_id
      FROM public.timetable_periods p
      JOIN public.timetable_timing_sets ts ON ts.id=p.timing_set_id
     WHERE p.id=p_period_id AND p.school_id=p_school_id
       AND p.academic_year_id=v_workspace.academic_year_id
       AND ts.timetable_version_id=v_workspace.child_version_id
     FOR UPDATE OF p;
    IF NOT FOUND THEN RAISE EXCEPTION 'workspace period not found' USING ERRCODE='P0002'; END IF;
    SELECT EXISTS(SELECT 1 FROM public.timetable_entries e
      WHERE e.school_id=p_school_id AND e.academic_year_id=v_workspace.academic_year_id
        AND e.timetable_version_id=v_workspace.child_version_id AND e.period_id=v_period_id)
      INTO v_in_use;
    IF v_in_use THEN RAISE EXCEPTION 'period is in use by timetable allocations' USING ERRCODE='23503'; END IF;
    DELETE FROM public.timetable_periods WHERE id=v_period_id AND school_id=p_school_id;
    v_period:=NULL;
  ELSE
    IF p_timing_set_id IS NULL OR p_timing_set_id<=0 OR p_period_number IS NULL OR p_period_number<=0
       OR NULLIF(pg_catalog.btrim(p_name),'') IS NULL OR pg_catalog.char_length(p_name)>80
       OR p_starts_at IS NULL OR p_ends_at IS NULL OR p_is_break IS NULL THEN
      RAISE EXCEPTION 'invalid period details; end time must be after start time' USING ERRCODE='23514';
    END IF;
    BEGIN
      v_starts_at:=p_starts_at::TIME;
      v_ends_at:=p_ends_at::TIME;
    EXCEPTION WHEN invalid_datetime_format OR datetime_field_overflow THEN
      RAISE EXCEPTION 'invalid period start or end time' USING ERRCODE='23514';
    END;
    IF v_starts_at>=v_ends_at THEN
      RAISE EXCEPTION 'period end time must be after start time' USING ERRCODE='23514';
    END IF;
    PERFORM 1 FROM public.timetable_timing_sets ts
     WHERE ts.id=p_timing_set_id AND ts.school_id=p_school_id
       AND ts.academic_year_id=v_workspace.academic_year_id
       AND ts.timetable_version_id=v_workspace.child_version_id
     FOR UPDATE;
    IF NOT FOUND THEN
      RAISE EXCEPTION 'timing set does not belong to this workspace' USING ERRCODE='23514';
    END IF;
    IF p_operation='create' THEN
      INSERT INTO public.timetable_periods(school_id,academic_year_id,period_number,name,starts_at,ends_at,is_break,timing_set_id)
      VALUES(p_school_id,v_workspace.academic_year_id,p_period_number,pg_catalog.btrim(p_name),
             p_starts_at::TIME,p_ends_at::TIME,p_is_break,p_timing_set_id)
      RETURNING id INTO v_period_id;
    ELSE
      IF p_period_id IS NULL OR p_period_id<=0 THEN
        RAISE EXCEPTION 'period ID is required for update' USING ERRCODE='23514';
      END IF;
      SELECT p.id INTO v_period_id FROM public.timetable_periods p
       WHERE p.id=p_period_id AND p.school_id=p_school_id
         AND p.academic_year_id=v_workspace.academic_year_id
         AND p.timing_set_id=p_timing_set_id FOR UPDATE;
      IF NOT FOUND THEN RAISE EXCEPTION 'workspace period not found' USING ERRCODE='P0002'; END IF;
      SELECT EXISTS(SELECT 1 FROM public.timetable_entries e
        WHERE e.school_id=p_school_id AND e.academic_year_id=v_workspace.academic_year_id
          AND e.timetable_version_id=v_workspace.child_version_id AND e.period_id=v_period_id)
        INTO v_in_use;
      IF v_in_use AND p_is_break THEN
        RAISE EXCEPTION 'allocated period cannot be converted to a break' USING ERRCODE='23503';
      END IF;
      IF EXISTS(SELECT 1 FROM public.staff_substitutions ss
        JOIN public.timetable_entries e ON e.id=ss.timetable_entry_id AND e.school_id=ss.school_id
        WHERE e.school_id=p_school_id AND e.timetable_version_id=v_workspace.child_version_id
          AND e.period_id=v_period_id AND ss.status='active') THEN
        RAISE EXCEPTION 'period cannot be changed while active substitutions reference it' USING ERRCODE='55000';
      END IF;
      UPDATE public.timetable_periods
         SET period_number=p_period_number,name=pg_catalog.btrim(p_name),
             starts_at=p_starts_at::TIME,ends_at=p_ends_at::TIME,is_break=p_is_break,
             updated_at=statement_timestamp()
       WHERE id=v_period_id AND school_id=p_school_id;
    END IF;
    SELECT jsonb_build_object(
      'id',p.id,'school_id',p.school_id,'academic_year_id',p.academic_year_id,
      'period_number',p.period_number,'name',p.name,
      'starts_at',to_char(p.starts_at,'HH24:MI'),'ends_at',to_char(p.ends_at,'HH24:MI'),
      'is_break',p.is_break,'timing_set_id',p.timing_set_id,
      'created_at',p.created_at,'updated_at',p.updated_at
    ) INTO v_period FROM public.timetable_periods p WHERE p.id=v_period_id AND p.school_id=p_school_id;
  END IF;

  UPDATE public.timetable_published_edit_workspaces w
     SET content_revision=w.content_revision+1,updated_at=statement_timestamp()
   WHERE w.id=p_workspace_id AND w.school_id=p_school_id
  RETURNING w.content_revision INTO v_revision;

  INSERT INTO public.audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
  VALUES(p_actor_principal_id,p_school_id,'school.timetable.published_edit_workspace.period_'||p_operation,
         'timetable_edit_workspace',p_workspace_id::TEXT,'success',
         jsonb_build_object('period_id',v_period_id,'timing_set_id',p_timing_set_id,
                            'expected_revision',p_expected_revision,'content_revision',v_revision));

  RETURN QUERY SELECT v_period,v_revision;
END;
$v194_mutate$;

ALTER FUNCTION public.mutate_timetable_published_edit_workspace_period(BIGINT,BIGINT,UUID,BIGINT,TEXT,BIGINT,BIGINT,INTEGER,TEXT,TEXT,TEXT,BOOLEAN) OWNER TO school_owner;
ALTER FUNCTION public.mutate_timetable_published_edit_workspace_period(BIGINT,BIGINT,UUID,BIGINT,TEXT,BIGINT,BIGINT,INTEGER,TEXT,TEXT,TEXT,BOOLEAN) SECURITY DEFINER;
ALTER FUNCTION public.mutate_timetable_published_edit_workspace_period(BIGINT,BIGINT,UUID,BIGINT,TEXT,BIGINT,BIGINT,INTEGER,TEXT,TEXT,TEXT,BOOLEAN) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.mutate_timetable_published_edit_workspace_period(BIGINT,BIGINT,UUID,BIGINT,TEXT,BIGINT,BIGINT,INTEGER,TEXT,TEXT,TEXT,BOOLEAN) FROM PUBLIC,school_timetable_publisher;
GRANT EXECUTE ON FUNCTION public.mutate_timetable_published_edit_workspace_period(BIGINT,BIGINT,UUID,BIGINT,TEXT,BIGINT,BIGINT,INTEGER,TEXT,TEXT,TEXT,BOOLEAN) TO school_runtime;

DO $v194_assert$
BEGIN
  IF NOT has_function_privilege('school_runtime','public.mutate_timetable_published_edit_workspace_period(bigint,bigint,uuid,bigint,text,bigint,bigint,integer,text,text,text,boolean)','EXECUTE')
     OR has_function_privilege('school_timetable_publisher','public.mutate_timetable_published_edit_workspace_period(bigint,bigint,uuid,bigint,text,bigint,bigint,integer,text,text,text,boolean)','EXECUTE')
     OR has_table_privilege('school_runtime','public.timetable_published_edit_workspaces','SELECT')
     OR (SELECT p.prosecdef AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
           AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%'
           FROM pg_catalog.pg_proc p
          WHERE p.oid='public.mutate_timetable_published_edit_workspace_period(bigint,bigint,uuid,bigint,text,bigint,bigint,integer,text,text,text,boolean)'::regprocedure) IS DISTINCT FROM TRUE THEN
    RAISE EXCEPTION 'V194 workspace period mutation security assertions failed';
  END IF;
END;
$v194_assert$;
