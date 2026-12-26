-- V140: durable, school-local scheduled timetable publication jobs.
DO $v140_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V140 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v140_owner_check$;

CREATE TABLE public.timetable_publication_schedules (
  id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  school_id BIGINT NOT NULL,
  academic_year_id BIGINT NOT NULL,
  timetable_version_id BIGINT NOT NULL,
  actor_principal_id BIGINT NOT NULL,
  effective_from DATE NOT NULL,
  school_timezone TEXT NOT NULL,
  reason TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'scheduled'
    CHECK (status IN ('scheduled','processing','published','failed','cancelled')),
  attempts INTEGER NOT NULL DEFAULT 0 CHECK (attempts >= 0),
  lease_token UUID,
  lease_expires_at TIMESTAMPTZ,
  publication_id BIGINT REFERENCES public.timetable_publications(id) ON DELETE RESTRICT,
  last_error TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
  completed_at TIMESTAMPTZ,
  CONSTRAINT fk_timetable_publication_schedule_version
    FOREIGN KEY (timetable_version_id,school_id,academic_year_id)
    REFERENCES public.timetable_versions(id,school_id,academic_year_id) ON DELETE RESTRICT,
  CONSTRAINT fk_timetable_publication_schedule_school
    FOREIGN KEY (school_id) REFERENCES public.schools(id) ON DELETE RESTRICT,
  CONSTRAINT fk_timetable_publication_schedule_actor
    FOREIGN KEY (actor_principal_id,school_id)
    REFERENCES public.users(principal_id,school_id) ON DELETE RESTRICT,
  CONSTRAINT ck_timetable_publication_schedule_lease
    CHECK ((status='processing' AND lease_token IS NOT NULL AND lease_expires_at IS NOT NULL)
        OR (status<>'processing' AND lease_token IS NULL AND lease_expires_at IS NULL)),
  CONSTRAINT ck_timetable_publication_schedule_result
    CHECK ((status='published' AND publication_id IS NOT NULL AND completed_at IS NOT NULL)
        OR (status<>'published' AND publication_id IS NULL)),
  CONSTRAINT ck_timetable_publication_schedule_error
    CHECK (status<>'failed' OR NULLIF(btrim(last_error),'') IS NOT NULL)
);

CREATE UNIQUE INDEX ux_timetable_publication_schedule_active_version
  ON public.timetable_publication_schedules(timetable_version_id)
  WHERE status IN ('scheduled','processing');

CREATE INDEX ix_timetable_publication_schedule_due
  ON public.timetable_publication_schedules(status,effective_from,id)
  WHERE status IN ('scheduled','processing');

CREATE OR REPLACE FUNCTION public.schedule_timetable_version_publication(
  p_actor_principal_id BIGINT,
  p_school_id BIGINT,
  p_academic_year_id BIGINT,
  p_timetable_version_id BIGINT,
  p_effective_from DATE,
  p_reason TEXT
)
RETURNS SETOF public.timetable_publication_schedules
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v140_schedule$
DECLARE
  v_timezone TEXT;
  v_today DATE;
  v_year_start DATE;
  v_year_end DATE;
  v_item public.timetable_publication_schedules%ROWTYPE;
  v_lock_key BIGINT;
  v_database_oid OID;
