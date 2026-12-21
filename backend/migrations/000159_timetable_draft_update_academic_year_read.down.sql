-- V159 rollback removes the narrow privilege added for the timetable draft update function.
DO $v159_down_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V159 rollback must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v159_down_owner_check$;

REVOKE SELECT ON TABLE public.academic_years FROM school_owner;
