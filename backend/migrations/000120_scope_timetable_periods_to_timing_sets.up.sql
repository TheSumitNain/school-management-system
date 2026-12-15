-- V120: scope period numbering and clock-time overlap to one timing set.
-- Legacy periods (timing_set_id IS NULL) retain the original AY-wide catalogue.
DO $v120_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V120 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v120_owner_check$;

ALTER TABLE public.timetable_periods
  DROP CONSTRAINT timetable_periods_number_unique;

CREATE UNIQUE INDEX ux_timetable_periods_legacy_number
  ON public.timetable_periods (school_id, academic_year_id, period_number)
  WHERE timing_set_id IS NULL;

CREATE UNIQUE INDEX ux_timetable_periods_timing_set_number
  ON public.timetable_periods (school_id, academic_year_id, timing_set_id, period_number)
  WHERE timing_set_id IS NOT NULL;

CREATE INDEX ix_timetable_periods_timing_set_order
  ON public.timetable_periods (school_id, academic_year_id, timing_set_id, period_number, id)
  WHERE timing_set_id IS NOT NULL;

CREATE OR REPLACE FUNCTION public.prevent_v26_timetable_period_overlap()
RETURNS trigger
LANGUAGE plpgsql
SET search_path = pg_catalog, public
AS $v120$
BEGIN
  -- Preserve the original transaction-scoped AY serialization key. It is
  -- intentionally broader than the period conflict predicate.
  PERFORM pg_advisory_xact_lock(
    hashtextextended(NEW.school_id::text || ':' || NEW.academic_year_id::text, 0)
  );

  -- V118 validates entry ownership when an entry is written. Do not let a
  -- later period move invalidate an already-valid versioned entry.
  IF TG_OP = 'UPDATE' THEN
    IF NEW.timing_set_id IS DISTINCT FROM OLD.timing_set_id
       AND EXISTS (
         SELECT 1 FROM public.timetable_entries e
          WHERE e.period_id = OLD.id
            AND e.school_id = OLD.school_id
            AND e.academic_year_id = OLD.academic_year_id
            AND e.timetable_version_id IS NOT NULL
       ) THEN
      RAISE EXCEPTION 'period timing set cannot change while versioned timetable entries reference it'
        USING ERRCODE = '23514';
    END IF;
  END IF;

  IF EXISTS (
    SELECT 1
      FROM public.timetable_periods p
     WHERE p.school_id = NEW.school_id
       AND p.academic_year_id = NEW.academic_year_id
       AND p.timing_set_id IS NOT DISTINCT FROM NEW.timing_set_id
       AND p.id <> COALESCE(NEW.id, 0)
       AND p.starts_at < NEW.ends_at
       AND p.ends_at > NEW.starts_at
  ) THEN
    RAISE EXCEPTION 'timetable periods cannot overlap within the same timing set'
      USING ERRCODE = '23514';
  END IF;

  RETURN NEW;
END;
$v120$;

DROP TRIGGER trg_prevent_v26_timetable_period_overlap ON public.timetable_periods;
CREATE TRIGGER trg_prevent_v26_timetable_period_overlap
BEFORE INSERT OR UPDATE OF school_id, academic_year_id, timing_set_id, starts_at, ends_at
ON public.timetable_periods
FOR EACH ROW EXECUTE FUNCTION public.prevent_v26_timetable_period_overlap();

COMMENT ON INDEX public.ux_timetable_periods_legacy_number IS
'Preserves the V26 one-catalogue-per-academic-year period numbering rule for legacy rows without a timing set.';
COMMENT ON INDEX public.ux_timetable_periods_timing_set_number IS
'Period numbers are unique within one version-owned timing set, allowing Summer/Winter sets to reuse period numbers.';
COMMENT ON FUNCTION public.prevent_v26_timetable_period_overlap() IS
'Serializes period writes by school/academic year while rejecting half-open clock-time overlaps only within the same timing set; NULL timing_set_id is the legacy set.';

DO $v120_assert$
DECLARE
  v_trigger_definition TEXT;
BEGIN
  IF to_regclass('public.ux_timetable_periods_legacy_number') IS NULL
     OR to_regclass('public.ux_timetable_periods_timing_set_number') IS NULL
     OR to_regclass('public.ix_timetable_periods_timing_set_order') IS NULL THEN
    RAISE EXCEPTION 'V120 period numbering indexes are incomplete';
  END IF;

  SELECT pg_get_triggerdef(t.oid)
    INTO v_trigger_definition
    FROM pg_trigger t
   WHERE t.tgrelid = 'public.timetable_periods'::regclass
     AND t.tgname = 'trg_prevent_v26_timetable_period_overlap'
     AND NOT t.tgisinternal
     AND t.tgenabled = 'O';

  IF v_trigger_definition IS NULL
     OR position('TIMING_SET_ID' IN upper(v_trigger_definition)) = 0 THEN
    RAISE EXCEPTION 'V120 period overlap trigger does not observe timing_set_id changes';
  END IF;
END;
$v120_assert$;
