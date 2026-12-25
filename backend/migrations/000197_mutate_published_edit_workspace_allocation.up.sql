-- V197: revision-fenced allocation CRUD inside a Published-edit workspace.
DO $v197_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V197 must run as school_owner; current_user=%',current_user;
  END IF;
  IF to_regclass('public.timetable_published_edit_workspaces') IS NULL
     OR to_regprocedure('public.is_timetable_published_edit_workspace_child(bigint,bigint,bigint)') IS NULL THEN
    RAISE EXCEPTION 'V197 requires the Published edit workspace foundation';
  END IF;
END;
$v197_owner_check$;

CREATE FUNCTION public.mutate_timetable_published_edit_workspace_allocation(
  p_actor_principal_id BIGINT,
  p_school_id BIGINT,
  p_workspace_id UUID,
  p_expected_revision BIGINT,
  p_operation TEXT,
  p_entry_id BIGINT,
  p_section_id BIGINT,
  p_subject_id BIGINT,
  p_teacher_principal_id BIGINT,
  p_teacher_subject_assignment_id BIGINT,
  p_period_id BIGINT,
  p_day_of_week SMALLINT,
  p_room TEXT
)
RETURNS TABLE(allocation JSONB,content_revision BIGINT)
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v197_mutate$
DECLARE
  v_workspace public.timetable_published_edit_workspaces%ROWTYPE;
  v_entry_id BIGINT;
  v_revision BIGINT;
  v_allocation JSONB;
