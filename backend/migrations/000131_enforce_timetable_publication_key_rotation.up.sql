-- V131: make the approved seven-day verify-only overlap a database invariant.
DO $v131_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V131 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v131_owner_check$;

ALTER TABLE public.timetable_publication_signing_keys
  ADD COLUMN verify_started_at TIMESTAMPTZ;

UPDATE public.timetable_publication_signing_keys
   SET verify_started_at=created_at
 WHERE NOT signing_enabled;

ALTER TABLE public.timetable_publication_signing_keys
  ADD CONSTRAINT ck_timetable_publication_key_rotation_window
  CHECK (
    (signing_enabled AND verify_started_at IS NULL AND verify_until IS NULL)
    OR
    (NOT signing_enabled AND verify_started_at IS NOT NULL
      AND verify_until IS NOT NULL
      AND verify_until <= verify_started_at + INTERVAL '7 days')
  );

CREATE OR REPLACE FUNCTION public.enforce_timetable_publication_key_rotation()
RETURNS TRIGGER
LANGUAGE plpgsql
SET search_path=pg_catalog,public
AS $v131_rotation$
BEGIN
  IF TG_OP='INSERT' THEN
    IF NEW.signing_enabled THEN
      NEW.verify_started_at := NULL;
    ELSE
      NEW.verify_started_at := statement_timestamp();
    END IF;
  ELSE
    IF OLD.key_id IS DISTINCT FROM NEW.key_id
       OR OLD.key_fingerprint IS DISTINCT FROM NEW.key_fingerprint
       OR OLD.created_at IS DISTINCT FROM NEW.created_at THEN
      RAISE EXCEPTION 'timetable publication key identity and fingerprint are immutable'
        USING ERRCODE='23514';
    END IF;

    IF OLD.signing_enabled AND NOT NEW.signing_enabled THEN
      NEW.verify_started_at := statement_timestamp();
    ELSIF NOT OLD.signing_enabled AND NEW.signing_enabled THEN
      RAISE EXCEPTION 'a verify-only timetable publication key cannot be reactivated'
        USING ERRCODE='23514';
    ELSE
      NEW.verify_started_at := OLD.verify_started_at;
    END IF;
  END IF;

  IF NEW.signing_enabled THEN
    IF NEW.verify_until IS NOT NULL THEN
      RAISE EXCEPTION 'active timetable publication key cannot have a verification expiry'
        USING ERRCODE='23514';
    END IF;
  ELSE
    IF NEW.verify_until IS NULL OR NEW.verify_started_at IS NULL
       OR NEW.verify_until > NEW.verify_started_at + INTERVAL '7 days' THEN
      RAISE EXCEPTION 'verify-only timetable publication key overlap cannot exceed seven days'
        USING ERRCODE='23514';
    END IF;
  END IF;
  RETURN NEW;
END;
$v131_rotation$;

ALTER FUNCTION public.enforce_timetable_publication_key_rotation() OWNER TO school_owner;
ALTER FUNCTION public.enforce_timetable_publication_key_rotation() SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.enforce_timetable_publication_key_rotation() FROM PUBLIC,school_runtime,school_timetable_publisher;

CREATE TRIGGER trg_timetable_publication_key_rotation
BEFORE INSERT OR UPDATE ON public.timetable_publication_signing_keys
FOR EACH ROW EXECUTE FUNCTION public.enforce_timetable_publication_key_rotation();

DO $v131_assert$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_constraint
     WHERE conrelid='public.timetable_publication_signing_keys'::regclass
       AND conname='ck_timetable_publication_key_rotation_window'
  ) OR NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_trigger
     WHERE tgrelid='public.timetable_publication_signing_keys'::regclass
       AND tgname='trg_timetable_publication_key_rotation'
       AND NOT tgisinternal
  ) THEN
    RAISE EXCEPTION 'V131 seven-day publication key rotation guard is missing';
  END IF;
END;
$v131_assert$;

COMMENT ON COLUMN public.timetable_publication_signing_keys.verify_started_at IS
'Immutable start of the verify-only overlap; the database enforces retirement no later than seven days after this instant.';
