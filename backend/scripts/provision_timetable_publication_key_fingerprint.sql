-- Provision or rotate the database-side publication key fingerprint.
-- Run only through the separately approved deployment-owner change process.
-- Inputs come from the secret manager: the 32-byte key stays outside PostgreSQL.
-- Example:
--   psql ... -v publication_key_id='pub-2026-02' \
--     -v publication_key_fingerprint_hex='<64 lowercase hex chars>' \
--     -f backend/scripts/provision_timetable_publication_key_fingerprint.sql
\set ON_ERROR_STOP on

BEGIN;

SELECT set_config('app.publication_key_id', :'publication_key_id', TRUE);
SELECT set_config('app.publication_key_fingerprint_hex', :'publication_key_fingerprint_hex', TRUE);

DO $validate$
DECLARE
  v_key_id TEXT := current_setting('app.publication_key_id', TRUE);
  v_fingerprint TEXT := current_setting('app.publication_key_fingerprint_hex', TRUE);
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'publication key fingerprint provisioning must run as school_owner';
  END IF;
  IF v_key_id IS NULL OR v_key_id !~ '^[A-Za-z0-9_.-]{1,64}$'
     OR v_fingerprint IS NULL OR v_fingerprint !~ '^[0-9a-fA-F]{64}$' THEN
    RAISE EXCEPTION 'invalid publication key ID or SHA-256 fingerprint';
  END IF;
END;
$validate$;

-- Keep the previous active key verify-only for seven days. Existing older
-- verify-only keys retain their original retirement deadlines.
UPDATE public.timetable_publication_signing_keys
   SET signing_enabled=FALSE,
       verify_until=statement_timestamp()+INTERVAL '7 days'
 WHERE signing_enabled=TRUE;

INSERT INTO public.timetable_publication_signing_keys(
  key_id,key_fingerprint,signing_enabled,verify_until
) VALUES (
  current_setting('app.publication_key_id', TRUE),
  decode(current_setting('app.publication_key_fingerprint_hex', TRUE),'hex'),
  TRUE,
  NULL
)
ON CONFLICT (key_id) DO UPDATE
  SET key_fingerprint=EXCLUDED.key_fingerprint,
      signing_enabled=TRUE,
      verify_until=NULL;

COMMIT;
