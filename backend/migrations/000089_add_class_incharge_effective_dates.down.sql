DROP INDEX IF EXISTS public.ix_class_incharge_assignments_effective_lookup;
DROP TRIGGER IF EXISTS trg_validate_v89_class_incharge_effective_dates ON public.class_incharge_assignments;
DROP FUNCTION IF EXISTS public.validate_v89_class_incharge_effective_dates();

ALTER TABLE public.class_incharge_assignments
  DROP CONSTRAINT IF EXISTS class_incharge_assignments_effective_range_check,
  DROP COLUMN IF EXISTS effective_to,
  DROP COLUMN IF EXISTS effective_from;

-- Restoring this legacy uniqueness rule can fail if the application has
-- already created sequential active history rows under the new date model.
CREATE UNIQUE INDEX ux_class_incharge_one_active_per_section
  ON public.class_incharge_assignments (section_id)
  WHERE revoked_at IS NULL;
