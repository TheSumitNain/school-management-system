-- V200: append the source withdrawal for workspace Apply without moving its
-- version to Draft. V181's successor publication function performs that
-- transition only after the successor publication event is appended.
DO $v200_owner_check$
BEGIN
  IF current_user<>'school_owner' THEN
    RAISE EXCEPTION 'V200 must run as school_owner; current_user=%',current_user;
  END IF;
  IF to_regprocedure('public.consume_timetable_publication_withdrawal_assertion(text,bytea,bytea,timestamp with time zone,bytea,bigint,bigint,bigint,bigint,date,text,bigint)') IS NULL
     OR to_regprocedure('public.cancel_timetable_publication_schedules_for_withdrawal(bigint,bigint,bigint)') IS NULL
     OR to_regclass('public.timetable_published_edit_workspaces') IS NULL THEN
    RAISE EXCEPTION 'V200 requires signed withdrawal, schedule cancellation and workspace primitives';
  END IF;
END;
$v200_owner_check$;

CREATE FUNCTION public.withdraw_timetable_publication_for_workspace_apply(
  p_key_id TEXT,p_key BYTEA,p_signature BYTEA,p_issued_at TIMESTAMPTZ,p_nonce BYTEA,
  p_actor_principal_id BIGINT,p_school_id BIGINT,p_timetable_version_id BIGINT,
  p_publication_id BIGINT,p_effective_school_date DATE,p_reason TEXT,
  p_expected_lifecycle_head_id BIGINT,p_workspace_id UUID,p_expected_revision BIGINT
)
RETURNS BIGINT
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v200_withdraw$
DECLARE
  v_workspace public.timetable_published_edit_workspaces%ROWTYPE;
  v_version public.timetable_versions%ROWTYPE;
  v_publication public.timetable_publications%ROWTYPE;
  v_head_id BIGINT;
  v_event_id BIGINT;
  v_cancelled INTEGER;
BEGIN
  IF p_workspace_id IS NULL OR p_expected_revision IS NULL OR p_expected_revision<=0
     OR p_school_id IS NULL OR p_school_id<=0 THEN
    RAISE EXCEPTION 'invalid workspace Apply withdrawal identity' USING ERRCODE='23514';
  END IF;

  PERFORM pg_catalog.pg_advisory_xact_lock(
    pg_catalog.hashtextextended('school-schedule-write:'||p_school_id::TEXT,0)
  );

  SELECT * INTO v_workspace
    FROM public.timetable_published_edit_workspaces w
   WHERE w.id=p_workspace_id AND w.school_id=p_school_id
     AND w.editor_principal_id=p_actor_principal_id
   FOR UPDATE;
  IF NOT FOUND OR v_workspace.state<>'editing'
     OR v_workspace.expires_at<=statement_timestamp()
     OR v_workspace.content_revision<>p_expected_revision
     OR v_workspace.source_version_id<>p_timetable_version_id
     OR v_workspace.source_publication_id<>p_publication_id
     OR v_workspace.source_lifecycle_head_event_id IS DISTINCT FROM p_expected_lifecycle_head_id THEN
    RAISE EXCEPTION 'Published edit workspace changed before source withdrawal' USING ERRCODE='40001';
  END IF;

  PERFORM public.consume_timetable_publication_withdrawal_assertion(
    p_key_id,p_key,p_signature,p_issued_at,p_nonce,
    p_actor_principal_id,p_school_id,p_timetable_version_id,p_publication_id,
    p_effective_school_date,p_reason,p_expected_lifecycle_head_id
  );

  SELECT * INTO v_version
    FROM public.timetable_versions version
   WHERE version.id=p_timetable_version_id AND version.school_id=p_school_id
   FOR UPDATE;
  IF NOT FOUND OR v_version.academic_year_id<>v_workspace.academic_year_id
     OR v_version.status<>'published' THEN
    RAISE EXCEPTION 'workspace source must remain Published until successor append' USING ERRCODE='55000';
  END IF;

  SELECT * INTO v_publication
    FROM public.timetable_publications publication
   WHERE publication.id=p_publication_id AND publication.school_id=p_school_id
     AND publication.timetable_version_id=p_timetable_version_id
     AND publication.academic_year_id=v_version.academic_year_id
   FOR SHARE;
  IF NOT FOUND OR p_effective_school_date<v_publication.effective_from THEN
    RAISE EXCEPTION 'source publication does not support the selected withdrawal date' USING ERRCODE='55000';
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM public.timetable_publication_lifecycle_events event
     WHERE event.school_id=p_school_id AND event.publication_id=p_publication_id
       AND event.event_type='published'
  ) OR EXISTS (
    SELECT 1 FROM public.timetable_publication_lifecycle_events event
     WHERE event.school_id=p_school_id AND event.publication_id=p_publication_id
       AND event.event_type='withdrawn'
  ) THEN
    RAISE EXCEPTION 'source publication is already withdrawn or has no publish event' USING ERRCODE='55000';
  END IF;

  SELECT event.id INTO v_head_id
    FROM public.timetable_publication_lifecycle_events event
   WHERE event.school_id=p_school_id
     AND NOT EXISTS (
       SELECT 1 FROM public.timetable_publication_lifecycle_events successor
        WHERE successor.school_id=event.school_id
          AND successor.predecessor_event_id=event.id
     )
   FOR UPDATE;
  IF v_head_id IS DISTINCT FROM p_expected_lifecycle_head_id THEN
    RAISE EXCEPTION 'timetable publication lifecycle changed before workspace Apply' USING ERRCODE='40001';
  END IF;

  v_cancelled:=public.cancel_timetable_publication_schedules_for_withdrawal(
    p_actor_principal_id,p_school_id,p_timetable_version_id
  );

  INSERT INTO public.timetable_publication_lifecycle_events(
    school_id,event_type,publication_id,predecessor_event_id,
    effective_school_date,actor_principal_id,reason,recorded_at,provenance,
    assertion_key_id,assertion_issued_at,assertion_nonce
  ) VALUES (
    p_school_id,'withdrawn',p_publication_id,v_head_id,
    p_effective_school_date,p_actor_principal_id,btrim(p_reason),
    statement_timestamp(),'signed',p_key_id,p_issued_at,p_nonce
  ) RETURNING id INTO v_event_id;

  -- Intentionally do not update source.status here. The V181 successor
  -- publication append transitions the predecessor only after its event exists.
  INSERT INTO public.audit_events(
    actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata
  ) VALUES (
    p_actor_principal_id,p_school_id,'school.timetable.version.withdrawn_for_workspace_apply',
    'timetable_publication',p_publication_id::TEXT,'success',
    jsonb_build_object('timetable_version_id',p_timetable_version_id,
      'publication_id',p_publication_id,'lifecycle_event_id',v_event_id,
      'effective_school_date',p_effective_school_date,
      'workspace_id',p_workspace_id,'content_revision',p_expected_revision,
      'cancelled_auto_publish_schedules',v_cancelled,
      'source_status_transition_deferred_until_successor_append',true)
  );

  RETURN v_event_id;
