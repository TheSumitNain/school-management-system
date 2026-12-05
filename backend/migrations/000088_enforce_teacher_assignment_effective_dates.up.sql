-- V88: enforce Subject Teacher effective dates at recurring timetable
-- and dated substitution boundaries. Weekly timetable entries have no date,
-- so only assignments effective today with no scheduled end may be linked.

CREATE OR REPLACE FUNCTION public.guard_v88_timetable_assignment_effective_range()
RETURNS trigger
LANGUAGE plpgsql
SET search_path = pg_catalog, public
AS $v88$
DECLARE
  v_today DATE := (CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata')::date;
BEGIN
  IF NOT EXISTS (
    SELECT 1
      FROM public.teacher_subject_assignments a
     WHERE a.id = NEW.teacher_subject_assignment_id
       AND a.school_id = NEW.school_id
       AND a.academic_year_id = NEW.academic_year_id
       AND a.section_id = NEW.section_id
       AND a.subject_id = NEW.subject_id
       AND a.teacher_principal_id = NEW.teacher_principal_id
       AND a.revoked_at IS NULL
       AND a.effective_from <= v_today
       AND a.effective_to IS NULL
  ) THEN
    RAISE EXCEPTION 'weekly timetable entries require a currently effective ongoing teacher assignment'
      USING ERRCODE = '23514',
            CONSTRAINT = 'timetable_entries_teacher_assignment_effective_range';
  END IF;
  RETURN NEW;
END;
$v88$;

CREATE TRIGGER trg_v88_timetable_assignment_effective_range
BEFORE INSERT OR UPDATE OF teacher_subject_assignment_id, school_id, academic_year_id,
  section_id, subject_id, teacher_principal_id
ON public.timetable_entries
FOR EACH ROW
EXECUTE FUNCTION public.guard_v88_timetable_assignment_effective_range();


CREATE OR REPLACE FUNCTION public.guard_v88_substitution_assignment_effective_range()
RETURNS trigger
LANGUAGE plpgsql
SET search_path = pg_catalog, public
AS $v88$
BEGIN
  IF NOT EXISTS (
    SELECT 1
      FROM public.teacher_subject_assignments a
     WHERE a.school_id = NEW.school_id
       AND a.academic_year_id = (
         SELECT te.academic_year_id FROM public.timetable_entries te
          WHERE te.id = NEW.timetable_entry_id AND te.school_id = NEW.school_id
       )
       AND a.section_id = (
         SELECT te.section_id
           FROM public.timetable_entries te
          WHERE te.id = NEW.timetable_entry_id
            AND te.school_id = NEW.school_id
       )
       AND a.subject_id = (
         SELECT te.subject_id
           FROM public.timetable_entries te
          WHERE te.id = NEW.timetable_entry_id
            AND te.school_id = NEW.school_id
       )
       AND a.teacher_principal_id = NEW.substitute_teacher_principal_id
       AND a.revoked_at IS NULL
       AND a.effective_from <= NEW.cover_date
       AND (a.effective_to IS NULL OR a.effective_to >= NEW.cover_date)
  ) THEN
    RAISE EXCEPTION 'substitute requires a teacher assignment effective on the cover date'
      USING ERRCODE = '23514',
            CONSTRAINT = 'staff_substitutions_assignment_effective_range';
  END IF;
  RETURN NEW;
END;
$v88$;

CREATE TRIGGER trg_v88_substitution_assignment_effective_range
BEFORE INSERT OR UPDATE OF school_id, timetable_entry_id, cover_date, substitute_teacher_principal_id
ON public.staff_substitutions
FOR EACH ROW
EXECUTE FUNCTION public.guard_v88_substitution_assignment_effective_range();
