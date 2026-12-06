-- V90: permit a one-way Effective To update while preserving immutable
-- assignment identity and the existing one-way revocation history.
--
-- Weekly timetable rows have no occurrence date. Until dated timetable
-- occurrences exist, an assignment with any linked weekly entry cannot be
-- given an end date or revoked; administrators must resolve dependencies first.

CREATE OR REPLACE FUNCTION public.guard_v18_assignment_history()
RETURNS trigger
LANGUAGE plpgsql
SET search_path = pg_catalog, public
AS $v90$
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
       OR NEW.assigned_at IS DISTINCT FROM OLD.assigned_at
       OR NEW.effective_from IS DISTINCT FROM OLD.effective_from THEN
        RAISE EXCEPTION 'teacher assignment identity and effective start are immutable';
    END IF;

    IF OLD.revoked_at IS NOT NULL THEN
        RAISE EXCEPTION 'revoked teacher assignment history is immutable';
    END IF;

    -- A one-time end-date update is allowed on an otherwise unchanged active
    -- row. Effective To is inclusive and validated by the date-range triggers.
    IF NEW.revoked_at IS NOT DISTINCT FROM OLD.revoked_at
       AND NEW.effective_to IS DISTINCT FROM OLD.effective_to
       AND (to_jsonb(NEW) - 'effective_to')
           = (to_jsonb(OLD) - 'effective_to') THEN
        IF NEW.effective_to IS NULL THEN
            RAISE EXCEPTION 'an assignment end date cannot be cleared';
        END IF;
        RETURN NEW;
    END IF;

    -- Revocation remains a one-way transition and cannot be combined with
    -- edits to any other assignment field.
    IF NEW.revoked_at IS DISTINCT FROM OLD.revoked_at
       AND NEW.revoked_at IS NOT NULL
       AND NEW.effective_to IS NOT DISTINCT FROM OLD.effective_to
       AND (to_jsonb(NEW) - 'revoked_at')
           = (to_jsonb(OLD) - 'revoked_at') THEN
        RETURN NEW;
    END IF;

    RAISE EXCEPTION 'teacher assignment history only permits ending or one-way revocation';
END;
$v90$;

-- Subject Teacher dates previously validated only on INSERT. Extend the same
-- academic-year and overlap protection to the one permitted Effective To edit.
DROP TRIGGER IF EXISTS trg_validate_v87_teacher_subject_assignment_dates
    ON public.teacher_subject_assignments;
CREATE TRIGGER trg_validate_v87_teacher_subject_assignment_dates
BEFORE INSERT OR UPDATE OF school_id, academic_year_id, section_id, subject_id,
    teacher_principal_id, effective_from, effective_to, revoked_at
ON public.teacher_subject_assignments
FOR EACH ROW
EXECUTE FUNCTION public.validate_v87_teacher_subject_assignment_dates();

-- Weekly timetable entries have no calendar occurrence date. Do not let an
-- assignment be ended while any recurring timetable entry still references it.
CREATE OR REPLACE FUNCTION public.guard_v90_teacher_assignment_end_dependencies()
RETURNS trigger
LANGUAGE plpgsql
SET search_path = pg_catalog, public
AS $v90$
BEGIN
    IF (
        (NEW.effective_to IS DISTINCT FROM OLD.effective_to AND NEW.effective_to IS NOT NULL)
        OR (OLD.revoked_at IS NULL AND NEW.revoked_at IS NOT NULL)
    ) AND EXISTS (
        SELECT 1
          FROM public.timetable_entries te
         WHERE te.teacher_subject_assignment_id = OLD.id
    ) THEN
        RAISE EXCEPTION 'teacher assignment has weekly timetable dependencies; resolve them before ending or revoking'
            USING ERRCODE = '23514',
                  CONSTRAINT = 'teacher_assignment_end_timetable_dependencies';
    END IF;
    RETURN NEW;
END;
$v90$;

CREATE TRIGGER trg_guard_v90_teacher_assignment_end_dependencies
BEFORE UPDATE OF effective_to, revoked_at
ON public.teacher_subject_assignments
FOR EACH ROW
EXECUTE FUNCTION public.guard_v90_teacher_assignment_end_dependencies();

COMMENT ON FUNCTION public.guard_v18_assignment_history() IS
'Assignment identity is immutable; Effective To may be set once; revocation is one-way; rows cannot be deleted.';
COMMENT ON FUNCTION public.guard_v90_teacher_assignment_end_dependencies() IS
'Weekly timetable dependencies must be explicitly resolved before a Subject Teacher assignment is ended or revoked.';
