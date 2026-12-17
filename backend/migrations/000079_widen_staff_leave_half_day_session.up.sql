-- V79: second_half is 11 characters; V59's VARCHAR(10) was too short.
ALTER TABLE public.staff_leave_requests
    ALTER COLUMN half_day_session TYPE VARCHAR(16);
