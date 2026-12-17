-- V83: support inclusive multi-day school holidays scoped to configured Academic Years.
-- Existing single-day holidays are preserved as one-day ranges. Academic Year linkage
-- is backfilled only when exactly one configured year contains the legacy holiday date.
ALTER TABLE public.school_holidays
  ADD COLUMN academic_year_id BIGINT,
  ADD COLUMN start_date DATE,
  ADD COLUMN end_date DATE;

UPDATE public.school_holidays
   SET start_date = holiday_date,
       end_date = holiday_date;

UPDATE public.school_holidays h
   SET academic_year_id = matches.academic_year_id
  FROM (
    SELECT h2.id, MIN(ay.id) AS academic_year_id
      FROM public.school_holidays h2
      JOIN public.academic_years ay
        ON ay.school_id = h2.school_id
       AND h2.holiday_date BETWEEN ay.starts_on AND ay.ends_on
     GROUP BY h2.id
    HAVING COUNT(ay.id) = 1
  ) matches
 WHERE h.id = matches.id;

ALTER TABLE public.school_holidays
  ALTER COLUMN start_date SET NOT NULL,
  ALTER COLUMN end_date SET NOT NULL,
  ADD CONSTRAINT ck_school_holiday_date_range CHECK (start_date <= end_date),
  ADD CONSTRAINT fk_school_holiday_academic_year
    FOREIGN KEY (academic_year_id, school_id) REFERENCES public.academic_years(id, school_id) ON DELETE RESTRICT;

CREATE INDEX ix_school_holidays_school_academic_year_dates
  ON public.school_holidays(school_id, academic_year_id, start_date, end_date);
