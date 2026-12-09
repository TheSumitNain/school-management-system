-- Restore V86's fixed-IST trigger implementation. This rollback is
-- intentionally explicit; the V86 approved-leave projection exception and
-- effective_end_date semantics remain unchanged.
CREATE OR REPLACE FUNCTION public.validate_staff_attendance_date()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $v86_staff_attendance_date$
DECLARE
    v_school_today DATE := (NOW() AT TIME ZONE 'Asia/Kolkata')::date;
    v_is_approved_leave_projection BOOLEAN := FALSE;
BEGIN
    IF NEW.attendance_date > v_school_today THEN
        IF NEW.status = 'leave' AND NEW.leave_request_id IS NOT NULL THEN
            SELECT EXISTS (
                SELECT 1
                  FROM public.staff_leave_requests request
                 WHERE request.id = NEW.leave_request_id
                   AND request.school_id = NEW.school_id
                   AND request.staff_principal_id = NEW.staff_principal_id
                   AND request.status = 'approved'
                   AND request.start_date <= NEW.attendance_date
                   AND request.effective_end_date >= NEW.attendance_date
            ) INTO v_is_approved_leave_projection;
        END IF;

        IF NOT v_is_approved_leave_projection THEN
            RAISE EXCEPTION 'staff attendance cannot be recorded for a future school date'
                USING ERRCODE = '23514';
        END IF;
    END IF;
    RETURN NEW;
END;
$v86_staff_attendance_date$;
