DO $v122_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V122 down must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v122_owner_check$;
DROP FUNCTION IF EXISTS public.set_timetable_version_weekday(BIGINT,BIGINT,BIGINT,BIGINT,SMALLINT,TEXT,BIGINT);
DROP FUNCTION IF EXISTS public.create_timetable_timing_set(BIGINT,BIGINT,BIGINT,BIGINT,TEXT,INTEGER);
DROP FUNCTION IF EXISTS public.list_timetable_version_weekdays(BIGINT,BIGINT,BIGINT);
DROP FUNCTION IF EXISTS public.list_timetable_timing_sets(BIGINT,BIGINT,BIGINT);
