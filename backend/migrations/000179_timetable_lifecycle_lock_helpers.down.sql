-- V179 is reversible: remove only the narrow lock helpers introduced by this migration.
DO $v179_down_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V179 down must run as school_owner; current_user=%',current_user;
  END IF;
END;
$v179_down_owner_check$;

DROP FUNCTION public.lock_timetable_publication_for_withdrawal(BIGINT,BIGINT);
DROP FUNCTION public.lock_timetable_version_for_lifecycle(BIGINT,BIGINT);
