-- V198: finalize a Published-edit workspace only after its signed replacement pair exists.
DO $v198_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V198 must run as school_owner; current_user=%',current_user;
  END IF;
  IF to_regclass('public.timetable_published_edit_workspaces') IS NULL
     OR to_regclass('public.timetable_publication_lifecycle_events') IS NULL THEN
    RAISE EXCEPTION 'V198 requires workspace and publication lifecycle storage';
  END IF;
END;
$v198_owner_check$;

ALTER TABLE public.timetable_published_edit_workspaces
  ADD COLUMN applied_withdrawal_event_id BIGINT,
  ADD COLUMN successor_publication_id BIGINT,
  ADD COLUMN applied_effective_date DATE;

ALTER TABLE public.timetable_published_edit_workspaces
  ADD CONSTRAINT fk_timetable_edit_workspace_applied_withdrawal
    FOREIGN KEY(applied_withdrawal_event_id,school_id)
    REFERENCES public.timetable_publication_lifecycle_events(id,school_id) ON DELETE RESTRICT,
  ADD CONSTRAINT fk_timetable_edit_workspace_successor_publication
    FOREIGN KEY(successor_publication_id,school_id)
    REFERENCES public.timetable_publications(id,school_id) ON DELETE RESTRICT,
  ADD CONSTRAINT ck_timetable_edit_workspace_apply_result
    CHECK (
      (state='applied' AND applied_withdrawal_event_id IS NOT NULL
        AND successor_publication_id IS NOT NULL AND applied_effective_date IS NOT NULL)
      OR
      (state<>'applied' AND applied_withdrawal_event_id IS NULL
        AND successor_publication_id IS NULL AND applied_effective_date IS NULL)
    );

CREATE FUNCTION public.complete_timetable_published_edit_workspace_apply(
  p_actor_principal_id BIGINT,
  p_school_id BIGINT,
  p_workspace_id UUID,
  p_expected_revision BIGINT,
  p_withdrawal_event_id BIGINT,
  p_successor_publication_id BIGINT,
  p_effective_date DATE
)
RETURNS TABLE(workspace_state TEXT,closed_at TIMESTAMPTZ,successor_publication_id BIGINT,effective_date DATE)
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v198_complete$
DECLARE
  v_workspace public.timetable_published_edit_workspaces%ROWTYPE;
  v_closed_at TIMESTAMPTZ;
BEGIN
  IF p_actor_principal_id IS NULL OR p_actor_principal_id<=0
     OR p_school_id IS NULL OR p_school_id<=0 OR p_workspace_id IS NULL
     OR p_expected_revision IS NULL OR p_expected_revision<=0
     OR p_withdrawal_event_id IS NULL OR p_withdrawal_event_id<=0
     OR p_successor_publication_id IS NULL OR p_successor_publication_id<=0
     OR p_effective_date IS NULL THEN
    RAISE EXCEPTION 'invalid Published edit workspace Apply completion input' USING ERRCODE='23514';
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
  IF NOT FOUND THEN RAISE EXCEPTION 'Published edit workspace not found' USING ERRCODE='P0002'; END IF;

  IF v_workspace.state='applied' THEN
    IF v_workspace.content_revision<>p_expected_revision
       OR v_workspace.applied_withdrawal_event_id<>p_withdrawal_event_id
       OR v_workspace.successor_publication_id<>p_successor_publication_id
       OR v_workspace.applied_effective_date<>p_effective_date THEN
      RAISE EXCEPTION 'Published edit workspace was already applied with a different result' USING ERRCODE='40001';
    END IF;
    RETURN QUERY SELECT v_workspace.state,v_workspace.closed_at,
                        v_workspace.successor_publication_id,v_workspace.applied_effective_date;
    RETURN;
  END IF;

  IF v_workspace.state<>'editing' OR v_workspace.expires_at<=statement_timestamp() THEN
    RAISE EXCEPTION 'Published edit workspace is not editable or has expired' USING ERRCODE='55000';
  END IF;
  IF v_workspace.content_revision<>p_expected_revision THEN
    RAISE EXCEPTION 'workspace content changed; reload before applying' USING ERRCODE='40001';
  END IF;

  IF NOT EXISTS (
    SELECT 1
      FROM public.timetable_publication_lifecycle_events withdrawal
      JOIN public.timetable_publication_lifecycle_events successor_event
        ON successor_event.school_id=withdrawal.school_id
       AND successor_event.predecessor_event_id=withdrawal.id
       AND successor_event.event_type='published'
      JOIN public.timetable_publications successor
        ON successor.id=successor_event.publication_id
       AND successor.school_id=successor_event.school_id
      JOIN public.timetable_versions child
        ON child.id=successor.timetable_version_id
       AND child.school_id=successor.school_id
       AND child.academic_year_id=v_workspace.academic_year_id
     WHERE withdrawal.id=p_withdrawal_event_id
       AND withdrawal.school_id=p_school_id
       AND withdrawal.event_type='withdrawn'
       AND withdrawal.publication_id=v_workspace.source_publication_id
       AND withdrawal.predecessor_event_id=v_workspace.source_lifecycle_head_event_id
       AND withdrawal.effective_school_date=p_effective_date
       AND successor.id=p_successor_publication_id
       AND successor.timetable_version_id=v_workspace.child_version_id
       AND successor.effective_from=p_effective_date
       AND child.status='published'
  ) THEN
    RAISE EXCEPTION 'signed source withdrawal and successor publication do not form the expected Apply pair' USING ERRCODE='55000';
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM public.timetable_versions source
     WHERE source.id=v_workspace.source_version_id
       AND source.school_id=p_school_id
       AND source.academic_year_id=v_workspace.academic_year_id
       AND source.status='draft'
  ) THEN
    RAISE EXCEPTION 'Published source did not transition to Draft after successor publication' USING ERRCODE='55000';
  END IF;

  v_closed_at:=statement_timestamp();
  UPDATE public.timetable_published_edit_workspaces w
     SET state='applied',closed_at=v_closed_at,updated_at=v_closed_at,
         applied_withdrawal_event_id=p_withdrawal_event_id,
         successor_publication_id=p_successor_publication_id,
         applied_effective_date=p_effective_date
   WHERE w.id=p_workspace_id AND w.school_id=p_school_id;

  INSERT INTO public.audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
  VALUES(p_actor_principal_id,p_school_id,'school.timetable.published_edit_workspace.applied',
         'timetable_edit_workspace',p_workspace_id::TEXT,'success',
         pg_catalog.jsonb_build_object('source_version_id',v_workspace.source_version_id,
           'source_publication_id',v_workspace.source_publication_id,
           'successor_publication_id',p_successor_publication_id,
           'withdrawal_event_id',p_withdrawal_event_id,
           'effective_date',p_effective_date,
           'content_revision',p_expected_revision));

  RETURN QUERY SELECT 'applied'::TEXT,v_closed_at,p_successor_publication_id,p_effective_date;
