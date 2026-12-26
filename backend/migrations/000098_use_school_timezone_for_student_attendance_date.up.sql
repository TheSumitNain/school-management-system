-- V98: preserve the V82 academic-year eligibility contract while moving
-- future-date enforcement to each affected school's configured IANA timezone.
-- Admission date remains deliberately irrelevant within the same academic year.
DO $v98_timezone_preflight$
BEGIN
    IF EXISTS (
        SELECT 1
          FROM public.schools
         WHERE timezone IS NULL
            OR timezone = ''
            OR timezone <> BTRIM(timezone)
            OR NOT EXISTS (
                SELECT 1 FROM pg_catalog.pg_timezone_names zone
                 WHERE zone.name = schools.timezone
            )
    ) THEN
        RAISE EXCEPTION
            'V98 requires every existing school to have an explicitly reconciled, valid IANA timezone; resolve Platform Admin timezone records before migrating'
            USING ERRCODE = 'PZ002';
    END IF;
END;
$v98_timezone_preflight$;

CREATE OR REPLACE FUNCTION public.validate_v20_attendance_record()
RETURNS trigger LANGUAGE plpgsql SET search_path = pg_catalog, public
AS $v98$
DECLARE
    v_year_start DATE;
    v_year_end DATE;
    v_ended_at DATE;
    v_school_today DATE;
BEGIN
    IF TG_OP = 'UPDATE' AND (
        NEW.school_id IS DISTINCT FROM OLD.school_id OR
        NEW.enrollment_id IS DISTINCT FROM OLD.enrollment_id OR
        NEW.attendance_date IS DISTINCT FROM OLD.attendance_date OR
        NEW.marked_by_principal_id IS DISTINCT FROM OLD.marked_by_principal_id OR
        NEW.created_at IS DISTINCT FROM OLD.created_at
    ) THEN
        RAISE EXCEPTION 'attendance identity is immutable';
    END IF;

    SELECT ay.starts_on, ay.ends_on, e.ended_at
      INTO v_year_start, v_year_end, v_ended_at
      FROM public.student_enrollments e
      JOIN public.academic_years ay ON ay.id=e.academic_year_id AND ay.school_id=e.school_id
     WHERE e.id=NEW.enrollment_id AND e.school_id=NEW.school_id;
    IF NOT FOUND THEN
        RAISE EXCEPTION 'attendance enrollment does not exist in this school';
    END IF;

    IF NEW.attendance_date < v_year_start OR NEW.attendance_date > v_year_end
       OR (v_ended_at IS NOT NULL AND NEW.attendance_date > v_ended_at) THEN
        RAISE EXCEPTION 'attendance date is outside the student enrollment period';
    END IF;

    -- Serialize direct SQL writes with Platform Admin timezone updates too.
    PERFORM 1 FROM public.schools WHERE id = NEW.school_id FOR SHARE;
    IF NOT FOUND THEN
        RAISE EXCEPTION 'school timezone school not found'
            USING ERRCODE = 'PZ001';
    END IF;

    v_school_today := public.school_local_date(NEW.school_id, statement_timestamp());
    IF NEW.attendance_date > v_school_today THEN
        RAISE EXCEPTION 'future attendance cannot be recorded';
    END IF;
    RETURN NEW;
END;
$v98$;
