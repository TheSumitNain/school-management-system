-- V81: record the inclusive final date of employment and its reason.
-- Attendance and leave eligibility are enforced in repository transactions,
-- which lock staff_profiles FOR SHARE while employment changes take a conflicting lock.
ALTER TABLE public.staff_profiles
    ADD COLUMN employment_end_date DATE,
    ADD COLUMN employment_end_reason VARCHAR(12);

ALTER TABLE public.staff_profiles
    ADD CONSTRAINT staff_profiles_employment_end_reason_check
        CHECK (employment_end_reason IS NULL OR employment_end_reason IN ('relieved', 'terminated')),
    ADD CONSTRAINT staff_profiles_employment_end_pair_check
        CHECK (
            (employment_end_date IS NULL AND employment_end_reason IS NULL)
            OR
            (employment_end_date IS NOT NULL AND employment_end_reason IS NOT NULL)
        ),
    ADD CONSTRAINT staff_profiles_employment_date_range_check
        CHECK (
            employment_end_date IS NULL
            OR joining_date IS NULL
            OR employment_end_date >= joining_date
        );

CREATE INDEX ix_staff_profiles_school_employment_end
    ON public.staff_profiles (school_id, employment_end_date, principal_id)
    WHERE employment_end_date IS NOT NULL;
