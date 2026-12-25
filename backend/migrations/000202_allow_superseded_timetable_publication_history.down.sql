BEGIN;

DO $v202_down$
DECLARE
  v_definition TEXT;
  v_updated_definition TEXT;
  v_function REGPROCEDURE;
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

  FOREACH v_function IN ARRAY ARRAY[
    'public.v134_assignment_end_has_active_published_dependency(bigint,bigint,bigint,date)'::regprocedure,
    'public.v135_timetable_entry_is_operational_on_date(bigint,bigint,date)'::regprocedure
  ] LOOP
    SELECT pg_catalog.pg_get_functiondef(v_function) INTO v_definition;
    v_updated_definition := pg_catalog.regexp_replace(
      v_definition,
      'AND\s*\(\s*p\.effective_from',
      'AND (v.status <> ''published'' OR p.effective_from',
      'i'
    );
    IF v_updated_definition = v_definition THEN
      RAISE EXCEPTION 'V202 could not restore the prior mutable-status predicate in %',v_function;
    END IF;
    EXECUTE v_updated_definition;
  END LOOP;
END;
$v202_down$;

COMMIT;
