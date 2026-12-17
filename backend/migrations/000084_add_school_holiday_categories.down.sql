-- Refuse rollback if a meaningful category has been assigned.
DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM public.school_holidays WHERE category <> 'other') THEN
    RAISE EXCEPTION 'Cannot roll back V84: school holiday categories contain data';
  END IF;
END $$;

ALTER TABLE public.school_holidays
  DROP CONSTRAINT ck_school_holiday_category,
  DROP COLUMN category;
