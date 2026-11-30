-- V75 rollback. Do not discard recorded staff leave attendance.
DO $v75_guard$
BEGIN
    IF EXISTS (SELECT 1 FROM public.staff_attendance_records WHERE status='leave') THEN
        RAISE EXCEPTION 'Cannot roll back V75 while staff leave attendance records exist';
    END IF;
END;
$v75_guard$;

ALTER TABLE public.staff_attendance_records
    DROP CONSTRAINT ck_staff_attendance_leave_details,
    DROP COLUMN leave_type_code,
    DROP COLUMN leave_duration_type,
    DROP CONSTRAINT ck_staff_attendance_status;
ALTER TABLE public.staff_attendance_records
    ADD CONSTRAINT staff_attendance_records_status_check CHECK (status IN ('present','absent','late','half_day'));

-- The system-maintained leave catalogue is intentionally retained on rollback.
