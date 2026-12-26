-- V173 removes only the read API. Immutable V172 publication evidence remains intact.
DO $v173_down_owner$
BEGIN
 IF current_user<>'school_owner' THEN RAISE EXCEPTION 'V173 down must run as school_owner'; END IF;
END;
$v173_down_owner$;
REVOKE ALL ON FUNCTION public.read_timetable_publication_content_snapshot(BIGINT,BIGINT)
 FROM PUBLIC,school_runtime,school_timetable_publisher;
DROP FUNCTION IF EXISTS public.read_timetable_publication_content_snapshot(BIGINT,BIGINT);
