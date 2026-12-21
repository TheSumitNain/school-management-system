-- V150: stop operational timetable resolution after the selected version's inclusive End Date.
-- A selected expired/unconfigured version produces no active timetable; it never
-- falls back to a prior publication or legacy baseline. Signed publication
-- assertion payloads and append-only ledger rows are unchanged.
DO $v150_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V150 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v150_owner_check$;

CREATE OR REPLACE FUNCTION public.v135_timetable_entry_is_operational_on_date(
  p_school_id BIGINT,
  p_timetable_entry_id BIGINT,
  p_operational_date DATE
)
RETURNS BOOLEAN
LANGUAGE plpgsql
STABLE
SECURITY DEFINER
SET search_path = pg_catalog, public, pg_temp
AS $v135_resolver$
DECLARE
  v_entry RECORD;
  v_year_start DATE;
  v_year_end_exclusive DATE;
  v_entry_version_status TEXT;
  v_selected_version_id BIGINT;
  v_selected_end_date DATE;
  v_selected_found BOOLEAN := FALSE;
BEGIN
  IF p_school_id IS NULL OR p_school_id <= 0
     OR p_timetable_entry_id IS NULL OR p_timetable_entry_id <= 0
     OR p_operational_date IS NULL THEN
    RAISE EXCEPTION 'invalid operational timetable entry resolver input'
      USING ERRCODE = '23514';
  END IF;

  SELECT te.id, te.academic_year_id, te.section_id, te.day_of_week,
         te.timetable_version_id
    INTO v_entry
    FROM public.timetable_entries te
   WHERE te.id = p_timetable_entry_id
     AND te.school_id = p_school_id;
  IF NOT FOUND THEN
    RETURN FALSE;
  END IF;

  SELECT ay.starts_on, ay.ends_on + 1
    INTO v_year_start, v_year_end_exclusive
    FROM public.academic_years ay
   WHERE ay.id = v_entry.academic_year_id
     AND ay.school_id = p_school_id;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'operational timetable entry references a missing academic year'
      USING ERRCODE = '23514';
  END IF;
  IF p_operational_date < v_year_start
     OR p_operational_date >= v_year_end_exclusive
     OR EXTRACT(ISODOW FROM p_operational_date)::INTEGER <> v_entry.day_of_week THEN
    RETURN FALSE;
  END IF;

  -- Validate the complete append-only ledger before deciding whether a legacy,
  -- draft, selected or superseded row is operational. A malformed unrelated
  -- chain must not silently change the winner for this section/date.
  IF EXISTS (
    SELECT 1
      FROM public.timetable_publications p
      JOIN public.timetable_versions v
        ON v.id = p.timetable_version_id
       AND v.school_id = p.school_id
       AND v.academic_year_id = p.academic_year_id
     WHERE p.school_id = p_school_id
       AND p.academic_year_id = v_entry.academic_year_id
       AND (v.status <> 'published'
            OR p.effective_from < v_year_start
            OR p.effective_from >= v_year_end_exclusive
            OR (p.scope_type = 'school_default' AND p.section_id IS NOT NULL)
            OR (p.scope_type = 'section_override' AND (p.section_id IS NULL OR p.section_id <= 0))
            OR (p.day_scope_type = 'all_week' AND p.weekday_mask <> 127)
            OR (p.day_scope_type = 'selected_weekdays' AND p.weekday_mask NOT BETWEEN 1 AND 126))
  ) THEN
    RAISE EXCEPTION 'timetable publication ledger contains an invalid version, scope, mask, or effective date'
      USING ERRCODE = '23514';
  END IF;

  IF EXISTS (
    WITH ordered_publications AS (
      SELECT p.id, p.supersedes_publication_id,
             row_number() OVER (
               PARTITION BY p.scope_type, p.scope_key, p.day_scope_type, p.weekday_mask
               ORDER BY p.effective_from, p.id
             ) AS chain_position,
             lag(p.id) OVER (
               PARTITION BY p.scope_type, p.scope_key, p.day_scope_type, p.weekday_mask
               ORDER BY p.effective_from, p.id
             ) AS previous_publication_id
        FROM public.timetable_publications p
       WHERE p.school_id = p_school_id
         AND p.academic_year_id = v_entry.academic_year_id
    )
    SELECT 1
      FROM ordered_publications op
     WHERE (op.chain_position = 1 AND op.supersedes_publication_id IS NOT NULL)
        OR (op.chain_position > 1 AND op.supersedes_publication_id IS DISTINCT FROM op.previous_publication_id)
  ) THEN
    RAISE EXCEPTION 'timetable publication ledger contains a malformed predecessor chain'
      USING ERRCODE = '23514';
  END IF;

  IF v_entry.timetable_version_id IS NOT NULL THEN
    SELECT v.status
      INTO v_entry_version_status
      FROM public.timetable_versions v
     WHERE v.id = v_entry.timetable_version_id
       AND v.school_id = p_school_id
       AND v.academic_year_id = v_entry.academic_year_id;
    IF NOT FOUND THEN
      RAISE EXCEPTION 'timetable entry % references a missing version', p_timetable_entry_id
        USING ERRCODE = '23514';
    END IF;
    IF v_entry_version_status = 'draft' THEN
      RETURN FALSE;
    ELSIF v_entry_version_status <> 'published' THEN
      RAISE EXCEPTION 'timetable entry % references an invalid version state', p_timetable_entry_id
        USING ERRCODE = '23514';
    END IF;
    IF NOT EXISTS (
      SELECT 1
        FROM public.timetable_publications p
       WHERE p.school_id = p_school_id
         AND p.academic_year_id = v_entry.academic_year_id
         AND p.timetable_version_id = v_entry.timetable_version_id
    ) THEN
      RAISE EXCEPTION 'published timetable version % is missing its publication ledger record',
        v_entry.timetable_version_id USING ERRCODE = '23514';
    END IF;
  END IF;

  -- Resolve each exact scope/day chain at the requested operational date.
  -- A section override replaces the school default before priority and
  -- effective-date/publication-ID tie-breaks are applied.
  SELECT selected.timetable_version_id, selected.version_end_date
    INTO v_selected_version_id, v_selected_end_date
    FROM (
      SELECT chain_tip.*
        FROM (
          SELECT p.*, v.end_date AS version_end_date,
                 row_number() OVER (
                   PARTITION BY p.scope_type, p.scope_key, p.day_scope_type, p.weekday_mask
                   ORDER BY p.effective_from DESC, p.id DESC
                 ) AS chain_rank
            FROM public.timetable_publications p
            JOIN public.timetable_versions v
              ON v.id=p.timetable_version_id AND v.school_id=p.school_id
             AND v.academic_year_id=p.academic_year_id
           WHERE p.school_id = p_school_id
             AND p.academic_year_id = v_entry.academic_year_id
             AND (p.scope_type = 'school_default' OR p.section_id = v_entry.section_id)
             AND p.effective_from <= p_operational_date
             AND (p.weekday_mask::INTEGER
                  & (1 << (EXTRACT(ISODOW FROM p_operational_date)::INTEGER - 1))) <> 0
        ) chain_tip
       WHERE chain_tip.chain_rank = 1
    ) selected
   ORDER BY (selected.scope_type = 'section_override') DESC,
            selected.priority DESC,
            selected.effective_from DESC,
            selected.id DESC
   LIMIT 1;

  v_selected_found := FOUND;
  IF NOT v_selected_found THEN
    RETURN v_entry.timetable_version_id IS NULL;
  END IF;
  -- An expired or date-unconfigured selected version means no active
  -- timetable. Never restore the prior publication or legacy baseline.
  IF v_selected_end_date IS NULL OR p_operational_date > v_selected_end_date THEN
    RETURN FALSE;
  END IF;
  RETURN v_entry.timetable_version_id IS NOT DISTINCT FROM v_selected_version_id;
END;
$v135_resolver$;

COMMENT ON FUNCTION public.v135_timetable_entry_is_operational_on_date(BIGINT,BIGINT,DATE) IS
'V150 fail-closed operational resolver: a selected timetable is operational only through its configured inclusive End Date. Expiry or missing configured dates never restore a prior publication or legacy baseline.';
