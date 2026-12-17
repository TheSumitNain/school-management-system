DO $v123_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V123 down must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v123_owner_check$;
DROP FUNCTION IF EXISTS public.update_timetable_timing_set(BIGINT,BIGINT,BIGINT,BIGINT,BIGINT,TEXT,INTEGER);
