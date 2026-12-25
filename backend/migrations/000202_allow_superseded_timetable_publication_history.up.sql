BEGIN;

-- Preserve the V174 immutable-snapshot resolver definitions. Only remove the
-- mutable-status predicate that became invalid after V181 began demoting
-- superseded timetable records to Draft.
DO $v202_up$
DECLARE
  v_definition TEXT;
  v_updated_definition TEXT;
  v_function REGPROCEDURE;
BEGIN
  FOREACH v_function IN ARRAY ARRAY[
    'public.v134_assignment_end_has_active_published_dependency(bigint,bigint,bigint,date)'::regprocedure,
    'public.v135_timetable_entry_is_operational_on_date(bigint,bigint,date)'::regprocedure
  ] LOOP
    SELECT pg_catalog.pg_get_functiondef(v_function) INTO v_definition;
    v_updated_definition := pg_catalog.regexp_replace(
      v_definition,
      'v\.status\s*<>\s*''published''\s+OR\s+',
      '',
      'gi'
    );
    IF v_updated_definition = v_definition THEN
      RAISE EXCEPTION 'V202 could not locate the historical mutable-status predicate in %',v_function;
    END IF;
    EXECUTE v_updated_definition;
  END LOOP;
END;
$v202_up$;

DO $v202_assert$
DECLARE
  v134_definition TEXT;
  v135_definition TEXT;
BEGIN
  SELECT pg_catalog.pg_get_functiondef(
    'public.v134_assignment_end_has_active_published_dependency(bigint,bigint,bigint,date)'::regprocedure
  ) INTO v134_definition;
  SELECT pg_catalog.pg_get_functiondef(
    'public.v135_timetable_entry_is_operational_on_date(bigint,bigint,date)'::regprocedure
  ) INTO v135_definition;
  IF position('v.status <> ''published''' IN lower(v134_definition))>0
     OR position('v.status <> ''published''' IN lower(v135_definition))>0 THEN
    RAISE EXCEPTION 'V202 historical publication validation still depends on mutable version status';
  END IF;
  IF position('resolve_timetable_publication_snapshot_id_for_date' IN v135_definition)=0
     OR position('timetable_publication_content_snapshots' IN v135_definition)=0 THEN
    RAISE EXCEPTION 'V202 must preserve the V174 immutable-snapshot operational resolver';
  END IF;
  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_proc proc
     WHERE proc.oid='public.v134_assignment_end_has_active_published_dependency(bigint,bigint,bigint,date)'::regprocedure
       AND proc.prosecdef AND pg_catalog.pg_get_userbyid(proc.proowner)='school_owner'
  ) OR NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_proc proc
     WHERE proc.oid='public.v135_timetable_entry_is_operational_on_date(bigint,bigint,date)'::regprocedure
       AND proc.prosecdef AND pg_catalog.pg_get_userbyid(proc.proowner)='school_owner'
  ) THEN
    RAISE EXCEPTION 'V202 lifecycle-aware resolver SECURITY DEFINER ownership changed';
  END IF;
END;
$v202_assert$;

COMMIT;
