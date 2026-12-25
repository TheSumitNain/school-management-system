-- V183 allows the restricted publisher connection to use the validated
-- SECURITY DEFINER lifecycle reader during publication-impact planning.
-- The publisher still receives no direct SELECT on lifecycle snapshot tables.
DO $v183_preflight$
DECLARE
  v_owner TEXT;
  v_security_definer BOOLEAN;
  v_search_path TEXT[];
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V183 must run as school_owner; current_user=%',current_user;
  END IF;

  SELECT pg_catalog.pg_get_userbyid(p.proowner),p.prosecdef,p.proconfig
    INTO v_owner,v_security_definer,v_search_path
    FROM pg_catalog.pg_proc p
   WHERE p.oid='public.read_timetable_publication_lifecycle_snapshot(bigint)'::regprocedure;

  IF v_owner IS DISTINCT FROM 'school_owner'
     OR v_security_definer IS DISTINCT FROM TRUE
     OR v_search_path IS DISTINCT FROM ARRAY['search_path=pg_catalog, public, pg_temp']::text[] THEN
    RAISE EXCEPTION 'V183 lifecycle snapshot reader security boundary is invalid';
  END IF;

  IF NOT has_function_privilege('school_runtime',
       'public.read_timetable_publication_lifecycle_snapshot(bigint)','EXECUTE')
     OR has_table_privilege('school_timetable_publisher',
       'public.timetable_publication_lifecycle_events','SELECT')
     OR has_table_privilege('school_timetable_publisher',
       'public.timetable_publication_configured_windows','SELECT') THEN
    RAISE EXCEPTION 'V183 expected runtime reader access and publisher table isolation';
  END IF;
END;
$v183_preflight$;

GRANT EXECUTE ON FUNCTION public.read_timetable_publication_lifecycle_snapshot(BIGINT)
  TO school_timetable_publisher;

DO $v183_assert$
BEGIN
  IF NOT has_function_privilege('school_timetable_publisher',
       'public.read_timetable_publication_lifecycle_snapshot(bigint)','EXECUTE')
     OR NOT has_function_privilege('school_runtime',
       'public.read_timetable_publication_lifecycle_snapshot(bigint)','EXECUTE')
     OR has_table_privilege('school_timetable_publisher',
       'public.timetable_publication_lifecycle_events','SELECT')
     OR has_table_privilege('school_timetable_publisher',
       'public.timetable_publication_configured_windows','SELECT') THEN
    RAISE EXCEPTION 'V183 publisher lifecycle reader grant or table isolation assertion failed';
  END IF;
END;
$v183_assert$;
