-- V178: replace destructive timetable deletion with an audited, history-preserving tombstone.
DO $v178_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V178 must run as school_owner; current_user=%', current_user;
  END IF;
  IF to_regclass('public.timetable_version_archives') IS NULL
     OR to_regclass('public.timetable_publication_schedules') IS NULL
     OR to_regclass('public.timetable_publication_alerts') IS NULL
     OR to_regclass('public.timetable_publication_lifecycle_events') IS NULL
     OR to_regclass('public.staff_substitutions') IS NULL
     OR to_regclass('public.staff_substitution_uncovered_periods') IS NULL THEN
    RAISE EXCEPTION 'V178 requires timetable archive, schedule, lifecycle and substitution history tables';
  END IF;
  IF to_regprocedure('public.cancel_timetable_publication_schedules_for_withdrawal(bigint,bigint,bigint)') IS NULL THEN
    RAISE EXCEPTION 'V178 requires the V169 schedule cancellation function';
  END IF;
END;
$v178_owner_check$;

ALTER TABLE public.timetable_version_archives
  ADD COLUMN removal_action TEXT NOT NULL DEFAULT 'archived',
  ADD COLUMN removal_reason TEXT;
ALTER TABLE public.timetable_version_archives
  ADD CONSTRAINT ck_timetable_version_archives_removal_action
  CHECK (removal_action IN ('archived','deleted'));
ALTER TABLE public.timetable_version_archives
  ADD CONSTRAINT ck_timetable_version_archives_removal_reason
  CHECK (removal_reason IS NULL OR octet_length(convert_to(removal_reason,'UTF8')) BETWEEN 1 AND 500);

-- A tombstoned timetable remains queryable for historical publication resolution,
-- but no timetable metadata or child configuration can be changed afterwards.
CREATE FUNCTION public.guard_tombstoned_timetable_content()
RETURNS trigger
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v178_guard$
DECLARE
  v_old_version_id BIGINT;
  v_new_version_id BIGINT;
BEGIN
  IF TG_TABLE_NAME='timetable_versions' THEN
    IF TG_OP<>'INSERT' THEN v_old_version_id:=OLD.id; END IF;
    IF TG_OP<>'DELETE' THEN v_new_version_id:=NEW.id; END IF;
  ELSIF TG_TABLE_NAME IN ('timetable_timing_sets','timetable_version_weekdays','timetable_entries') THEN
    IF TG_OP<>'INSERT' THEN v_old_version_id:=OLD.timetable_version_id; END IF;
    IF TG_OP<>'DELETE' THEN v_new_version_id:=NEW.timetable_version_id; END IF;
  ELSIF TG_TABLE_NAME='timetable_periods' THEN
    IF TG_OP<>'INSERT' THEN
      SELECT timetable_version_id INTO v_old_version_id
        FROM public.timetable_timing_sets WHERE id=OLD.timing_set_id;
    END IF;
    IF TG_OP<>'DELETE' THEN
      SELECT timetable_version_id INTO v_new_version_id
        FROM public.timetable_timing_sets WHERE id=NEW.timing_set_id;
    END IF;
  ELSE
    RAISE EXCEPTION 'V178 tombstone guard attached to unsupported table %',TG_TABLE_NAME;
  END IF;

  IF EXISTS (
    SELECT 1 FROM public.timetable_version_archives archive
     WHERE archive.timetable_version_id=ANY(ARRAY[v_old_version_id,v_new_version_id]::BIGINT[])
       
  ) THEN
    RAISE EXCEPTION 'archived or deleted timetable is retained for history and cannot be changed'
      USING ERRCODE='55000';
  END IF;

  IF TG_OP='DELETE' THEN RETURN OLD; END IF;
  RETURN NEW;
END;
$v178_guard$;

ALTER FUNCTION public.guard_tombstoned_timetable_content() OWNER TO school_owner;
ALTER FUNCTION public.guard_tombstoned_timetable_content() SECURITY DEFINER;
ALTER FUNCTION public.guard_tombstoned_timetable_content() SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.guard_tombstoned_timetable_content() FROM PUBLIC,school_runtime,school_timetable_publisher;

CREATE TRIGGER trg_zz_v178_tombstone_guard
BEFORE INSERT OR UPDATE OR DELETE ON public.timetable_versions
FOR EACH ROW EXECUTE FUNCTION public.guard_tombstoned_timetable_content();
CREATE TRIGGER trg_zz_v178_tombstone_guard
BEFORE INSERT OR UPDATE OR DELETE ON public.timetable_timing_sets
FOR EACH ROW EXECUTE FUNCTION public.guard_tombstoned_timetable_content();
CREATE TRIGGER trg_zz_v178_tombstone_guard
BEFORE INSERT OR UPDATE OR DELETE ON public.timetable_version_weekdays
FOR EACH ROW EXECUTE FUNCTION public.guard_tombstoned_timetable_content();
CREATE TRIGGER trg_zz_v178_tombstone_guard
BEFORE INSERT OR UPDATE OR DELETE ON public.timetable_periods
FOR EACH ROW EXECUTE FUNCTION public.guard_tombstoned_timetable_content();
CREATE TRIGGER trg_zz_v178_tombstone_guard
BEFORE INSERT OR UPDATE OR DELETE ON public.timetable_entries
FOR EACH ROW EXECUTE FUNCTION public.guard_tombstoned_timetable_content();

