-- V112: move the legacy users.status substitution guard to the configured
-- school calendar, serialized with Platform Admin timezone edits.
CREATE OR REPLACE FUNCTION public.guard_v60_substitution_login_lifecycle()
RETURNS trigger
LANGUAGE plpgsql
SET search_path=pg_catalog,public
AS $v112$
DECLARE
  v_school_today DATE;
BEGIN
  IF NEW.status='disabled' AND OLD.status IS DISTINCT FROM NEW.status THEN
    PERFORM 1 FROM public.lock_school_timezone_row(NEW.school_id);
    IF NOT FOUND THEN
      RAISE EXCEPTION 'school timezone school not found' USING ERRCODE='PZ001';
    END IF;
    v_school_today := public.school_local_date(NEW.school_id,statement_timestamp());
    IF EXISTS (
      SELECT 1 FROM public.staff_substitutions ss
       WHERE ss.school_id=NEW.school_id
         AND ss.substitute_teacher_principal_id=NEW.principal_id
         AND ss.status='active'
         AND ss.cover_date>=v_school_today
    ) THEN
      RAISE EXCEPTION 'cancel future substitutions before disabling this substitute login'
        USING ERRCODE='23514';
    END IF;
  END IF;
  RETURN NEW;
END;
$v112$;

COMMENT ON FUNCTION public.guard_v60_substitution_login_lifecycle() IS
'Prevents disabling a substitute user login while an active cover exists on or after the school-local date; serializes against school timezone updates.';

DO $v112_assert$
DECLARE
  v_definition TEXT;
BEGIN
  SELECT pg_catalog.pg_get_functiondef(
    'public.guard_v60_substitution_login_lifecycle()'::regprocedure
  ) INTO v_definition;
  IF v_definition NOT LIKE '%lock_school_timezone_row%'
     OR v_definition NOT LIKE '%school_local_date%'
     OR v_definition LIKE '%Asia/Kolkata%'
     OR v_definition LIKE '%CURRENT_DATE%' THEN
    RAISE EXCEPTION 'V112 substitution login timezone assertion failed';
  END IF;
END;
$v112_assert$;
