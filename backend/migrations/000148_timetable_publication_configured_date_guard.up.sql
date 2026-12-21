-- V148: enforce the configured inclusive timetable validity window at publication append.
DO $v148_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V148 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v148_owner_check$;

CREATE OR REPLACE FUNCTION public.enforce_timetable_publication_configured_date_range()
RETURNS TRIGGER
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v148_guard$
DECLARE
  v_start_date DATE;
  v_end_date DATE;
BEGIN
  SELECT v.start_date,v.end_date
    INTO v_start_date,v_end_date
    FROM public.timetable_versions v
   WHERE v.id=NEW.timetable_version_id
     AND v.school_id=NEW.school_id
     AND v.academic_year_id=NEW.academic_year_id;
  IF NOT FOUND OR v_start_date IS NULL OR v_end_date IS NULL THEN
    RAISE EXCEPTION 'timetable must have configured Start Date and End Date before publication'
      USING ERRCODE='23514';
  END IF;
  IF NEW.effective_from < v_start_date OR NEW.effective_from > v_end_date THEN
    RAISE EXCEPTION 'manual publication date % is outside configured timetable range % to %',
      NEW.effective_from,v_start_date,v_end_date
      USING ERRCODE='23514';
  END IF;
  RETURN NEW;
END;
$v148_guard$;

ALTER FUNCTION public.enforce_timetable_publication_configured_date_range() OWNER TO school_owner;
REVOKE ALL ON FUNCTION public.enforce_timetable_publication_configured_date_range() FROM PUBLIC,school_runtime,school_timetable_publisher;

CREATE TRIGGER trg_timetable_publication_configured_date_range
BEFORE INSERT ON public.timetable_publications
FOR EACH ROW
EXECUTE FUNCTION public.enforce_timetable_publication_configured_date_range();

DO $v148_assert$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_trigger t
    JOIN pg_catalog.pg_class c ON c.oid=t.tgrelid
    JOIN pg_catalog.pg_namespace n ON n.oid=c.relnamespace
    WHERE n.nspname='public' AND c.relname='timetable_publications'
      AND t.tgname='trg_timetable_publication_configured_date_range'
      AND NOT t.tgisinternal
  ) THEN
    RAISE EXCEPTION 'V148 publication date-range trigger was not installed';
  END IF;
  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_proc p
    JOIN pg_catalog.pg_namespace n ON n.oid=p.pronamespace
    WHERE n.nspname='public' AND p.proname='enforce_timetable_publication_configured_date_range'
      AND p.prosecdef AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
      AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%'
  ) THEN
    RAISE EXCEPTION 'V148 publication date guard must be owner-controlled SECURITY DEFINER';
  END IF;
END;
$v148_assert$;

COMMENT ON FUNCTION public.enforce_timetable_publication_configured_date_range() IS
'Blocks every publication append unless its effective date falls within the timetable version configured inclusive Start Date–End Date range.';
