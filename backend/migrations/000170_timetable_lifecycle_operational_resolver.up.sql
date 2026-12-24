-- V170 switches the shared operational timetable predicate to the immutable
-- V169 lifecycle event stream. No API/UI cutover or data mutation is performed.
DO $v170_preflight$
BEGIN
  IF current_user<>'school_owner' THEN
    RAISE EXCEPTION 'V170 must run as school_owner; current_user=%',current_user;
  END IF;
  IF to_regclass('public.timetable_publication_lifecycle_events') IS NULL
     OR to_regclass('public.timetable_publications') IS NULL
     OR to_regclass('public.timetable_entries') IS NULL
     OR to_regclass('public.timetable_versions') IS NULL THEN
    RAISE EXCEPTION 'V170 requires V169 lifecycle events and publication tables';
  END IF;
  IF EXISTS (
    SELECT 1 FROM public.timetable_publications publication
    JOIN public.timetable_versions version
      ON version.id=publication.timetable_version_id
     AND version.school_id=publication.school_id
     AND version.academic_year_id=publication.academic_year_id
    WHERE version.start_date IS NULL OR version.end_date IS NULL
  ) THEN
    RAISE EXCEPTION 'V170 blocked: existing published timetable has no complete configured date window';
  END IF;
  IF EXISTS (
    SELECT 1 FROM public.timetable_publication_lifecycle_events event
    LEFT JOIN public.timetable_publications publication
      ON publication.id=event.publication_id AND publication.school_id=event.school_id
    WHERE publication.id IS NULL
  ) THEN
    RAISE EXCEPTION 'V170 blocked: lifecycle event references an unknown publication';
  END IF;
END;
$v170_preflight$;

-- Keep immutable publication date windows outside the editable timetable
-- version row. The publication ledger itself is append-only, so snapshots live
-- in their own owner-only append-only table.
CREATE TABLE public.timetable_publication_configured_windows (
  publication_id BIGINT PRIMARY KEY,
  school_id BIGINT NOT NULL,
  configured_start_date DATE NOT NULL,
  configured_end_date DATE NOT NULL,
  CONSTRAINT uq_timetable_publication_configured_window_identity
    UNIQUE(publication_id,school_id),
  CONSTRAINT fk_timetable_publication_configured_window_publication
    FOREIGN KEY(publication_id,school_id)
    REFERENCES public.timetable_publications(id,school_id) ON DELETE RESTRICT,
  CONSTRAINT ck_timetable_publication_configured_window_order
    CHECK(configured_start_date<=configured_end_date)
);

INSERT INTO public.timetable_publication_configured_windows(
  publication_id,school_id,configured_start_date,configured_end_date
)
SELECT publication.id,publication.school_id,version.start_date,version.end_date
  FROM public.timetable_publications publication
  JOIN public.timetable_versions version
    ON version.id=publication.timetable_version_id
   AND version.school_id=publication.school_id
   AND version.academic_year_id=publication.academic_year_id
 WHERE version.start_date IS NOT NULL AND version.end_date IS NOT NULL;

DO $v170_window_backfill_assert$
BEGIN
  IF (SELECT count(*) FROM public.timetable_publication_configured_windows)
       <> (SELECT count(*) FROM public.timetable_publications) THEN
    RAISE EXCEPTION 'V170 blocked: immutable publication date-window snapshot backfill is incomplete';
  END IF;
  IF EXISTS (
    SELECT 1
      FROM public.timetable_publications publication
      JOIN public.timetable_publication_configured_windows snapshot
        ON snapshot.publication_id=publication.id AND snapshot.school_id=publication.school_id
     WHERE publication.effective_from<snapshot.configured_start_date
        OR publication.effective_from>snapshot.configured_end_date
  ) THEN
    RAISE EXCEPTION 'V170 blocked: publication effective date is outside its configured date-window snapshot';
  END IF;
END;
$v170_window_backfill_assert$;

CREATE OR REPLACE FUNCTION public.snapshot_timetable_publication_configured_window()
RETURNS TRIGGER
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public,pg_temp
AS $v170_snapshot$
DECLARE
  v_start DATE;
  v_end DATE;
