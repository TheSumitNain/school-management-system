-- V127 down: remove the draft/versioned substitution boundary.
DO $v127_owner_check$ BEGIN
 IF current_user <> 'school_owner' THEN RAISE EXCEPTION 'V127 down must run as school_owner; current_user=%',current_user; END IF;
END; $v127_owner_check$;
DROP TRIGGER IF EXISTS trg_guard_000_v127_uncovered_version_scope ON public.staff_substitution_uncovered_periods;
DROP TRIGGER IF EXISTS trg_guard_v127_substitution_version_scope ON public.staff_substitutions;
DROP FUNCTION IF EXISTS public.guard_v127_substitution_version_scope();
