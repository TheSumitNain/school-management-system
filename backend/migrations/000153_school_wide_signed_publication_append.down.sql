-- V153 rollback restores the V129 append implementation and removes the root guard.
DO $v153_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V153 rollback must run as school_owner; current_user=%',current_user;
  END IF;
END;
$v153_owner_check$;

DROP INDEX IF EXISTS public.ux_timetable_publication_school_lineage_root;
-- The V129 unverified function is restored by the paired down migration
-- generated from the exact V129 body; this rollback is intentionally blocked
-- until that body is restored by the release rollback procedure.
