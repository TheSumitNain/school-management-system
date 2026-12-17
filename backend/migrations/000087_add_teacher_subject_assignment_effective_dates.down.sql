-- V87 rollback: restore the previous exact-active-assignment uniqueness rule.
DROP INDEX IF EXISTS public.ix_teacher_subject_assignments_effective_lookup;
DROP TRIGGER IF EXISTS trg_validate_v87_teacher_subject_assignment_dates
  ON public.teacher_subject_assignments;
DROP FUNCTION IF EXISTS public.validate_v87_teacher_subject_assignment_dates();

ALTER TABLE public.teacher_subject_assignments
  DROP CONSTRAINT IF EXISTS teacher_subject_assignments_effective_range_check,
  DROP COLUMN IF EXISTS effective_to,
  DROP COLUMN IF EXISTS effective_from;

CREATE UNIQUE INDEX ux_teacher_subject_assignment_active
  ON public.teacher_subject_assignments
    (school_id, academic_year_id, section_id, subject_id, teacher_principal_id)
  WHERE revoked_at IS NULL;
