-- V135: permit substitution/uncovered targets only when the exact recurring
-- entry is operational on the requested school-local cover date. The helper
-- is read-only and shared by the repository and the V127 database guard.
DO $v135_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V135 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v135_owner_check$;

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

-- Expose only the selected lesson's clock window to the restricted runtime.
-- The SECURITY DEFINER boundary keeps timetable_periods outside its table grants.
CREATE OR REPLACE FUNCTION public.v135_timetable_entry_period_window(
  p_school_id BIGINT,
  p_timetable_entry_id BIGINT,
  p_operational_date DATE
)
RETURNS TABLE(starts_at TIME, ends_at TIME)
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path = pg_catalog, public, pg_temp
AS $v135_period_window$
  SELECT tp.starts_at, tp.ends_at
    FROM public.timetable_entries te
    JOIN public.timetable_periods tp
      ON tp.id = te.period_id
     AND tp.school_id = te.school_id
     AND tp.academic_year_id = te.academic_year_id
   WHERE te.id = p_timetable_entry_id
     AND te.school_id = p_school_id
     AND public.v135_timetable_entry_is_operational_on_date(
       p_school_id, p_timetable_entry_id, p_operational_date
     )
$v135_period_window$;

ALTER FUNCTION public.v135_timetable_entry_period_window(BIGINT,BIGINT,DATE)
  OWNER TO school_owner;
ALTER FUNCTION public.v135_timetable_entry_period_window(BIGINT,BIGINT,DATE)
  SECURITY DEFINER;
ALTER FUNCTION public.v135_timetable_entry_period_window(BIGINT,BIGINT,DATE)
  SET search_path = pg_catalog, public, pg_temp;
REVOKE ALL ON FUNCTION public.v135_timetable_entry_period_window(BIGINT,BIGINT,DATE)
  FROM PUBLIC;

ALTER FUNCTION public.v135_timetable_entry_is_operational_on_date(BIGINT,BIGINT,DATE)
  OWNER TO school_owner;
ALTER FUNCTION public.v135_timetable_entry_is_operational_on_date(BIGINT,BIGINT,DATE)
  SECURITY DEFINER;
ALTER FUNCTION public.v135_timetable_entry_is_operational_on_date(BIGINT,BIGINT,DATE)
  SET search_path = pg_catalog, public, pg_temp;
REVOKE ALL ON FUNCTION public.v135_timetable_entry_is_operational_on_date(BIGINT,BIGINT,DATE)
  FROM PUBLIC;

CREATE OR REPLACE FUNCTION public.guard_v127_substitution_version_scope()
RETURNS trigger
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public, pg_temp
AS $v135_guard$
BEGIN
  -- Preserve the established entry-row lock. All application writes already
  -- hold the school timezone lock and schedule mutex before this trigger.
  PERFORM 1
    FROM public.timetable_entries te
   WHERE te.id = NEW.timetable_entry_id
     AND te.school_id = NEW.school_id
   FOR SHARE;
  IF NOT FOUND THEN
    RETURN NEW; -- the existing FK reports a missing target
  END IF;

  IF NOT public.v135_timetable_entry_is_operational_on_date(
    NEW.school_id, NEW.timetable_entry_id, NEW.cover_date
  ) THEN
    RAISE EXCEPTION 'timetable entry is not operational for the requested cover date'
      USING ERRCODE = '23514';
  END IF;
  RETURN NEW;
END;
$v135_guard$;

ALTER FUNCTION public.guard_v127_substitution_version_scope() OWNER TO school_owner;
ALTER FUNCTION public.guard_v127_substitution_version_scope() SECURITY DEFINER;
ALTER FUNCTION public.guard_v127_substitution_version_scope() SET search_path = pg_catalog, public, pg_temp;
REVOKE ALL ON FUNCTION public.guard_v127_substitution_version_scope() FROM PUBLIC;

DROP TRIGGER IF EXISTS trg_guard_v127_substitution_version_scope ON public.staff_substitutions;
DROP TRIGGER IF EXISTS trg_guard_000_v127_uncovered_version_scope ON public.staff_substitution_uncovered_periods;

CREATE TRIGGER trg_guard_v127_substitution_version_scope
BEFORE INSERT OR UPDATE OF school_id, timetable_entry_id, cover_date
ON public.staff_substitutions
FOR EACH ROW EXECUTE FUNCTION public.guard_v127_substitution_version_scope();

CREATE TRIGGER trg_guard_000_v127_uncovered_version_scope
BEFORE INSERT OR UPDATE OF school_id, timetable_entry_id, cover_date
ON public.staff_substitution_uncovered_periods
FOR EACH ROW EXECUTE FUNCTION public.guard_v127_substitution_version_scope();

