-- V129: publish a ready timetable version through one owner-controlled atomic append.
DO $v129_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V129 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v129_owner_check$;

CREATE OR REPLACE FUNCTION public.publish_timetable_version(
  p_actor_principal_id BIGINT,
  p_school_id BIGINT,
  p_academic_year_id BIGINT,
  p_timetable_version_id BIGINT,
  p_effective_from DATE,
  p_reason TEXT,
  p_expected_predecessor_publication_id BIGINT
)
RETURNS SETOF public.timetable_publications
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $v129_publish$
DECLARE
  v_version public.timetable_versions%ROWTYPE;
  v_year_start DATE;
  v_year_end DATE;
  v_tip_id BIGINT;
  v_tip_date DATE;
  v_lock_key BIGINT;
  v_database_oid OID;
  v_readiness RECORD;
  v_publication public.timetable_publications%ROWTYPE;
BEGIN
  IF p_actor_principal_id IS NULL OR p_actor_principal_id <= 0
     OR p_school_id IS NULL OR p_school_id <= 0
     OR p_academic_year_id IS NULL OR p_academic_year_id <= 0
     OR p_timetable_version_id IS NULL OR p_timetable_version_id <= 0
     OR p_effective_from IS NULL
     OR p_reason IS NULL
     OR octet_length(convert_to(btrim(p_reason),'UTF8')) NOT BETWEEN 1 AND 500 THEN
    RAISE EXCEPTION 'invalid timetable publication input' USING ERRCODE = '23514';
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM public.users u
     WHERE u.principal_id=p_actor_principal_id
       AND u.school_id=p_school_id
       AND u.status='active'
  ) THEN
    RAISE EXCEPTION 'timetable publication actor is not active in this school' USING ERRCODE = '42501';
  END IF;

  v_lock_key := pg_catalog.hashtextextended('school-schedule-write:' || p_school_id::TEXT, 0);
  SELECT d.oid INTO v_database_oid
    FROM pg_catalog.pg_database d WHERE d.datname = pg_catalog.current_database();
  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_locks l
     WHERE l.locktype='advisory'
       AND l.pid=pg_catalog.pg_backend_pid()
       AND l.database=v_database_oid
       AND l.classid=((v_lock_key >> 32) & 4294967295)::OID
       AND l.objid=(v_lock_key & 4294967295)::OID
       AND l.objsubid=1 AND l.granted
  ) THEN
    RAISE EXCEPTION 'school schedule write mutex must be acquired before publishing a timetable version'
      USING ERRCODE='55000';
  END IF;

  SELECT ay.starts_on, ay.ends_on
    INTO v_year_start, v_year_end
    FROM public.academic_years ay
   WHERE ay.id=p_academic_year_id AND ay.school_id=p_school_id
     AND ay.status<>'closed'
   FOR SHARE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'timetable academic year not found or closed' USING ERRCODE='23503';
  END IF;
  IF p_effective_from < v_year_start OR p_effective_from > v_year_end THEN
    RAISE EXCEPTION 'publication effective date is outside the academic year' USING ERRCODE='23514';
  END IF;

  SELECT * INTO v_version
    FROM public.timetable_versions v
   WHERE v.id=p_timetable_version_id
     AND v.school_id=p_school_id
     AND v.academic_year_id=p_academic_year_id
   FOR UPDATE;
  IF NOT FOUND OR v_version.status<>'draft' THEN
    RAISE EXCEPTION 'only an existing draft timetable version can be published' USING ERRCODE='55000';
  END IF;
  IF v_version.legacy_compatibility THEN
    RAISE EXCEPTION 'legacy compatibility timetable versions require explicit conversion before publication'
      USING ERRCODE='55000';
  END IF;

  SELECT * INTO v_readiness
    FROM public.get_timetable_version_readiness(p_school_id,p_academic_year_id,p_timetable_version_id);
  IF NOT FOUND OR NOT COALESCE(v_readiness.is_ready,FALSE) THEN
    RAISE EXCEPTION 'timetable version is not ready for publication' USING ERRCODE='23514';
  END IF;

  SELECT publication.id, publication.effective_from
    INTO v_tip_id, v_tip_date
    FROM public.timetable_publications publication
   WHERE publication.school_id=p_school_id
     AND publication.academic_year_id=p_academic_year_id
     AND publication.scope_type=v_version.scope_type
     AND publication.scope_key=v_version.scope_key
     AND publication.day_scope_type=v_version.day_scope_type
     AND publication.weekday_mask=v_version.weekday_mask
   ORDER BY publication.effective_from DESC, publication.id DESC
   LIMIT 1
   FOR UPDATE;

  IF v_tip_id IS DISTINCT FROM p_expected_predecessor_publication_id THEN
    RAISE EXCEPTION 'timetable publication chain changed; reload impact preview'
      USING ERRCODE='40001';
  END IF;
  IF v_tip_date IS NOT NULL AND p_effective_from <= v_tip_date THEN
    RAISE EXCEPTION 'publication effective date must be after the current chain tip'
      USING ERRCODE='40001';
  END IF;
  IF EXISTS (
    SELECT 1 FROM public.timetable_publications
     WHERE timetable_version_id=p_timetable_version_id
  ) THEN
    RAISE EXCEPTION 'timetable version has already been published'
      USING ERRCODE='23505', CONSTRAINT='ux_timetable_publications_version_once';
  END IF;

  INSERT INTO public.timetable_publications(
    school_id,academic_year_id,scope_type,section_id,day_scope_type,weekday_mask,
    priority,timetable_version_id,effective_from,supersedes_publication_id,
    published_by_principal_id,reason
  ) VALUES (
    p_school_id,p_academic_year_id,v_version.scope_type,v_version.section_id,
    v_version.day_scope_type,v_version.weekday_mask,v_version.priority,
    p_timetable_version_id,p_effective_from,p_expected_predecessor_publication_id,
    p_actor_principal_id,btrim(p_reason)
  ) RETURNING * INTO v_publication;

  UPDATE public.timetable_versions
     SET status='published',
         updated_by_principal_id=p_actor_principal_id,
         updated_at=statement_timestamp()
   WHERE id=p_timetable_version_id
     AND school_id=p_school_id
     AND academic_year_id=p_academic_year_id
     AND status='draft';
  IF NOT FOUND THEN
    RAISE EXCEPTION 'timetable version changed during publication' USING ERRCODE='40001';
  END IF;

  INSERT INTO public.audit_events(
    actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata
  ) VALUES (
    p_actor_principal_id,p_school_id,'school.timetable.version.published',
    'timetable_publication',v_publication.id::TEXT,'success',
    jsonb_build_object(
      'academic_year_id',p_academic_year_id,
      'timetable_version_id',p_timetable_version_id,
      'effective_from',p_effective_from,
      'scope_type',v_version.scope_type,
      'section_id',v_version.section_id,
      'day_scope_type',v_version.day_scope_type,
      'weekday_mask',v_version.weekday_mask,
      'supersedes_publication_id',p_expected_predecessor_publication_id
    )
  );

  RETURN NEXT v_publication;
  RETURN;
