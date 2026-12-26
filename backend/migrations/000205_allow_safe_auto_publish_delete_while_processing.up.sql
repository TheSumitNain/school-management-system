BEGIN;

CREATE TABLE public.timetable_version_deletion_transactions (
  transaction_id BIGINT PRIMARY KEY CHECK (transaction_id>0),
  school_id BIGINT NOT NULL CHECK (school_id>0),
  timetable_version_id BIGINT NOT NULL CHECK (timetable_version_id>0),
  actor_principal_id BIGINT NOT NULL CHECK (actor_principal_id>0),
  created_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp()
);
ALTER TABLE public.timetable_version_deletion_transactions OWNER TO school_owner;
REVOKE ALL ON TABLE public.timetable_version_deletion_transactions
  FROM PUBLIC,school_runtime,school_timetable_publisher;

CREATE OR REPLACE FUNCTION public.assert_timetable_version_deletion_finished()
RETURNS TRIGGER
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public,pg_temp
AS $v205_guard$
BEGIN
  IF EXISTS (
    SELECT 1 FROM public.timetable_version_deletion_transactions pending
     WHERE pending.transaction_id=NEW.transaction_id
  ) THEN
    RAISE EXCEPTION 'timetable deletion transaction marker must be cleared before commit'
      USING ERRCODE='23514';
  END IF;
  RETURN NULL;
END;
$v205_guard$;
ALTER FUNCTION public.assert_timetable_version_deletion_finished() OWNER TO school_owner;
ALTER FUNCTION public.assert_timetable_version_deletion_finished() SECURITY DEFINER;
ALTER FUNCTION public.assert_timetable_version_deletion_finished()
  SET search_path=pg_catalog,public,pg_temp;
REVOKE ALL ON FUNCTION public.assert_timetable_version_deletion_finished()
  FROM PUBLIC,school_runtime,school_timetable_publisher;

CREATE CONSTRAINT TRIGGER timetable_version_deletion_must_finish
AFTER INSERT ON public.timetable_version_deletion_transactions
DEFERRABLE INITIALLY DEFERRED
FOR EACH ROW
EXECUTE FUNCTION public.assert_timetable_version_deletion_finished();

-- A processing schedule is safe to cancel only inside the owner-controlled
-- deletion transaction after it has acquired the school schedule mutex. The
-- private marker distinguishes that path from an ordinary editor OFF action.
CREATE OR REPLACE FUNCTION public.sync_timetable_version_auto_publish_schedule()
RETURNS TRIGGER
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v205_sync$
DECLARE
  v_actor BIGINT;
  v_schedule_id BIGINT;
  v_schedule_date DATE;
  v_schedule_status TEXT;
  v_cancelled BOOLEAN;
BEGIN
  IF TG_OP='UPDATE'
     AND NEW.start_date IS NOT DISTINCT FROM OLD.start_date
     AND NEW.end_date IS NOT DISTINCT FROM OLD.end_date
     AND NEW.auto_publish IS NOT DISTINCT FROM OLD.auto_publish THEN
    RETURN NEW;
  END IF;

  v_actor := COALESCE(NEW.updated_by_principal_id,NEW.created_by_principal_id);
  IF v_actor IS NULL OR v_actor<=0 THEN
    RAISE EXCEPTION 'Auto-publish schedule requires a valid timetable editor'
      USING ERRCODE='23514';
  END IF;

  SELECT s.id,s.effective_from,s.status
    INTO v_schedule_id,v_schedule_date,v_schedule_status
    FROM public.timetable_publication_schedules s
   WHERE s.school_id=NEW.school_id
     AND s.timetable_version_id=NEW.id
     AND s.status IN ('scheduled','processing')
   ORDER BY s.id DESC
   LIMIT 1
   FOR UPDATE;

  IF NOT NEW.auto_publish THEN
    IF EXISTS (
      SELECT 1 FROM public.timetable_version_deletion_transactions deletion
       WHERE deletion.transaction_id=pg_catalog.txid_current()
         AND deletion.school_id=NEW.school_id
         AND deletion.timetable_version_id=NEW.id
         AND deletion.actor_principal_id=v_actor
    ) THEN
      RETURN NEW;
    END IF;
    -- Ordinary editor cancellation remains restricted to a pending schedule.
    IF TG_OP='UPDATE' AND OLD.auto_publish AND v_schedule_id IS NOT NULL THEN
      IF v_schedule_status<>'scheduled' THEN
        RAISE EXCEPTION 'Auto-publish schedule is already processing and cannot be turned off yet'
          USING ERRCODE='55000';
      END IF;
      SELECT public.cancel_timetable_publication_schedule(v_actor,NEW.school_id,v_schedule_id)
        INTO v_cancelled;
      IF NOT v_cancelled THEN
        RAISE EXCEPTION 'Auto-publish schedule could not be cancelled; reload timetable status and try again'
          USING ERRCODE='55000';
      END IF;
    END IF;
    RETURN NEW;
  END IF;

  IF NEW.start_date IS NULL OR NEW.end_date IS NULL OR NEW.end_date<NEW.start_date THEN
    RAISE EXCEPTION 'Auto-publish requires a valid configured Start Date and End Date'
      USING ERRCODE='23514';
  END IF;

  IF v_schedule_id IS NOT NULL THEN
    IF v_schedule_status='processing' THEN
      RAISE EXCEPTION 'Auto-publish schedule is already processing; its configured Start Date cannot be changed now'
        USING ERRCODE='55000';
    END IF;
    IF v_schedule_date=NEW.start_date THEN
      RETURN NEW;
    END IF;
    SELECT public.cancel_timetable_publication_schedule(v_actor,NEW.school_id,v_schedule_id)
      INTO v_cancelled;
    IF NOT v_cancelled THEN
      RAISE EXCEPTION 'Existing Auto-publish schedule could not be rescheduled'
        USING ERRCODE='55000';
    END IF;
  END IF;

  PERFORM public.schedule_timetable_version_publication(
    v_actor,NEW.school_id,NEW.academic_year_id,NEW.id,NEW.start_date,
    left('Auto-publish configured for timetable: ' || NEW.name,500)
  );
  RETURN NEW;