END;
$v198_complete$;

ALTER FUNCTION public.complete_timetable_published_edit_workspace_apply(BIGINT,BIGINT,UUID,BIGINT,BIGINT,BIGINT,DATE) OWNER TO school_owner;
ALTER FUNCTION public.complete_timetable_published_edit_workspace_apply(BIGINT,BIGINT,UUID,BIGINT,BIGINT,BIGINT,DATE) SECURITY DEFINER;
ALTER FUNCTION public.complete_timetable_published_edit_workspace_apply(BIGINT,BIGINT,UUID,BIGINT,BIGINT,BIGINT,DATE) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.complete_timetable_published_edit_workspace_apply(BIGINT,BIGINT,UUID,BIGINT,BIGINT,BIGINT,DATE) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.complete_timetable_published_edit_workspace_apply(BIGINT,BIGINT,UUID,BIGINT,BIGINT,BIGINT,DATE) TO school_runtime,school_timetable_publisher;

DO $v198_assert$
BEGIN
  IF NOT has_function_privilege('school_runtime','public.complete_timetable_published_edit_workspace_apply(bigint,bigint,uuid,bigint,bigint,bigint,date)','EXECUTE')
     OR NOT has_function_privilege('school_timetable_publisher','public.complete_timetable_published_edit_workspace_apply(bigint,bigint,uuid,bigint,bigint,bigint,date)','EXECUTE')
     OR has_table_privilege('school_runtime','public.timetable_published_edit_workspaces','SELECT')
     OR (SELECT p.prosecdef AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
           AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%'
           FROM pg_catalog.pg_proc p
          WHERE p.oid='public.complete_timetable_published_edit_workspace_apply(bigint,bigint,uuid,bigint,bigint,bigint,date)'::regprocedure) IS DISTINCT FROM TRUE THEN
    RAISE EXCEPTION 'V198 workspace Apply completion security assertions failed';
  END IF;
END;
$v198_assert$;


CREATE FUNCTION public.read_timetable_published_edit_workspace_apply_result(
  p_actor_principal_id BIGINT,p_school_id BIGINT,p_workspace_id UUID,p_expected_revision BIGINT
)
RETURNS TABLE(workspace_state TEXT,successor_publication_id BIGINT,effective_date DATE)
LANGUAGE SQL
STABLE
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v198_result$
  SELECT w.state,w.successor_publication_id,w.applied_effective_date
    FROM public.timetable_published_edit_workspaces w
   WHERE w.id=p_workspace_id AND w.school_id=p_school_id
     AND w.editor_principal_id=p_actor_principal_id
     AND w.state='applied' AND w.content_revision=p_expected_revision
$v198_result$;

ALTER FUNCTION public.read_timetable_published_edit_workspace_apply_result(BIGINT,BIGINT,UUID,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.read_timetable_published_edit_workspace_apply_result(BIGINT,BIGINT,UUID,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.read_timetable_published_edit_workspace_apply_result(BIGINT,BIGINT,UUID,BIGINT) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.read_timetable_published_edit_workspace_apply_result(BIGINT,BIGINT,UUID,BIGINT) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.read_timetable_published_edit_workspace_apply_result(BIGINT,BIGINT,UUID,BIGINT) TO school_runtime,school_timetable_publisher;

COMMENT ON FUNCTION public.complete_timetable_published_edit_workspace_apply(BIGINT,BIGINT,UUID,BIGINT,BIGINT,BIGINT,DATE) IS
'Closes an actor-owned Published-edit workspace only after verifying the signed source withdrawal and successor publication are linked in the immutable lifecycle stream at the same exact effective date, with source Draft and child Published; exact-result replay is available through the actor-bound Apply result reader.';
