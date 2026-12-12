-- V91: make the one-way Effective To transition compatible with PostgreSQL
-- row-level BEFORE triggers while keeping assignment identity immutable.
-- V90 remains unchanged because it may already be applied in existing databases.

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

    IF NEW.id IS DISTINCT FROM OLD.id
       OR NEW.school_id IS DISTINCT FROM OLD.school_id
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
       THEN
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

