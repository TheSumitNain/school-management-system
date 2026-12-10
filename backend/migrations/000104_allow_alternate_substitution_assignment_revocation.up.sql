-- V104: keep the V60 revocation guard consistent with V93's alternate-assignment exception.
-- The older guard fires first, so it must independently recognize a later
-- effective assignment for the same teacher and class/subject scope.
CREATE OR REPLACE FUNCTION public.guard_v60_substitution_assignment_lifecycle()
RETURNS trigger
LANGUAGE plpgsql
SET search_path = pg_catalog, public
AS $v104$
DECLARE
  v_today DATE;
BEGIN
  IF OLD.revoked_at IS NULL AND NEW.revoked_at IS NOT NULL THEN
    PERFORM 1 FROM public.lock_school_timezone_row(OLD.school_id);
    IF NOT FOUND THEN
      RAISE EXCEPTION 'teacher assignment school not found' USING ERRCODE = 'PZ001';
    END IF;
    v_today := public.school_local_date(OLD.school_id, statement_timestamp());

    IF EXISTS (
      SELECT 1
        FROM public.staff_substitutions ss
        JOIN public.timetable_entries te
          ON te.id = ss.timetable_entry_id
         AND te.school_id = ss.school_id
       WHERE ss.school_id = OLD.school_id
         AND ss.substitute_teacher_principal_id = OLD.teacher_principal_id
         AND ss.status = 'active'
         AND ss.cover_date >= v_today
         AND te.academic_year_id = OLD.academic_year_id
         AND te.section_id = OLD.section_id
         AND te.subject_id = OLD.subject_id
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
    ) THEN
      RAISE EXCEPTION 'cancel future substitutions before revoking the substitute class/subject assignment'
        USING ERRCODE = '23514';
    END IF;
  END IF;

  RETURN NEW;
END;
$v104$;
