-- V133 rollback: restore the V129/V130 publication function search_path.
DO $v133_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V133 rollback must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v133_owner_check$;

ALTER FUNCTION public.publish_timetable_version_unverified(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT)
  SET search_path=pg_catalog,public;
ALTER FUNCTION public.publish_timetable_version(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT,TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA)
  SET search_path=pg_catalog,public;
ALTER FUNCTION public.consume_timetable_publication_assertion(TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA,BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT)
  SET search_path=pg_catalog,public;
