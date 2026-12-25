BEGIN;

DO $v202_rollback_guard$
BEGIN
  IF EXISTS (
    SELECT 1
      FROM public.timetable_publications publication
      JOIN public.timetable_versions version
        ON version.id=publication.timetable_version_id
       AND version.school_id=publication.school_id
       AND version.academic_year_id=publication.academic_year_id
     WHERE version.status<>'published'
       AND EXISTS (
         SELECT 1 FROM public.timetable_publication_lifecycle_events event
          WHERE event.school_id=publication.school_id
            AND event.publication_id=publication.id
            AND event.event_type='published'
       )
  ) THEN
    RAISE EXCEPTION 'cannot roll back V202 while historical publication episodes reference superseded Draft timetable versions';
  END IF;
END;
$v202_rollback_guard$;

CREATE OR REPLACE FUNCTION public.v134_assignment_end_has_active_published_dependency(
  p_school_id BIGINT,
  p_academic_year_id BIGINT,
  p_assignment_id BIGINT,
  p_effective_to DATE
)
RETURNS BOOLEAN
LANGUAGE plpgsql
STABLE
SECURITY DEFINER
SET search_path = pg_catalog, public, pg_temp
AS $v134_classifier$
DECLARE
  v_year_start DATE;
  v_year_end_exclusive DATE;
  v_entry RECORD;
  v_version_status TEXT;
  v_occurrence DATE;
  v_selected_version_id BIGINT;
