-- V174: resolve operational entry membership by immutable publication episode,
-- not by the mutable timetable_version_id stored on the current child row.
DO $v174_preflight$
BEGIN
  IF to_regclass('public.timetable_publication_content_snapshots') IS NULL
     OR to_regclass('public.timetable_publication_lifecycle_events') IS NULL
     OR to_regclass('public.timetable_publication_configured_windows') IS NULL
     OR to_regprocedure('public.read_timetable_publication_content_snapshot(bigint,bigint)') IS NULL THEN
    RAISE EXCEPTION 'V174 requires V169 lifecycle, V170 windows, V172 content snapshots, and V173 reader';
  END IF;
  IF EXISTS (
    SELECT 1
      FROM public.timetable_publications publication
      LEFT JOIN public.timetable_publication_content_snapshots snapshot
        ON snapshot.publication_id=publication.id AND snapshot.school_id=publication.school_id
     WHERE snapshot.publication_id IS NULL
  ) THEN
    RAISE EXCEPTION 'V174 found a publication without an immutable content snapshot';
  END IF;
  IF EXISTS (
    SELECT 1 FROM public.timetable_publication_content_snapshots snapshot
     WHERE CASE
       WHEN jsonb_typeof(snapshot.content_snapshot->'allocations')='array'
         THEN jsonb_array_length(snapshot.content_snapshot->'allocations')<>snapshot.allocation_count
       ELSE TRUE
     END
  ) THEN
    RAISE EXCEPTION 'V174 found incomplete publication allocation snapshot metadata';
  END IF;
END;
$v174_preflight$;

CREATE OR REPLACE FUNCTION public.resolve_timetable_publication_snapshot_id_for_date(
  p_school_id BIGINT,
  p_academic_year_id BIGINT,
  p_operational_date DATE
)
RETURNS BIGINT
LANGUAGE plpgsql
STABLE
SECURITY DEFINER
SET search_path=pg_catalog,public,pg_temp
AS $v174_select_episode$
DECLARE
  v_selected_publication_id BIGINT;
  v_selected_end_date DATE;
  v_withdrawal_date DATE;
  v_event_count BIGINT;
  v_reachable_event_count BIGINT;
