-- Restore the V49 fixed-IST checks when rolling back the tenant-local guards.
DROP TRIGGER IF EXISTS student_physical_details_school_timezone_date_guard ON public.student_physical_details;
DROP TRIGGER IF EXISTS student_basic_details_school_timezone_date_guard ON public.student_basic_details;
DROP FUNCTION IF EXISTS public.validate_student_physical_date_school_timezone();
DROP FUNCTION IF EXISTS public.validate_student_birth_date_school_timezone();

ALTER TABLE public.student_basic_details
    ADD CONSTRAINT student_basic_details_birth_date
    CHECK (
        date_of_birth IS NULL
        OR date_of_birth <= (CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata')::date
    );

ALTER TABLE public.student_physical_details
    ADD CONSTRAINT student_physical_details_measured_on_not_future
    CHECK (measured_on <= (CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata')::date);