BEGIN
  SELECT version.start_date,version.end_date
    INTO v_start,v_end
    FROM public.timetable_versions version
   WHERE version.id=NEW.timetable_version_id
     AND version.school_id=NEW.school_id
     AND version.academic_year_id=NEW.academic_year_id;
  IF NOT FOUND OR v_start IS NULL OR v_end IS NULL
     OR NEW.effective_from<v_start OR NEW.effective_from>v_end THEN
    RAISE EXCEPTION 'published timetable must have a configured date window containing its effective date'
      USING ERRCODE='23514';
  END IF;
  INSERT INTO public.timetable_publication_configured_windows(
    publication_id,school_id,configured_start_date,configured_end_date
  ) VALUES(NEW.id,NEW.school_id,v_start,v_end);
  RETURN NEW;
END;
$v170_snapshot$;

ALTER FUNCTION public.snapshot_timetable_publication_configured_window() OWNER TO school_owner;
ALTER FUNCTION public.snapshot_timetable_publication_configured_window() SECURITY DEFINER;
ALTER FUNCTION public.snapshot_timetable_publication_configured_window() SET search_path=pg_catalog,public,pg_temp;
REVOKE ALL ON FUNCTION public.snapshot_timetable_publication_configured_window() FROM PUBLIC,school_runtime,school_timetable_publisher;

CREATE TRIGGER trg_snapshot_timetable_publication_configured_window
AFTER INSERT ON public.timetable_publications
FOR EACH ROW EXECUTE FUNCTION public.snapshot_timetable_publication_configured_window();

CREATE OR REPLACE FUNCTION public.reject_timetable_publication_configured_window_mutation()
RETURNS TRIGGER
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public,pg_temp
AS $v170_window_guard$
BEGIN
  RAISE EXCEPTION 'timetable publication configured date windows are append-only'
    USING ERRCODE='55000';
END;
$v170_window_guard$;

ALTER FUNCTION public.reject_timetable_publication_configured_window_mutation() OWNER TO school_owner;
ALTER FUNCTION public.reject_timetable_publication_configured_window_mutation() SECURITY DEFINER;
ALTER FUNCTION public.reject_timetable_publication_configured_window_mutation() SET search_path=pg_catalog,public,pg_temp;
REVOKE ALL ON FUNCTION public.reject_timetable_publication_configured_window_mutation() FROM PUBLIC,school_runtime,school_timetable_publisher;

CREATE TRIGGER trg_guard_timetable_publication_configured_window_append_only
BEFORE UPDATE OR DELETE ON public.timetable_publication_configured_windows
FOR EACH ROW EXECUTE FUNCTION public.reject_timetable_publication_configured_window_mutation();
CREATE TRIGGER trg_guard_timetable_publication_configured_window_truncate
BEFORE TRUNCATE ON public.timetable_publication_configured_windows
FOR EACH STATEMENT EXECUTE FUNCTION public.reject_timetable_publication_configured_window_mutation();

REVOKE ALL ON TABLE public.timetable_publication_configured_windows FROM PUBLIC,school_runtime,school_timetable_publisher;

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
AS $v170_resolver$
DECLARE
  v_entry RECORD;
  v_year_start DATE;
  v_year_end_exclusive DATE;
  v_selected_publication_id BIGINT;
  v_selected_version_id BIGINT;
  v_selected_academic_year_id BIGINT;
  v_selected_end_date DATE;
  v_withdrawal_date DATE;
  v_first_publication_date DATE;
  v_event_count BIGINT;
  v_reachable_event_count BIGINT;
