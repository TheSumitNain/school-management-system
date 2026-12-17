-- V128: enforce the one-publication-per-immutable-version invariant at the database boundary.
-- The publish transaction still validates chain-tip, effective-date, readiness,
-- operational impact, actor/school scope and atomic audit semantics.
DO $v128_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V128 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v128_owner_check$;

CREATE UNIQUE INDEX ux_timetable_publications_version_once
    ON public.timetable_publications (timetable_version_id);

DO $v128_assert$
DECLARE
  v_unique BOOLEAN;
  v_valid BOOLEAN;
  v_columns TEXT[];
BEGIN
  SELECT i.indisunique, i.indisvalid,
         ARRAY(
           SELECT a.attname
             FROM unnest(i.indkey) WITH ORDINALITY AS k(attnum, ord)
             JOIN pg_catalog.pg_attribute a
               ON a.attrelid = i.indrelid AND a.attnum = k.attnum
            ORDER BY k.ord
         )
    INTO v_unique, v_valid, v_columns
    FROM pg_catalog.pg_index i
   WHERE i.indexrelid = 'public.ux_timetable_publications_version_once'::regclass;

  IF v_unique IS DISTINCT FROM TRUE
     OR v_valid IS DISTINCT FROM TRUE
     OR v_columns IS DISTINCT FROM ARRAY['timetable_version_id']::TEXT[] THEN
    RAISE EXCEPTION 'V128 one-publication-per-version unique index is missing or invalid';
  END IF;
END;
$v128_assert$;

COMMENT ON INDEX public.ux_timetable_publications_version_once IS
'Enforces the publication contract: an immutable timetable version can appear in at most one publication row; replacements must create a new draft version.';
