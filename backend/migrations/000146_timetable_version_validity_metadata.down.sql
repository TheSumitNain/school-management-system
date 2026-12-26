-- V146 rollback: remove only the additive timetable validity metadata.
DO $v146_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V146 down migration must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v146_owner_check$;

DROP INDEX IF EXISTS public.ix_timetable_versions_auto_publish_window;
ALTER TABLE public.timetable_versions
  DROP CONSTRAINT IF EXISTS timetable_versions_auto_publish_requires_dates_check,
  DROP CONSTRAINT IF EXISTS timetable_versions_configured_date_range_check,
  DROP COLUMN IF EXISTS auto_publish,
  DROP COLUMN IF EXISTS end_date,
  DROP COLUMN IF EXISTS start_date;

REVOKE SELECT (start_date,end_date,auto_publish)
  ON TABLE public.timetable_versions FROM school_timetable_publisher;