END;
$v205_sync$;
ALTER FUNCTION public.sync_timetable_version_auto_publish_schedule() OWNER TO school_owner;
ALTER FUNCTION public.sync_timetable_version_auto_publish_schedule() SECURITY DEFINER;
ALTER FUNCTION public.sync_timetable_version_auto_publish_schedule() SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.sync_timetable_version_auto_publish_schedule()
  FROM PUBLIC,school_runtime,school_timetable_publisher;

CREATE OR REPLACE FUNCTION public.delete_school_timetable_version(
  p_actor_principal_id BIGINT,p_school_id BIGINT,p_timetable_version_id BIGINT
)
RETURNS BOOLEAN
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v205_tombstone$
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
  IF EXISTS (SELECT 1 FROM public.timetable_version_archives
              WHERE school_id=p_school_id AND timetable_version_id=p_timetable_version_id
                AND removal_action='deleted') THEN
    RETURN TRUE;
  END IF;

  INSERT INTO public.timetable_version_deletion_transactions(
    transaction_id,school_id,timetable_version_id,actor_principal_id
  ) VALUES (pg_catalog.txid_current(),p_school_id,p_timetable_version_id,p_actor_principal_id);

  -- The marker allows this SECURITY DEFINER deletion path to switch OFF even
  -- a processing Auto-publish schedule. The school mutex fences its worker;
  -- cancellation below clears the lease before this transaction commits.
  UPDATE public.timetable_versions
     SET auto_publish=FALSE,updated_by_principal_id=p_actor_principal_id,
         updated_at=statement_timestamp()
   WHERE id=p_timetable_version_id AND school_id=p_school_id AND status='draft';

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

  DELETE FROM public.timetable_version_deletion_transactions
   WHERE transaction_id=pg_catalog.txid_current()
     AND school_id=p_school_id
     AND timetable_version_id=p_timetable_version_id
     AND actor_principal_id=p_actor_principal_id;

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
$v205_tombstone$;
ALTER FUNCTION public.delete_school_timetable_version(BIGINT,BIGINT,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.delete_school_timetable_version(BIGINT,BIGINT,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.delete_school_timetable_version(BIGINT,BIGINT,BIGINT) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.delete_school_timetable_version(BIGINT,BIGINT,BIGINT)
  FROM PUBLIC,school_runtime,school_timetable_publisher;

DO $v205_assert$
DECLARE
  v_sync TEXT;
  v_delete TEXT;
  v_trigger RECORD;
BEGIN
  SELECT pg_catalog.pg_get_functiondef(
    'public.sync_timetable_version_auto_publish_schedule()'::regprocedure
  ) INTO v_sync;
  SELECT pg_catalog.pg_get_functiondef(
    'public.delete_school_timetable_version(bigint,bigint,bigint)'::regprocedure
  ) INTO v_delete;
  IF position('timetable_version_deletion_transactions' IN v_sync)=0
     OR position('timetable_version_deletion_transactions' IN v_delete)=0
     OR position('INSERT INTO public.timetable_version_deletion_transactions' IN v_delete)=0
     OR position('DELETE FROM public.timetable_version_deletion_transactions' IN v_delete)=0 THEN
    RAISE EXCEPTION 'V205 deletion marker must fence the Auto-publish trigger and be cleared before return';
  END IF;
  IF pg_catalog.has_table_privilege('school_runtime','public.timetable_version_deletion_transactions','SELECT')
     OR pg_catalog.has_table_privilege('school_runtime','public.timetable_version_deletion_transactions','INSERT')
     OR pg_catalog.has_table_privilege('school_runtime','public.timetable_version_deletion_transactions','DELETE')
     OR pg_catalog.has_table_privilege('school_timetable_publisher','public.timetable_version_deletion_transactions','SELECT')
     OR pg_catalog.has_table_privilege('school_timetable_publisher','public.timetable_version_deletion_transactions','INSERT')
     OR pg_catalog.has_table_privilege('school_timetable_publisher','public.timetable_version_deletion_transactions','DELETE') THEN
    RAISE EXCEPTION 'V205 deletion marker table must remain inaccessible to application roles';
  END IF;
  SELECT tgdeferrable,tginitdeferred INTO v_trigger
    FROM pg_catalog.pg_trigger
   WHERE tgrelid='public.timetable_version_deletion_transactions'::regclass
     AND tgname='timetable_version_deletion_must_finish' AND NOT tgisinternal;
  IF NOT FOUND OR NOT v_trigger.tgdeferrable OR NOT v_trigger.tginitdeferred THEN
    RAISE EXCEPTION 'V205 deletion marker commit guard must be initially deferred';
  END IF;
  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_proc proc
     WHERE proc.oid='public.sync_timetable_version_auto_publish_schedule()'::regprocedure
       AND proc.prosecdef AND pg_catalog.pg_get_userbyid(proc.proowner)='school_owner'
  ) OR NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_proc proc
     WHERE proc.oid='public.delete_school_timetable_version(bigint,bigint,bigint)'::regprocedure
       AND proc.prosecdef AND pg_catalog.pg_get_userbyid(proc.proowner)='school_owner'
  ) THEN
    RAISE EXCEPTION 'V205 deletion and schedule sync boundaries must remain owner-controlled';
  END IF;
END;
$v205_assert$;

COMMIT;
