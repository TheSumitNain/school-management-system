-- V191 rollback removes only the workspace substitution-target guard.
DO $v191_down_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V191 down migration must run as school_owner; current_user=%',current_user;
  END IF;
END;
$v191_down_check$;
DROP TRIGGER trg_guard_staff_substitution_workspace_target ON public.staff_substitutions;
DROP FUNCTION public.guard_staff_substitution_workspace_target();
