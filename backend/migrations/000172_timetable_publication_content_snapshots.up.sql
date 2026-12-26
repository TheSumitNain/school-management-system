-- V172: immutable publication-episode snapshot of all version-owned timetable content.
DO $v172_owner_check$
BEGIN
 IF current_user<>'school_owner' THEN RAISE EXCEPTION 'V172 must run as school_owner'; END IF;
 IF to_regclass('public.timetable_publication_lifecycle_events') IS NULL
    OR to_regclass('public.timetable_publication_configured_windows') IS NULL THEN
   RAISE EXCEPTION 'V172 requires V169 and V170';
 END IF;
END;
$v172_owner_check$;

-- The publication ID is globally unique, but PostgreSQL requires an exact
-- unique key for the scoped composite FK used by immutable snapshots.
-- This redundant key is safe because id is already the primary key.
ALTER TABLE public.timetable_publications
 ADD CONSTRAINT uq_timetable_publications_id_school_academic_year
 UNIQUE (id,school_id,academic_year_id);

CREATE TABLE public.timetable_publication_content_snapshots (
 publication_id BIGINT PRIMARY KEY,
 school_id BIGINT NOT NULL,
 academic_year_id BIGINT NOT NULL,
 timetable_version_id BIGINT NOT NULL,
 content_snapshot JSONB NOT NULL,
 content_sha256 BYTEA NOT NULL CHECK(octet_length(content_sha256)=32),
 weekday_count INTEGER NOT NULL CHECK(weekday_count=7),
 timing_set_count INTEGER NOT NULL CHECK(timing_set_count>=0),
 period_count INTEGER NOT NULL CHECK(period_count>=0),
 allocation_count INTEGER NOT NULL CHECK(allocation_count>=0),
 captured_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
 FOREIGN KEY(publication_id,school_id,academic_year_id)
   REFERENCES public.timetable_publications(id,school_id,academic_year_id) ON DELETE RESTRICT,
 FOREIGN KEY(timetable_version_id,school_id,academic_year_id)
   REFERENCES public.timetable_versions(id,school_id,academic_year_id) ON DELETE RESTRICT,
 UNIQUE(publication_id,school_id,academic_year_id,timetable_version_id)
);
ALTER TABLE public.timetable_publication_content_snapshots OWNER TO school_owner;

-- Reusable internal capture routine supports both historical backfill and the
-- future publication INSERT trigger. It never updates an existing snapshot.
CREATE OR REPLACE FUNCTION public.capture_timetable_publication_content_snapshot_for_publication(p_publication_id BIGINT)
RETURNS VOID
LANGUAGE plpgsql SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v172_capture$
DECLARE
 p public.timetable_publications%ROWTYPE;
 v public.timetable_versions%ROWTYPE;
 n_weekdays INTEGER;
 n_sets INTEGER;
 n_periods INTEGER;
 n_entries INTEGER;
 n_snapshot_allocations INTEGER;
 payload JSONB;
