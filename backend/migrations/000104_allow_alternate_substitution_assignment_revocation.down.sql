-- V104 rollback: restore the original V60 assignment-revocation guard.
CREATE OR REPLACE FUNCTION public.guard_v60_substitution_assignment_lifecycle()
RETURNS trigger
LANGUAGE plpgsql
SET search_path = pg_catalog, public
AS $v60$
BEGIN
  IF OLD.revoked_at IS NULL AND NEW.revoked_at IS NOT NULL
     AND EXISTS (
       SELECT 1
         FROM public.staff_substitutions ss
         JOIN public.timetable_entries te ON te.id=ss.timetable_entry_id AND te.school_id=ss.school_id
        WHERE ss.school_id=OLD.school_id
          AND ss.substitute_teacher_principal_id=OLD.teacher_principal_id
          AND ss.status='active'
          AND ss.cover_date>=(CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata')::date
          AND te.academic_year_id=OLD.academic_year_id
          AND te.section_id=OLD.section_id
          AND te.subject_id=OLD.subject_id
     ) THEN
    RAISE EXCEPTION 'cancel future substitutions before revoking the substitute class/subject assignment' USING ERRCODE='23514';
  END IF;
  RETURN NEW;
END;
$v60$;
