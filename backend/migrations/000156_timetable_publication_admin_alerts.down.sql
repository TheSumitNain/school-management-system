-- V156 rollback removes timetable publication alert storage and API functions.
DO $v156_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V156 rollback must run as school_owner; current_user=%',current_user;
  END IF;
END;
$v156_owner_check$;
REVOKE ALL ON FUNCTION public.refresh_timetable_publication_alerts() FROM PUBLIC,school_runtime,school_timetable_publisher;
REVOKE ALL ON FUNCTION public.list_timetable_publication_alerts(BIGINT,BIGINT) FROM PUBLIC,school_runtime,school_timetable_publisher;
REVOKE ALL ON FUNCTION public.acknowledge_timetable_publication_alert(BIGINT,BIGINT,BIGINT) FROM PUBLIC,school_runtime,school_timetable_publisher;
DROP FUNCTION public.acknowledge_timetable_publication_alert(BIGINT,BIGINT,BIGINT);
DROP FUNCTION public.list_timetable_publication_alerts(BIGINT,BIGINT);
DROP FUNCTION public.refresh_timetable_publication_alerts();
DROP TABLE public.timetable_publication_alerts;
