-- Restore the V169 direct read grants when rolling back the V171 reader.
GRANT SELECT ON TABLE public.timetable_publication_lifecycle_events
  TO school_runtime,school_timetable_publisher;
REVOKE ALL ON FUNCTION public.read_timetable_publication_lifecycle_snapshot(BIGINT)
  FROM PUBLIC,school_runtime,school_timetable_publisher;
DROP FUNCTION IF EXISTS public.read_timetable_publication_lifecycle_snapshot(BIGINT);
