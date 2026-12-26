-- V206 rollback: remove recipient-scoped timetable notices and their API functions.
DROP FUNCTION IF EXISTS public.acknowledge_timetable_recipient_notification(BIGINT,BIGINT,BIGINT);
DROP FUNCTION IF EXISTS public.list_timetable_recipient_notifications(BIGINT,BIGINT,BOOLEAN);
DROP FUNCTION IF EXISTS public.refresh_timetable_recipient_notifications();
DROP FUNCTION IF EXISTS public.guard_timetable_recipient_notification();
DROP TABLE IF EXISTS public.timetable_recipient_notifications;
