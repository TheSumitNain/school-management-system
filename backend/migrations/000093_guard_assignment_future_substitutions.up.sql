-- V93: prevent ending/revoking a teacher assignment while it is still
-- required by future active substitution coverage.
--
-- Substitution creation locks its matching teacher_subject_assignments row
-- FOR UPDATE in V60. Assignment end also owns that row before this trigger
-- runs. Therefore whichever operation acquires the assignment row first
-- commits first: a cover committed first is observed here and blocks an
-- incompatible end; an end committed first is rejected by V88 on cover insert.

CREATE OR REPLACE FUNCTION public.guard_v93_teacher_assignment_future_substitutions()
RETURNS trigger
LANGUAGE plpgsql
SET search_path = pg_catalog, public
AS $v93$
DECLARE
  v_today DATE := (CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata')::date;
BEGIN
  IF (
    (NEW.effective_to IS DISTINCT FROM OLD.effective_to AND NEW.effective_to IS NOT NULL)
    OR (OLD.revoked_at IS NULL AND NEW.revoked_at IS NOT NULL)
  ) AND EXISTS (
    SELECT 1
      FROM public.staff_substitutions ss
      JOIN public.timetable_entries te
        ON te.id = ss.timetable_entry_id
       AND te.school_id = ss.school_id
     WHERE ss.school_id = OLD.school_id
       AND ss.status = 'active'
       AND ss.substitute_teacher_principal_id = OLD.teacher_principal_id
       AND te.academic_year_id = OLD.academic_year_id
       AND te.section_id = OLD.section_id
       AND te.subject_id = OLD.subject_id
       -- A different, still-effective assignment for the same teacher/scope
       -- can legitimately continue to authorize this cover after this row ends.
       AND NOT EXISTS (
         SELECT 1
           FROM public.teacher_subject_assignments eligible
          WHERE eligible.school_id = OLD.school_id
            AND eligible.academic_year_id = OLD.academic_year_id
            AND eligible.section_id = OLD.section_id
            AND eligible.subject_id = OLD.subject_id
            AND eligible.teacher_principal_id = OLD.teacher_principal_id
            AND eligible.id <> OLD.id
            AND eligible.revoked_at IS NULL
            AND eligible.effective_from <= ss.cover_date
            AND (eligible.effective_to IS NULL OR eligible.effective_to >= ss.cover_date)
       )
       AND (
         (NEW.effective_to IS NOT NULL AND ss.cover_date > NEW.effective_to)
         OR (NEW.revoked_at IS NOT NULL AND ss.cover_date >= v_today)
       )
  ) THEN
    RAISE EXCEPTION 'teacher assignment has future active substitution coverage; cancel or resolve those covers before ending or revoking the assignment'
      USING ERRCODE = '23514',
            CONSTRAINT = 'teacher_assignment_future_substitution_dependencies';
  END IF;

  RETURN NEW;
END;
$v93$;

CREATE TRIGGER trg_guard_v93_teacher_assignment_future_substitutions
BEFORE UPDATE OF effective_to, revoked_at
ON public.teacher_subject_assignments
FOR EACH ROW
EXECUTE FUNCTION public.guard_v93_teacher_assignment_future_substitutions();

COMMENT ON FUNCTION public.guard_v93_teacher_assignment_future_substitutions() IS
'Prevents ending or revoking a teacher-subject assignment while future active substitutions still rely on that teacher and assignment scope. Assignment-row locking serializes this guard with substitution eligibility validation.';