-- This function is deliberately not allowed to withdraw a Published timetable:
-- Go performs the signed V169 withdrawal in the same transaction before calling it.
CREATE OR REPLACE FUNCTION public.delete_school_timetable_version(
  p_actor_principal_id BIGINT,p_school_id BIGINT,p_timetable_version_id BIGINT
)
RETURNS BOOLEAN
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v178_tombstone$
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

  UPDATE public.timetable_versions
     SET auto_publish=FALSE,updated_by_principal_id=p_actor_principal_id,
         updated_at=statement_timestamp()
   WHERE id=p_timetable_version_id AND school_id=p_school_id AND status='draft';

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
$v178_tombstone$;

ALTER FUNCTION public.delete_school_timetable_version(BIGINT,BIGINT,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.delete_school_timetable_version(BIGINT,BIGINT,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.delete_school_timetable_version(BIGINT,BIGINT,BIGINT) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.delete_school_timetable_version(BIGINT,BIGINT,BIGINT) FROM PUBLIC,school_runtime,school_timetable_publisher;

CREATE OR REPLACE FUNCTION public.delete_school_timetable_version_with_audit(
  p_actor_principal_id BIGINT,p_school_id BIGINT,p_timetable_version_id BIGINT
)
RETURNS BOOLEAN
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v178_audited_tombstone$
BEGIN
  RETURN public.delete_school_timetable_version(
    p_actor_principal_id,p_school_id,p_timetable_version_id
  );
END;
$v178_audited_tombstone$;
ALTER FUNCTION public.delete_school_timetable_version_with_audit(BIGINT,BIGINT,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.delete_school_timetable_version_with_audit(BIGINT,BIGINT,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.delete_school_timetable_version_with_audit(BIGINT,BIGINT,BIGINT) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.delete_school_timetable_version_with_audit(BIGINT,BIGINT,BIGINT) FROM PUBLIC,school_runtime,school_timetable_publisher;
GRANT EXECUTE ON FUNCTION public.delete_school_timetable_version_with_audit(BIGINT,BIGINT,BIGINT) TO school_timetable_publisher;

DO $v178_assert$
DECLARE
  v_guard_ok BOOLEAN;
  v_delete_ok BOOLEAN;
  v_audit_ok BOOLEAN;
BEGIN
  SELECT p.prosecdef AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
         AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%'
    INTO v_guard_ok FROM pg_catalog.pg_proc p
   WHERE p.oid='public.guard_tombstoned_timetable_content()'::regprocedure;
  SELECT p.prosecdef AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
         AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%'
    INTO v_delete_ok FROM pg_catalog.pg_proc p
   WHERE p.oid='public.delete_school_timetable_version(bigint,bigint,bigint)'::regprocedure;
  SELECT p.prosecdef AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
         AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%'
    INTO v_audit_ok FROM pg_catalog.pg_proc p
   WHERE p.oid='public.delete_school_timetable_version_with_audit(bigint,bigint,bigint)'::regprocedure;

  IF v_guard_ok IS DISTINCT FROM TRUE OR v_delete_ok IS DISTINCT FROM TRUE OR v_audit_ok IS DISTINCT FROM TRUE
     OR has_function_privilege('school_runtime','public.delete_school_timetable_version_with_audit(bigint,bigint,bigint)','EXECUTE')
     OR NOT has_function_privilege('school_timetable_publisher','public.delete_school_timetable_version_with_audit(bigint,bigint,bigint)','EXECUTE')
     OR has_function_privilege('school_runtime','public.delete_school_timetable_version(bigint,bigint,bigint)','EXECUTE')
     OR has_function_privilege('school_timetable_publisher','public.delete_school_timetable_version(bigint,bigint,bigint)','EXECUTE')
     OR has_function_privilege('school_runtime','public.guard_tombstoned_timetable_content()','EXECUTE')
     OR has_function_privilege('school_timetable_publisher','public.guard_tombstoned_timetable_content()','EXECUTE')
     OR (SELECT count(*) FROM pg_catalog.pg_trigger
          WHERE tgname='trg_zz_v178_tombstone_guard'
            AND tgrelid IN ('public.timetable_versions'::regclass,
                            'public.timetable_timing_sets'::regclass,
                            'public.timetable_version_weekdays'::regclass,
                            'public.timetable_periods'::regclass,
                            'public.timetable_entries'::regclass)
            AND NOT tgisinternal)<>5 THEN
    RAISE EXCEPTION 'V178 tombstone security boundary is invalid';
  END IF;
END;
$v178_assert$;

COMMENT ON TABLE public.timetable_version_archives IS
'Management exclusion registry: archived rows are historical/superseded; deleted rows are audited tombstones. Timetable, publication, substitution and uncovered-period history is retained.';
COMMENT ON FUNCTION public.delete_school_timetable_version_with_audit(BIGINT,BIGINT,BIGINT) IS
'V178 audited tombstone. Does not physically delete timetable configuration, publication snapshots, substitution rows or uncovered-period history. Published records must first be withdrawn with signed V169 evidence in the same transaction.';