BEGIN
 SELECT * INTO p FROM public.timetable_publications WHERE id=p_publication_id;
 IF NOT FOUND THEN RAISE EXCEPTION 'V172 publication not found: %',p_publication_id USING ERRCODE='23503'; END IF;
 IF EXISTS(SELECT 1 FROM public.timetable_publication_content_snapshots s WHERE s.publication_id=p.id) THEN
   RAISE EXCEPTION 'V172 publication content snapshot already exists for publication %',p.id USING ERRCODE='23505';
 END IF;
 SELECT * INTO v FROM public.timetable_versions
  WHERE id=p.timetable_version_id AND school_id=p.school_id AND academic_year_id=p.academic_year_id FOR SHARE;
 IF NOT FOUND THEN RAISE EXCEPTION 'V172 publication version scope mismatch' USING ERRCODE='23503'; END IF;

 SELECT count(*)::INTEGER INTO n_weekdays FROM public.timetable_version_weekdays
  WHERE timetable_version_id=v.id AND school_id=p.school_id AND academic_year_id=p.academic_year_id;
 SELECT count(*)::INTEGER INTO n_sets FROM public.timetable_timing_sets
  WHERE timetable_version_id=v.id AND school_id=p.school_id AND academic_year_id=p.academic_year_id;
 SELECT count(*)::INTEGER INTO n_periods FROM public.timetable_periods tp
  JOIN public.timetable_timing_sets timing_set ON timing_set.id=tp.timing_set_id
   AND timing_set.school_id=tp.school_id AND timing_set.academic_year_id=tp.academic_year_id
  WHERE timing_set.timetable_version_id=v.id AND tp.school_id=p.school_id AND tp.academic_year_id=p.academic_year_id;
 SELECT count(*)::INTEGER INTO n_entries FROM public.timetable_entries
  WHERE timetable_version_id=v.id AND school_id=p.school_id AND academic_year_id=p.academic_year_id;

 IF n_weekdays<>7 THEN RAISE EXCEPTION 'V172 requires seven weekday rows; found %',n_weekdays USING ERRCODE='23514'; END IF;
 IF NOT EXISTS(SELECT 1 FROM public.timetable_publication_configured_windows w
   WHERE w.publication_id=p.id AND w.school_id=p.school_id
     AND p.effective_from BETWEEN w.configured_start_date AND w.configured_end_date) THEN
   RAISE EXCEPTION 'V172 requires a valid immutable V170 configured date window' USING ERRCODE='23514';
 END IF;
 IF EXISTS(
  SELECT 1 FROM public.timetable_version_weekdays wd
  WHERE wd.timetable_version_id=v.id AND wd.school_id=p.school_id AND wd.academic_year_id=p.academic_year_id
   AND wd.day_state='working'
   AND (wd.timing_set_id IS NULL OR NOT EXISTS(
    SELECT 1 FROM public.timetable_timing_sets ts WHERE ts.id=wd.timing_set_id
     AND ts.school_id=p.school_id AND ts.academic_year_id=p.academic_year_id AND ts.timetable_version_id=v.id)
    OR NOT EXISTS(SELECT 1 FROM public.timetable_periods pr WHERE pr.timing_set_id=wd.timing_set_id
     AND pr.school_id=p.school_id AND pr.academic_year_id=p.academic_year_id AND pr.is_break=FALSE))
 ) THEN RAISE EXCEPTION 'V172 found a working weekday without a valid same-version teaching timing set' USING ERRCODE='23514'; END IF;
 IF EXISTS(
  SELECT 1 FROM public.timetable_entries e
  LEFT JOIN public.timetable_periods pr ON pr.id=e.period_id AND pr.school_id=e.school_id AND pr.academic_year_id=e.academic_year_id
  LEFT JOIN public.timetable_timing_sets ts ON ts.id=pr.timing_set_id AND ts.school_id=pr.school_id AND ts.academic_year_id=pr.academic_year_id
  WHERE e.timetable_version_id=v.id AND e.school_id=p.school_id AND e.academic_year_id=p.academic_year_id
   AND (pr.id IS NULL OR pr.is_break OR ts.timetable_version_id IS DISTINCT FROM v.id)
 ) THEN RAISE EXCEPTION 'V172 found an allocation with a missing, break, or foreign-version period' USING ERRCODE='23514'; END IF;

 payload:=jsonb_build_object(
  'schema_version',1,
  'publication',to_jsonb(p),
  'configured_window',(SELECT jsonb_build_object('start_date',w.configured_start_date,'end_date',w.configured_end_date)
    FROM public.timetable_publication_configured_windows w WHERE w.publication_id=p.id AND w.school_id=p.school_id),
  'version',to_jsonb(v),
  'weekdays',COALESCE((SELECT jsonb_agg(to_jsonb(wd) ORDER BY wd.iso_weekday)
    FROM public.timetable_version_weekdays wd WHERE wd.timetable_version_id=v.id
     AND wd.school_id=p.school_id AND wd.academic_year_id=p.academic_year_id),'[]'::JSONB),
  'timing_sets',COALESCE((SELECT jsonb_agg(to_jsonb(ts) ORDER BY ts.sort_order,ts.id)
    FROM public.timetable_timing_sets ts WHERE ts.timetable_version_id=v.id
     AND ts.school_id=p.school_id AND ts.academic_year_id=p.academic_year_id),'[]'::JSONB),
  'periods',COALESCE((SELECT jsonb_agg(to_jsonb(pr) ORDER BY ts.sort_order,ts.id,pr.period_number,pr.id)
    FROM public.timetable_periods pr JOIN public.timetable_timing_sets ts
     ON ts.id=pr.timing_set_id AND ts.school_id=pr.school_id AND ts.academic_year_id=pr.academic_year_id
    WHERE ts.timetable_version_id=v.id AND pr.school_id=p.school_id AND pr.academic_year_id=p.academic_year_id),'[]'::JSONB),
  'allocations',COALESCE((SELECT jsonb_agg(jsonb_build_object(
      'entry',to_jsonb(e),'period',to_jsonb(pr),'teacher',to_jsonb(u),
      'subject',to_jsonb(sub),'section',to_jsonb(sec),'class',to_jsonb(cl),
      'teacher_subject_assignment',to_jsonb(a)
    ) ORDER BY e.day_of_week,e.period_id,e.section_id,e.id)
    FROM public.timetable_entries e
    JOIN public.timetable_periods pr ON pr.id=e.period_id AND pr.school_id=e.school_id
      AND pr.academic_year_id=e.academic_year_id
    JOIN public.users u ON u.principal_id=e.teacher_principal_id AND u.school_id=e.school_id
    JOIN public.subjects sub ON sub.id=e.subject_id AND sub.school_id=e.school_id
    JOIN public.sections sec ON sec.id=e.section_id AND sec.school_id=e.school_id
      AND sec.academic_year_id=e.academic_year_id
    JOIN public.classes cl ON cl.id=sec.class_id AND cl.school_id=sec.school_id
    JOIN public.teacher_subject_assignments a ON a.id=e.teacher_subject_assignment_id
      AND a.school_id=e.school_id AND a.academic_year_id=e.academic_year_id
    WHERE e.timetable_version_id=v.id AND e.school_id=p.school_id
      AND e.academic_year_id=p.academic_year_id),'[]'::JSONB)
 );
 n_snapshot_allocations:=jsonb_array_length(payload->'allocations');
 IF n_snapshot_allocations<>n_entries THEN
   RAISE EXCEPTION 'V172 allocation snapshot incomplete: source %, captured %',n_entries,n_snapshot_allocations USING ERRCODE='23514';
 END IF;
 INSERT INTO public.timetable_publication_content_snapshots(
  publication_id,school_id,academic_year_id,timetable_version_id,content_snapshot,content_sha256,
  weekday_count,timing_set_count,period_count,allocation_count
 ) VALUES(p.id,p.school_id,p.academic_year_id,v.id,payload,
  public.digest(convert_to(payload::TEXT,'UTF8'),'sha256'),n_weekdays,n_sets,n_periods,n_entries);
