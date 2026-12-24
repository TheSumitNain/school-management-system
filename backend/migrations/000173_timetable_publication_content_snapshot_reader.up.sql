-- V173: expose immutable publication content through a validated owner-controlled reader.
DO $v173_preflight$
BEGIN
 IF current_user<>'school_owner' THEN RAISE EXCEPTION 'V173 must run as school_owner'; END IF;
 IF to_regclass('public.timetable_publication_content_snapshots') IS NULL THEN
  RAISE EXCEPTION 'V173 requires V172 publication content snapshots';
 END IF;
END;
$v173_preflight$;

CREATE OR REPLACE FUNCTION public.read_timetable_publication_content_snapshot(
 p_school_id BIGINT,
 p_publication_id BIGINT
)
RETURNS TABLE(
 publication_id BIGINT,
 school_id BIGINT,
 academic_year_id BIGINT,
 timetable_version_id BIGINT,
 content_snapshot JSONB,
 content_sha256 BYTEA,
 weekday_count INTEGER,
 timing_set_count INTEGER,
 period_count INTEGER,
 allocation_count INTEGER,
 captured_at TIMESTAMPTZ
)
LANGUAGE plpgsql
STABLE
SECURITY DEFINER
SET search_path=pg_catalog,public,pg_temp
AS $v173_reader$
DECLARE
 s public.timetable_publication_content_snapshots%ROWTYPE;
 actual_weekdays INTEGER;
 actual_sets INTEGER;
 actual_periods INTEGER;
 actual_allocations INTEGER;
BEGIN
 IF p_school_id IS NULL OR p_school_id<=0 OR p_publication_id IS NULL OR p_publication_id<=0 THEN
  RAISE EXCEPTION 'invalid timetable publication content snapshot scope' USING ERRCODE='23514';
 END IF;
 SELECT * INTO s FROM public.timetable_publication_content_snapshots snapshot
  WHERE snapshot.school_id=p_school_id AND snapshot.publication_id=p_publication_id;
 IF NOT FOUND THEN
  RAISE EXCEPTION 'timetable publication content snapshot not found' USING ERRCODE='P0002';
 END IF;
 IF public.digest(convert_to(s.content_snapshot::TEXT,'UTF8'),'sha256') IS DISTINCT FROM s.content_sha256 THEN
  RAISE EXCEPTION 'timetable publication content snapshot integrity check failed' USING ERRCODE='23514';
 END IF;
 actual_weekdays:=jsonb_array_length(COALESCE(s.content_snapshot->'weekdays','[]'::JSONB));
 actual_sets:=jsonb_array_length(COALESCE(s.content_snapshot->'timing_sets','[]'::JSONB));
 actual_periods:=jsonb_array_length(COALESCE(s.content_snapshot->'periods','[]'::JSONB));
 actual_allocations:=jsonb_array_length(COALESCE(s.content_snapshot->'allocations','[]'::JSONB));
 IF actual_weekdays<>s.weekday_count OR actual_sets<>s.timing_set_count
    OR actual_periods<>s.period_count OR actual_allocations<>s.allocation_count
    OR actual_weekdays<>7 THEN
  RAISE EXCEPTION 'timetable publication content snapshot completeness check failed' USING ERRCODE='23514';
 END IF;
 RETURN QUERY SELECT s.publication_id,s.school_id,s.academic_year_id,s.timetable_version_id,
  s.content_snapshot,s.content_sha256,s.weekday_count,s.timing_set_count,s.period_count,
  s.allocation_count,s.captured_at;
END;
$v173_reader$;

ALTER FUNCTION public.read_timetable_publication_content_snapshot(BIGINT,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.read_timetable_publication_content_snapshot(BIGINT,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.read_timetable_publication_content_snapshot(BIGINT,BIGINT)
 SET search_path=pg_catalog,public,pg_temp;
REVOKE ALL ON FUNCTION public.read_timetable_publication_content_snapshot(BIGINT,BIGINT)
 FROM PUBLIC,school_runtime,school_timetable_publisher;
REVOKE ALL ON TABLE public.timetable_publication_content_snapshots
 FROM PUBLIC,school_runtime,school_timetable_publisher;
GRANT EXECUTE ON FUNCTION public.read_timetable_publication_content_snapshot(BIGINT,BIGINT)
 TO school_runtime;

DO $v173_assert$
BEGIN
 IF NOT has_function_privilege('school_runtime',
   'public.read_timetable_publication_content_snapshot(bigint,bigint)','EXECUTE')
   OR has_table_privilege('school_runtime',
   'public.timetable_publication_content_snapshots','SELECT')
   OR has_table_privilege('school_runtime',
   'public.timetable_publication_content_snapshots','INSERT')
   OR has_function_privilege('school_timetable_publisher',
   'public.read_timetable_publication_content_snapshot(bigint,bigint)','EXECUTE') THEN
  RAISE EXCEPTION 'V173 snapshot reader grants are not least-privilege';
 END IF;
 IF (SELECT prosecdef FROM pg_catalog.pg_proc
      WHERE oid='public.read_timetable_publication_content_snapshot(bigint,bigint)'::regprocedure) IS DISTINCT FROM TRUE
    OR (SELECT proconfig FROM pg_catalog.pg_proc
      WHERE oid='public.read_timetable_publication_content_snapshot(bigint,bigint)'::regprocedure)
      IS DISTINCT FROM ARRAY['search_path=pg_catalog, public, pg_temp']::TEXT[] THEN
  RAISE EXCEPTION 'V173 snapshot reader is not SECURITY DEFINER with a fixed search_path';
 END IF;
END;
$v173_assert$;