BEGIN
  IF p_school_id IS NULL OR p_school_id<=0
     OR p_timetable_entry_id IS NULL OR p_timetable_entry_id<=0
     OR p_operational_date IS NULL THEN
    RAISE EXCEPTION 'invalid operational timetable entry resolver input'
      USING ERRCODE='23514';
  END IF;

  SELECT te.id,te.academic_year_id,te.section_id,te.day_of_week,te.timetable_version_id
    INTO v_entry
    FROM public.timetable_entries te
   WHERE te.id=p_timetable_entry_id AND te.school_id=p_school_id;
  IF NOT FOUND THEN RETURN FALSE; END IF;

  SELECT ay.starts_on,ay.ends_on+1
    INTO v_year_start,v_year_end_exclusive
    FROM public.academic_years ay
   WHERE ay.id=v_entry.academic_year_id AND ay.school_id=p_school_id;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'operational timetable entry references a missing academic year'
      USING ERRCODE='23514';
  END IF;
  IF p_operational_date<v_year_start OR p_operational_date>=v_year_end_exclusive
     OR EXTRACT(ISODOW FROM p_operational_date)::INTEGER<>v_entry.day_of_week THEN
    RETURN FALSE;
  END IF;

  -- Fail closed if the immutable event stream has more than one root,
  -- a disconnected component, or a cycle.
  SELECT count(*) INTO v_event_count
    FROM public.timetable_publication_lifecycle_events event
   WHERE event.school_id=p_school_id;
  IF v_event_count>0 THEN
    IF (SELECT count(*) FROM public.timetable_publication_lifecycle_events event
         WHERE event.school_id=p_school_id AND event.predecessor_event_id IS NULL)<>1 THEN
      RAISE EXCEPTION 'timetable publication lifecycle has an invalid root count'
        USING ERRCODE='23514';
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
      RAISE EXCEPTION 'timetable publication lifecycle is disconnected or cyclic'
        USING ERRCODE='23514';
    END IF;
  END IF;

  -- V169 backfills every immutable publication into the event stream.
  -- Refuse partial cutover: an omitted publication would otherwise disappear
  -- silently from operational resolution.
  IF EXISTS (
    SELECT 1
      FROM public.timetable_publications publication
      LEFT JOIN public.timetable_publication_lifecycle_events published
        ON published.publication_id=publication.id
       AND published.school_id=publication.school_id
       AND published.event_type='published'
     WHERE publication.school_id=p_school_id
       AND published.id IS NULL
  ) THEN
    RAISE EXCEPTION 'timetable publication lifecycle is missing a published event'
      USING ERRCODE='23514';
  END IF;

  IF EXISTS (
    SELECT 1
      FROM public.timetable_publication_lifecycle_events event
      JOIN public.timetable_publications publication
        ON publication.id=event.publication_id AND publication.school_id=event.school_id
     WHERE event.school_id=p_school_id
       AND event.event_type='published'
       AND event.effective_school_date IS DISTINCT FROM publication.effective_from
  ) THEN
    RAISE EXCEPTION 'published lifecycle date differs from immutable publication effective date'
      USING ERRCODE='23514';
  END IF;

  IF EXISTS (
    SELECT 1
      FROM public.timetable_publication_lifecycle_events withdrawn
      JOIN public.timetable_publication_lifecycle_events published
        ON published.publication_id=withdrawn.publication_id
       AND published.school_id=withdrawn.school_id
       AND published.event_type='published'
     WHERE withdrawn.school_id=p_school_id
       AND withdrawn.event_type='withdrawn'
       AND withdrawn.effective_school_date<published.effective_school_date
  ) THEN
    RAISE EXCEPTION 'withdrawal lifecycle date predates its publication episode'
      USING ERRCODE='23514';
  END IF;

  -- Every immutable publication must retain its configured school-wide scope
  -- and date window. Version status is deliberately not used: a withdrawn
  -- episode can be Draft while its historical event remains valid.
  IF EXISTS (
    SELECT 1
      FROM public.timetable_publications publication
      JOIN public.timetable_versions version
        ON version.id=publication.timetable_version_id
       AND version.school_id=publication.school_id
       AND version.academic_year_id=publication.academic_year_id
      LEFT JOIN public.timetable_publication_configured_windows snapshot
        ON snapshot.publication_id=publication.id AND snapshot.school_id=publication.school_id
     WHERE publication.school_id=p_school_id
       AND (publication.scope_type<>'school_default'
         OR publication.section_id IS NOT NULL
         OR publication.day_scope_type<>'all_week'
         OR publication.weekday_mask<>127
         OR snapshot.configured_start_date IS NULL OR snapshot.configured_end_date IS NULL
         OR snapshot.configured_start_date>publication.effective_from
         OR publication.effective_from>snapshot.configured_end_date)
  ) THEN
    RAISE EXCEPTION 'school-wide timetable publication ledger contains an invalid scope or configured date window'
      USING ERRCODE='23514';
  END IF;

  SELECT min(event.effective_school_date) INTO v_first_publication_date
    FROM public.timetable_publication_lifecycle_events event
   WHERE event.school_id=p_school_id AND event.event_type='published';

  -- The winning episode is the latest published episode effective on this
  -- date. A withdrawal closes only that episode; it never restores an older
  -- publication. A later republished episode naturally wins.
  SELECT publication.id,publication.timetable_version_id,
         publication.academic_year_id,snapshot.configured_end_date
    INTO v_selected_publication_id,v_selected_version_id,
         v_selected_academic_year_id,v_selected_end_date
    FROM public.timetable_publication_lifecycle_events event
    JOIN public.timetable_publications publication
      ON publication.id=event.publication_id AND publication.school_id=event.school_id
    JOIN public.timetable_versions version
      ON version.id=publication.timetable_version_id
     AND version.school_id=publication.school_id
     AND version.academic_year_id=publication.academic_year_id
    JOIN public.timetable_publication_configured_windows snapshot
      ON snapshot.publication_id=publication.id AND snapshot.school_id=publication.school_id
   WHERE event.school_id=p_school_id
     AND event.event_type='published'
     AND event.effective_school_date<=p_operational_date
   ORDER BY event.effective_school_date DESC,event.id DESC
   LIMIT 1;

  IF NOT FOUND THEN
    -- Preserve legacy rows only before the first-ever publication event.
    RETURN v_entry.timetable_version_id IS NULL
       AND (v_first_publication_date IS NULL OR p_operational_date<v_first_publication_date);
  END IF;

  IF v_selected_academic_year_id IS DISTINCT FROM v_entry.academic_year_id
     OR v_selected_end_date IS NULL
     OR p_operational_date>v_selected_end_date THEN
    RETURN FALSE;
  END IF;

  SELECT event.effective_school_date INTO v_withdrawal_date
    FROM public.timetable_publication_lifecycle_events event
   WHERE event.school_id=p_school_id
     AND event.publication_id=v_selected_publication_id
     AND event.event_type='withdrawn';
  IF FOUND AND p_operational_date>=v_withdrawal_date THEN
    RETURN FALSE;
  END IF;

  IF v_entry.timetable_version_id IS NOT NULL
     AND NOT EXISTS (
       SELECT 1 FROM public.timetable_versions version
        WHERE version.id=v_entry.timetable_version_id
          AND version.school_id=p_school_id
          AND version.academic_year_id=v_entry.academic_year_id
     ) THEN
    RAISE EXCEPTION 'timetable entry % references a missing version',p_timetable_entry_id
      USING ERRCODE='23514';
  END IF;

  RETURN v_entry.timetable_version_id IS NOT DISTINCT FROM v_selected_version_id;
