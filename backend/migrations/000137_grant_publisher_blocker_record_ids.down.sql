REVOKE SELECT (id)
  ON public.staff_substitutions
  FROM school_timetable_publisher;

REVOKE SELECT (id)
  ON public.staff_substitution_uncovered_periods
  FROM school_timetable_publisher;
