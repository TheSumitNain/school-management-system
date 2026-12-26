BEGIN;

DO $v203_down$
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
  v_updated_definition:=replace(v_definition,v_validation_block,'');
  IF v_updated_definition=v_definition THEN
    RAISE EXCEPTION 'V203 rollback could not locate the lifecycle completeness guard';
  END IF;
  EXECUTE v_updated_definition;
END;
$v203_down$;

COMMIT;