BEGIN
  IF p_actor_principal_id IS NULL OR p_actor_principal_id<=0
     OR p_school_id IS NULL OR p_school_id<=0
     OR p_academic_year_id IS NULL OR p_academic_year_id<=0
     OR p_timetable_version_id IS NULL OR p_timetable_version_id<=0
     OR p_effective_from IS NULL
     OR p_reason IS NULL
     OR octet_length(convert_to(btrim(p_reason),'UTF8')) NOT BETWEEN 1 AND 500 THEN
    RAISE EXCEPTION 'invalid timetable publication schedule input' USING ERRCODE='23514';
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM public.users u
     WHERE u.principal_id=p_actor_principal_id AND u.school_id=p_school_id AND u.status='active'
  ) THEN
    RAISE EXCEPTION 'timetable publication schedule actor is not active in this school' USING ERRCODE='42501';
  END IF;

  v_lock_key := pg_catalog.hashtextextended('school-schedule-write:' || p_school_id::TEXT,0);
  SELECT d.oid INTO v_database_oid FROM pg_catalog.pg_database d WHERE d.datname=pg_catalog.current_database();
  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_locks l
     WHERE l.locktype='advisory' AND l.pid=pg_catalog.pg_backend_pid()
       AND l.database=v_database_oid
       AND l.classid=((v_lock_key >> 32) & 4294967295)::OID
       AND l.objid=(v_lock_key & 4294967295)::OID
       AND l.objsubid=1 AND l.granted
  ) THEN
    RAISE EXCEPTION 'school schedule write mutex must be acquired before scheduling publication' USING ERRCODE='55000';
  END IF;

  SELECT s.timezone INTO v_timezone
    FROM public.schools s
   WHERE s.id=p_school_id
   FOR SHARE;
  IF NOT FOUND OR v_timezone IS NULL OR NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_timezone_names z WHERE z.name=v_timezone
  ) THEN
    RAISE EXCEPTION 'school timezone is not configured or invalid' USING ERRCODE='23514';
  END IF;
  v_today := (statement_timestamp() AT TIME ZONE v_timezone)::DATE;

  SELECT ay.starts_on,ay.ends_on INTO v_year_start,v_year_end
    FROM public.academic_years ay
   WHERE ay.id=p_academic_year_id AND ay.school_id=p_school_id AND ay.status<>'closed'
   FOR SHARE;
  IF NOT FOUND OR p_effective_from<v_year_start OR p_effective_from>v_year_end OR p_effective_from<v_today THEN
    RAISE EXCEPTION 'scheduled publication date must be today or later within the open academic year' USING ERRCODE='23514';
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM public.timetable_versions v
     WHERE v.id=p_timetable_version_id AND v.school_id=p_school_id
       AND v.academic_year_id=p_academic_year_id AND v.status='draft'
       AND NOT v.legacy_compatibility
  ) OR EXISTS (
    SELECT 1 FROM public.timetable_publications p WHERE p.timetable_version_id=p_timetable_version_id
  ) THEN
    RAISE EXCEPTION 'only an unpublished, non-legacy draft timetable version can be scheduled' USING ERRCODE='55000';
  END IF;

  INSERT INTO public.timetable_publication_schedules(
    school_id,academic_year_id,timetable_version_id,actor_principal_id,
    effective_from,school_timezone,reason
  ) VALUES (
    p_school_id,p_academic_year_id,p_timetable_version_id,p_actor_principal_id,
    p_effective_from,v_timezone,btrim(p_reason)
  ) RETURNING * INTO v_item;

  INSERT INTO public.audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
  VALUES(p_actor_principal_id,p_school_id,'school.timetable.publication.scheduled',
    'timetable_publication_schedule',v_item.id::TEXT,'success',
    jsonb_build_object('academic_year_id',p_academic_year_id,
      'timetable_version_id',p_timetable_version_id,'effective_from',p_effective_from,
      'school_timezone',v_timezone));

  RETURN NEXT v_item;
  RETURN;
END;
$v140_schedule$;

CREATE OR REPLACE FUNCTION public.list_timetable_publication_schedules(
  p_school_id BIGINT,
  p_academic_year_id BIGINT
)
RETURNS SETOF public.timetable_publication_schedules
LANGUAGE SQL
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v140_list$
  SELECT s.* FROM public.timetable_publication_schedules s
   WHERE s.school_id=p_school_id AND s.academic_year_id=p_academic_year_id
   ORDER BY s.effective_from DESC,s.id DESC
$v140_list$;

CREATE OR REPLACE FUNCTION public.claim_due_timetable_publication_schedules(p_limit INTEGER DEFAULT 10)
RETURNS SETOF public.timetable_publication_schedules
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v140_claim$
BEGIN
  IF p_limit IS NULL OR p_limit<1 OR p_limit>50 THEN
    RAISE EXCEPTION 'invalid timetable publication claim limit' USING ERRCODE='22023';
  END IF;
  RETURN QUERY
  WITH due AS (
    SELECT s.id
      FROM public.timetable_publication_schedules s
      JOIN public.schools school ON school.id=s.school_id
     WHERE (
       (s.status='scheduled' AND (statement_timestamp() AT TIME ZONE school.timezone)::DATE>=s.effective_from)
       OR (s.status='processing' AND s.lease_expires_at<statement_timestamp())
     )
     ORDER BY s.effective_from,s.id
     FOR UPDATE OF s SKIP LOCKED
     LIMIT p_limit
  )
  UPDATE public.timetable_publication_schedules s
     SET status='processing',attempts=s.attempts+1,
         lease_token=pg_catalog.gen_random_uuid(),
         lease_expires_at=statement_timestamp()+INTERVAL '2 minutes',
         updated_at=statement_timestamp()
    FROM due
   WHERE s.id=due.id
  RETURNING s.*;
END;
$v140_claim$;