END;
$v172_capture$;

ALTER FUNCTION public.capture_timetable_publication_content_snapshot_for_publication(BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.capture_timetable_publication_content_snapshot_for_publication(BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.capture_timetable_publication_content_snapshot_for_publication(BIGINT) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.capture_timetable_publication_content_snapshot_for_publication(BIGINT) FROM PUBLIC,school_runtime,school_timetable_publisher;

CREATE OR REPLACE FUNCTION public.capture_timetable_publication_content_snapshot()
RETURNS TRIGGER LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public
AS $v172_trigger$
BEGIN
 PERFORM public.capture_timetable_publication_content_snapshot_for_publication(NEW.id);
 RETURN NEW;
END;
$v172_trigger$;
ALTER FUNCTION public.capture_timetable_publication_content_snapshot() OWNER TO school_owner;
ALTER FUNCTION public.capture_timetable_publication_content_snapshot() SECURITY DEFINER;
ALTER FUNCTION public.capture_timetable_publication_content_snapshot() SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.capture_timetable_publication_content_snapshot() FROM PUBLIC,school_runtime,school_timetable_publisher;

-- The V170 trigger is named trg_snapshot_...; zz ensures its AFTER INSERT
-- window snapshot runs before this content capture trigger.
CREATE TRIGGER trg_zz_capture_timetable_publication_content_snapshot
AFTER INSERT ON public.timetable_publications FOR EACH ROW
EXECUTE FUNCTION public.capture_timetable_publication_content_snapshot();

CREATE OR REPLACE FUNCTION public.reject_timetable_publication_content_snapshot_mutation()
RETURNS TRIGGER LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public
AS $v172_immutable$
BEGIN RAISE EXCEPTION 'published timetable content snapshots are append-only' USING ERRCODE='55000'; END;
$v172_immutable$;
ALTER FUNCTION public.reject_timetable_publication_content_snapshot_mutation() OWNER TO school_owner;
ALTER FUNCTION public.reject_timetable_publication_content_snapshot_mutation() SECURITY DEFINER;
ALTER FUNCTION public.reject_timetable_publication_content_snapshot_mutation() SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.reject_timetable_publication_content_snapshot_mutation() FROM PUBLIC,school_runtime,school_timetable_publisher;

CREATE TRIGGER trg_guard_timetable_publication_content_snapshot_update_delete
BEFORE UPDATE OR DELETE ON public.timetable_publication_content_snapshots FOR EACH ROW
EXECUTE FUNCTION public.reject_timetable_publication_content_snapshot_mutation();
CREATE TRIGGER trg_guard_timetable_publication_content_snapshot_truncate
BEFORE TRUNCATE ON public.timetable_publication_content_snapshots FOR EACH STATEMENT
EXECUTE FUNCTION public.reject_timetable_publication_content_snapshot_mutation();

REVOKE ALL ON TABLE public.timetable_publication_content_snapshots FROM PUBLIC,school_runtime,school_timetable_publisher;

-- Backfill from the still-immutable published source versions.
DO $v172_backfill$
DECLARE item RECORD; total BIGINT;
BEGIN
 FOR item IN SELECT id FROM public.timetable_publications ORDER BY id LOOP
  PERFORM public.capture_timetable_publication_content_snapshot_for_publication(item.id);
 END LOOP;
 SELECT count(*) INTO total FROM public.timetable_publication_content_snapshots;
 IF total<>(SELECT count(*) FROM public.timetable_publications) THEN
  RAISE EXCEPTION 'V172 snapshot backfill incomplete: snapshots %, publications %',
   total,(SELECT count(*) FROM public.timetable_publications);
 END IF;
END;
$v172_backfill$;

DO $v172_assert$
DECLARE n BIGINT; owner_name TEXT; secdef BOOLEAN; cfg TEXT;
BEGIN
 SELECT count(*) INTO n FROM public.timetable_publication_content_snapshots;
 IF n<>(SELECT count(*) FROM public.timetable_publications) THEN RAISE EXCEPTION 'V172 publication snapshot count mismatch'; END IF;
 SELECT pg_catalog.pg_get_userbyid(p.proowner),p.prosecdef,COALESCE(array_to_string(p.proconfig,','),'')
  INTO owner_name,secdef,cfg FROM pg_catalog.pg_proc p
  WHERE p.oid='public.capture_timetable_publication_content_snapshot_for_publication(bigint)'::regprocedure;
 -- PostgreSQL may normalize the GUC list with spaces after commas.
 -- Compare the effective catalog value without whitespace, not its display formatting.
 IF owner_name<>'school_owner' OR NOT secdef
    OR regexp_replace(COALESCE(cfg,''),'[[:space:]]','','g') NOT LIKE '%search_path=pg_catalog,public%' THEN
  RAISE EXCEPTION 'V172 snapshot capture security boundary is invalid';
 END IF;
 IF has_table_privilege('school_runtime','public.timetable_publication_content_snapshots','SELECT')
  OR has_table_privilege('school_timetable_publisher','public.timetable_publication_content_snapshots','SELECT')
  OR has_table_privilege('school_runtime','public.timetable_publication_content_snapshots','INSERT')
  OR has_table_privilege('school_timetable_publisher','public.timetable_publication_content_snapshots','INSERT') THEN
  RAISE EXCEPTION 'V172 snapshot table must remain private to school_owner';
 END IF;
END;
$v172_assert$;

COMMENT ON TABLE public.timetable_publication_content_snapshots IS
'Immutable per-publication JSONB snapshot of version metadata, weekdays, timing sets, periods, allocations and configured date window. Runtime readers are intentionally not exposed until a later cutover.';
