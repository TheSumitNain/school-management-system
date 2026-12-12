-- V93 rollback: remove the future-substitution dependency guard.

DROP TRIGGER IF EXISTS trg_guard_v93_teacher_assignment_future_substitutions
  ON public.teacher_subject_assignments;

DROP FUNCTION IF EXISTS public.guard_v93_teacher_assignment_future_substitutions();
