-- V176: permit a new immutable publication episode for a withdrawn timetable
-- version, including a same-day successor when the previous episode is withdrawn.
DO $v176_preflight$
BEGIN
  IF to_regclass('public.timetable_publication_content_snapshots') IS NULL
     OR to_regclass('public.timetable_publication_configured_windows') IS NULL
     OR to_regclass('public.timetable_publication_lifecycle_events') IS NULL
     OR to_regprocedure('public.publish_timetable_version_unverified(bigint,bigint,bigint,bigint,date,text,bigint)') IS NULL
     OR to_regprocedure('public.resolve_timetable_publication_snapshot_id_for_date(bigint,bigint,date)') IS NULL
     OR to_regprocedure('public.read_timetable_publication_content_snapshot(bigint,bigint)') IS NULL
     OR NOT EXISTS (
       SELECT 1 FROM pg_catalog.pg_proc guard
        WHERE guard.oid='public.guard_v117_published_timetable_content()'::regprocedure
          AND guard.prosecdef
          AND guard.prosrc LIKE '%assertion_nonce%'
          AND guard.prosrc LIKE '%expected_lifecycle_head_id%'
     )
     OR NOT EXISTS (
       SELECT 1 FROM pg_catalog.pg_trigger trigger_row
       JOIN pg_catalog.pg_class relation ON relation.oid=trigger_row.tgrelid
       JOIN pg_catalog.pg_namespace namespace ON namespace.oid=relation.relnamespace
        WHERE namespace.nspname='public'
          AND relation.relname='timetable_versions'
          AND trigger_row.tgname='trg_ab_v117_published_immutable_versions'
          AND trigger_row.tgenabled='O' AND NOT trigger_row.tgisinternal
     ) THEN
    RAISE EXCEPTION 'V176 requires V153 signed publication writer and V169–V172 immutable publication evidence';
  END IF;
  IF EXISTS (
    SELECT 1 FROM public.timetable_publications publication
     WHERE publication.scope_type<>'school_default'
        OR publication.section_id IS NOT NULL
        OR publication.day_scope_type<>'all_week'
        OR publication.weekday_mask<>127
  ) THEN
    RAISE EXCEPTION 'V176 requires all historical publication episodes to use school-default All Week scope';
  END IF;
  IF EXISTS (
    SELECT 1 FROM public.timetable_publications publication
    LEFT JOIN public.timetable_publication_content_snapshots snapshot
      ON snapshot.publication_id=publication.id AND snapshot.school_id=publication.school_id
    WHERE snapshot.publication_id IS NULL
  ) OR EXISTS (
    SELECT 1 FROM public.timetable_publications publication
    LEFT JOIN public.timetable_publication_configured_windows configured_window
      ON configured_window.publication_id=publication.id AND configured_window.school_id=publication.school_id
    WHERE configured_window.publication_id IS NULL
  ) OR EXISTS (
    SELECT 1 FROM public.timetable_publications publication
    LEFT JOIN public.timetable_publication_school_lineage lineage
      ON lineage.publication_id=publication.id AND lineage.school_id=publication.school_id
    WHERE lineage.publication_id IS NULL
  ) OR EXISTS (
    SELECT 1 FROM public.timetable_publications publication
    LEFT JOIN public.timetable_publication_lifecycle_events published
      ON published.publication_id=publication.id AND published.school_id=publication.school_id
     AND published.event_type='published'
    WHERE published.id IS NULL
  ) THEN
    RAISE EXCEPTION 'V176 found a publication missing immutable content, configured-window, lineage, or lifecycle evidence';
  END IF;
END;
$v176_preflight$;

DROP INDEX IF EXISTS public.ux_timetable_publications_version_once;
DROP INDEX IF EXISTS public.ux_timetable_publications_default_effective_from;
DROP INDEX IF EXISTS public.ux_timetable_publication_school_lineage_school_date;

