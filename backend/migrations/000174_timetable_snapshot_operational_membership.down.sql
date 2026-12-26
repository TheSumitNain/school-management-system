-- Restore the V170 version-ID resolver before removing the V174 helper.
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

DROP FUNCTION public.resolve_timetable_publication_snapshot_id_for_date(BIGINT,BIGINT,DATE);
