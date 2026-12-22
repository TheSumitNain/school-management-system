-- V164 down: remove the per-version timetable deletion capability.
DROP FUNCTION IF EXISTS public.delete_school_timetable_version(BIGINT, BIGINT, BIGINT);
