BEGIN;

-- V204: switch Auto-publish OFF before cancelling its schedule rows. The
-- schedule guard deliberately rejects direct cancellation while auto_publish
-- is still enabled; a deletion is allowed to perform the same safe transition
-- inside the already-held school schedule mutex.
CREATE OR REPLACE FUNCTION public.delete_school_timetable_version(
  p_actor_principal_id BIGINT,p_school_id BIGINT,p_timetable_version_id BIGINT
)
RETURNS BOOLEAN
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v204_tombstone$
DECLARE
  v_version public.timetable_versions%ROWTYPE;
  v_lock_key BIGINT;
  v_database_oid OID;
  v_cancelled INTEGER;
BEGIN
  IF p_actor_principal_id IS NULL OR p_actor_principal_id<=0
     OR p_school_id IS NULL OR p_school_id<=0
     OR p_timetable_version_id IS NULL OR p_timetable_version_id<=0 THEN
    RAISE EXCEPTION 'invalid timetable tombstone input' USING ERRCODE='23514';
  END IF;
  IF NOT EXISTS (
    SELECT 1 FROM public.users u JOIN public.schools s ON s.id=u.school_id
     WHERE u.principal_id=p_actor_principal_id AND u.school_id=p_school_id
       AND u.status='active' AND s.status='active'
  ) THEN
    RAISE EXCEPTION 'timetable deletion actor is not active in this school' USING ERRCODE='42501';
  END IF;

  v_lock_key:=pg_catalog.hashtextextended('school-schedule-write:'||p_school_id::TEXT,0);
  SELECT d.oid INTO v_database_oid FROM pg_catalog.pg_database d
   WHERE d.datname=pg_catalog.current_database();
  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_locks l
     WHERE l.locktype='advisory' AND l.pid=pg_catalog.pg_backend_pid()
       AND l.database=v_database_oid
       AND l.classid=((v_lock_key >> 32) & 4294967295)::OID
       AND l.objid=(v_lock_key & 4294967295)::OID
       AND l.objsubid=1 AND l.granted
  ) THEN
    RAISE EXCEPTION 'school schedule write mutex must be acquired before timetable deletion'
      USING ERRCODE='55000';
  END IF;

  SELECT * INTO v_version FROM public.timetable_versions
   WHERE id=p_timetable_version_id AND school_id=p_school_id FOR UPDATE;
  IF NOT FOUND THEN RETURN FALSE; END IF;
  IF v_version.status='published' THEN
    RAISE EXCEPTION 'Published timetable must be withdrawn through the signed lifecycle before deletion'
      USING ERRCODE='55000';
  END IF;

  -- Idempotent retries preserve the original tombstone/audit record.
  IF EXISTS (SELECT 1 FROM public.timetable_version_archives
              WHERE school_id=p_school_id AND timetable_version_id=p_timetable_version_id
                AND removal_action='deleted') THEN
    RETURN TRUE;
  END IF;

  -- The schedule trigger permits cancellation only after Auto-publish has
  -- been switched off. The caller has already withdrawn Published records,
  -- so the version is Draft and this metadata update is allowed.
  UPDATE public.timetable_versions
     SET auto_publish=FALSE,updated_by_principal_id=p_actor_principal_id,
         updated_at=statement_timestamp()
   WHERE id=p_timetable_version_id AND school_id=p_school_id AND status='draft';

  -- Fence queued and claimed Auto-publish work under the same school mutex.
  WITH cancelled AS (
    UPDATE public.timetable_publication_schedules schedule
       SET status='cancelled',lease_token=NULL,lease_expires_at=NULL,
           completed_at=statement_timestamp(),updated_at=statement_timestamp(),
           last_error=NULL
     WHERE schedule.school_id=p_school_id
       AND schedule.timetable_version_id=p_timetable_version_id
       AND schedule.status IN ('scheduled','processing')
    RETURNING schedule.id,schedule.effective_from
  )
  INSERT INTO public.audit_events(
    actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata
  )
  SELECT p_actor_principal_id,p_school_id,
         'school.timetable.publication.schedule_cancelled_by_deletion',
         'timetable_publication_schedule',cancelled.id::TEXT,'success',
         jsonb_build_object(
           'timetable_version_id',p_timetable_version_id,
           'effective_from',cancelled.effective_from,
           'cancellation_mode','school_mutex_fenced'
         )
    FROM cancelled;
  GET DIAGNOSTICS v_cancelled = ROW_COUNT;

  INSERT INTO public.timetable_version_archives(
    school_id,academic_year_id,timetable_version_id,archived_by_principal_id,
    removal_action,removal_reason
  ) VALUES (
    p_school_id,v_version.academic_year_id,p_timetable_version_id,p_actor_principal_id,
    'deleted','User-requested timetable deletion'
  )
  ON CONFLICT(school_id,timetable_version_id) DO UPDATE
    SET archived_by_principal_id=EXCLUDED.archived_by_principal_id,
        archived_at=statement_timestamp(),removal_action='deleted',
        removal_reason=EXCLUDED.removal_reason;

  DELETE FROM public.timetable_publication_alerts alert
   WHERE alert.school_id=p_school_id
     AND (alert.timetable_version_id=p_timetable_version_id
       OR alert.schedule_id IN (
         SELECT schedule.id FROM public.timetable_publication_schedules schedule
          WHERE schedule.school_id=p_school_id
            AND schedule.timetable_version_id=p_timetable_version_id
       ));

  INSERT INTO public.audit_events(
    actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata
  ) VALUES (
    p_actor_principal_id,p_school_id,'school.timetable.version.deleted',
    'timetable_version',p_timetable_version_id::TEXT,'success',
    jsonb_build_object(
      'timetable_version_id',p_timetable_version_id,
      'academic_year_id',v_version.academic_year_id,
      'preserved_timetable_content',true,
      'preserved_substitution_history',true,
      'preserved_publication_history',true,
      'cancelled_auto_publish_schedules',v_cancelled
    )
  );
  RETURN TRUE;
