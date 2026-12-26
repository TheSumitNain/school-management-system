-- V146: persist the configured timetable validity window and Auto-publish flag.
-- Existing versions intentionally remain NULL for dates: do not infer user intent
-- from academic-year boundaries or historical publication assertions.
DO $v146_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V146 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v146_owner_check$;

ALTER TABLE public.timetable_versions
  ADD COLUMN start_date DATE,
  ADD COLUMN end_date DATE,
  ADD COLUMN auto_publish BOOLEAN NOT NULL DEFAULT FALSE;

ALTER TABLE public.timetable_versions
  ADD CONSTRAINT timetable_versions_configured_date_range_check
    CHECK (
      (start_date IS NULL AND end_date IS NULL)
      OR
      (start_date IS NOT NULL AND end_date IS NOT NULL AND end_date >= start_date)
    ),
  ADD CONSTRAINT timetable_versions_auto_publish_requires_dates_check
    CHECK (NOT auto_publish OR (start_date IS NOT NULL AND end_date IS NOT NULL));

CREATE INDEX ix_timetable_versions_auto_publish_window
  ON public.timetable_versions (school_id, start_date, end_date)
  WHERE auto_publish = TRUE AND start_date IS NOT NULL;

COMMENT ON COLUMN public.timetable_versions.start_date IS
  'Configured inclusive first effective date. NULL only for legacy versions awaiting explicit admin configuration.';
COMMENT ON COLUMN public.timetable_versions.end_date IS
  'Configured inclusive final effective date. NULL only for legacy versions awaiting explicit admin configuration.';
COMMENT ON COLUMN public.timetable_versions.auto_publish IS
  'When true, this timetable is configured for scheduled automatic publication; this flag alone does not publish it.';

-- The publisher repository reads these configured lifecycle fields after a signed
-- publish. Keep the grant column-scoped; it does not permit direct mutation.
GRANT SELECT (start_date,end_date,auto_publish)
  ON TABLE public.timetable_versions TO school_timetable_publisher;
