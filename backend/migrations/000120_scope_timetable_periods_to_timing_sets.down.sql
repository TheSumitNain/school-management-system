-- V120 down: restore the V26 academic-year-wide period catalogue.
-- Refuse rollback if versioned timing sets currently depend on cross-set
-- duplicate numbers or overlapping clock ranges.
DO $v120_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V120 down must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v120_owner_check$;

DO $v120_rollback_check$
BEGIN
  IF EXISTS (
    SELECT 1
      FROM public.timetable_periods
     GROUP BY school_id, academic_year_id, period_number
    HAVING count(*) > 1
  ) THEN
    RAISE EXCEPTION 'cannot roll back V120: period numbers are reused across timing sets'
      USING ERRCODE = '55000';
  END IF;

  IF EXISTS (
    SELECT 1
      FROM public.timetable_periods a
      JOIN public.timetable_periods b
        ON b.school_id = a.school_id
       AND b.academic_year_id = a.academic_year_id
       AND b.id > a.id
       AND a.starts_at < b.ends_at
       AND a.ends_at > b.starts_at
  ) THEN
    RAISE EXCEPTION 'cannot roll back V120: periods overlap across timing sets'
      USING ERRCODE = '55000';
  END IF;
END;
$v120_rollback_check$;

DROP INDEX public.ix_timetable_periods_timing_set_order;
DROP INDEX public.ux_timetable_periods_timing_set_number;
DROP INDEX public.ux_timetable_periods_legacy_number;

ALTER TABLE public.timetable_periods
  ADD CONSTRAINT timetable_periods_number_unique
  UNIQUE (school_id, academic_year_id, period_number);

CREATE OR REPLACE FUNCTION public.prevent_v26_timetable_period_overlap()
RETURNS trigger
LANGUAGE plpgsql
SET search_path = pg_catalog, public
AS $v26$
BEGIN
  PERFORM pg_advisory_xact_lock(
    hashtextextended(NEW.school_id::text || ':' || NEW.academic_year_id::text, 0)
  );
  IF EXISTS (
    SELECT 1
      FROM public.timetable_periods p
     WHERE p.school_id = NEW.school_id
       AND p.academic_year_id = NEW.academic_year_id
       AND p.id <> COALESCE(NEW.id, 0)
       AND p.starts_at < NEW.ends_at
       AND p.ends_at > NEW.starts_at
  ) THEN
    RAISE EXCEPTION 'timetable periods cannot overlap within an academic year';
  END IF;
  RETURN NEW;
END;
$v26$;

DROP TRIGGER trg_prevent_v26_timetable_period_overlap ON public.timetable_periods;
CREATE TRIGGER trg_prevent_v26_timetable_period_overlap
BEFORE INSERT OR UPDATE OF school_id, academic_year_id, starts_at, ends_at
ON public.timetable_periods
FOR EACH ROW EXECUTE FUNCTION public.prevent_v26_timetable_period_overlap();
