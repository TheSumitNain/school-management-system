-- V113: make the timetable/substitution history guard use the affected
-- school's configured calendar. Keep V63's history and advisory-lock rules.
--
-- Repository write paths acquire the secured school timezone row lock before
-- touching timetable entries. This trigger repeats that secured lock for
-- direct SQL writers, then resolves the local date from the same transaction
-- statement. Keep the existing V61 entry-first/advisory-key protocol intact.

CREATE OR REPLACE FUNCTION public.guard_v60_timetable_substitution_history()
RETURNS trigger
LANGUAGE plpgsql
SET search_path=pg_catalog,public
AS $v113$
DECLARE
  v_school_today DATE;
BEGIN
  IF TG_OP='DELETE' THEN
    IF EXISTS (
      SELECT 1 FROM public.staff_substitutions ss
       WHERE ss.school_id=OLD.school_id
         AND ss.timetable_entry_id=OLD.id
    ) THEN
      RAISE EXCEPTION 'timetable entry has substitution history and cannot be deleted'
        USING ERRCODE='23514';
    END IF;
    RETURN OLD;
  END IF;

  PERFORM 1 FROM public.lock_school_timezone_row(NEW.school_id);
  IF NOT FOUND THEN
    RAISE EXCEPTION 'timetable school timezone school not found'
      USING ERRCODE='PZ001';
  END IF;
  v_school_today := public.school_local_date(NEW.school_id,statement_timestamp());

  IF TG_OP='UPDATE' AND EXISTS (
    SELECT 1 FROM public.staff_substitutions ss
     WHERE ss.school_id=OLD.school_id
       AND ss.timetable_entry_id=OLD.id
       AND ss.status='active'
       AND ss.cover_date>=v_school_today
  ) THEN
    RAISE EXCEPTION 'cancel current or future dated substitutions before changing the recurring schedule'
      USING ERRCODE='23514';
  END IF;

  PERFORM pg_advisory_xact_lock(hashtextextended(
    NEW.school_id::text||':'||NEW.teacher_principal_id::text||':'||
    NEW.day_of_week::text||':'||NEW.period_id::text,0));

  IF EXISTS (
    SELECT 1 FROM public.staff_substitutions ss
     WHERE ss.school_id=NEW.school_id
       AND ss.substitute_teacher_principal_id=NEW.teacher_principal_id
       AND ss.period_id=NEW.period_id
       AND ss.status='active'
       AND ss.cover_date>=v_school_today
       AND EXTRACT(ISODOW FROM ss.cover_date)::integer=NEW.day_of_week
  ) THEN
    RAISE EXCEPTION 'teacher has an active current or future substitute assignment in this weekly slot'
      USING ERRCODE='23505', CONSTRAINT='ux_staff_substitutions_substitute_period_active';
  END IF;

  RETURN NEW;
END;
$v113$;

COMMENT ON FUNCTION public.guard_v60_timetable_substitution_history() IS
'Preserves every referenced substitution-history row and blocks current/future cover conflicts using the affected school local date; retains the V61 teacher/weekday/period advisory lock.';
