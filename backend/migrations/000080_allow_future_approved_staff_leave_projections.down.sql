-- V80 rollback: restore the original rule that blocks every future date.
CREATE OR REPLACE FUNCTION public.validate_staff_attendance_date()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $v80_down_staff_attendance_date$
DECLARE
    v_school_today DATE := (NOW() AT TIME ZONE 'Asia/Kolkata')::date;
BEGIN
    IF NEW.attendance_date > v_school_today THEN
        RAISE EXCEPTION 'staff attendance cannot be recorded for a future school date'
            USING ERRCODE = '23514';
    END IF;
    RETURN NEW;
END;
$v80_down_staff_attendance_date$;