END;
$v204_tombstone$;
ALTER FUNCTION public.delete_school_timetable_version(BIGINT,BIGINT,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.delete_school_timetable_version(BIGINT,BIGINT,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.delete_school_timetable_version(BIGINT,BIGINT,BIGINT) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.delete_school_timetable_version(BIGINT,BIGINT,BIGINT)
  FROM PUBLIC,school_runtime,school_timetable_publisher;

-- The old child-workspace API is not part of the approved same-record edit
-- lifecycle. Keep its schema/history for safe compatibility, but make its
-- creation, mutation, preview/apply and read entrypoints unavailable to both
-- application roles. Read-only child/source predicates remain available to
-- protect/hide historical workspace artifacts.
REVOKE ALL ON FUNCTION public.open_timetable_published_edit_workspace(BIGINT,BIGINT,BIGINT,BIGINT)
  FROM PUBLIC,school_runtime,school_timetable_publisher;
REVOKE ALL ON FUNCTION public.read_timetable_published_edit_workspace(BIGINT,BIGINT,UUID)
  FROM PUBLIC,school_runtime,school_timetable_publisher;
REVOKE ALL ON FUNCTION public.discard_timetable_published_edit_workspace(BIGINT,BIGINT,UUID)
  FROM PUBLIC,school_runtime,school_timetable_publisher;
REVOKE ALL ON FUNCTION public.mutate_timetable_published_edit_workspace_period(
  BIGINT,BIGINT,UUID,BIGINT,TEXT,BIGINT,BIGINT,INTEGER,TEXT,TEXT,TEXT,BOOLEAN
) FROM PUBLIC,school_runtime,school_timetable_publisher;
REVOKE ALL ON FUNCTION public.mutate_timetable_published_edit_workspace_configuration(
  BIGINT,BIGINT,UUID,BIGINT,TEXT,BIGINT,TEXT,INTEGER,SMALLINT,TEXT,BIGINT
) FROM PUBLIC,school_runtime,school_timetable_publisher;
REVOKE ALL ON FUNCTION public.mutate_timetable_published_edit_workspace_metadata(
  BIGINT,BIGINT,UUID,BIGINT,TEXT,DATE,DATE
) FROM PUBLIC,school_runtime,school_timetable_publisher;
REVOKE ALL ON FUNCTION public.mutate_timetable_published_edit_workspace_allocation(
  BIGINT,BIGINT,UUID,BIGINT,TEXT,BIGINT,BIGINT,BIGINT,BIGINT,BIGINT,BIGINT,SMALLINT,TEXT
) FROM PUBLIC,school_runtime,school_timetable_publisher;
REVOKE ALL ON FUNCTION public.complete_timetable_published_edit_workspace_apply(
  BIGINT,BIGINT,UUID,BIGINT,BIGINT,BIGINT,DATE
) FROM PUBLIC,school_runtime,school_timetable_publisher;
REVOKE ALL ON FUNCTION public.read_timetable_published_edit_workspace_apply_result(
  BIGINT,BIGINT,UUID,BIGINT
) FROM PUBLIC,school_runtime,school_timetable_publisher;
REVOKE ALL ON FUNCTION public.withdraw_timetable_publication_for_workspace_apply(
  TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA,BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT,UUID,BIGINT
) FROM PUBLIC,school_runtime,school_timetable_publisher;

DO $v204_assert$
DECLARE
  v_definition TEXT;
  v_autopublish_position INTEGER;
  v_cancel_position INTEGER;
BEGIN
  SELECT pg_catalog.pg_get_functiondef(
    'public.delete_school_timetable_version(bigint,bigint,bigint)'::regprocedure
  ) INTO v_definition;
  v_autopublish_position:=position('SET auto_publish=FALSE' IN v_definition);
  v_cancel_position:=position('WITH cancelled AS' IN v_definition);
  IF v_autopublish_position=0 OR v_cancel_position=0 OR v_autopublish_position>=v_cancel_position THEN
    RAISE EXCEPTION 'V204 must disable Auto-publish before cancelling its schedule rows';
  END IF;
  IF pg_catalog.has_function_privilege('school_runtime',
       'public.delete_school_timetable_version(bigint,bigint,bigint)','EXECUTE')
     OR pg_catalog.has_function_privilege('school_timetable_publisher',
       'public.delete_school_timetable_version(bigint,bigint,bigint)','EXECUTE') THEN
    RAISE EXCEPTION 'V204 tombstone function must remain publisher-wrapper-only';
  END IF;
  IF pg_catalog.has_function_privilege('school_runtime',
       'public.open_timetable_published_edit_workspace(bigint,bigint,bigint,bigint)','EXECUTE')
     OR pg_catalog.has_function_privilege('school_runtime',
       'public.read_timetable_published_edit_workspace(bigint,bigint,uuid)','EXECUTE')
     OR pg_catalog.has_function_privilege('school_runtime',
       'public.discard_timetable_published_edit_workspace(bigint,bigint,uuid)','EXECUTE')
     OR pg_catalog.has_function_privilege('school_runtime',
       'public.mutate_timetable_published_edit_workspace_period(bigint,bigint,uuid,bigint,text,bigint,bigint,integer,text,text,text,boolean)','EXECUTE')
     OR pg_catalog.has_function_privilege('school_runtime',
       'public.mutate_timetable_published_edit_workspace_configuration(bigint,bigint,uuid,bigint,text,bigint,text,integer,smallint,text,bigint)','EXECUTE')
     OR pg_catalog.has_function_privilege('school_runtime',
       'public.mutate_timetable_published_edit_workspace_metadata(bigint,bigint,uuid,bigint,text,date,date)','EXECUTE')
     OR pg_catalog.has_function_privilege('school_runtime',
       'public.mutate_timetable_published_edit_workspace_allocation(bigint,bigint,uuid,bigint,text,bigint,bigint,bigint,bigint,bigint,bigint,smallint,text)','EXECUTE')
     OR pg_catalog.has_function_privilege('school_runtime',
       'public.complete_timetable_published_edit_workspace_apply(bigint,bigint,uuid,bigint,bigint,bigint,date)','EXECUTE')
     OR pg_catalog.has_function_privilege('school_runtime',
       'public.read_timetable_published_edit_workspace_apply_result(bigint,bigint,uuid,bigint)','EXECUTE')
     OR pg_catalog.has_function_privilege('school_timetable_publisher',
       'public.withdraw_timetable_publication_for_workspace_apply(text,bytea,bytea,timestamp with time zone,bytea,bigint,bigint,bigint,bigint,date,text,bigint,uuid,bigint)','EXECUTE') THEN
    RAISE EXCEPTION 'V204 legacy Published-edit workspace functions remain executable by application roles';
  END IF;
END;
$v204_assert$;

COMMIT;
