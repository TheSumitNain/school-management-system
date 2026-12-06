-- V87: add date-bounded Subject Teacher responsibility without collecting
-- speculative notes/reasons. Existing creation/revocation audit timestamps remain
-- unchanged; legacy effective starts are derived from assigned_at in school IST.

ALTER TABLE public.teacher_subject_assignments
  ADD COLUMN effective_from DATE,
  ADD COLUMN effective_to DATE;

-- V18 protects assignment history by rejecting every UPDATE to an active
-- assignment. Temporarily remove only that trigger while backfilling the new
-- effective_from column; the migration runs as one database migration and
-- recreates the exact history guard immediately afterwards.
DROP TRIGGER trg_guard_v18_teacher_subject_assignment_history
  ON public.teacher_subject_assignments;

UPDATE public.teacher_subject_assignments a
   SET effective_from = GREATEST(
     ay.starts_on,
     LEAST((a.assigned_at AT TIME ZONE 'Asia/Kolkata')::date, ay.ends_on)
   )
  FROM public.academic_years ay
 WHERE ay.id = a.academic_year_id
   AND ay.school_id = a.school_id;

CREATE TRIGGER trg_guard_v18_teacher_subject_assignment_history
BEFORE INSERT OR DELETE OR UPDATE ON public.teacher_subject_assignments
FOR EACH ROW
EXECUTE FUNCTION public.guard_v18_assignment_history();

ALTER TABLE public.teacher_subject_assignments
  ALTER COLUMN effective_from SET NOT NULL,
  ADD CONSTRAINT teacher_subject_assignments_effective_range_check
    CHECK (effective_to IS NULL OR effective_to >= effective_from);

DROP INDEX IF EXISTS public.ux_teacher_subject_assignment_active;

CREATE OR REPLACE FUNCTION public.validate_v87_teacher_subject_assignment_dates()
RETURNS trigger
LANGUAGE plpgsql
SET search_path = pg_catalog, public
AS $v87$
DECLARE
  v_year public.academic_years%ROWTYPE;
  v_today DATE;
BEGIN
  SELECT * INTO v_year
    FROM public.academic_years
   WHERE id = NEW.academic_year_id AND school_id = NEW.school_id;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'teacher assignment academic year was not found'
      USING ERRCODE = '23503';
  END IF;

  -- Compatibility for older clients during a rolling deployment. New API
  -- requests provide effective_from explicitly; omitted values start today,
  -- clamped to the selected Academic Year's boundaries.
  IF NEW.effective_from IS NULL THEN
    v_today := (NOW() AT TIME ZONE 'Asia/Kolkata')::date;
    NEW.effective_from := GREATEST(v_year.starts_on, LEAST(v_today, v_year.ends_on));
  END IF;

  IF NEW.effective_from < v_year.starts_on OR NEW.effective_from > v_year.ends_on
     OR (NEW.effective_to IS NOT NULL AND
         (NEW.effective_to < NEW.effective_from OR NEW.effective_to > v_year.ends_on)) THEN
    RAISE EXCEPTION 'teacher assignment effective dates must be within the academic year'
      USING ERRCODE = '23514',
            CONSTRAINT = 'teacher_subject_assignments_effective_range_check';
  END IF;

  IF NEW.revoked_at IS NULL THEN
    PERFORM pg_advisory_xact_lock(hashtextextended(
      NEW.school_id::text || ':' || NEW.academic_year_id::text || ':' ||
      NEW.section_id::text || ':' || NEW.subject_id::text || ':' ||
      NEW.teacher_principal_id::text, 0));

    IF EXISTS (
      SELECT 1
        FROM public.teacher_subject_assignments existing
       WHERE existing.school_id = NEW.school_id
         AND existing.academic_year_id = NEW.academic_year_id
         AND existing.section_id = NEW.section_id
         AND existing.subject_id = NEW.subject_id
         AND existing.teacher_principal_id = NEW.teacher_principal_id
         AND existing.revoked_at IS NULL
         AND existing.id IS DISTINCT FROM NEW.id
         AND existing.effective_from <= COALESCE(NEW.effective_to, 'infinity'::date)
         AND COALESCE(existing.effective_to, 'infinity'::date) >= NEW.effective_from
    ) THEN
      RAISE EXCEPTION 'teacher already has an overlapping assignment for this section and subject'
        USING ERRCODE = '23505',
              CONSTRAINT = 'teacher_subject_assignments_effective_overlap';
    END IF;
  END IF;

  RETURN NEW;
END;
$v87$;

CREATE TRIGGER trg_validate_v87_teacher_subject_assignment_dates
BEFORE INSERT ON public.teacher_subject_assignments
FOR EACH ROW
EXECUTE FUNCTION public.validate_v87_teacher_subject_assignment_dates();

CREATE INDEX ix_teacher_subject_assignments_effective_lookup
  ON public.teacher_subject_assignments
    (school_id, academic_year_id, section_id, teacher_principal_id, effective_from, effective_to)
  WHERE revoked_at IS NULL;