CREATE OR REPLACE FUNCTION public.complete_timetable_publication_schedule(
  p_schedule_id BIGINT,p_lease_token UUID,p_publication_id BIGINT
)
RETURNS BOOLEAN
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v140_complete$
DECLARE v_updated INTEGER;
BEGIN
  UPDATE public.timetable_publication_schedules
     SET status='published',publication_id=p_publication_id,
         lease_token=NULL,lease_expires_at=NULL,last_error=NULL,
         completed_at=statement_timestamp(),updated_at=statement_timestamp()
   WHERE id=p_schedule_id AND status='processing' AND lease_token=p_lease_token
     AND EXISTS (
       SELECT 1 FROM public.timetable_publications p
        WHERE p.id=p_publication_id AND p.timetable_version_id=public.timetable_publication_schedules.timetable_version_id
          AND p.school_id=public.timetable_publication_schedules.school_id
          AND p.academic_year_id=public.timetable_publication_schedules.academic_year_id
     );
  GET DIAGNOSTICS v_updated=ROW_COUNT;
  RETURN v_updated=1;
END;
$v140_complete$;

CREATE OR REPLACE FUNCTION public.fail_timetable_publication_schedule(
  p_schedule_id BIGINT,p_lease_token UUID,p_error TEXT
)
RETURNS BOOLEAN
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v140_fail$
DECLARE v_updated INTEGER;
BEGIN
  IF p_error IS NULL OR length(btrim(p_error))=0 THEN
    RAISE EXCEPTION 'publication failure reason is required' USING ERRCODE='23514';
  END IF;
  UPDATE public.timetable_publication_schedules
     SET status='failed',last_error=left(btrim(p_error),2000),
         lease_token=NULL,lease_expires_at=NULL,updated_at=statement_timestamp(),
         completed_at=statement_timestamp()
   WHERE id=p_schedule_id AND status='processing' AND lease_token=p_lease_token;
  GET DIAGNOSTICS v_updated=ROW_COUNT;
  RETURN v_updated=1;
END;
$v140_fail$;

DO $v140_secure_functions$
DECLARE fn RECORD;
BEGIN
  FOR fn IN SELECT * FROM (VALUES
    ('schedule_timetable_version_publication(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT)'),
    ('list_timetable_publication_schedules(BIGINT,BIGINT)'),
    ('claim_due_timetable_publication_schedules(INTEGER)'),
    ('complete_timetable_publication_schedule(BIGINT,UUID,BIGINT)'),
    ('fail_timetable_publication_schedule(BIGINT,UUID,TEXT)')
  ) AS f(signature)
  LOOP
    EXECUTE format('ALTER FUNCTION public.%s OWNER TO school_owner',fn.signature);
    EXECUTE format('REVOKE ALL ON FUNCTION public.%s FROM PUBLIC',fn.signature);
  END LOOP;
  IF EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname='school_runtime') THEN
    GRANT EXECUTE ON FUNCTION public.schedule_timetable_version_publication(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT) TO school_runtime;
    GRANT EXECUTE ON FUNCTION public.list_timetable_publication_schedules(BIGINT,BIGINT) TO school_runtime;
    GRANT EXECUTE ON FUNCTION public.claim_due_timetable_publication_schedules(INTEGER) TO school_runtime;
    GRANT EXECUTE ON FUNCTION public.complete_timetable_publication_schedule(BIGINT,UUID,BIGINT) TO school_runtime;
    GRANT EXECUTE ON FUNCTION public.fail_timetable_publication_schedule(BIGINT,UUID,TEXT) TO school_runtime;
  END IF;
END;
$v140_secure_functions$;

DO $v140_assert$
DECLARE v_count INTEGER;
BEGIN
  SELECT count(*) INTO v_count
    FROM pg_catalog.pg_proc p
    JOIN pg_catalog.pg_namespace n ON n.oid=p.pronamespace
   WHERE n.nspname='public'
     AND p.proname IN ('schedule_timetable_version_publication','list_timetable_publication_schedules',
       'claim_due_timetable_publication_schedules','complete_timetable_publication_schedule',
       'fail_timetable_publication_schedule')
     AND p.prosecdef AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
     AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%';
  IF v_count<>5 THEN RAISE EXCEPTION 'V140 expected five owner-controlled schedule functions; found %',v_count; END IF;
  IF EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname='school_runtime')
     AND (has_table_privilege('school_runtime','public.timetable_publication_schedules','SELECT')
       OR has_table_privilege('school_runtime','public.timetable_publication_schedules','INSERT')
       OR has_table_privilege('school_runtime','public.timetable_publication_schedules','UPDATE')
       OR has_table_privilege('school_runtime','public.timetable_publication_schedules','DELETE')) THEN
    RAISE EXCEPTION 'V140 must not grant direct schedule-table access to school_runtime';
  END IF;
END;
$v140_assert$;
