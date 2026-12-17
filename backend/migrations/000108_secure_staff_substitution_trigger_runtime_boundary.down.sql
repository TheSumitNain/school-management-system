-- V108 rollback: restore invoker-rights execution for the guarded trigger
-- functions. Runtime positive Create is expected to fail closed again until a
-- replacement privilege boundary is deployed.
ALTER FUNCTION public.lock_v61_staff_substitution_slot() SECURITY INVOKER;
ALTER FUNCTION public.validate_v60_staff_substitution() SECURITY INVOKER;
ALTER FUNCTION public.validate_v62_substitute_principal() SECURITY INVOKER;
ALTER FUNCTION public.guard_v105_staff_substitution_uncovered_period() SECURITY INVOKER;
ALTER FUNCTION public.audit_v105_staff_substitution_uncovered_period() SECURITY INVOKER;
ALTER FUNCTION public.resolve_v105_staff_substitution_uncovered_period() SECURITY INVOKER;
ALTER FUNCTION public.guard_v106_staff_substitution_employment_end_date() SECURITY INVOKER;
ALTER FUNCTION public.guard_v107_staff_substitution_effective_leave_end() SECURITY INVOKER;
