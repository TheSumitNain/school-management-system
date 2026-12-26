-- Restore V87/V89 compatibility defaults to their historical fixed-IST behavior.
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
      SELECT 1 FROM public.teacher_subject_assignments existing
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
      SELECT 1 FROM public.class_incharge_assignments existing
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
