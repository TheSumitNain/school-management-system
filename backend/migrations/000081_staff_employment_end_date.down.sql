-- V81 rollback: removes employment end metadata only.
DROP INDEX IF EXISTS public.ix_staff_profiles_school_employment_end;
ALTER TABLE public.staff_profiles
    DROP CONSTRAINT IF EXISTS staff_profiles_employment_date_range_check,
    DROP CONSTRAINT IF EXISTS staff_profiles_employment_end_pair_check,
    DROP CONSTRAINT IF EXISTS staff_profiles_employment_end_reason_check,
    DROP COLUMN IF EXISTS employment_end_reason,
    DROP COLUMN IF EXISTS employment_end_date;
