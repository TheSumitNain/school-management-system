-- V109: an active dated substitution must remain inside both teachers' employment period.
-- V106 validates the period at substitution INSERT. This inverse guard prevents a
-- later profile-date edit from making an already-active substitution invalid.
DO $v109_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V109 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v109_owner_check$;

CREATE OR REPLACE FUNCTION public.guard_v109_staff_substitution_employment_period_update()
RETURNS trigger
LANGUAGE plpgsql
SET search_path=pg_catalog,public
AS $v109$
BEGIN
  IF NEW.joining_date IS DISTINCT FROM OLD.joining_date
     OR NEW.employment_end_date IS DISTINCT FROM OLD.employment_end_date THEN
    IF EXISTS (
      SELECT 1
        FROM public.staff_substitutions ss
       WHERE ss.school_id=NEW.school_id
         AND ss.status='active'
         AND (ss.original_teacher_principal_id=NEW.principal_id
              OR ss.substitute_teacher_principal_id=NEW.principal_id)
         AND (
           (NEW.joining_date IS NOT NULL AND ss.cover_date<NEW.joining_date)
           OR (NEW.employment_end_date IS NOT NULL AND ss.cover_date>NEW.employment_end_date)
         )
    ) THEN
      RAISE EXCEPTION 'cancel or reassign active substitutions outside the updated employment period'
        USING ERRCODE='23514',
              CONSTRAINT='staff_principal_active_substitutions_check';
    END IF;
  END IF;
  RETURN NEW;
END;
$v109$;

ALTER FUNCTION public.guard_v109_staff_substitution_employment_period_update() OWNER TO school_owner;
ALTER FUNCTION public.guard_v109_staff_substitution_employment_period_update() SECURITY DEFINER;
ALTER FUNCTION public.guard_v109_staff_substitution_employment_period_update()
  SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.guard_v109_staff_substitution_employment_period_update() FROM PUBLIC;

CREATE TRIGGER trg_v109_guard_staff_substitution_employment_period_update
BEFORE UPDATE OF joining_date,employment_end_date
ON public.staff_profiles
FOR EACH ROW
EXECUTE FUNCTION public.guard_v109_staff_substitution_employment_period_update();

COMMENT ON FUNCTION public.guard_v109_staff_substitution_employment_period_update() IS
'Prevents changing a teacher employment period so an existing active substitution falls before joining or after final working date.';

DO $v109_assert$
BEGIN
  IF NOT EXISTS (
    SELECT 1
      FROM pg_catalog.pg_proc p
      JOIN pg_catalog.pg_namespace n ON n.oid=p.pronamespace
     WHERE n.nspname='public'
       AND p.proname='guard_v109_staff_substitution_employment_period_update'
       AND p.prosecdef
       AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
       AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%'
  ) THEN
    RAISE EXCEPTION 'V109 SECURITY DEFINER owner/search_path assertion failed';
  END IF;
  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_trigger t
    JOIN pg_catalog.pg_class c ON c.oid=t.tgrelid
    JOIN pg_catalog.pg_namespace n ON n.oid=c.relnamespace
    WHERE n.nspname='public' AND c.relname='staff_profiles'
      AND t.tgname='trg_v109_guard_staff_substitution_employment_period_update'
      AND NOT t.tgisinternal
  ) THEN
    RAISE EXCEPTION 'V109 staff profile employment-period trigger was not installed';
  END IF;
END;
$v109_assert$;
