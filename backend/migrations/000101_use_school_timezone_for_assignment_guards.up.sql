-- V101: switch assignment/timetable lifecycle guards from fixed IST to
-- each affected school's configured IANA timezone. Existing schools must be
-- explicitly reconciled before this fail-closed guard is installed.
DO $v101_timezone_preflight$
BEGIN
    IF EXISTS (
        SELECT 1 FROM public.schools s
         WHERE s.timezone IS NULL
            OR s.timezone = ''
            OR s.timezone <> BTRIM(s.timezone)
            OR NOT EXISTS (SELECT 1 FROM pg_catalog.pg_timezone_names z WHERE z.name=s.timezone)
    ) THEN
        RAISE EXCEPTION
            'V101 requires every existing school to have an explicitly reconciled, valid IANA timezone'
            USING ERRCODE = 'PZ002';
    END IF;
END;
$v101_timezone_preflight$;

CREATE OR REPLACE FUNCTION public.guard_v88_timetable_assignment_effective_range()
RETURNS trigger
LANGUAGE plpgsql
SET search_path = pg_catalog, public
AS $v101_v88$
DECLARE
  v_today DATE;
BEGIN
  PERFORM 1 FROM public.schools WHERE id=NEW.school_id FOR SHARE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'timetable school not found' USING ERRCODE='PZ001';
  END IF;
  v_today := public.school_local_date(NEW.school_id, statement_timestamp());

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
$v101_v88$;

CREATE OR REPLACE FUNCTION public.guard_v93_teacher_assignment_future_substitutions()
RETURNS trigger
LANGUAGE plpgsql
SET search_path = pg_catalog, public
AS $v101_v93$
DECLARE
  v_today DATE;
BEGIN
  PERFORM 1 FROM public.schools WHERE id=OLD.school_id FOR SHARE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'teacher assignment school not found' USING ERRCODE='PZ001';
  END IF;
  v_today := public.school_local_date(OLD.school_id, statement_timestamp());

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
$v101_v93$;

COMMENT ON FUNCTION public.guard_v88_timetable_assignment_effective_range() IS
'Requires a weekly timetable entry to reference an ongoing teacher assignment effective on the affected school local date; school FOR SHARE lock serializes timezone updates.';
COMMENT ON FUNCTION public.guard_v93_teacher_assignment_future_substitutions() IS
'Prevents ending or revoking a teacher-subject assignment while future active substitutions still rely on that teacher and assignment scope, using the affected school local date.';
