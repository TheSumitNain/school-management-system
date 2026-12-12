-- V111: remove the remaining fixed-IST date comparisons from substitution
-- lifecycle guards. Every comparison is evaluated in the affected school's
-- configured IANA timezone and serialized with Platform Admin timezone edits.
-- Preserve V94's overlapping-academic-year lock scope when redefining leave approval.

CREATE OR REPLACE FUNCTION public.guard_v60_substitution_principal_lifecycle()
RETURNS trigger
LANGUAGE plpgsql
SET search_path=pg_catalog,public
AS $v111_principal$
DECLARE
  v_school_id BIGINT;
  v_school_today DATE;
BEGIN
  IF NEW.principal_type='staff' AND OLD.status='active' AND NEW.status='disabled' THEN
    SELECT sp.school_id INTO v_school_id
      FROM public.staff_profiles sp
     WHERE sp.principal_id=NEW.id;

    IF v_school_id IS NOT NULL THEN
      PERFORM 1 FROM public.lock_school_timezone_row(v_school_id);
      IF NOT FOUND THEN
        RAISE EXCEPTION 'school timezone school not found' USING ERRCODE='PZ001';
      END IF;
      v_school_today := public.school_local_date(v_school_id,statement_timestamp());

      IF EXISTS (
        SELECT 1
          FROM public.staff_substitutions ss
         WHERE ss.school_id=v_school_id
           AND ss.status='active'
           AND ss.cover_date >= v_school_today
           AND (ss.original_teacher_principal_id=NEW.id OR ss.substitute_teacher_principal_id=NEW.id)
      ) THEN
        RAISE EXCEPTION 'cancel or reassign active substitutions before disabling this staff account'
          USING ERRCODE='23514', CONSTRAINT='staff_principal_active_substitutions_check';
      END IF;
    END IF;
  END IF;
  RETURN NEW;
END;
$v111_principal$;

CREATE OR REPLACE FUNCTION public.guard_v60_substitution_staff_lifecycle()
RETURNS trigger
LANGUAGE plpgsql
SET search_path=pg_catalog,public
AS $v111_staff$
DECLARE
  v_school_today DATE;
BEGIN
  IF NEW.employment_status='inactive' AND OLD.employment_status IS DISTINCT FROM NEW.employment_status THEN
    PERFORM 1 FROM public.lock_school_timezone_row(NEW.school_id);
    IF NOT FOUND THEN
      RAISE EXCEPTION 'school timezone school not found' USING ERRCODE='PZ001';
    END IF;
    v_school_today := public.school_local_date(NEW.school_id,statement_timestamp());

    IF EXISTS (
      SELECT 1
        FROM public.staff_substitutions ss
       WHERE ss.school_id=NEW.school_id
         AND ss.status='active'
         AND ss.cover_date>=v_school_today
         AND (ss.original_teacher_principal_id=NEW.principal_id OR ss.substitute_teacher_principal_id=NEW.principal_id)
    ) THEN
      RAISE EXCEPTION 'cancel or reassign active substitutions before making this staff member inactive'
        USING ERRCODE='23514', CONSTRAINT='staff_principal_active_substitutions_check';
    END IF;
  END IF;
  RETURN NEW;
END;
$v111_staff$;

CREATE OR REPLACE FUNCTION public.guard_v71_leave_approval_against_substitution()
RETURNS trigger
LANGUAGE plpgsql
SET search_path=pg_catalog,public
AS $v111_leave$
DECLARE
  v_slot RECORD;
  v_school_today DATE;
BEGIN
  IF NEW.status='approved' AND (
       TG_OP='INSERT'
       OR OLD.status IS DISTINCT FROM NEW.status
       OR OLD.start_date IS DISTINCT FROM NEW.start_date
       OR OLD.end_date IS DISTINCT FROM NEW.end_date
       OR OLD.staff_principal_id IS DISTINCT FROM NEW.staff_principal_id
       OR OLD.school_id IS DISTINCT FROM NEW.school_id
     ) THEN
    PERFORM 1 FROM public.lock_school_timezone_row(NEW.school_id);
    IF NOT FOUND THEN
      RAISE EXCEPTION 'school timezone school not found' USING ERRCODE='PZ001';
    END IF;
    v_school_today := public.school_local_date(NEW.school_id,statement_timestamp());

    FOR v_slot IN
      SELECT DISTINCT
             EXTRACT(ISODOW FROM calendar.cover_day)::integer AS day_of_week,
             tp.id AS period_id
        FROM generate_series(
               NEW.start_date::timestamp,
               NEW.end_date::timestamp,
               interval '1 day'
             ) AS calendar(cover_day)
        JOIN public.academic_years ay
          ON ay.school_id=NEW.school_id
         AND ay.starts_on<=NEW.end_date
         AND ay.ends_on>=NEW.start_date
        JOIN public.timetable_periods tp
          ON tp.school_id=ay.school_id
         AND tp.academic_year_id=ay.id
       WHERE tp.school_id=NEW.school_id
       ORDER BY day_of_week,tp.id
    LOOP
      PERFORM pg_advisory_xact_lock(hashtextextended(
        NEW.school_id::text||':'||NEW.staff_principal_id::text||':'||
        v_slot.day_of_week::text||':'||v_slot.period_id::text,0));
    END LOOP;

    IF EXISTS (
      SELECT 1
        FROM public.staff_substitutions ss
       WHERE ss.school_id=NEW.school_id
         AND ss.substitute_teacher_principal_id=NEW.staff_principal_id
         AND ss.status='active'
         AND ss.cover_date >= v_school_today
         AND ss.cover_date BETWEEN NEW.start_date AND NEW.end_date
    ) THEN
      RAISE EXCEPTION 'cancel or reassign active substitute coverage before approving overlapping leave'
        USING ERRCODE='23505', CONSTRAINT='staff_substitution_leave_overlap';
    END IF;
  END IF;
  RETURN NEW;
END;
$v111_leave$;

COMMENT ON FUNCTION public.guard_v60_substitution_principal_lifecycle() IS
'Prevents disabling a staff principal with active substitution coverage on or after that school local date; serializes against school timezone updates.';
COMMENT ON FUNCTION public.guard_v60_substitution_staff_lifecycle() IS
'Prevents staff inactivation with active substitution coverage on or after that school local date; serializes against school timezone updates.';
COMMENT ON FUNCTION public.guard_v71_leave_approval_against_substitution() IS
'Serializes approved leave against dated substitute coverage using the affected school local date and the same timetable slot advisory locks as substitution writes.';

DO $v111_assert$
DECLARE
  v_name TEXT;
BEGIN
  FOREACH v_name IN ARRAY ARRAY[
    'guard_v60_substitution_principal_lifecycle',
    'guard_v60_substitution_staff_lifecycle',
    'guard_v71_leave_approval_against_substitution'
  ] LOOP
    IF NOT EXISTS (
      SELECT 1
        FROM pg_catalog.pg_proc p
        JOIN pg_catalog.pg_namespace n ON n.oid=p.pronamespace
       WHERE n.nspname='public'
         AND p.proname=v_name
         AND pg_catalog.pg_get_functiondef(p.oid) LIKE '%school_local_date%'
         AND pg_catalog.pg_get_functiondef(p.oid) LIKE '%lock_school_timezone_row%'
         AND pg_catalog.pg_get_functiondef(p.oid) NOT LIKE '%Asia/Kolkata%'
    ) THEN
      RAISE EXCEPTION 'V111 timezone guard assertion failed for public.%',v_name;
    END IF;
  END LOOP;
END;
$v111_assert$;
