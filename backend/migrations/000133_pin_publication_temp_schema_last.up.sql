-- V133: explicitly put the temporary schema last for every publication SECURITY DEFINER function.
-- pg_temp is otherwise implicitly searched before ordinary search_path entries
-- for relation/type names, even when it is not listed.
DO $v133_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V133 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v133_owner_check$;

DO $v133_preflight$
BEGIN
  IF to_regprocedure('public.publish_timetable_version_unverified(bigint,bigint,bigint,bigint,date,text,bigint)') IS NULL
     OR to_regprocedure('public.publish_timetable_version(bigint,bigint,bigint,bigint,date,text,bigint,text,bytea,bytea,timestamp with time zone,bytea)') IS NULL
     OR to_regprocedure('public.consume_timetable_publication_assertion(text,bytea,bytea,timestamp with time zone,bytea,bigint,bigint,bigint,bigint,date,text,bigint)') IS NULL THEN
    RAISE EXCEPTION 'V133 requires the V129/V130 publication function set (including the V130-renamed internal function)';
  END IF;
END;
$v133_preflight$;

ALTER FUNCTION public.publish_timetable_version_unverified(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT)
  SET search_path=pg_catalog,public,pg_temp;
ALTER FUNCTION public.publish_timetable_version(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT,TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA)
  SET search_path=pg_catalog,public,pg_temp;
ALTER FUNCTION public.consume_timetable_publication_assertion(TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA,BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT)
  SET search_path=pg_catalog,public,pg_temp;

DO $v133_assert$
DECLARE
  v_count INTEGER;
BEGIN
  SELECT count(*) INTO v_count
    FROM pg_catalog.pg_proc p
   WHERE p.oid IN (
     'public.publish_timetable_version_unverified(bigint,bigint,bigint,bigint,date,text,bigint)'::regprocedure,
     'public.publish_timetable_version(bigint,bigint,bigint,bigint,date,text,bigint,text,bytea,bytea,timestamp with time zone,bytea)'::regprocedure,
     'public.consume_timetable_publication_assertion(text,bytea,bytea,timestamp with time zone,bytea,bigint,bigint,bigint,bigint,date,text,bigint)'::regprocedure
   )
     AND p.prosecdef
     AND p.proconfig @> ARRAY['search_path=pg_catalog, public, pg_temp'];
  IF v_count <> 3 THEN
    RAISE EXCEPTION 'V133 failed to pin pg_temp last on all publication SECURITY DEFINER functions';
  END IF;
END;
$v133_assert$;
