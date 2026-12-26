-- V162: keep publication academic-year validation read-only.
DO $v162_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V162 must run as school_owner; current_user=%',current_user;
  END IF;
END;
$v162_owner_check$;

CREATE OR REPLACE FUNCTION public.publish_timetable_version_unverified(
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
SET search_path=pg_catalog,public,pg_temp
AS $v153_publish$
DECLARE
  v_version public.timetable_versions%ROWTYPE;
  v_year_start DATE;
  v_year_end DATE;
  v_global_tip_id BIGINT;
  v_global_tip_date DATE;
  v_local_tip_id BIGINT;
  v_local_tip_date DATE;
  v_lock_key BIGINT;
  v_database_oid OID;
  v_readiness RECORD;
  v_publication public.timetable_publications%ROWTYPE;
BEGIN
  IF p_actor_principal_id IS NULL OR p_actor_principal_id<=0
     OR p_school_id IS NULL OR p_school_id<=0
     OR p_academic_year_id IS NULL OR p_academic_year_id<=0
     OR p_timetable_version_id IS NULL OR p_timetable_version_id<=0
     OR p_effective_from IS NULL OR p_reason IS NULL
     OR octet_length(convert_to(btrim(p_reason),'UTF8')) NOT BETWEEN 1 AND 500 THEN
    RAISE EXCEPTION 'invalid timetable publication input' USING ERRCODE='23514';
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM public.users u
     WHERE u.principal_id=p_actor_principal_id
       AND u.school_id=p_school_id AND u.status='active'
  ) THEN
    RAISE EXCEPTION 'timetable publication actor is not active in this school' USING ERRCODE='42501';
  END IF;

  v_lock_key:=pg_catalog.hashtextextended('school-schedule-write:'||p_school_id::TEXT,0);
  SELECT d.oid INTO v_database_oid
    FROM pg_catalog.pg_database d WHERE d.datname=pg_catalog.current_database();
  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_locks l
     WHERE l.locktype='advisory' AND l.pid=pg_catalog.pg_backend_pid()
       AND l.database=v_database_oid
       AND l.classid=((v_lock_key>>32)&4294967295)::OID
       AND l.objid=(v_lock_key&4294967295)::OID
       AND l.objsubid=1 AND l.granted
  ) THEN
    RAISE EXCEPTION 'school schedule write mutex must be acquired before publishing a timetable version'
      USING ERRCODE='55000';
  END IF;

  -- Serialize against every publication in this school, including across AYs.
  PERFORM 1 FROM public.schools WHERE id=p_school_id FOR UPDATE;

  SELECT ay.starts_on,ay.ends_on INTO v_year_start,v_year_end
    FROM public.academic_years ay
   WHERE ay.id=p_academic_year_id AND ay.school_id=p_school_id
     AND ay.status<>'closed';
  -- The caller already holds the school schedule-write mutex. Keep this
  -- metadata access as a plain SELECT without a row lock. school_owner owns
  -- this table (and therefore has PostgreSQL's implicit owner privileges);
  -- the read-only guarantee here is enforced by this function's SQL path.
  IF NOT FOUND THEN
    RAISE EXCEPTION 'timetable academic year not found or closed' USING ERRCODE='23503';
  END IF;
  IF p_effective_from<v_year_start OR p_effective_from>v_year_end THEN
    RAISE EXCEPTION 'publication effective date is outside the academic year' USING ERRCODE='23514';
  END IF;

  SELECT * INTO v_version
    FROM public.timetable_versions v
   WHERE v.id=p_timetable_version_id AND v.school_id=p_school_id
     AND v.academic_year_id=p_academic_year_id
   FOR UPDATE;
  IF NOT FOUND OR v_version.status<>'draft' THEN
    RAISE EXCEPTION 'only an existing draft timetable version can be published' USING ERRCODE='55000';
  END IF;
  IF v_version.legacy_compatibility THEN
    RAISE EXCEPTION 'legacy compatibility timetable versions require explicit conversion before publication'
      USING ERRCODE='55000';
  END IF;
  IF v_version.scope_type<>'school_default' OR v_version.section_id IS NOT NULL
     OR v_version.day_scope_type<>'all_week' OR v_version.weekday_mask<>127 THEN
    RAISE EXCEPTION 'only School Default + All Week timetables can be published'
      USING ERRCODE='23514';
  END IF;
  IF v_version.start_date IS NULL OR v_version.end_date IS NULL
     OR v_version.start_date<v_year_start OR v_version.end_date>v_year_end
     OR p_effective_from<v_version.start_date OR p_effective_from>v_version.end_date THEN
    RAISE EXCEPTION 'publication effective date must be within the timetable configured Start Date and End Date'
      USING ERRCODE='23514';
  END IF;

  SELECT * INTO v_readiness
    FROM public.get_timetable_version_readiness(p_school_id,p_academic_year_id,p_timetable_version_id);
  IF NOT FOUND OR NOT COALESCE(v_readiness.is_ready,FALSE) THEN
    RAISE EXCEPTION 'timetable version is not ready for publication' USING ERRCODE='23514';
  END IF;

  SELECT l.publication_id,l.effective_from
    INTO v_global_tip_id,v_global_tip_date
    FROM public.timetable_publication_school_lineage l
   WHERE l.school_id=p_school_id
   ORDER BY l.effective_from DESC,l.publication_id DESC
   LIMIT 1 FOR UPDATE;

  IF v_global_tip_id IS DISTINCT FROM p_expected_predecessor_publication_id THEN
    RAISE EXCEPTION 'school-wide timetable publication chain changed; reload impact preview'
      USING ERRCODE='40001';
  END IF;
  IF v_global_tip_date IS NOT NULL AND p_effective_from<=v_global_tip_date THEN
    RAISE EXCEPTION 'publication effective date must be after the current school-wide publication chain tip'
      USING ERRCODE='40001';
  END IF;

  IF EXISTS (
    SELECT 1
      FROM public.timetable_publication_school_lineage l
      JOIN public.timetable_publications old_publication
        ON old_publication.id=l.publication_id
      JOIN public.timetable_versions old_version
        ON old_version.id=old_publication.timetable_version_id
       AND old_version.school_id=old_publication.school_id
       AND old_version.academic_year_id=old_publication.academic_year_id
     WHERE l.school_id=p_school_id
       AND old_version.end_date>=p_effective_from
  ) THEN
    RAISE EXCEPTION 'publication date overlaps an existing school-wide timetable validity window'
      USING ERRCODE='23P01';
  END IF;

  IF EXISTS (
    SELECT 1 FROM public.timetable_publications
     WHERE timetable_version_id=p_timetable_version_id
  ) THEN
    RAISE EXCEPTION 'timetable version has already been published'
      USING ERRCODE='23505',CONSTRAINT='ux_timetable_publications_version_once';
  END IF;

  -- Keep the legacy academic-year-local FK intact. The new lineage table
  -- records the true global predecessor even when it belongs to a prior AY.
  SELECT publication.id,publication.effective_from
    INTO v_local_tip_id,v_local_tip_date
    FROM public.timetable_publications publication
   WHERE publication.school_id=p_school_id
     AND publication.academic_year_id=p_academic_year_id
   ORDER BY publication.effective_from DESC,publication.id DESC
   LIMIT 1 FOR UPDATE;

  INSERT INTO public.timetable_publications(
    school_id,academic_year_id,scope_type,section_id,day_scope_type,weekday_mask,
    priority,timetable_version_id,effective_from,supersedes_publication_id,
    published_by_principal_id,reason
  ) VALUES (
    p_school_id,p_academic_year_id,'school_default',NULL,'all_week',127,
    v_version.priority,p_timetable_version_id,p_effective_from,
    CASE WHEN v_local_tip_id IS NOT NULL THEN v_local_tip_id ELSE NULL END,
    p_actor_principal_id,btrim(p_reason)
  ) RETURNING * INTO v_publication;

  INSERT INTO public.timetable_publication_school_lineage(
    publication_id,school_id,predecessor_publication_id,effective_from
  ) VALUES (
    v_publication.id,p_school_id,v_global_tip_id,p_effective_from
  );

  UPDATE public.timetable_versions
     SET status='published',updated_by_principal_id=p_actor_principal_id,
         updated_at=statement_timestamp()
   WHERE id=p_timetable_version_id AND school_id=p_school_id
     AND academic_year_id=p_academic_year_id AND status='draft';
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
      'scope_type','school_default',
      'section_id',NULL,
      'day_scope_type','all_week',
      'weekday_mask',127,
      'supersedes_publication_id',v_global_tip_id,
      'legacy_academic_year_predecessor_publication_id',v_local_tip_id
    )
  );

  RETURN NEXT v_publication;
  RETURN;