DO $v135_grants$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'school_runtime') THEN
    GRANT EXECUTE ON FUNCTION public.guard_v127_substitution_version_scope() TO school_runtime;
    GRANT EXECUTE ON FUNCTION public.v135_timetable_entry_is_operational_on_date(BIGINT,BIGINT,DATE)
      TO school_runtime;
    GRANT EXECUTE ON FUNCTION public.v135_timetable_entry_period_window(BIGINT,BIGINT,DATE)
      TO school_runtime;
  END IF;
END;
$v135_grants$;

DO $v135_assert$
DECLARE
  v_owner TEXT;
  v_security_definer BOOLEAN;
  v_volatility "char";
  v_config TEXT[];
BEGIN
  SELECT pg_catalog.pg_get_userbyid(p.proowner), p.prosecdef, p.proconfig
    INTO v_owner, v_security_definer, v_config
    FROM pg_catalog.pg_proc p
   WHERE p.oid = 'public.guard_v127_substitution_version_scope()'::regprocedure;
  IF v_owner <> 'school_owner' OR NOT v_security_definer
     OR COALESCE(array_to_string(v_config, ','), '') NOT LIKE '%search_path=pg_catalog, public, pg_temp%' THEN
    RAISE EXCEPTION 'V135 substitution guard security ownership/configuration is invalid';
  END IF;

  SELECT pg_catalog.pg_get_userbyid(p.proowner), p.prosecdef, p.provolatile, p.proconfig
    INTO v_owner, v_security_definer, v_volatility, v_config
    FROM pg_catalog.pg_proc p
   WHERE p.oid = 'public.v135_timetable_entry_is_operational_on_date(bigint,bigint,date)'::regprocedure;
  IF v_owner <> 'school_owner' OR NOT v_security_definer OR v_volatility <> 's'
     OR COALESCE(array_to_string(v_config, ','), '') NOT LIKE '%search_path=pg_catalog, public, pg_temp%' THEN
    RAISE EXCEPTION 'V135 operational timetable resolver security configuration is invalid';
  END IF;
  SELECT pg_catalog.pg_get_userbyid(p.proowner), p.prosecdef, p.proconfig
    INTO v_owner, v_security_definer, v_config
    FROM pg_catalog.pg_proc p
   WHERE p.oid = 'public.v135_timetable_entry_period_window(bigint,bigint,date)'::regprocedure;
  IF v_owner <> 'school_owner' OR NOT v_security_definer
     OR COALESCE(array_to_string(v_config, ','), '') NOT LIKE '%search_path=pg_catalog, public, pg_temp%' THEN
    RAISE EXCEPTION 'V135 period-window helper security configuration is invalid';
  END IF;
  IF EXISTS (
    SELECT 1
      FROM pg_catalog.pg_proc p,
           LATERAL pg_catalog.aclexplode(COALESCE(p.proacl, pg_catalog.acldefault('f', p.proowner))) acl
     WHERE p.oid IN (
       'public.guard_v127_substitution_version_scope()'::regprocedure,
       'public.v135_timetable_entry_is_operational_on_date(bigint,bigint,date)'::regprocedure,
       'public.v135_timetable_entry_period_window(bigint,bigint,date)'::regprocedure
     )
       AND acl.grantee = 0 AND acl.privilege_type = 'EXECUTE'
  ) THEN
    RAISE EXCEPTION 'V135 substitution guard/resolver must not grant PUBLIC EXECUTE';
  END IF;
  IF EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname='school_runtime')
     AND (NOT has_function_privilege('school_runtime','public.guard_v127_substitution_version_scope()','EXECUTE')
       OR NOT has_function_privilege('school_runtime','public.v135_timetable_entry_is_operational_on_date(bigint,bigint,date)','EXECUTE')
       OR NOT has_function_privilege('school_runtime','public.v135_timetable_entry_period_window(bigint,bigint,date)','EXECUTE')) THEN
    RAISE EXCEPTION 'school_runtime must execute the V135 substitution guard and read-only resolver';
  END IF;
END;
$v135_assert$;

COMMENT ON FUNCTION public.v135_timetable_entry_is_operational_on_date(BIGINT,BIGINT,DATE) IS
'Read-only fail-closed resolver for whether a recurring timetable entry is the selected school-default/section-override publication on the requested school-local date; legacy rows are operational only when no publication is selected.';

COMMENT ON FUNCTION public.guard_v127_substitution_version_scope() IS
'V135 permits substitution and uncovered rows only for the exact recurring entry selected by the immutable publication ledger on NEW.cover_date; drafts and superseded rows remain blocked.';
