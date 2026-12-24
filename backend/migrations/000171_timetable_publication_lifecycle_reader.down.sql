REVOKE ALL ON FUNCTION public.read_timetable_publication_lifecycle_snapshot(BIGINT)
  FROM PUBLIC,school_runtime,school_timetable_publisher;
DROP FUNCTION IF EXISTS public.read_timetable_publication_lifecycle_snapshot(BIGINT);