BEGIN
  IF p_actor_principal_id IS NULL OR p_actor_principal_id<=0
     OR p_school_id IS NULL OR p_school_id<=0 OR p_workspace_id IS NULL
     OR p_expected_revision IS NULL OR p_expected_revision<=0
     OR p_operation IS NULL OR p_operation NOT IN ('create','update','delete') THEN
    RAISE EXCEPTION 'invalid workspace allocation mutation input' USING ERRCODE='23514';
  END IF;
  IF p_operation IN ('create','update') AND (
       p_section_id IS NULL OR p_subject_id IS NULL OR p_teacher_principal_id IS NULL
       OR p_teacher_subject_assignment_id IS NULL OR p_period_id IS NULL
       OR p_day_of_week IS NULL OR p_day_of_week NOT BETWEEN 1 AND 7
       OR (p_room IS NOT NULL AND pg_catalog.char_length(pg_catalog.btrim(p_room)) NOT BETWEEN 1 AND 80)
  ) THEN
    RAISE EXCEPTION 'complete allocation details are required' USING ERRCODE='23514';
  END IF;
  IF p_operation IN ('update','delete') AND (p_entry_id IS NULL OR p_entry_id<=0) THEN
    RAISE EXCEPTION 'allocation ID is required' USING ERRCODE='23514';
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
  IF NOT EXISTS (
    SELECT 1 FROM public.timetable_versions v
     WHERE v.id=v_workspace.child_version_id AND v.school_id=p_school_id
       AND v.academic_year_id=v_workspace.academic_year_id AND v.status='draft'
  ) THEN RAISE EXCEPTION 'workspace child is unavailable' USING ERRCODE='55000'; END IF;

  IF p_operation='delete' THEN
    SELECT e.id INTO v_entry_id FROM public.timetable_entries e
     WHERE e.id=p_entry_id AND e.school_id=p_school_id
       AND e.academic_year_id=v_workspace.academic_year_id
       AND e.timetable_version_id=v_workspace.child_version_id
     FOR UPDATE;
    IF NOT FOUND THEN RAISE EXCEPTION 'workspace allocation not found' USING ERRCODE='P0002'; END IF;
    IF EXISTS(SELECT 1 FROM public.staff_substitutions ss
       WHERE ss.timetable_entry_id=v_entry_id AND ss.school_id=p_school_id) THEN
      RAISE EXCEPTION 'allocation has substitution history and cannot be deleted' USING ERRCODE='23503';
    END IF;
    DELETE FROM public.timetable_entries
     WHERE id=v_entry_id AND school_id=p_school_id
       AND timetable_version_id=v_workspace.child_version_id;
    v_allocation:=NULL;
  ELSE
    IF NOT EXISTS (
      SELECT 1 FROM public.sections s
       WHERE s.id=p_section_id AND s.school_id=p_school_id
         AND s.academic_year_id=v_workspace.academic_year_id
    ) THEN RAISE EXCEPTION 'section does not belong to this school and academic year' USING ERRCODE='23503'; END IF;
    IF NOT EXISTS (
      SELECT 1 FROM public.timetable_versions v
       JOIN public.sections s ON s.id=p_section_id
        AND s.school_id=v.school_id AND s.academic_year_id=v.academic_year_id
       WHERE v.id=v_workspace.child_version_id AND v.school_id=p_school_id
         AND (v.scope_type<>'section_override' OR v.section_id=p_section_id)
    ) THEN RAISE EXCEPTION 'section is outside this timetable version scope' USING ERRCODE='23514'; END IF;
    IF NOT EXISTS (
      SELECT 1 FROM public.subjects s
       WHERE s.id=p_subject_id AND s.school_id=p_school_id
    ) THEN RAISE EXCEPTION 'subject does not belong to this school' USING ERRCODE='23503'; END IF;
    IF NOT EXISTS (
      SELECT 1 FROM public.users u
       WHERE u.principal_id=p_teacher_principal_id AND u.school_id=p_school_id
         AND u.status='active'
    ) THEN RAISE EXCEPTION 'teacher is not active in this school' USING ERRCODE='23503'; END IF;
    IF NOT EXISTS (
      SELECT 1 FROM public.teacher_subject_assignments a
       WHERE a.id=p_teacher_subject_assignment_id AND a.school_id=p_school_id
         AND a.academic_year_id=v_workspace.academic_year_id
         AND a.section_id=p_section_id AND a.subject_id=p_subject_id
         AND a.teacher_principal_id=p_teacher_principal_id AND a.revoked_at IS NULL
    ) THEN RAISE EXCEPTION 'teacher subject assignment is not active for this class and subject' USING ERRCODE='23503'; END IF;
    IF NOT EXISTS (
      SELECT 1 FROM public.timetable_periods p
       JOIN public.timetable_timing_sets ts ON ts.id=p.timing_set_id
       JOIN public.timetable_version_weekdays wd
         ON wd.timetable_version_id=ts.timetable_version_id
        AND wd.school_id=ts.school_id AND wd.academic_year_id=ts.academic_year_id
        AND wd.iso_weekday=p_day_of_week
       WHERE p.id=p_period_id AND p.school_id=p_school_id
         AND p.academic_year_id=v_workspace.academic_year_id
         AND ts.timetable_version_id=v_workspace.child_version_id
         AND p.is_break=FALSE AND wd.day_state='working'
         AND wd.timing_set_id=p.timing_set_id
    ) THEN RAISE EXCEPTION 'period must belong to the working weekday timing set in this workspace' USING ERRCODE='23514'; END IF;

    IF p_operation='create' THEN
      INSERT INTO public.timetable_entries(
        school_id,academic_year_id,section_id,subject_id,teacher_principal_id,
        teacher_subject_assignment_id,period_id,day_of_week,room,
        created_by_principal_id,updated_by_principal_id,timetable_version_id
      ) VALUES (
        p_school_id,v_workspace.academic_year_id,p_section_id,p_subject_id,p_teacher_principal_id,
        p_teacher_subject_assignment_id,p_period_id,p_day_of_week,NULLIF(pg_catalog.btrim(p_room),''),
        p_actor_principal_id,p_actor_principal_id,v_workspace.child_version_id
      ) RETURNING id INTO v_entry_id;
    ELSE
      SELECT e.id INTO v_entry_id FROM public.timetable_entries e
       WHERE e.id=p_entry_id AND e.school_id=p_school_id
         AND e.academic_year_id=v_workspace.academic_year_id
         AND e.timetable_version_id=v_workspace.child_version_id
       FOR UPDATE;
      IF NOT FOUND THEN RAISE EXCEPTION 'workspace allocation not found' USING ERRCODE='P0002'; END IF;
      IF EXISTS(SELECT 1 FROM public.staff_substitutions ss
        WHERE ss.timetable_entry_id=v_entry_id AND ss.school_id=p_school_id
          AND ss.status='active') THEN
        RAISE EXCEPTION 'allocation cannot be changed while an active substitution references it' USING ERRCODE='55000';
      END IF;
      UPDATE public.timetable_entries SET
        section_id=p_section_id,subject_id=p_subject_id,teacher_principal_id=p_teacher_principal_id,
        teacher_subject_assignment_id=p_teacher_subject_assignment_id,period_id=p_period_id,
        day_of_week=p_day_of_week,room=NULLIF(pg_catalog.btrim(p_room),''),
        updated_by_principal_id=p_actor_principal_id,updated_at=statement_timestamp()
       WHERE id=v_entry_id AND school_id=p_school_id
         AND timetable_version_id=v_workspace.child_version_id;
    END IF;
    SELECT pg_catalog.jsonb_build_object(
      'id',e.id,'section_id',e.section_id,'subject_id',e.subject_id,
      'teacher_principal_id',e.teacher_principal_id,
      'teacher_subject_assignment_id',e.teacher_subject_assignment_id,
      'period_id',e.period_id,'day_of_week',e.day_of_week,'room',e.room
    ) INTO v_allocation FROM public.timetable_entries e
     WHERE e.id=v_entry_id AND e.school_id=p_school_id;
  END IF;

  UPDATE public.timetable_published_edit_workspaces w
     SET content_revision=w.content_revision+1,updated_at=statement_timestamp()
   WHERE w.id=p_workspace_id AND w.school_id=p_school_id
  RETURNING w.content_revision INTO v_revision;

  INSERT INTO public.audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
  VALUES(p_actor_principal_id,p_school_id,'school.timetable.published_edit_workspace.allocation_'||p_operation,
         'timetable_edit_workspace',p_workspace_id::TEXT,'success',
         pg_catalog.jsonb_build_object('allocation_id',v_entry_id,
           'expected_revision',p_expected_revision,'content_revision',v_revision));
  RETURN QUERY SELECT v_allocation,v_revision;
