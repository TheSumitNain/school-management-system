-- V171 exposes the lifecycle read model through one owner-controlled boundary.
-- Runtime callers never receive direct SELECT access to immutable snapshot tables.
DO $v171_preflight$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V171 must run as school_owner; current_user=%', current_user;
  END IF;
  IF to_regclass('public.timetable_publication_lifecycle_events') IS NULL
     OR to_regclass('public.timetable_publications') IS NULL
     OR to_regclass('public.timetable_publication_configured_windows') IS NULL
     OR to_regclass('public.timetable_publication_school_lineage') IS NULL THEN
    RAISE EXCEPTION 'V171 requires V169 and V170 publication lifecycle structures';
  END IF;
END;
$v171_preflight$;

CREATE OR REPLACE FUNCTION public.read_timetable_publication_lifecycle_snapshot(
  p_school_id BIGINT
)
RETURNS TABLE (
  event_id BIGINT,
  event_school_id BIGINT,
  event_type TEXT,
  publication_id BIGINT,
  predecessor_event_id BIGINT,
  event_effective_school_date DATE,
  publication_school_id BIGINT,
  academic_year_id BIGINT,
  scope_type TEXT,
  section_id BIGINT,
  day_scope_type TEXT,
  weekday_mask SMALLINT,
  priority INTEGER,
  timetable_version_id BIGINT,
  publication_effective_from DATE,
  configured_start_date DATE,
  configured_end_date DATE,
  supersedes_publication_id BIGINT,
  predecessor_publication_id BIGINT,
  published_at TIMESTAMPTZ
)
LANGUAGE plpgsql
STABLE
SECURITY DEFINER
SET search_path=pg_catalog,public,pg_temp
AS $v171_reader$
BEGIN
  IF p_school_id IS NULL OR p_school_id <= 0 THEN
    RAISE EXCEPTION 'invalid timetable publication lifecycle school'
      USING ERRCODE='23514';
  END IF;

  IF EXISTS (
    SELECT 1
      FROM public.timetable_publications publication
      LEFT JOIN public.timetable_publication_configured_windows configured_window
        ON configured_window.publication_id=publication.id
       AND configured_window.school_id=publication.school_id
     WHERE publication.school_id=p_school_id
       AND configured_window.publication_id IS NULL
  ) THEN
    RAISE EXCEPTION 'timetable publication configured window snapshot is incomplete'
      USING ERRCODE='23514';
  END IF;

  IF EXISTS (
    SELECT 1
      FROM public.timetable_publications publication
      LEFT JOIN public.timetable_publication_lifecycle_events event
        ON event.publication_id=publication.id
       AND event.school_id=publication.school_id
       AND event.event_type='published'
     WHERE publication.school_id=p_school_id
       AND event.id IS NULL
  ) THEN
    RAISE EXCEPTION 'timetable publication lifecycle is missing a published event'
      USING ERRCODE='23514';
  END IF;

  RETURN QUERY
  SELECT event.id,event.school_id,event.event_type,event.publication_id,
         event.predecessor_event_id,event.effective_school_date,
         publication.school_id,publication.academic_year_id,
         publication.scope_type,publication.section_id,publication.day_scope_type,
         publication.weekday_mask,publication.priority,publication.timetable_version_id,
         publication.effective_from,configured_window.configured_start_date,configured_window.configured_end_date,
         publication.supersedes_publication_id,lineage.predecessor_publication_id,
         publication.published_at
    FROM public.timetable_publication_lifecycle_events event
    JOIN public.timetable_publications publication
      ON publication.id=event.publication_id
     AND publication.school_id=event.school_id
    JOIN public.timetable_publication_configured_windows configured_window
      ON configured_window.publication_id=publication.id
     AND configured_window.school_id=publication.school_id
    JOIN public.timetable_publication_school_lineage lineage
      ON lineage.publication_id=publication.id
     AND lineage.school_id=publication.school_id
   WHERE event.school_id=p_school_id
   ORDER BY event.id;
END;
$v171_reader$;

ALTER FUNCTION public.read_timetable_publication_lifecycle_snapshot(BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.read_timetable_publication_lifecycle_snapshot(BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.read_timetable_publication_lifecycle_snapshot(BIGINT)
  SET search_path=pg_catalog,public,pg_temp;
REVOKE ALL ON FUNCTION public.read_timetable_publication_lifecycle_snapshot(BIGINT)
  FROM PUBLIC,school_runtime,school_timetable_publisher;
-- All lifecycle reads now flow through the validated SECURITY DEFINER reader.
REVOKE ALL ON TABLE public.timetable_publication_lifecycle_events
  FROM PUBLIC,school_runtime,school_timetable_publisher;
GRANT EXECUTE ON FUNCTION public.read_timetable_publication_lifecycle_snapshot(BIGINT)
  TO school_runtime;

DO $v171_assert$
BEGIN
  IF NOT has_function_privilege('school_runtime',
       'public.read_timetable_publication_lifecycle_snapshot(bigint)','EXECUTE')
     OR has_table_privilege('school_runtime',
       'public.timetable_publication_configured_windows','SELECT')
     OR has_table_privilege('school_runtime',
       'public.timetable_publication_lifecycle_events','SELECT') THEN
    RAISE EXCEPTION 'V171 lifecycle reader grants do not preserve the runtime read boundary';
  END IF;
  IF (SELECT prosecdef FROM pg_proc
       WHERE oid='public.read_timetable_publication_lifecycle_snapshot(bigint)'::regprocedure) IS DISTINCT FROM TRUE
     OR (SELECT proconfig FROM pg_proc
       WHERE oid='public.read_timetable_publication_lifecycle_snapshot(bigint)'::regprocedure)
       IS DISTINCT FROM ARRAY['search_path=pg_catalog, public, pg_temp']::text[] THEN
    RAISE EXCEPTION 'V171 lifecycle reader is not SECURITY DEFINER with a fixed search_path';
  END IF;
END;
$v171_assert$;
