-- V111 down: restore the previous fixed-IST lifecycle guard definitions.
-- This rollback is only for migration reversal; reapplying V111 is required
-- before operating schools outside Asia/Kolkata.

CREATE OR REPLACE FUNCTION public.guard_v60_substitution_principal_lifecycle()
RETURNS trigger
LANGUAGE plpgsql
SET search_path=pg_catalog,public
AS $v70$
DECLARE
    v_school_id BIGINT;
BEGIN
    IF NEW.principal_type='staff' AND OLD.status='active' AND NEW.status='disabled' THEN
        SELECT sp.school_id INTO v_school_id
          FROM public.staff_profiles sp
         WHERE sp.principal_id=NEW.id;

        IF v_school_id IS NOT NULL AND EXISTS (
            SELECT 1
              FROM public.staff_substitutions ss
             WHERE ss.school_id=v_school_id
               AND ss.status='active'
               AND ss.cover_date >= (CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata')::date
               AND (ss.original_teacher_principal_id=NEW.id OR ss.substitute_teacher_principal_id=NEW.id)
        ) THEN
            RAISE EXCEPTION 'cancel or reassign active substitutions before disabling this staff account'
                USING ERRCODE='23514', CONSTRAINT='staff_principal_active_substitutions_check';
        END IF;
    END IF;
    RETURN NEW;
END;
$v70$;

CREATE OR REPLACE FUNCTION public.guard_v60_substitution_staff_lifecycle()
RETURNS trigger
LANGUAGE plpgsql
SET search_path=pg_catalog,public
AS $v70$
BEGIN
  IF NEW.employment_status='inactive' AND OLD.employment_status IS DISTINCT FROM NEW.employment_status
     AND EXISTS (
       SELECT 1 FROM public.staff_substitutions ss
        WHERE ss.school_id=NEW.school_id
          AND ss.status='active'
          AND ss.cover_date>=(CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata')::date
          AND (ss.original_teacher_principal_id=NEW.principal_id OR ss.substitute_teacher_principal_id=NEW.principal_id)
     ) THEN
    RAISE EXCEPTION 'cancel or reassign active substitutions before making this staff member inactive'
      USING ERRCODE='23514', CONSTRAINT='staff_principal_active_substitutions_check';
  END IF;
  RETURN NEW;
END;
$v70$;

CREATE OR REPLACE FUNCTION public.guard_v71_leave_approval_against_substitution()
RETURNS trigger
LANGUAGE plpgsql
SET search_path=pg_catalog,public
AS $v72$
DECLARE
  v_slot RECORD;
BEGIN
  IF NEW.status='approved' AND (
       TG_OP='INSERT'
       OR OLD.status IS DISTINCT FROM NEW.status
       OR OLD.start_date IS DISTINCT FROM NEW.start_date
       OR OLD.end_date IS DISTINCT FROM NEW.end_date
       OR OLD.staff_principal_id IS DISTINCT FROM NEW.staff_principal_id
       OR OLD.school_id IS DISTINCT FROM NEW.school_id
     ) THEN
    FOR v_slot IN
      SELECT DISTINCT
             EXTRACT(ISODOW FROM calendar.cover_day)::integer AS day_of_week,
             tp.id AS period_id
        FROM generate_series(
               NEW.start_date::timestamp,
               NEW.end_date::timestamp,
               interval '1 day'
             ) AS calendar(cover_day)
        CROSS JOIN public.timetable_periods tp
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
         AND ss.cover_date >= (CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata')::date
         AND ss.cover_date BETWEEN NEW.start_date AND NEW.end_date
    ) THEN
      RAISE EXCEPTION 'cancel or reassign active substitute coverage before approving overlapping leave'
        USING ERRCODE='23505', CONSTRAINT='staff_substitution_leave_overlap';
    END IF;
  END IF;
  RETURN NEW;
END;
$v72$;
