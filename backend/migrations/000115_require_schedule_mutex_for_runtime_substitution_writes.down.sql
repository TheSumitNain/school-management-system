DROP TRIGGER IF EXISTS trg_aa_v115_school_schedule_mutex_uncovered_periods
  ON public.staff_substitution_uncovered_periods;
DROP TRIGGER IF EXISTS trg_aa_v115_school_schedule_mutex_staff_substitutions
  ON public.staff_substitutions;
DROP FUNCTION IF EXISTS public.guard_v115_school_schedule_write_mutex();