BEGIN
  IF p_school_id IS NULL OR p_school_id<=0 OR p_academic_year_id IS NULL OR p_academic_year_id<=0 OR p_operational_date IS NULL THEN
    RAISE EXCEPTION 'invalid publication snapshot date resolver input' USING ERRCODE='23514';
  END IF;

  SELECT count(*) INTO v_event_count
    FROM public.timetable_publication_lifecycle_events event
   WHERE event.school_id=p_school_id;
  IF v_event_count>0 THEN
    IF (SELECT count(*) FROM public.timetable_publication_lifecycle_events event
         WHERE event.school_id=p_school_id AND event.predecessor_event_id IS NULL)<>1 THEN
      RAISE EXCEPTION 'timetable publication lifecycle has an invalid root count' USING ERRCODE='23514';
    END IF;
    IF EXISTS (
      SELECT 1 FROM public.timetable_publication_lifecycle_events event
       WHERE event.school_id=p_school_id AND event.predecessor_event_id IS NOT NULL
       GROUP BY event.predecessor_event_id HAVING count(*)>1
    ) THEN
      RAISE EXCEPTION 'timetable publication lifecycle contains a fork' USING ERRCODE='23514';
    END IF;
    WITH RECURSIVE chain(id) AS (
      SELECT event.id FROM public.timetable_publication_lifecycle_events event
       WHERE event.school_id=p_school_id AND event.predecessor_event_id IS NULL
      UNION ALL
      SELECT successor.id
        FROM public.timetable_publication_lifecycle_events successor
        JOIN chain predecessor ON successor.predecessor_event_id=predecessor.id
       WHERE successor.school_id=p_school_id
    )
    SELECT count(*) INTO v_reachable_event_count FROM chain;
    IF v_reachable_event_count<>v_event_count THEN
      RAISE EXCEPTION 'timetable publication lifecycle is disconnected or cyclic' USING ERRCODE='23514';
    END IF;
  END IF;

  IF EXISTS (
    SELECT 1
      FROM public.timetable_publications publication
      LEFT JOIN public.timetable_publication_lifecycle_events published
        ON published.publication_id=publication.id AND published.school_id=publication.school_id
       AND published.event_type='published'
     WHERE publication.school_id=p_school_id AND published.id IS NULL
  ) THEN
    RAISE EXCEPTION 'timetable publication lifecycle is missing a published event' USING ERRCODE='23514';
  END IF;
  IF EXISTS (
    SELECT 1
      FROM public.timetable_publication_lifecycle_events event
      JOIN public.timetable_publications publication
        ON publication.id=event.publication_id AND publication.school_id=event.school_id
     WHERE event.school_id=p_school_id AND event.event_type='published'
       AND event.effective_school_date IS DISTINCT FROM publication.effective_from
  ) THEN
    RAISE EXCEPTION 'published lifecycle date differs from immutable publication effective date' USING ERRCODE='23514';
  END IF;
  IF EXISTS (
    SELECT 1
      FROM public.timetable_publication_lifecycle_events withdrawn
      JOIN public.timetable_publication_lifecycle_events published
        ON published.publication_id=withdrawn.publication_id AND published.school_id=withdrawn.school_id
       AND published.event_type='published'
     WHERE withdrawn.school_id=p_school_id AND withdrawn.event_type='withdrawn'
       AND withdrawn.effective_school_date<published.effective_school_date
  ) THEN
    RAISE EXCEPTION 'withdrawal lifecycle date predates its publication episode' USING ERRCODE='23514';
  END IF;
  IF EXISTS (
    SELECT 1
      FROM public.timetable_publications publication
      JOIN public.timetable_versions version
        ON version.id=publication.timetable_version_id AND version.school_id=publication.school_id
       AND version.academic_year_id=publication.academic_year_id
      LEFT JOIN public.timetable_publication_configured_windows configured_window
        ON configured_window.publication_id=publication.id AND configured_window.school_id=publication.school_id
     WHERE publication.school_id=p_school_id
       AND (publication.scope_type<>'school_default' OR publication.section_id IS NOT NULL
         OR publication.day_scope_type<>'all_week' OR publication.weekday_mask<>127
         OR configured_window.configured_start_date IS NULL OR configured_window.configured_end_date IS NULL
         OR configured_window.configured_start_date>publication.effective_from
         OR publication.effective_from>configured_window.configured_end_date)
  ) THEN
    RAISE EXCEPTION 'school-wide timetable publication ledger contains an invalid scope or configured date'
      USING ERRCODE='23514';
  END IF;

  SELECT publication.id,configured_window.configured_end_date
    INTO v_selected_publication_id,v_selected_end_date
    FROM public.timetable_publication_lifecycle_events event
    JOIN public.timetable_publications publication
      ON publication.id=event.publication_id AND publication.school_id=event.school_id
    JOIN public.timetable_versions version
      ON version.id=publication.timetable_version_id AND version.school_id=publication.school_id
     AND version.academic_year_id=publication.academic_year_id
    JOIN public.timetable_publication_configured_windows configured_window
      ON configured_window.publication_id=publication.id AND configured_window.school_id=publication.school_id
   WHERE event.school_id=p_school_id AND event.event_type='published'
     AND publication.academic_year_id=p_academic_year_id
     AND event.effective_school_date<=p_operational_date
   ORDER BY event.effective_school_date DESC,event.id DESC
   LIMIT 1;
  IF NOT FOUND THEN RETURN NULL; END IF;
  IF v_selected_end_date IS NULL OR p_operational_date>v_selected_end_date THEN RETURN NULL; END IF;

  SELECT event.effective_school_date INTO v_withdrawal_date
    FROM public.timetable_publication_lifecycle_events event
   WHERE event.school_id=p_school_id AND event.publication_id=v_selected_publication_id
     AND event.event_type='withdrawn';
  IF FOUND AND p_operational_date>=v_withdrawal_date THEN RETURN NULL; END IF;
  RETURN v_selected_publication_id;
END;
$v174_select_episode$;

ALTER FUNCTION public.resolve_timetable_publication_snapshot_id_for_date(BIGINT,BIGINT,DATE) OWNER TO school_owner;
ALTER FUNCTION public.resolve_timetable_publication_snapshot_id_for_date(BIGINT,BIGINT,DATE) SECURITY DEFINER;
ALTER FUNCTION public.resolve_timetable_publication_snapshot_id_for_date(BIGINT,BIGINT,DATE) SET search_path=pg_catalog,public,pg_temp;
REVOKE ALL ON FUNCTION public.resolve_timetable_publication_snapshot_id_for_date(BIGINT,BIGINT,DATE) FROM PUBLIC,school_runtime,school_timetable_publisher;

CREATE OR REPLACE FUNCTION public.v135_timetable_entry_is_operational_on_date(
  p_school_id BIGINT,
  p_timetable_entry_id BIGINT,
  p_operational_date DATE
)
RETURNS BOOLEAN
LANGUAGE plpgsql
STABLE
SECURITY DEFINER
SET search_path=pg_catalog,public,pg_temp
AS $v174_entry_membership$
DECLARE
  v_entry_academic_year_id BIGINT;
  v_entry_version_id BIGINT;
  v_year_start DATE;
  v_year_end_exclusive DATE;
  v_first_publication_date DATE;
  v_publication_id BIGINT;
  v_snapshot JSONB;
  v_snapshot_digest BYTEA;
  v_snapshot_allocation_count INTEGER;
