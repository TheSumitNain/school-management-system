-- V90 rollback: restore the strict V18 one-way-revocation guard.
-- Effective date columns and any already-recorded Effective To values remain.

DROP TRIGGER IF EXISTS trg_guard_v90_teacher_assignment_end_dependencies
    ON public.teacher_subject_assignments;
DROP FUNCTION IF EXISTS public.guard_v90_teacher_assignment_end_dependencies();

DROP TRIGGER IF EXISTS trg_validate_v87_teacher_subject_assignment_dates
    ON public.teacher_subject_assignments;
CREATE TRIGGER trg_validate_v87_teacher_subject_assignment_dates
BEFORE INSERT ON public.teacher_subject_assignments
FOR EACH ROW
EXECUTE FUNCTION public.validate_v87_teacher_subject_assignment_dates();

CREATE OR REPLACE FUNCTION public.guard_v18_assignment_history()
RETURNS trigger
LANGUAGE plpgsql
SET search_path = pg_catalog, public
AS $v18$
BEGIN
    IF TG_OP = 'DELETE' THEN
        RAISE EXCEPTION 'teacher assignment history cannot be deleted';
    END IF;

    IF TG_OP = 'INSERT' THEN
        IF NEW.revoked_at IS NOT NULL THEN
            RAISE EXCEPTION 'new teacher assignments must start active';
        END IF;
        RETURN NEW;
    END IF;

    IF NEW.school_id IS DISTINCT FROM OLD.school_id
       OR NEW.academic_year_id IS DISTINCT FROM OLD.academic_year_id
       OR NEW.section_id IS DISTINCT FROM OLD.section_id
       OR (TG_TABLE_NAME = 'teacher_subject_assignments'
           AND (to_jsonb(NEW) -> 'subject_id') IS DISTINCT FROM (to_jsonb(OLD) -> 'subject_id'))
       OR NEW.teacher_principal_id IS DISTINCT FROM OLD.teacher_principal_id
       OR NEW.assigned_by_principal_id IS DISTINCT FROM OLD.assigned_by_principal_id
       OR NEW.assigned_at IS DISTINCT FROM OLD.assigned_at THEN
        RAISE EXCEPTION 'teacher assignment identity is immutable';
    END IF;

    IF OLD.revoked_at IS NOT NULL THEN
        RAISE EXCEPTION 'revoked teacher assignment history is immutable';
    END IF;

    IF NEW.revoked_at IS NULL THEN
        RAISE EXCEPTION 'active teacher assignments may only transition to revoked';
    END IF;

    RETURN NEW;
END;
$v18$;

COMMENT ON FUNCTION public.guard_v18_assignment_history() IS
'Teacher assignment rows are append-only; the only permitted update is one-way revocation.';
