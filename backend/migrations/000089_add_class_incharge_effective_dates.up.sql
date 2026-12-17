-- V89: add inclusive effective dates to permanent Class In-charge assignments.
-- Keep assignment history; allow non-overlapping successors within one section.

ALTER TABLE public.class_incharge_assignments
  ADD COLUMN effective_from DATE,
  ADD COLUMN effective_to DATE;

-- V18 makes assignment identity append-only. Temporarily disable only its
-- user trigger for this one-time additive backfill, then immediately restore it.
ALTER TABLE public.class_incharge_assignments
  DISABLE TRIGGER trg_guard_v18_class_incharge_assignment_history;

UPDATE public.class_incharge_assignments cia
   SET effective_from = GREATEST(
     ay.starts_on,
     LEAST((cia.assigned_at AT TIME ZONE 'Asia/Kolkata')::date, ay.ends_on)
   )
  FROM public.academic_years ay
 WHERE ay.id = cia.academic_year_id
   AND ay.school_id = cia.school_id;

ALTER TABLE public.class_incharge_assignments
  ENABLE TRIGGER trg_guard_v18_class_incharge_assignment_history;

ALTER TABLE public.class_incharge_assignments
  ALTER COLUMN effective_from SET NOT NULL,
  ADD CONSTRAINT class_incharge_assignments_effective_range_check
    CHECK (effective_to IS NULL OR effective_to >= effective_from);

-- The old index prevented any successor record while a prior row remained
-- unrevoked, even when its effective period had already ended.
DROP INDEX IF EXISTS public.ux_class_incharge_one_active_per_section;

CREATE OR REPLACE FUNCTION public.validate_v89_class_incharge_effective_dates()
RETURNS trigger
LANGUAGE plpgsql
SET search_path = pg_catalog, public
AS $v89$
DECLARE
  v_year public.academic_years%ROWTYPE;
  v_today DATE;
BEGIN
  SELECT * INTO v_year
    FROM public.academic_years
   WHERE id = NEW.academic_year_id
     AND school_id = NEW.school_id;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'class in-charge academic year was not found'
      USING ERRCODE = '23503';
  END IF;

  -- Compatibility for older internal callers during rolling deployment.
  IF NEW.effective_from IS NULL THEN
    v_today := (CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata')::date;
    NEW.effective_from := GREATEST(v_year.starts_on, LEAST(v_today, v_year.ends_on));
  END IF;

  IF NEW.effective_from < v_year.starts_on
     OR NEW.effective_from > v_year.ends_on
     OR (NEW.effective_to IS NOT NULL AND
         (NEW.effective_to < NEW.effective_from OR NEW.effective_to > v_year.ends_on)) THEN
    RAISE EXCEPTION 'class in-charge effective dates must be within the academic year'
      USING ERRCODE = '23514',
            CONSTRAINT = 'class_incharge_assignments_effective_range_check';
  END IF;

  IF NEW.revoked_at IS NULL THEN
    PERFORM pg_advisory_xact_lock(hashtextextended(
      NEW.school_id::text || ':' || NEW.academic_year_id::text || ':' || NEW.section_id::text, 0));

    IF EXISTS (
      SELECT 1
        FROM public.class_incharge_assignments existing
       WHERE existing.school_id = NEW.school_id
         AND existing.academic_year_id = NEW.academic_year_id
         AND existing.section_id = NEW.section_id
         AND existing.revoked_at IS NULL
         AND existing.id IS DISTINCT FROM NEW.id
         AND existing.effective_from <= COALESCE(NEW.effective_to, 'infinity'::date)
         AND COALESCE(existing.effective_to, 'infinity'::date) >= NEW.effective_from
    ) THEN
      RAISE EXCEPTION 'section already has an overlapping permanent class in-charge assignment'
        USING ERRCODE = '23505',
              CONSTRAINT = 'class_incharge_assignments_effective_overlap';
    END IF;
  END IF;

  RETURN NEW;
END;
$v89$;

CREATE TRIGGER trg_validate_v89_class_incharge_effective_dates
BEFORE INSERT OR UPDATE OF school_id, academic_year_id, section_id, effective_from, effective_to, revoked_at
ON public.class_incharge_assignments
FOR EACH ROW
EXECUTE FUNCTION public.validate_v89_class_incharge_effective_dates();

CREATE INDEX ix_class_incharge_assignments_effective_lookup
  ON public.class_incharge_assignments
    (school_id, academic_year_id, section_id, effective_from, effective_to)
  WHERE revoked_at IS NULL;