CREATE INDEX ix_timetable_publications_version_episodes
  ON public.timetable_publications(school_id,timetable_version_id,id DESC);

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
     AND ay.status<>'closed'
   FOR SHARE;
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
  IF v_global_tip_date IS NOT NULL AND p_effective_from<v_global_tip_date THEN
    RAISE EXCEPTION 'publication effective date cannot precede the current school-wide publication chain tip'
      USING ERRCODE='40001';
  END IF;

  IF EXISTS (
    SELECT 1
      FROM public.timetable_publication_school_lineage l
      JOIN public.timetable_publications old_publication
        ON old_publication.id=l.publication_id AND old_publication.school_id=l.school_id
      JOIN public.timetable_publication_configured_windows old_window
        ON old_window.publication_id=old_publication.id AND old_window.school_id=old_publication.school_id
      JOIN public.timetable_publication_lifecycle_events old_published
        ON old_published.publication_id=old_publication.id
       AND old_published.school_id=old_publication.school_id
       AND old_published.event_type='published'
      LEFT JOIN public.timetable_publication_lifecycle_events old_withdrawn
        ON old_withdrawn.publication_id=old_publication.id
       AND old_withdrawn.school_id=old_publication.school_id
       AND old_withdrawn.event_type='withdrawn'
      LEFT JOIN public.timetable_publication_withdrawal_assertion_nonces old_withdrawal_nonce
        ON old_withdrawal_nonce.nonce=old_withdrawn.assertion_nonce
       AND old_withdrawal_nonce.key_id=old_withdrawn.assertion_key_id
       AND old_withdrawal_nonce.issued_at=old_withdrawn.assertion_issued_at
       AND old_withdrawal_nonce.actor_principal_id=old_withdrawn.actor_principal_id
       AND old_withdrawal_nonce.school_id=old_withdrawn.school_id
       AND old_withdrawal_nonce.publication_id=old_withdrawn.publication_id
       AND old_withdrawal_nonce.timetable_version_id=old_publication.timetable_version_id
       AND old_withdrawal_nonce.expected_lifecycle_head_id IS NOT DISTINCT FROM old_withdrawn.predecessor_event_id
       AND old_withdrawal_nonce.consumed_at IS NOT NULL
     WHERE l.school_id=p_school_id
       AND old_published.effective_school_date<=p_effective_from
       AND old_window.configured_end_date>=p_effective_from
       AND (old_withdrawn.id IS NULL
         OR old_withdrawn.provenance IS DISTINCT FROM 'signed'
         OR old_withdrawal_nonce.nonce IS NULL
         OR old_withdrawn.effective_school_date>p_effective_from)
  ) THEN
    RAISE EXCEPTION 'publication date overlaps an active immutable timetable publication window'
      USING ERRCODE='23P01';
  END IF;

  IF EXISTS (
    SELECT 1 FROM public.timetable_publications prior
     WHERE prior.school_id=p_school_id
       AND prior.timetable_version_id=p_timetable_version_id
  ) AND NOT EXISTS (
    SELECT 1
      FROM public.timetable_publications prior
      JOIN public.timetable_publication_lifecycle_events withdrawn
        ON withdrawn.publication_id=prior.id AND withdrawn.school_id=prior.school_id
       AND withdrawn.event_type='withdrawn' AND withdrawn.provenance='signed'
      JOIN public.timetable_publication_withdrawal_assertion_nonces nonce
        ON nonce.nonce=withdrawn.assertion_nonce
       AND nonce.key_id=withdrawn.assertion_key_id
       AND nonce.issued_at=withdrawn.assertion_issued_at
       AND nonce.actor_principal_id=withdrawn.actor_principal_id
       AND nonce.school_id=withdrawn.school_id
       AND nonce.timetable_version_id=p_timetable_version_id
       AND nonce.publication_id=withdrawn.publication_id
       AND nonce.expected_lifecycle_head_id IS NOT DISTINCT FROM withdrawn.predecessor_event_id
       AND nonce.consumed_at IS NOT NULL
     WHERE prior.school_id=p_school_id
       AND prior.timetable_version_id=p_timetable_version_id
       AND prior.id=(
         SELECT max(latest_prior.id) FROM public.timetable_publications latest_prior
          WHERE latest_prior.school_id=p_school_id
            AND latest_prior.timetable_version_id=p_timetable_version_id
       )
  ) THEN
    RAISE EXCEPTION 'a previously published timetable version can be republished only after its latest episode has a signed withdrawal assertion'
      USING ERRCODE='40001';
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

COMMENT ON INDEX public.ix_timetable_publications_version_episodes IS
'Non-unique lookup index for multiple immutable publication episodes belonging to the same timetable version.';

ALTER FUNCTION public.publish_timetable_version_unverified(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.publish_timetable_version_unverified(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.publish_timetable_version_unverified(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT) SET search_path=pg_catalog,public,pg_temp;
REVOKE ALL ON FUNCTION public.publish_timetable_version_unverified(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT) FROM PUBLIC,school_runtime,school_timetable_publisher;

COMMENT ON FUNCTION public.publish_timetable_version_unverified(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT) IS
'Internal append implementation invoked only by the V130 signed assertion wrapper. Allows a new immutable episode after signed withdrawal, validates active overlap against immutable publication windows, and appends after the current school-wide lineage tip.';

DO $v176_assert$
BEGIN
  IF to_regclass('public.ux_timetable_publications_version_once') IS NOT NULL
     OR to_regclass('public.ux_timetable_publications_default_effective_from') IS NOT NULL
     OR to_regclass('public.ux_timetable_publication_school_lineage_school_date') IS NOT NULL
     OR to_regclass('public.ix_timetable_publications_version_episodes') IS NULL
     OR NOT EXISTS (
       SELECT 1 FROM pg_catalog.pg_proc proc
        WHERE proc.oid='public.publish_timetable_version_unverified(bigint,bigint,bigint,bigint,date,text,bigint)'::regprocedure
          AND proc.prosecdef AND pg_catalog.pg_get_userbyid(proc.proowner)='school_owner'
          AND COALESCE(array_to_string(proc.proconfig,','),'') LIKE '%search_path=pg_catalog, public, pg_temp%'
     ) OR has_function_privilege('school_runtime','public.publish_timetable_version_unverified(bigint,bigint,bigint,bigint,date,text,bigint)','EXECUTE')
       OR has_function_privilege('school_timetable_publisher','public.publish_timetable_version_unverified(bigint,bigint,bigint,bigint,date,text,bigint)','EXECUTE') THEN
    RAISE EXCEPTION 'V176 same-version publication episode boundary is invalid';
  END IF;
END;
$v176_assert$;
