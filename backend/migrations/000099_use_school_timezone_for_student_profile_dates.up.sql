-- V99: remove fixed-IST DATE checks for student DOB and physical measurements.
-- Direct SQL writers are protected by row-level triggers that resolve the
-- timezone from NEW.school_id and serialize with concurrent timezone updates.
DO $v99_timezone_preflight$
BEGIN
    IF EXISTS (
        SELECT 1 FROM public.schools s
         WHERE s.timezone IS NULL
            OR s.timezone = ''
            OR s.timezone <> BTRIM(s.timezone)
            OR NOT EXISTS (SELECT 1 FROM pg_catalog.pg_timezone_names z WHERE z.name=s.timezone)
    ) THEN
        RAISE EXCEPTION
            'V99 requires every existing school to have an explicitly reconciled, valid IANA timezone'
            USING ERRCODE = 'PZ002';
    END IF;
END;
$v99_timezone_preflight$;

ALTER TABLE public.student_basic_details
    DROP CONSTRAINT student_basic_details_birth_date;

ALTER TABLE public.student_physical_details
    DROP CONSTRAINT student_physical_details_measured_on_not_future;

CREATE OR REPLACE FUNCTION public.validate_student_birth_date_school_timezone()
RETURNS trigger
LANGUAGE plpgsql
SET search_path = pg_catalog, public
AS $v99_dob$
DECLARE
    v_today DATE;
BEGIN
    IF NEW.date_of_birth IS NULL THEN
        RETURN NEW;
    END IF;
    PERFORM 1 FROM public.schools WHERE id=NEW.school_id FOR SHARE;
    IF NOT FOUND THEN
        RAISE EXCEPTION 'student birth date school not found' USING ERRCODE='PZ001';
    END IF;
    v_today := public.school_local_date(NEW.school_id, statement_timestamp());
    IF NEW.date_of_birth > v_today THEN
        RAISE EXCEPTION 'student date of birth cannot be in the future' USING ERRCODE='23514';
    END IF;
    RETURN NEW;
END;
$v99_dob$;

CREATE OR REPLACE FUNCTION public.validate_student_physical_date_school_timezone()
RETURNS trigger
LANGUAGE plpgsql
SET search_path = pg_catalog, public
AS $v99_physical$
DECLARE
    v_today DATE;
BEGIN
    PERFORM 1 FROM public.schools WHERE id=NEW.school_id FOR SHARE;
    IF NOT FOUND THEN
        RAISE EXCEPTION 'student physical measurement school not found' USING ERRCODE='PZ001';
    END IF;
    v_today := public.school_local_date(NEW.school_id, statement_timestamp());
    IF NEW.measured_on > v_today THEN
        RAISE EXCEPTION 'student physical measurement date cannot be in the future' USING ERRCODE='23514';
    END IF;
    RETURN NEW;
END;
$v99_physical$;

CREATE TRIGGER student_basic_details_school_timezone_date_guard
BEFORE INSERT OR UPDATE OF school_id, date_of_birth
ON public.student_basic_details
FOR EACH ROW EXECUTE FUNCTION public.validate_student_birth_date_school_timezone();

CREATE TRIGGER student_physical_details_school_timezone_date_guard
BEFORE INSERT OR UPDATE OF school_id, measured_on
ON public.student_physical_details
FOR EACH ROW EXECUTE FUNCTION public.validate_student_physical_date_school_timezone();
