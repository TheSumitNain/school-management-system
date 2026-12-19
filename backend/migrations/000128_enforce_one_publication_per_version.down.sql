-- V128 rollback: remove the one-publication-per-version database invariant.
DO $v128_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V128 down migration must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v128_owner_check$;

DROP INDEX IF EXISTS public.ux_timetable_publications_version_once;
