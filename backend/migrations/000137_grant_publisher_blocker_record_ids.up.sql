-- The publication impact resolver orders blocker rows by their record id.
-- Keep this as a narrow column-level read; the publisher receives no table-wide
-- SELECT or mutation privileges on either operational history table.
GRANT SELECT (id)
  ON public.staff_substitutions
  TO school_timetable_publisher;

GRANT SELECT (id)
  ON public.staff_substitution_uncovered_periods
  TO school_timetable_publisher;
