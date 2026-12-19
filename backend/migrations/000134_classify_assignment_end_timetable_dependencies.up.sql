-- V134: make Subject Teacher assignment ending aware of the immutable,
-- date-effective timetable publication ledger. Revocation and legacy rows keep
-- the conservative V90 blocker. No timetable row is changed by this guard.
DO $v134_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V134 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v134_owner_check$;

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

ALTER FUNCTION public.v134_assignment_end_has_active_published_dependency(BIGINT,BIGINT,BIGINT,DATE)
  OWNER TO school_owner;
ALTER FUNCTION public.v134_assignment_end_has_active_published_dependency(BIGINT,BIGINT,BIGINT,DATE)
  SECURITY DEFINER;
ALTER FUNCTION public.v134_assignment_end_has_active_published_dependency(BIGINT,BIGINT,BIGINT,DATE)
  SET search_path = pg_catalog, public, pg_temp;
REVOKE ALL ON FUNCTION public.v134_assignment_end_has_active_published_dependency(BIGINT,BIGINT,BIGINT,DATE)
  FROM PUBLIC;

CREATE OR REPLACE FUNCTION public.guard_v90_teacher_assignment_end_dependencies()
RETURNS trigger
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public, pg_temp
AS $v134_guard$
BEGIN
  IF OLD.revoked_at IS NULL AND NEW.revoked_at IS NOT NULL
     AND EXISTS (
       SELECT 1
         FROM public.timetable_entries te
        WHERE te.school_id = OLD.school_id
          AND te.academic_year_id = OLD.academic_year_id
          AND te.teacher_subject_assignment_id = OLD.id
     ) THEN
    RAISE EXCEPTION 'teacher assignment has weekly timetable dependencies; resolve them before revoking'
      USING ERRCODE = '23514',
            CONSTRAINT = 'teacher_assignment_end_timetable_dependencies';
  END IF;

  IF OLD.effective_to IS NULL AND NEW.effective_to IS NOT NULL
     AND public.v134_assignment_end_has_active_published_dependency(
       OLD.school_id, OLD.academic_year_id, OLD.id, NEW.effective_to
     ) THEN
    RAISE EXCEPTION 'teacher assignment has active timetable dependencies after its effective end date'
      USING ERRCODE = '23514',
            CONSTRAINT = 'teacher_assignment_end_timetable_dependencies';
  END IF;

  RETURN NEW;
END;
$v134_guard$;

ALTER FUNCTION public.guard_v90_teacher_assignment_end_dependencies() OWNER TO school_owner;
ALTER FUNCTION public.guard_v90_teacher_assignment_end_dependencies() SECURITY DEFINER;
ALTER FUNCTION public.guard_v90_teacher_assignment_end_dependencies() SET search_path = pg_catalog, public, pg_temp;
REVOKE ALL ON FUNCTION public.guard_v90_teacher_assignment_end_dependencies() FROM PUBLIC;

DO $v134_assert$
DECLARE
  v_owner TEXT;
  v_security_definer BOOLEAN;
  v_volatility "char";
  v_config TEXT[];
BEGIN
  SELECT pg_catalog.pg_get_userbyid(p.proowner), p.prosecdef, p.proconfig
    INTO v_owner, v_security_definer, v_config
    FROM pg_catalog.pg_proc p
   WHERE p.oid = 'public.guard_v90_teacher_assignment_end_dependencies()'::regprocedure;
  IF v_owner <> 'school_owner' OR NOT v_security_definer
     OR COALESCE(array_to_string(v_config, ','), '') NOT LIKE '%search_path=pg_catalog, public, pg_temp%' THEN
    RAISE EXCEPTION 'V134 assignment dependency trigger must be school_owner SECURITY DEFINER with fixed search_path';
  END IF;

  SELECT pg_catalog.pg_get_userbyid(p.proowner), p.prosecdef, p.provolatile, p.proconfig
    INTO v_owner, v_security_definer, v_volatility, v_config
    FROM pg_catalog.pg_proc p
   WHERE p.oid = 'public.v134_assignment_end_has_active_published_dependency(bigint,bigint,bigint,date)'::regprocedure;
  IF v_owner <> 'school_owner' OR NOT v_security_definer OR v_volatility <> 's'
     OR COALESCE(array_to_string(v_config, ','), '') NOT LIKE '%search_path=pg_catalog, public, pg_temp%' THEN
    RAISE EXCEPTION 'V134 assignment classifier must be school_owner SECURITY DEFINER with fixed search_path';
  END IF;
  IF EXISTS (
    SELECT 1
      FROM pg_catalog.pg_proc p,
           LATERAL pg_catalog.aclexplode(COALESCE(p.proacl, pg_catalog.acldefault('f', p.proowner))) acl
     WHERE p.oid IN (
         'public.v134_assignment_end_has_active_published_dependency(bigint,bigint,bigint,date)'::regprocedure,
         'public.guard_v90_teacher_assignment_end_dependencies()'::regprocedure
       )
       AND acl.grantee = 0 AND acl.privilege_type = 'EXECUTE'
  ) THEN
    RAISE EXCEPTION 'V134 classifier must not grant PUBLIC EXECUTE';
  END IF;
END;
$v134_assert$;

COMMENT ON FUNCTION public.v134_assignment_end_has_active_published_dependency(BIGINT,BIGINT,BIGINT,DATE) IS
'Read-only, fail-closed classifier for the next school-local weekly occurrence after an inclusive assignment end date. Legacy and selected published rows block; superseded immutable rows remain untouched.';

COMMENT ON FUNCTION public.guard_v90_teacher_assignment_end_dependencies() IS
'V134 preserves the broad revocation and legacy blockers while allowing assignment end only when the complete publication ledger proves all linked published rows are superseded or outside the academic year.';
