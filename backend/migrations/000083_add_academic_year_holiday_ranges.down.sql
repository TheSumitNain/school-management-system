DO $v83_rollback_guard$
BEGIN
  IF EXISTS (
    SELECT 1 FROM public.school_holidays
     WHERE academic_year_id IS NOT NULL OR start_date <> end_date
  ) THEN
    RAISE EXCEPTION 'Cannot roll back V83 while Academic Year-linked or multi-day holiday records exist; export/reconcile those records before rollback';
  END IF;
END;
$v83_rollback_guard$;

DROP INDEX IF EXISTS public.ix_school_holidays_school_academic_year_dates;
ALTER TABLE public.school_holidays
  DROP CONSTRAINT IF EXISTS fk_school_holiday_academic_year,
  DROP CONSTRAINT IF EXISTS ck_school_holiday_date_range,
  DROP COLUMN IF EXISTS academic_year_id,
  DROP COLUMN IF EXISTS start_date,
  DROP COLUMN IF EXISTS end_date;
