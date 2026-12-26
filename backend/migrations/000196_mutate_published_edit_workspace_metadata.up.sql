-- V196: edit workspace-owned timetable name and inclusive date window without touching its Published source.
DO $v196_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V196 must run as school_owner; current_user=%',current_user;
  END IF;
  IF to_regclass('public.timetable_published_edit_workspaces') IS NULL
     OR to_regclass('public.timetable_versions') IS NULL THEN
    RAISE EXCEPTION 'V196 requires the Published edit workspace foundation';
  END IF;
END;
$v196_owner_check$;

CREATE FUNCTION public.mutate_timetable_published_edit_workspace_metadata(
  p_actor_principal_id BIGINT,
  p_school_id BIGINT,
  p_workspace_id UUID,
  p_expected_revision BIGINT,
  p_name TEXT,
  p_start_date DATE,
  p_end_date DATE
)
RETURNS TABLE(item JSONB,content_revision BIGINT)
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v196_mutate$
DECLARE
  v_workspace public.timetable_published_edit_workspaces%ROWTYPE;
  v_version public.timetable_versions%ROWTYPE;
  v_revision BIGINT;
  v_item JSONB;
BEGIN
  IF p_actor_principal_id IS NULL OR p_actor_principal_id<=0
     OR p_school_id IS NULL OR p_school_id<=0 OR p_workspace_id IS NULL
     OR p_expected_revision IS NULL OR p_expected_revision<=0
     OR p_name IS NULL OR pg_catalog.char_length(pg_catalog.btrim(p_name)) NOT BETWEEN 1 AND 120
     OR p_start_date IS NULL OR p_end_date IS NULL OR p_end_date<p_start_date THEN
    RAISE EXCEPTION 'valid workspace name, Start Date and End Date are required; End Date cannot precede Start Date'
      USING ERRCODE='23514';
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

  SELECT v.* INTO v_version
    FROM public.timetable_versions v
   WHERE v.id=v_workspace.child_version_id AND v.school_id=p_school_id
     AND v.academic_year_id=v_workspace.academic_year_id AND v.status='draft'
   FOR UPDATE;
  IF NOT FOUND THEN RAISE EXCEPTION 'workspace child is unavailable' USING ERRCODE='55000'; END IF;

  UPDATE public.timetable_versions
     SET name=pg_catalog.btrim(p_name),
         start_date=p_start_date,
         end_date=p_end_date,
         auto_publish=FALSE,
         updated_by_principal_id=p_actor_principal_id,
         updated_at=statement_timestamp()
   WHERE id=v_workspace.child_version_id AND school_id=p_school_id
     AND academic_year_id=v_workspace.academic_year_id AND status='draft'
  RETURNING * INTO v_version;

  v_item:=pg_catalog.jsonb_build_object(
    'name',v_version.name,'start_date',v_version.start_date,
    'end_date',v_version.end_date,'auto_publish',v_version.auto_publish
  );
  UPDATE public.timetable_published_edit_workspaces w
     SET content_revision=w.content_revision+1,updated_at=statement_timestamp()
   WHERE w.id=p_workspace_id AND w.school_id=p_school_id
  RETURNING w.content_revision INTO v_revision;

  INSERT INTO public.audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
  VALUES(p_actor_principal_id,p_school_id,'school.timetable.published_edit_workspace.metadata_updated',
         'timetable_edit_workspace',p_workspace_id::TEXT,'success',
         pg_catalog.jsonb_build_object(
           'source_version_id',v_workspace.source_version_id,
           'child_version_id',v_workspace.child_version_id,
           'name',v_version.name,'start_date',v_version.start_date,'end_date',v_version.end_date,
           'expected_revision',p_expected_revision,'content_revision',v_revision
         ));
  RETURN QUERY SELECT v_item,v_revision;
END;
$v196_mutate$;

ALTER FUNCTION public.mutate_timetable_published_edit_workspace_metadata(BIGINT,BIGINT,UUID,BIGINT,TEXT,DATE,DATE) OWNER TO school_owner;
ALTER FUNCTION public.mutate_timetable_published_edit_workspace_metadata(BIGINT,BIGINT,UUID,BIGINT,TEXT,DATE,DATE) SECURITY DEFINER;
ALTER FUNCTION public.mutate_timetable_published_edit_workspace_metadata(BIGINT,BIGINT,UUID,BIGINT,TEXT,DATE,DATE) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.mutate_timetable_published_edit_workspace_metadata(BIGINT,BIGINT,UUID,BIGINT,TEXT,DATE,DATE) FROM PUBLIC,school_timetable_publisher;
GRANT EXECUTE ON FUNCTION public.mutate_timetable_published_edit_workspace_metadata(BIGINT,BIGINT,UUID,BIGINT,TEXT,DATE,DATE) TO school_runtime;

DO $v196_assert$
BEGIN
  IF NOT has_function_privilege('school_runtime','public.mutate_timetable_published_edit_workspace_metadata(bigint,bigint,uuid,bigint,text,date,date)','EXECUTE')
     OR has_function_privilege('school_timetable_publisher','public.mutate_timetable_published_edit_workspace_metadata(bigint,bigint,uuid,bigint,text,date,date)','EXECUTE')
     OR has_table_privilege('school_runtime','public.timetable_published_edit_workspaces','SELECT')
     OR has_table_privilege('school_runtime','public.timetable_versions','UPDATE')
     OR (SELECT p.prosecdef AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
           AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%'
           FROM pg_catalog.pg_proc p
          WHERE p.oid='public.mutate_timetable_published_edit_workspace_metadata(bigint,bigint,uuid,bigint,text,date,date)'::regprocedure) IS DISTINCT FROM TRUE THEN
    RAISE EXCEPTION 'V196 workspace metadata mutation security assertions failed';
  END IF;
END;
$v196_assert$;

COMMENT ON FUNCTION public.mutate_timetable_published_edit_workspace_metadata(BIGINT,BIGINT,UUID,BIGINT,TEXT,DATE,DATE) IS
'Updates only the actor-owned staged child name and inclusive date window using opaque workspace identity and revision fencing. Auto-publish remains disabled; the Published source is never modified.';
