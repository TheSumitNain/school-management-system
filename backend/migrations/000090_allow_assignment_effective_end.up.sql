-- V90: permit a one-way Effective To update while preserving append-only
-- assignment identity and all existing revocation/history protections.
--
-- Ending an assignment is distinct from revoking it. Effective To is inclusive;
-- it may be set once on an active row, but never cleared or changed afterwards.
-- Effective From and all identity/audit columns remain immutable.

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

    -- A single transition from an open-ended range to a finite inclusive end
    -- date is allowed. No other column may change in the same update.
    IF OLD.effective_to IS NULL
       AND NEW.effective_to IS NOT NULL
       AND NEW.revoked_at IS NOT DISTINCT FROM OLD.revoked_at
       AND (to_jsonb(NEW) - 'effective_to')
           = (to_jsonb(OLD) - 'effective_to') THEN
        RETURN NEW;
    END IF;

    -- Retain the legacy one-way revocation path for exceptional immediate
    -- administrative revocation. It cannot be combined with date mutation.
    IF OLD.revoked_at IS NULL
       AND NEW.revoked_at IS NOT NULL
       AND NEW.effective_to IS NOT DISTINCT FROM OLD.effective_to
       AND (to_jsonb(NEW) - 'revoked_at')
           = (to_jsonb(OLD) - 'revoked_at') THEN
        RETURN NEW;
    END IF;

    RAISE EXCEPTION 'assignment history permits only one-way ending or revocation';
END;
$v90$;

-- Subject Teacher date validation previously ran only on INSERT. Run it for
-- date-range updates too, so Effective To stays inside the Academic Year and
-- cannot overlap another unrevoked assignment for the same teacher/section/subject.
DROP TRIGGER IF EXISTS trg_validate_v87_teacher_subject_assignment_dates
    ON public.teacher_subject_assignments;
CREATE TRIGGER trg_validate_v87_teacher_subject_assignment_dates
BEFORE INSERT OR UPDATE OF effective_from, effective_to
ON public.teacher_subject_assignments
FOR EACH ROW
EXECUTE FUNCTION public.validate_v87_teacher_subject_assignment_dates();

COMMENT ON FUNCTION public.guard_v18_assignment_history() IS
'Assignment identity is append-only. An active assignment may be ended once by setting Effective To, or administratively revoked once; neither transition may rewrite other fields.';


-- Weekly timetable rows do not have occurrence dates. Until timetable
-- resolution is implemented, an assignment referenced by any recurring
-- timetable entry cannot be ended or revoked.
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

COMMENT ON FUNCTION public.guard_v90_teacher_assignment_end_dependencies() IS
'Weekly timetable dependencies must be explicitly resolved before a Subject Teacher assignment is ended or revoked.';
