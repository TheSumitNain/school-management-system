-- V106: a dated substitution cannot extend beyond either teacher's inclusive final working date.
-- Employment status can remain active through the final working day; date eligibility
-- therefore needs its own database guard in addition to the repository candidate filter.
CREATE OR REPLACE FUNCTION public.guard_v106_staff_substitution_employment_end_date()
RETURNS trigger
LANGUAGE plpgsql
SET search_path=pg_catalog,public
AS $v106$
BEGIN
  -- Serialize against employment-end-date edits. The employment lifecycle
  -- path takes a conflicting row lock before changing this date.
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
       AND sp.employment_end_date IS NOT NULL
       AND NEW.cover_date > sp.employment_end_date
  ) THEN
    RAISE EXCEPTION 'substitution date cannot be after either teacher employment end date'
      USING ERRCODE='23514',
            CONSTRAINT='staff_substitution_employment_end_date_check';
  END IF;
  RETURN NEW;
END;
$v106$;

CREATE TRIGGER trg_zz_guard_v106_staff_substitution_employment_end_date
BEFORE INSERT OR UPDATE OF school_id,cover_date,original_teacher_principal_id,substitute_teacher_principal_id
ON public.staff_substitutions
FOR EACH ROW
EXECUTE FUNCTION public.guard_v106_staff_substitution_employment_end_date();

COMMENT ON FUNCTION public.guard_v106_staff_substitution_employment_end_date() IS
'Prevents dated substitution coverage after the inclusive employment end date of either teacher.';
