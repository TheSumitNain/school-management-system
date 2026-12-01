-- V84: add a controlled category to school holiday records.
-- Existing records are retained and assigned the neutral "other" category.
ALTER TABLE public.school_holidays
  ADD COLUMN category VARCHAR(40) NOT NULL DEFAULT 'other';

ALTER TABLE public.school_holidays
  ALTER COLUMN category DROP DEFAULT,
  ADD CONSTRAINT ck_school_holiday_category CHECK (
    category IN (
      'national_public',
      'state_regional',
      'religious_festival',
      'summer_vacation',
      'winter_vacation',
      'autumn_midterm_break',
      'school_closure_special',
      'other'
    )
  );
