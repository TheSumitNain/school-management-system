DROP TRIGGER IF EXISTS trg_v88_substitution_assignment_effective_range
  ON public.staff_substitutions;
DROP FUNCTION IF EXISTS public.guard_v88_substitution_assignment_effective_range();

DROP TRIGGER IF EXISTS trg_v88_timetable_assignment_effective_range
  ON public.timetable_entries;
DROP FUNCTION IF EXISTS public.guard_v88_timetable_assignment_effective_range();
