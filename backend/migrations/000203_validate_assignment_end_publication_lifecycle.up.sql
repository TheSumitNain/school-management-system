BEGIN;

-- V203: immutable publication history must remain lifecycle-complete even
-- after V202 correctly allows a superseded timetable row to return to Draft.
-- A direct/inconsistent publication insert without its append-only published
-- lifecycle event must never be treated as a valid historical publication.
DO $v203_up$
DECLARE
  v_definition TEXT;
  v_updated_definition TEXT;
  v_validation_block TEXT := $block$
  -- Fail closed if any publication row is missing its immutable lifecycle
  -- publish event. Mutable timetable status is intentionally not consulted:
  -- V181 may return superseded versions to Draft without invalidating history.
  IF EXISTS (
    SELECT 1
      FROM public.timetable_publications publication
      LEFT JOIN public.timetable_publication_lifecycle_events published
        ON published.school_id=publication.school_id
       AND published.publication_id=publication.id
       AND published.event_type='published'
     WHERE publication.school_id=p_school_id
       AND publication.academic_year_id=p_academic_year_id
       AND published.id IS NULL
  ) THEN
    RAISE EXCEPTION 'timetable publication ledger contains an episode without immutable lifecycle publish evidence'
      USING ERRCODE='23514';
  END IF;

$block$;
BEGIN
  SELECT pg_catalog.pg_get_functiondef(
    'public.v134_assignment_end_has_active_published_dependency(bigint,bigint,bigint,date)'::regprocedure
  ) INTO v_definition;
  IF position('timetable_publication_lifecycle_events' IN v_definition)>0 THEN
    RAISE EXCEPTION 'V203 lifecycle completeness guard is already present';
  END IF;
  v_updated_definition:=replace(
    v_definition,
    '  -- Resolve only version-owned rows that are actually published.',
    v_validation_block||'  -- Resolve only version-owned rows that are actually published.'
  );
  IF v_updated_definition=v_definition THEN
    RAISE EXCEPTION 'V203 could not locate the V134 assignment-end publication resolver insertion point';
  END IF;
  EXECUTE v_updated_definition;
END;
$v203_up$;

DO $v203_assert$
DECLARE
  v_definition TEXT;
BEGIN
  SELECT pg_catalog.pg_get_functiondef(
    'public.v134_assignment_end_has_active_published_dependency(bigint,bigint,bigint,date)'::regprocedure
  ) INTO v_definition;
  IF position('timetable_publication_lifecycle_events' IN v_definition)=0
     OR position('immutable lifecycle publish evidence' IN v_definition)=0
     OR position('v.status <> ''published''' IN lower(v_definition))>0 THEN
    RAISE EXCEPTION 'V203 assignment-end resolver must validate immutable lifecycle evidence without mutable status';
  END IF;
  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_proc proc
     WHERE proc.oid='public.v134_assignment_end_has_active_published_dependency(bigint,bigint,bigint,date)'::regprocedure
       AND proc.prosecdef
       AND pg_catalog.pg_get_userbyid(proc.proowner)='school_owner'
       AND COALESCE(array_to_string(proc.proconfig,','),'') LIKE '%search_path=pg_catalog, public, pg_temp%'
  ) THEN
    RAISE EXCEPTION 'V203 changed the V134 SECURITY DEFINER ownership or search_path boundary';
  END IF;
END;
$v203_assert$;

COMMIT;