END;
$v170_resolver$;

ALTER FUNCTION public.v135_timetable_entry_is_operational_on_date(BIGINT,BIGINT,DATE) OWNER TO school_owner;
ALTER FUNCTION public.v135_timetable_entry_is_operational_on_date(BIGINT,BIGINT,DATE) SECURITY DEFINER;
ALTER FUNCTION public.v135_timetable_entry_is_operational_on_date(BIGINT,BIGINT,DATE) SET search_path=pg_catalog,public,pg_temp;

COMMENT ON FUNCTION public.v135_timetable_entry_is_operational_on_date(BIGINT,BIGINT,DATE) IS
'V170 lifecycle-aware operational resolver: publication episodes are selected by effective date; withdrawal closes only the selected episode and never restores an earlier timetable. Mutable version status does not invalidate immutable publication history.';

DO $v170_assert$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_proc proc
     WHERE proc.oid='public.v135_timetable_entry_is_operational_on_date(bigint,bigint,date)'::regprocedure
       AND proc.prosecdef
       AND pg_catalog.pg_get_userbyid(proc.proowner)='school_owner'
       AND COALESCE(array_to_string(proc.proconfig,','),'') LIKE '%search_path=pg_catalog, public, pg_temp%'
  ) THEN
    RAISE EXCEPTION 'V170 lifecycle-aware resolver security boundary is invalid';
  END IF;
END;
$v170_assert$;