BEGIN
  IF p_school_id IS NULL OR p_school_id <= 0
     OR p_academic_year_id IS NULL OR p_academic_year_id <= 0
     OR p_assignment_id IS NULL OR p_assignment_id <= 0
     OR p_effective_to IS NULL THEN
    RAISE EXCEPTION 'invalid assignment-end dependency classifier input'
      USING ERRCODE = '23514';
  END IF;

  SELECT ay.starts_on, ay.ends_on + 1
    INTO v_year_start, v_year_end_exclusive
    FROM public.academic_years ay
   WHERE ay.id = p_academic_year_id
     AND ay.school_id = p_school_id;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'assignment-end dependency academic year is missing'
      USING ERRCODE = '23514';
  END IF;
  IF p_effective_to < v_year_start OR p_effective_to >= v_year_end_exclusive THEN
    RAISE EXCEPTION 'assignment end date is outside its academic year'
      USING ERRCODE = '23514';
  END IF;

  -- Legacy rows have no immutable publication snapshot and always require an
  -- explicit resolution. They must never be silently detached or deleted here.
  IF EXISTS (
    SELECT 1
      FROM public.timetable_entries te
     WHERE te.school_id = p_school_id
       AND te.academic_year_id = p_academic_year_id
       AND te.teacher_subject_assignment_id = p_assignment_id
       AND te.timetable_version_id IS NULL
  ) THEN
    RETURN TRUE;
  END IF;

  -- Validate the complete ledger before considering any linked version row,
  -- including when the only linked row still belongs to a draft version.
  IF EXISTS (
    SELECT 1 FROM public.timetable_entries te
     WHERE te.school_id = p_school_id
       AND te.academic_year_id = p_academic_year_id
       AND te.teacher_subject_assignment_id = p_assignment_id
       AND te.timetable_version_id IS NOT NULL
  ) THEN
    IF EXISTS (
      SELECT 1
        FROM public.timetable_publications p
        JOIN public.timetable_versions v
          ON v.id = p.timetable_version_id
         AND v.school_id = p.school_id
         AND v.academic_year_id = p.academic_year_id
       WHERE p.school_id = p_school_id
         AND p.academic_year_id = p_academic_year_id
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
               row_number() OVER (PARTITION BY p.scope_type, p.scope_key, p.day_scope_type, p.weekday_mask
                                  ORDER BY p.effective_from, p.id) AS chain_position,
               lag(p.id) OVER (PARTITION BY p.scope_type, p.scope_key, p.day_scope_type, p.weekday_mask
                               ORDER BY p.effective_from, p.id) AS previous_publication_id
          FROM public.timetable_publications p
         WHERE p.school_id = p_school_id AND p.academic_year_id = p_academic_year_id
      )
      SELECT 1 FROM ordered_publications op
       WHERE (op.chain_position = 1 AND op.supersedes_publication_id IS NOT NULL)
          OR (op.chain_position > 1 AND op.supersedes_publication_id IS DISTINCT FROM op.previous_publication_id)
    ) THEN
      RAISE EXCEPTION 'timetable publication ledger contains a malformed predecessor chain'
        USING ERRCODE = '23514';
    END IF;
  END IF;

  -- Resolve only version-owned rows that are actually published. Draft rows
  -- are not part of the append-only publication ledger and are not operational.
  FOR v_entry IN
    SELECT te.id, te.section_id, te.day_of_week, te.timetable_version_id
      FROM public.timetable_entries te
     WHERE te.school_id = p_school_id
       AND te.academic_year_id = p_academic_year_id
       AND te.teacher_subject_assignment_id = p_assignment_id
       AND te.timetable_version_id IS NOT NULL
     ORDER BY te.id
  LOOP
    SELECT v.status
      INTO v_version_status
      FROM public.timetable_versions v
     WHERE v.id = v_entry.timetable_version_id
       AND v.school_id = p_school_id
       AND v.academic_year_id = p_academic_year_id;
    IF NOT FOUND THEN
      RAISE EXCEPTION 'linked timetable entry % references a missing version', v_entry.id
        USING ERRCODE = '23514';
    END IF;

    IF v_version_status = 'draft' THEN
      CONTINUE;
    ELSIF v_version_status <> 'published' THEN
      RAISE EXCEPTION 'linked timetable entry % has an invalid version state', v_entry.id
        USING ERRCODE = '23514';
    END IF;

    IF NOT EXISTS (
      SELECT 1
        FROM public.timetable_publications p
       WHERE p.school_id = p_school_id
         AND p.academic_year_id = p_academic_year_id
         AND p.timetable_version_id = v_entry.timetable_version_id
    ) THEN
      RAISE EXCEPTION 'published timetable version % is missing its publication ledger record',
        v_entry.timetable_version_id USING ERRCODE = '23514';
    END IF;

    v_occurrence := p_effective_to
      + ((v_entry.day_of_week - EXTRACT(ISODOW FROM p_effective_to)::INTEGER + 7) % 7);
    IF v_occurrence = p_effective_to THEN
      v_occurrence := v_occurrence + 7;
    END IF;
    IF v_occurrence >= v_year_end_exclusive THEN
      CONTINUE;
    END IF;

    -- Resolve each exact scope/day chain at the entry's next weekly occurrence.
    -- Section overrides replace school defaults; only after that does the
    -- priority/effective-date/publication-ID ordering choose the winner.
    SELECT selected.timetable_version_id
      INTO v_selected_version_id
      FROM (
        SELECT chain_tip.*
          FROM (
            SELECT p.*,
                   row_number() OVER (
                     PARTITION BY p.scope_type, p.scope_key, p.day_scope_type, p.weekday_mask
                     ORDER BY p.effective_from DESC, p.id DESC
                   ) AS chain_rank
              FROM public.timetable_publications p
             WHERE p.school_id = p_school_id
               AND p.academic_year_id = p_academic_year_id
               AND (p.scope_type = 'school_default' OR p.section_id = v_entry.section_id)
               AND p.effective_from <= v_occurrence
               AND (p.weekday_mask::INTEGER
                    & (1 << (EXTRACT(ISODOW FROM v_occurrence)::INTEGER - 1))) <> 0
          ) chain_tip
         WHERE chain_tip.chain_rank = 1
      ) selected
     ORDER BY (selected.scope_type = 'section_override') DESC,
              selected.priority DESC,
              selected.effective_from DESC,
              selected.id DESC
     LIMIT 1;

    IF v_selected_version_id = v_entry.timetable_version_id THEN
      RETURN TRUE;
    END IF;
  END LOOP;

  RETURN FALSE;
END;
$v134_classifier$;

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
  SELECT selected.timetable_version_id
    INTO v_selected_version_id
    FROM (
      SELECT chain_tip.*
        FROM (
          SELECT p.*,
                 row_number() OVER (
                   PARTITION BY p.scope_type, p.scope_key, p.day_scope_type, p.weekday_mask
                   ORDER BY p.effective_from DESC, p.id DESC
                 ) AS chain_rank
            FROM public.timetable_publications p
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

  IF v_selected_version_id IS NULL THEN
    RETURN v_entry.timetable_version_id IS NULL;
  END IF;
  RETURN v_entry.timetable_version_id IS NOT DISTINCT FROM v_selected_version_id;
END;
$v135_resolver$;

COMMIT;
