-- V118: bind every versioned recurring allocation to its version's weekday timing set.
DO $v118_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V118 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v118_owner_check$;

CREATE OR REPLACE FUNCTION public.guard_v118_timetable_entry_version_scope()
RETURNS trigger
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $v118_scope$
DECLARE
  v_scope_type TEXT;
  v_section_id BIGINT;
  v_day_scope_type TEXT;
  v_weekday_mask SMALLINT;
  v_period_timing_set_id BIGINT;
  v_period_is_break BOOLEAN;
  v_period_version_id BIGINT;
  v_weekday_state TEXT;
  v_weekday_timing_set_id BIGINT;
BEGIN
  IF TG_OP = 'UPDATE'
     AND OLD.timetable_version_id IS NOT NULL
     AND NEW.timetable_version_id IS NULL THEN
    RAISE EXCEPTION 'a versioned timetable entry cannot be detached to the legacy schedule'
      USING ERRCODE = '55000';
  END IF;

  IF NEW.timetable_version_id IS NULL THEN
    RETURN NEW;
  END IF;

  SELECT v.scope_type, v.section_id, v.day_scope_type, v.weekday_mask
    INTO v_scope_type, v_section_id, v_day_scope_type, v_weekday_mask
    FROM public.timetable_versions v
   WHERE v.id = NEW.timetable_version_id
     AND v.school_id = NEW.school_id
     AND v.academic_year_id = NEW.academic_year_id;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'timetable version does not belong to the entry school and academic year'
      USING ERRCODE = '23503';
  END IF;

  IF v_scope_type = 'section_override' AND NEW.section_id IS DISTINCT FROM v_section_id THEN
    RAISE EXCEPTION 'section timetable entry must belong to its version override section'
      USING ERRCODE = '23514';
  END IF;

  IF NEW.day_of_week NOT BETWEEN 1 AND 7
     OR (v_weekday_mask::INTEGER & (1 << (NEW.day_of_week - 1))) = 0 THEN
    RAISE EXCEPTION 'timetable entry weekday is outside its version weekday scope'
      USING ERRCODE = '23514';
  END IF;

  SELECT p.timing_set_id, p.is_break, ts.timetable_version_id
    INTO v_period_timing_set_id, v_period_is_break, v_period_version_id
    FROM public.timetable_periods p
    LEFT JOIN public.timetable_timing_sets ts
      ON ts.id = p.timing_set_id
     AND ts.school_id = p.school_id
     AND ts.academic_year_id = p.academic_year_id
   WHERE p.id = NEW.period_id
     AND p.school_id = NEW.school_id
     AND p.academic_year_id = NEW.academic_year_id;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'timetable period does not belong to the entry school and academic year'
      USING ERRCODE = '23503';
  END IF;

  IF v_period_timing_set_id IS NULL
     OR v_period_version_id IS DISTINCT FROM NEW.timetable_version_id THEN
    RAISE EXCEPTION 'versioned timetable entry period must belong to a timing set in the same version'
      USING ERRCODE = '23514';
  END IF;
  IF v_period_is_break THEN
    RAISE EXCEPTION 'a break cannot receive a timetable teaching allocation'
      USING ERRCODE = '23514';
  END IF;

  SELECT w.day_state, w.timing_set_id
    INTO v_weekday_state, v_weekday_timing_set_id
    FROM public.timetable_version_weekdays w
   WHERE w.timetable_version_id = NEW.timetable_version_id
     AND w.iso_weekday = NEW.day_of_week
     AND w.school_id = NEW.school_id
     AND w.academic_year_id = NEW.academic_year_id;
  IF NOT FOUND
     OR v_weekday_state <> 'working'
     OR v_weekday_timing_set_id IS DISTINCT FROM v_period_timing_set_id THEN
    RAISE EXCEPTION 'timetable entry must use the timing set assigned to its working weekday'
      USING ERRCODE = '23514';
  END IF;

  RETURN NEW;
END;
$v118_scope$;

ALTER FUNCTION public.guard_v118_timetable_entry_version_scope() OWNER TO school_owner;
ALTER FUNCTION public.guard_v118_timetable_entry_version_scope() SECURITY DEFINER;
ALTER FUNCTION public.guard_v118_timetable_entry_version_scope() SET search_path = pg_catalog, public;
REVOKE ALL ON FUNCTION public.guard_v118_timetable_entry_version_scope() FROM PUBLIC;

CREATE TRIGGER trg_ac_v118_validate_timetable_entry_version_scope
BEFORE INSERT OR UPDATE ON public.timetable_entries
FOR EACH ROW EXECUTE FUNCTION public.guard_v118_timetable_entry_version_scope();

DO $v118_assert$
DECLARE
  v_function_ok BOOLEAN;
  v_trigger_count INTEGER;
BEGIN
  SELECT p.prosecdef
         AND pg_catalog.pg_get_userbyid(p.proowner) = 'school_owner'
         AND COALESCE(array_to_string(p.proconfig, ','), '') LIKE '%search_path=pg_catalog, public%'
    INTO v_function_ok
    FROM pg_catalog.pg_proc p
    JOIN pg_catalog.pg_namespace n ON n.oid = p.pronamespace
   WHERE n.nspname = 'public'
     AND p.proname = 'guard_v118_timetable_entry_version_scope';

  IF v_function_ok IS DISTINCT FROM TRUE THEN
    RAISE EXCEPTION 'V118 entry/version guard must be school_owner SECURITY DEFINER with fixed search_path';
  END IF;

  SELECT count(*) INTO v_trigger_count
    FROM pg_catalog.pg_trigger t
    JOIN pg_catalog.pg_class c ON c.oid = t.tgrelid
    JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
   WHERE n.nspname = 'public'
     AND c.relname = 'timetable_entries'
     AND t.tgname = 'trg_ac_v118_validate_timetable_entry_version_scope'
     AND t.tgenabled = 'O'
     AND NOT t.tgisinternal;

  IF v_trigger_count <> 1 THEN
    RAISE EXCEPTION 'V118 timetable entry version-scope trigger is missing or disabled';
  END IF;
END;
$v118_assert$;