END;
$v200_withdraw$;

ALTER FUNCTION public.withdraw_timetable_publication_for_workspace_apply(TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA,BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT,UUID,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.withdraw_timetable_publication_for_workspace_apply(TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA,BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT,UUID,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.withdraw_timetable_publication_for_workspace_apply(TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA,BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT,UUID,BIGINT) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.withdraw_timetable_publication_for_workspace_apply(TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA,BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT,UUID,BIGINT) FROM PUBLIC,school_runtime;
GRANT EXECUTE ON FUNCTION public.withdraw_timetable_publication_for_workspace_apply(TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA,BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT,UUID,BIGINT) TO school_timetable_publisher;

DO $v200_assert$
BEGIN
  IF NOT has_function_privilege('school_timetable_publisher','public.withdraw_timetable_publication_for_workspace_apply(text,bytea,bytea,timestamp with time zone,bytea,bigint,bigint,bigint,bigint,date,text,bigint,uuid,bigint)','EXECUTE')
     OR has_function_privilege('school_runtime','public.withdraw_timetable_publication_for_workspace_apply(text,bytea,bytea,timestamp with time zone,bytea,bigint,bigint,bigint,bigint,date,text,bigint,uuid,bigint)','EXECUTE')
     OR has_table_privilege('school_timetable_publisher','public.timetable_published_edit_workspaces','SELECT')
     OR (SELECT p.prosecdef AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
           AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%'
           FROM pg_catalog.pg_proc p
          WHERE p.oid='public.withdraw_timetable_publication_for_workspace_apply(text,bytea,bytea,timestamp with time zone,bytea,bigint,bigint,bigint,bigint,date,text,bigint,uuid,bigint)'::regprocedure) IS DISTINCT FROM TRUE
     OR pg_catalog.pg_get_functiondef('public.withdraw_timetable_publication_for_workspace_apply(text,bytea,bytea,timestamp with time zone,bytea,bigint,bigint,bigint,bigint,date,text,bigint,uuid,bigint)'::regprocedure) LIKE '%UPDATE public.timetable_versions%' THEN
    RAISE EXCEPTION 'V200 deferred workspace source withdrawal boundary assertions failed';
  END IF;
END;
$v200_assert$;

COMMENT ON FUNCTION public.withdraw_timetable_publication_for_workspace_apply(TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA,BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT,UUID,BIGINT) IS
'Appends a signed withdrawal for the exact actor-owned Published-edit workspace source and effective date without changing source version status. The V181 successor publication append transitions the source to Draft only after the successor event succeeds; both events must share the caller transaction.';
