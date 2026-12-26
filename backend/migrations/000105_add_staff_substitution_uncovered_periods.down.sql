DROP TRIGGER IF EXISTS trg_resolve_v105_staff_substitution_uncovered_period
  ON public.staff_substitutions;
DROP FUNCTION IF EXISTS public.resolve_v105_staff_substitution_uncovered_period();

DROP TRIGGER IF EXISTS trg_audit_v105_staff_substitution_uncovered_period
  ON public.staff_substitution_uncovered_periods;
DROP FUNCTION IF EXISTS public.audit_v105_staff_substitution_uncovered_period();

DROP TRIGGER IF EXISTS trg_guard_v105_staff_substitution_uncovered_period
  ON public.staff_substitution_uncovered_periods;
DROP FUNCTION IF EXISTS public.guard_v105_staff_substitution_uncovered_period();

DROP TABLE IF EXISTS public.staff_substitution_uncovered_periods;