END;
$v153_publish$;

ALTER FUNCTION public.publish_timetable_version_unverified(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.publish_timetable_version_unverified(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.publish_timetable_version_unverified(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT) SET search_path=pg_catalog,public,pg_temp;
REVOKE ALL ON FUNCTION public.publish_timetable_version_unverified(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT) FROM PUBLIC,school_runtime,school_timetable_publisher;

DO $v162_assert$
DECLARE
  v_definition TEXT;
  v_year_read TEXT;
  v_year_read_end INTEGER;
BEGIN
  IF NOT EXISTS (
    SELECT 1
      FROM pg_catalog.pg_class c
      JOIN pg_catalog.pg_namespace n ON n.oid=c.relnamespace
     WHERE n.nspname='public' AND c.relname='academic_years'
       AND c.relkind IN ('r','p')
       AND pg_catalog.pg_get_userbyid(c.relowner)='school_owner'
  ) OR NOT has_table_privilege('school_owner','public.academic_years','SELECT') THEN
    RAISE EXCEPTION 'V162 requires school_owner ownership and SELECT access to academic_years';
  END IF;
  SELECT pg_catalog.pg_get_functiondef('public.publish_timetable_version_unverified(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT)'::regprocedure)
    INTO v_definition;
  v_year_read := substring(v_definition FROM position('FROM public.academic_years ay' IN v_definition));
  v_year_read_end := position('IF NOT FOUND' IN v_year_read);
  IF v_year_read = '' OR v_year_read_end = 0
     OR substring(v_year_read FROM 1 FOR v_year_read_end) LIKE '%FOR SHARE%' THEN
    RAISE EXCEPTION 'V162 publication academic-year validation must not request a row lock';
  END IF;
  IF v_definition NOT LIKE '%school schedule write mutex must be acquired before publishing a timetable version%' THEN
    RAISE EXCEPTION 'V162 must preserve the school schedule-write mutex guard';
  END IF;
  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_proc p
    WHERE p.oid='public.publish_timetable_version_unverified(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT)'::regprocedure
      AND p.prosecdef AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
      AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public, pg_temp%'
  ) THEN
    RAISE EXCEPTION 'V162 publication function security boundary is invalid';
  END IF;
  IF has_table_privilege('school_runtime','public.academic_years','SELECT')
     OR has_table_privilege('school_runtime','public.academic_years','UPDATE') THEN
    RAISE EXCEPTION 'V162 must not grant direct academic_years access to school_runtime';
  END IF;
END;
$v162_assert$;

COMMENT ON FUNCTION public.publish_timetable_version_unverified(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT) IS
'Internal append implementation invoked only by the V130 signed assertion wrapper. Uses the school-wide cross-academic-year lineage tip; academic-year metadata is read without row locking because the caller already holds the school schedule-write mutex.';