END;
$v129_publish$;

ALTER FUNCTION public.publish_timetable_version(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.publish_timetable_version(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.publish_timetable_version(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.publish_timetable_version(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT) FROM PUBLIC;

DO $v129_grants$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname='school_runtime') THEN
    GRANT EXECUTE ON FUNCTION public.publish_timetable_version(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT) TO school_runtime;
  END IF;
END;
$v129_grants$;

DO $v129_assert$
DECLARE
  v_owner TEXT;
  v_secdef BOOLEAN;
  v_config TEXT[];
BEGIN
  SELECT pg_catalog.pg_get_userbyid(p.proowner),p.prosecdef,p.proconfig
    INTO v_owner,v_secdef,v_config
    FROM pg_catalog.pg_proc p
   WHERE p.oid='public.publish_timetable_version(bigint,bigint,bigint,bigint,date,text,bigint)'::regprocedure;
  IF v_owner<>'school_owner' OR NOT v_secdef
     OR COALESCE(array_to_string(v_config,','),'') NOT LIKE '%search_path=pg_catalog, public%' THEN
    RAISE EXCEPTION 'V129 publication function security ownership/configuration is invalid';
  END IF;
  IF EXISTS (
    SELECT 1 FROM pg_catalog.pg_proc p,
      LATERAL pg_catalog.aclexplode(COALESCE(p.proacl,pg_catalog.acldefault('f',p.proowner))) acl
    WHERE p.oid='public.publish_timetable_version(bigint,bigint,bigint,bigint,date,text,bigint)'::regprocedure
      AND acl.grantee=0 AND acl.privilege_type='EXECUTE'
  ) THEN
    RAISE EXCEPTION 'V129 publication function must not grant PUBLIC EXECUTE';
  END IF;
  IF EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname='school_runtime')
     AND NOT has_function_privilege('school_runtime','public.publish_timetable_version(bigint,bigint,bigint,bigint,date,text,bigint)','EXECUTE') THEN
    RAISE EXCEPTION 'V129 school_runtime publication function grant is missing';
  END IF;
  IF EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname='school_runtime')
     AND (has_table_privilege('school_runtime','public.timetable_publications','INSERT')
       OR has_table_privilege('school_runtime','public.timetable_versions','UPDATE')) THEN
    RAISE EXCEPTION 'V129 must not grant direct publication or version DML to school_runtime';
  END IF;
END;
$v129_assert$;

COMMENT ON FUNCTION public.publish_timetable_version(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT) IS
'Owner-controlled atomic publication append. Caller must hold school timezone row lock then school schedule mutex and must revalidate full impact in the same transaction before invocation.';
