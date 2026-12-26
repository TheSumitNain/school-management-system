-- Emergency revocation for one publication signing key.
-- Run only through the separately approved deployment-owner incident process.
-- This never reads or accepts the plaintext signing key.
-- Example:
--   psql ... -v publication_key_id='pub-2026-01' \
--     -f backend/scripts/revoke_timetable_publication_signing_key.sql
\set ON_ERROR_STOP on

BEGIN;
SELECT set_config('app.publication_key_id', :'publication_key_id', TRUE);

DO $revoke$
DECLARE
  v_key_id TEXT := current_setting('app.publication_key_id', TRUE);
  v_rows INTEGER;
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'publication key revocation must run as school_owner';
  END IF;
  IF v_key_id IS NULL OR v_key_id !~ '^[A-Za-z0-9_.-]{1,64}$' THEN
    RAISE EXCEPTION 'invalid publication key ID';
  END IF;

  UPDATE public.timetable_publication_signing_keys
     SET signing_enabled=FALSE,
         verify_until=statement_timestamp()
   WHERE key_id=v_key_id;
  GET DIAGNOSTICS v_rows = ROW_COUNT;
  IF v_rows <> 1 THEN
    RAISE EXCEPTION 'publication key ID was not found; no key was revoked';
  END IF;
END;
$revoke$;

COMMIT;
