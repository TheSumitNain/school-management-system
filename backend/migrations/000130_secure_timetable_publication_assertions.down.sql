-- V130 rollback is fail-closed: publication remains unavailable until an
-- explicitly reviewed forward security migration restores an approved contract.
DROP FUNCTION IF EXISTS public.publish_timetable_version(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT,TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA);
DROP FUNCTION IF EXISTS public.consume_timetable_publication_assertion(TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA,BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT);
ALTER FUNCTION public.publish_timetable_version_unverified(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT)
  RENAME TO publish_timetable_version;
DROP TABLE IF EXISTS public.timetable_publication_assertion_nonces;
DROP TABLE IF EXISTS public.timetable_publication_signing_keys;
