-- V110: a substitution may not begin before either teacher's joining date.
-- V106 already serializes and validates the inclusive employment end date.
-- Keep the same profile-row lock protocol so Create is ordered with date edits.
DO $v110_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V110 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v110_owner_check$;

CREATE OR REPLACE FUNCTION public.guard_v110_staff_substitution_joining_date()
RETURNS trigger
LANGUAGE plpgsql
SET search_path=pg_catalog,public
AS $v110$
BEGIN
  PERFORM 1
    FROM public.staff_profiles sp
   WHERE sp.school_id=NEW.school_id
     AND sp.principal_id IN (
       NEW.original_teacher_principal_id,
       NEW.substitute_teacher_principal_id
     )
   ORDER BY sp.principal_id
   FOR SHARE;

  IF EXISTS (
    SELECT 1
      FROM public.staff_profiles sp
     WHERE sp.school_id=NEW.school_id
       AND sp.principal_id IN (
         NEW.original_teacher_principal_id,
         NEW.substitute_teacher_principal_id
       )
       AND sp.joining_date IS NOT NULL
       AND NEW.cover_date < sp.joining_date
  ) THEN
    RAISE EXCEPTION 'substitution date cannot be before either teacher joining date'
      USING ERRCODE='23514',
            CONSTRAINT='staff_substitution_joining_date_check';
  END IF;
  RETURN NEW;
END;
$v110$;

ALTER FUNCTION public.guard_v110_staff_substitution_joining_date() OWNER TO school_owner;
ALTER FUNCTION public.guard_v110_staff_substitution_joining_date() SECURITY DEFINER;
ALTER FUNCTION public.guard_v110_staff_substitution_joining_date()
  SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.guard_v110_staff_substitution_joining_date() FROM PUBLIC;

CREATE TRIGGER trg_zzz_guard_v110_staff_substitution_joining_date
BEFORE INSERT OR UPDATE OF school_id,cover_date,original_teacher_principal_id,substitute_teacher_principal_id
ON public.staff_substitutions
FOR EACH ROW
EXECUTE FUNCTION public.guard_v110_staff_substitution_joining_date();

COMMENT ON FUNCTION public.guard_v110_staff_substitution_joining_date() IS
'Prevents substitution coverage before the joining date of either teacher; uses the restricted runtime SECURITY DEFINER trigger boundary.';

DO $v110_assert$
BEGIN
  IF NOT EXISTS (
    SELECT 1
      FROM pg_catalog.pg_proc p
      JOIN pg_catalog.pg_namespace n ON n.oid=p.pronamespace
     WHERE n.nspname='public'
       AND p.proname='guard_v110_staff_substitution_joining_date'
       AND p.prosecdef
       AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
       AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%'
  ) THEN
    RAISE EXCEPTION 'V110 SECURITY DEFINER owner/search_path assertion failed';
  END IF;
  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_trigger t
    JOIN pg_catalog.pg_class c ON c.oid=t.tgrelid
    JOIN pg_catalog.pg_namespace n ON n.oid=c.relnamespace
    WHERE n.nspname='public' AND c.relname='staff_substitutions'
      AND t.tgname='trg_zzz_guard_v110_staff_substitution_joining_date'
      AND NOT t.tgisinternal
  ) THEN
    RAISE EXCEPTION 'V110 staff substitution joining-date trigger was not installed';
  END IF;
END;
$v110_assert$;
