-- V131 rollback removes the seven-day overlap guard; publication remains
-- protected by V130 signatures, key fingerprints, freshness and nonce checks.
DROP TRIGGER IF EXISTS trg_timetable_publication_key_rotation
  ON public.timetable_publication_signing_keys;
DROP FUNCTION IF EXISTS public.enforce_timetable_publication_key_rotation();
ALTER TABLE public.timetable_publication_signing_keys
  DROP CONSTRAINT IF EXISTS ck_timetable_publication_key_rotation_window,
  DROP COLUMN IF EXISTS verify_started_at;
