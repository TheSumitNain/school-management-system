DROP INDEX IF EXISTS public.ix_school_holidays_school_academic_year_dates;
ALTER TABLE public.school_holidays
  DROP CONSTRAINT IF EXISTS fk_school_holiday_academic_year,
  DROP CONSTRAINT IF EXISTS ck_school_holiday_date_range,
  DROP COLUMN IF EXISTS academic_year_id,
  DROP COLUMN IF EXISTS start_date,
  DROP COLUMN IF EXISTS end_date;
