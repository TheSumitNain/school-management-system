-- V168: retire the superseded inactive-timetable clone/revision database entry point.
--
-- The approved lifecycle edits the same timetable record in place. V167
-- introduced a SECURITY DEFINER clone function and granted it to
-- school_runtime; V168 must remove that legacy capability before the
-- same-record lifecycle migrations are applied.
DO $v168_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V168 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v168_owner_check$;

DROP FUNCTION IF EXISTS public.create_timetable_revision_from_inactive(BIGINT,BIGINT,BIGINT);

DO $v168_assert$
BEGIN
  IF to_regprocedure('public.create_timetable_revision_from_inactive(bigint,bigint,bigint)') IS NOT NULL
     OR has_function_privilege(
          'school_runtime',
          'public.create_timetable_revision_from_inactive(bigint,bigint,bigint)',
          'EXECUTE'
        ) THEN
    RAISE EXCEPTION 'V168 legacy timetable clone entry point was not fully retired';
  END IF;
END;
$v168_assert$;

COMMENT ON TABLE public.timetable_version_archives IS
'Management exclusion registry for audited timetable tombstones; it is not a clone/revision workflow or a user-facing timetable status.';