BEGIN
  IF p_school_id IS NULL OR p_school_id<=0 OR p_timetable_entry_id IS NULL OR p_timetable_entry_id<=0 OR p_operational_date IS NULL THEN
    RAISE EXCEPTION 'invalid operational timetable entry resolver input' USING ERRCODE='23514';
  END IF;
  SELECT te.academic_year_id,te.timetable_version_id
    INTO v_entry_academic_year_id,v_entry_version_id
    FROM public.timetable_entries te
   WHERE te.id=p_timetable_entry_id AND te.school_id=p_school_id;
  IF NOT FOUND THEN RETURN FALSE; END IF;

  SELECT ay.starts_on,ay.ends_on+1
    INTO v_year_start,v_year_end_exclusive
    FROM public.academic_years ay
   WHERE ay.id=v_entry_academic_year_id AND ay.school_id=p_school_id;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'operational timetable entry references a missing academic year' USING ERRCODE='23514';
  END IF;
  IF p_operational_date<v_year_start OR p_operational_date>=v_year_end_exclusive THEN RETURN FALSE; END IF;

  v_publication_id:=public.resolve_timetable_publication_snapshot_id_for_date(
    p_school_id,v_entry_academic_year_id,p_operational_date
  );
  IF v_publication_id IS NULL THEN
    SELECT min(event.effective_school_date) INTO v_first_publication_date
      FROM public.timetable_publication_lifecycle_events event
     WHERE event.school_id=p_school_id AND event.event_type='published';
    RETURN v_entry_version_id IS NULL
       AND (v_first_publication_date IS NULL OR p_operational_date<v_first_publication_date);
  END IF;

  SELECT snapshot.content_snapshot,snapshot.content_sha256,snapshot.allocation_count
    INTO v_snapshot,v_snapshot_digest,v_snapshot_allocation_count
    FROM public.timetable_publication_content_snapshots snapshot
   WHERE snapshot.publication_id=v_publication_id AND snapshot.school_id=p_school_id
     AND snapshot.academic_year_id=v_entry_academic_year_id;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'selected timetable publication % has no content snapshot',v_publication_id USING ERRCODE='23514';
  END IF;
  IF jsonb_typeof(v_snapshot->'allocations') IS DISTINCT FROM 'array' THEN
    RAISE EXCEPTION 'selected timetable publication % has invalid allocation snapshot shape',v_publication_id USING ERRCODE='23514';
  END IF;
  IF jsonb_array_length(v_snapshot->'allocations')<>v_snapshot_allocation_count
     OR v_snapshot_digest IS DISTINCT FROM public.digest(convert_to(v_snapshot::TEXT,'UTF8'),'sha256') THEN
    RAISE EXCEPTION 'selected timetable publication % has corrupt content snapshot evidence',v_publication_id USING ERRCODE='23514';
  END IF;

  RETURN EXISTS (
    SELECT 1
      FROM jsonb_array_elements(v_snapshot->'allocations') AS allocations(value)
     WHERE (value->'entry'->>'id')::BIGINT=p_timetable_entry_id
       AND (value->'entry'->>'school_id')::BIGINT=p_school_id
       AND (value->'entry'->>'academic_year_id')::BIGINT=v_entry_academic_year_id
       AND (value->'entry'->>'day_of_week')::INTEGER=EXTRACT(ISODOW FROM p_operational_date)::INTEGER
  );
END;
$v174_entry_membership$;

ALTER FUNCTION public.v135_timetable_entry_is_operational_on_date(BIGINT,BIGINT,DATE) OWNER TO school_owner;
ALTER FUNCTION public.v135_timetable_entry_is_operational_on_date(BIGINT,BIGINT,DATE) SECURITY DEFINER;
ALTER FUNCTION public.v135_timetable_entry_is_operational_on_date(BIGINT,BIGINT,DATE) SET search_path=pg_catalog,public,pg_temp;

COMMENT ON FUNCTION public.v135_timetable_entry_is_operational_on_date(BIGINT,BIGINT,DATE) IS
'V174 lifecycle and immutable content snapshot resolver: validates the selected publication episode and confirms exact entry ID/day membership in that episode snapshot; legacy rows are operational only before the first publication event.';

DO $v174_assert$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_proc proc
     WHERE proc.oid='public.v135_timetable_entry_is_operational_on_date(bigint,bigint,date)'::regprocedure
       AND proc.prosecdef AND pg_catalog.pg_get_userbyid(proc.proowner)='school_owner'
       AND COALESCE(array_to_string(proc.proconfig,','),'') LIKE '%search_path=pg_catalog, public, pg_temp%'
  ) OR NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_proc proc
     WHERE proc.oid='public.resolve_timetable_publication_snapshot_id_for_date(bigint,bigint,date)'::regprocedure
       AND proc.prosecdef AND pg_catalog.pg_get_userbyid(proc.proowner)='school_owner'
       AND COALESCE(array_to_string(proc.proconfig,','),'') LIKE '%search_path=pg_catalog, public, pg_temp%'
  ) THEN
    RAISE EXCEPTION 'V174 immutable publication snapshot resolver security boundary is invalid';
  END IF;
END;
$v174_assert$;
