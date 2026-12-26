BEGIN;

-- V181 demotes superseded timetable records to Draft. Their immutable
-- publication history remains valid, so the assignment-end ledger check must
-- not require every historical version row to remain Published.
DO $v202_up$
DECLARE
  v_definition TEXT;
  v_updated_definition TEXT;
BEGIN
  SELECT pg_catalog.pg_get_functiondef(
    'public.v134_assignment_end_has_active_published_dependency(bigint,bigint,bigint,date)'::regprocedure
  ) INTO v_definition;
  v_updated_definition := pg_catalog.regexp_replace(
    v_definition,
    'v\.status\s*<>\s*''published''\s+OR\s+',
    '',
    'gi'
  );
  IF v_updated_definition = v_definition THEN
    RAISE EXCEPTION 'V202 could not locate the historical mutable-status predicate in the V134 assignment-end resolver';
  END IF;
  EXECUTE v_updated_definition;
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
  IF position('v.status <> ''published''' IN lower(v134_definition))>0 THEN
    RAISE EXCEPTION 'V202 assignment-end ledger validation still depends on mutable version status';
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
