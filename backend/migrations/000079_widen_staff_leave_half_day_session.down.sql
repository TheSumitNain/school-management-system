-- Refuse rollback if a second_half value would be truncated.
DO $v79_down_guard$
BEGIN
    IF EXISTS (
        SELECT 1 FROM public.staff_leave_requests
         WHERE half_day_session IS NOT NULL
           AND length(half_day_session) > 10
    ) THEN
        RAISE EXCEPTION 'Cannot roll back V79: staff leave requests contain half-day session values longer than 10 characters';
    END IF;
END;
$v79_down_guard$;

ALTER TABLE public.staff_leave_requests
    ALTER COLUMN half_day_session TYPE VARCHAR(10);
