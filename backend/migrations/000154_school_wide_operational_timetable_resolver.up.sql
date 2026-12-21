-- V154: resolve operational timetable entries through one school-wide publication chain.
DO $v154_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V154 must run as school_owner; current_user=%',current_user;
  END IF;
  IF to_regclass('public.timetable_publication_school_lineage') IS NULL THEN
    RAISE EXCEPTION 'V154 requires the V152 school-wide publication lineage';
  END IF;
END;
$v154_owner_check$;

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
  v_selected_academic_year_id BIGINT;
  v_selected_end_date DATE;
  v_selected_found BOOLEAN := FALSE;
BEGIN
  IF p_school_id IS NULL OR p_school_id <= 0
     OR p_timetable_entry_id IS NULL OR p_timetable_entry_id <= 0
     OR p_operational_date IS NULL THEN
    RAISE EXCEPTION 'invalid operational timetable entry resolver input'
      USING ERRCODE = '23514';
  END IF;

  SELECT te.id,te.academic_year_id,te.section_id,te.day_of_week,te.timetable_version_id
    INTO v_entry
    FROM public.timetable_entries te
   WHERE te.id=p_timetable_entry_id AND te.school_id=p_school_id;
  IF NOT FOUND THEN
    RETURN FALSE;
  END IF;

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

  -- Every row must now be School Default + All Week, and each published
  -- version must retain its configured inclusive validity window.
  IF EXISTS (
    SELECT 1
      FROM public.timetable_publications p
      JOIN public.timetable_versions v
        ON v.id=p.timetable_version_id AND v.school_id=p.school_id
       AND v.academic_year_id=p.academic_year_id
     WHERE p.school_id=p_school_id
       AND (v.status<>'published'
         OR p.scope_type<>'school_default' OR p.section_id IS NOT NULL
         OR p.day_scope_type<>'all_week' OR p.weekday_mask<>127
         OR v.start_date IS NULL OR v.end_date IS NULL
         OR p.effective_from<v.start_date OR p.effective_from>v.end_date)
  ) THEN
    RAISE EXCEPTION 'school-wide timetable publication ledger contains an invalid version, scope, or configured date window'
      USING ERRCODE='23514';
  END IF;

  -- Validate one global predecessor chain across all academic years.
  IF (SELECT count(*) FROM public.timetable_publication_school_lineage l WHERE l.school_id=p_school_id)
       <> (SELECT count(*) FROM public.timetable_publications p WHERE p.school_id=p_school_id)
     OR EXISTS (
       SELECT 1 FROM public.timetable_publications p
        LEFT JOIN public.timetable_publication_school_lineage l
          ON l.publication_id=p.id AND l.school_id=p.school_id
       WHERE p.school_id=p_school_id AND l.publication_id IS NULL
     )
     OR EXISTS (
       WITH ordered AS (
         SELECT l.publication_id,l.predecessor_publication_id,
                lag(l.publication_id) OVER (ORDER BY l.effective_from,l.publication_id) AS previous_id,
                row_number() OVER (ORDER BY l.effective_from,l.publication_id) AS position
           FROM public.timetable_publication_school_lineage l
          WHERE l.school_id=p_school_id
       )
       SELECT 1
         FROM ordered o
         JOIN public.timetable_publication_school_lineage l
           ON l.publication_id=o.publication_id
         JOIN public.timetable_publications p
           ON p.id=l.publication_id AND p.school_id=l.school_id
        WHERE (o.position=1 AND o.predecessor_publication_id IS NOT NULL)
           OR (o.position>1 AND o.predecessor_publication_id IS DISTINCT FROM o.previous_id)
           OR l.school_id IS DISTINCT FROM p.school_id
           OR l.effective_from IS DISTINCT FROM p.effective_from
     ) THEN
    RAISE EXCEPTION 'school-wide timetable publication lineage is incomplete or disconnected'
      USING ERRCODE='23514';
  END IF;

  IF v_entry.timetable_version_id IS NOT NULL THEN
    SELECT v.status INTO v_entry_version_status
      FROM public.timetable_versions v
     WHERE v.id=v_entry.timetable_version_id
       AND v.school_id=p_school_id
       AND v.academic_year_id=v_entry.academic_year_id;
    IF NOT FOUND THEN
      RAISE EXCEPTION 'timetable entry % references a missing version',p_timetable_entry_id
        USING ERRCODE='23514';
    END IF;
    IF v_entry_version_status='draft' THEN
      RETURN FALSE;
    ELSIF v_entry_version_status<>'published' THEN
      RAISE EXCEPTION 'timetable entry % references an invalid version state',p_timetable_entry_id
        USING ERRCODE='23514';
    END IF;
    IF NOT EXISTS (
      SELECT 1 FROM public.timetable_publications p
       WHERE p.school_id=p_school_id
         AND p.academic_year_id=v_entry.academic_year_id
         AND p.timetable_version_id=v_entry.timetable_version_id
    ) THEN
      RAISE EXCEPTION 'published timetable version % is missing its publication ledger record',
        v_entry.timetable_version_id USING ERRCODE='23514';
    END IF;
  END IF;

  SELECT p.timetable_version_id,p.academic_year_id,v.end_date
    INTO v_selected_version_id,v_selected_academic_year_id,v_selected_end_date
    FROM public.timetable_publication_school_lineage l
    JOIN public.timetable_publications p
      ON p.id=l.publication_id AND p.school_id=l.school_id
    JOIN public.timetable_versions v
      ON v.id=p.timetable_version_id AND v.school_id=p.school_id
     AND v.academic_year_id=p.academic_year_id
   WHERE l.school_id=p_school_id
     AND l.effective_from<=p_operational_date
   ORDER BY l.effective_from DESC,l.publication_id DESC
   LIMIT 1;

  v_selected_found:=FOUND;
  IF NOT v_selected_found THEN
    -- Legacy baseline is permitted only before the school's first publication.
    RETURN v_entry.timetable_version_id IS NULL;
  END IF;

  -- A publication from a different AY cannot supply this AY's entry. Expiry
  -- never restores an older publication or a legacy baseline.
  IF v_selected_academic_year_id IS DISTINCT FROM v_entry.academic_year_id
     OR v_selected_end_date IS NULL
     OR p_operational_date>v_selected_end_date THEN
    RETURN FALSE;
  END IF;
  RETURN v_entry.timetable_version_id IS NOT DISTINCT FROM v_selected_version_id;
END;
$v135_resolver$;

ALTER FUNCTION public.v135_timetable_entry_is_operational_on_date(BIGINT,BIGINT,DATE) OWNER TO school_owner;
ALTER FUNCTION public.v135_timetable_entry_is_operational_on_date(BIGINT,BIGINT,DATE) SECURITY DEFINER;
ALTER FUNCTION public.v135_timetable_entry_is_operational_on_date(BIGINT,BIGINT,DATE) SET search_path=pg_catalog,public,pg_temp;

DO $v154_assert$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_proc p
     WHERE p.oid='public.v135_timetable_entry_is_operational_on_date(bigint,bigint,date)'::regprocedure
       AND p.prosecdef AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
       AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public, pg_temp%'
  ) THEN
    RAISE EXCEPTION 'V154 operational resolver security boundary is invalid';
  END IF;
END;
$v154_assert$;

COMMENT ON FUNCTION public.v135_timetable_entry_is_operational_on_date(BIGINT,BIGINT,DATE) IS
'V154 school-wide resolver: all sections use one School Default + All Week publication selected through the global cross-academic-year lineage. Expiry or a publication owned by another academic year never restores an earlier timetable or legacy baseline.';