END;
$v197_mutate$;

ALTER FUNCTION public.mutate_timetable_published_edit_workspace_allocation(BIGINT,BIGINT,UUID,BIGINT,TEXT,BIGINT,BIGINT,BIGINT,BIGINT,BIGINT,BIGINT,SMALLINT,TEXT) OWNER TO school_owner;
ALTER FUNCTION public.mutate_timetable_published_edit_workspace_allocation(BIGINT,BIGINT,UUID,BIGINT,TEXT,BIGINT,BIGINT,BIGINT,BIGINT,BIGINT,BIGINT,SMALLINT,TEXT) SECURITY DEFINER;
ALTER FUNCTION public.mutate_timetable_published_edit_workspace_allocation(BIGINT,BIGINT,UUID,BIGINT,TEXT,BIGINT,BIGINT,BIGINT,BIGINT,BIGINT,BIGINT,SMALLINT,TEXT) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.mutate_timetable_published_edit_workspace_allocation(BIGINT,BIGINT,UUID,BIGINT,TEXT,BIGINT,BIGINT,BIGINT,BIGINT,BIGINT,BIGINT,SMALLINT,TEXT) FROM PUBLIC,school_timetable_publisher;
GRANT EXECUTE ON FUNCTION public.mutate_timetable_published_edit_workspace_allocation(BIGINT,BIGINT,UUID,BIGINT,TEXT,BIGINT,BIGINT,BIGINT,BIGINT,BIGINT,BIGINT,SMALLINT,TEXT) TO school_runtime;

DO $v197_assert$
BEGIN
  IF NOT has_function_privilege('school_runtime','public.mutate_timetable_published_edit_workspace_allocation(bigint,bigint,uuid,bigint,text,bigint,bigint,bigint,bigint,bigint,bigint,smallint,text)','EXECUTE')
     OR has_function_privilege('school_timetable_publisher','public.mutate_timetable_published_edit_workspace_allocation(bigint,bigint,uuid,bigint,text,bigint,bigint,bigint,bigint,bigint,bigint,smallint,text)','EXECUTE')
     OR has_table_privilege('school_runtime','public.timetable_published_edit_workspaces','SELECT')
     OR has_table_privilege('school_runtime','public.timetable_entries','INSERT')
     OR has_table_privilege('school_runtime','public.timetable_entries','UPDATE')
     OR has_table_privilege('school_runtime','public.timetable_entries','DELETE')
     OR (SELECT p.prosecdef AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
           AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%'
           FROM pg_catalog.pg_proc p
          WHERE p.oid='public.mutate_timetable_published_edit_workspace_allocation(bigint,bigint,uuid,bigint,text,bigint,bigint,bigint,bigint,bigint,bigint,smallint,text)'::regprocedure) IS DISTINCT FROM TRUE THEN
    RAISE EXCEPTION 'V197 workspace allocation mutation security assertions failed';
  END IF;
END;
$v197_assert$;

COMMENT ON FUNCTION public.mutate_timetable_published_edit_workspace_allocation(BIGINT,BIGINT,UUID,BIGINT,TEXT,BIGINT,BIGINT,BIGINT,BIGINT,BIGINT,BIGINT,SMALLINT,TEXT) IS
'Actor-owned opaque-workspace allocation create/update/delete with content revision fencing, V118 weekday/timing-set validation, active assignment checks, overlap constraints, substitution-history preservation, shared schedule mutex and atomic audit.';
