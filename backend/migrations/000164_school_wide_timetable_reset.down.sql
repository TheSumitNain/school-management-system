-- V164 down: remove the timetable reset capability. Deleted timetable data cannot be restored.
DROP FUNCTION IF EXISTS public.delete_all_school_timetable_data(BIGINT, BIGINT);
