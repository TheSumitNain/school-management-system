-- V161: keep academic-year validation read-only in auto-publish scheduling.
-- SELECT ... FOR SHARE also requires UPDATE privilege. The scheduling definer
-- intentionally has SELECT-only access to academic_years, so validate the
-- dates with a plain SELECT rather than widening its table privileges.
DO $v161_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V161 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v161_owner_check$;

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
AS $v161_schedule$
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

  -- Read academic-year bounds without a row-locking clause: school_owner has
  -- SELECT only on academic_years by design.
  SELECT ay.starts_on,ay.ends_on INTO v_year_start,v_year_end
    FROM public.academic_years ay
   WHERE ay.id=p_academic_year_id AND ay.school_id=p_school_id AND ay.status<>'closed';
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
$v161_schedule$;

ALTER FUNCTION public.schedule_timetable_version_publication(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT) OWNER TO school_owner;
ALTER FUNCTION public.schedule_timetable_version_publication(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT) SECURITY DEFINER;
ALTER FUNCTION public.schedule_timetable_version_publication(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT) SET search_path=pg_catalog,public;

DO $v161_assert$
DECLARE v_ok BOOLEAN;
BEGIN
  SELECT p.prosecdef
         AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
         AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%'
    INTO v_ok
    FROM pg_catalog.pg_proc p
    JOIN pg_catalog.pg_namespace n ON n.oid=p.pronamespace
   WHERE n.nspname='public'
     AND p.proname='schedule_timetable_version_publication'
     AND p.pronargs=6;
  IF NOT COALESCE(v_ok,FALSE) THEN
    RAISE EXCEPTION 'V161 schedule function must remain school_owner SECURITY DEFINER with fixed search_path';
  END IF;
  IF has_table_privilege('school_runtime','public.academic_years','SELECT')
     OR has_table_privilege('school_runtime','public.academic_years','UPDATE') THEN
    RAISE EXCEPTION 'V161 must not grant direct academic_years access to school_runtime';
  END IF;
END;
$v161_assert$;
