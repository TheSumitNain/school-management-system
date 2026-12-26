-- V182 rollback restores the V176 function definition. This also restores
-- its FOR SHARE clause; reapplying V182 is required to keep publication working
-- with the intentional SELECT-only academic_years privilege boundary.
DO $v182_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V182 down must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v182_owner_check$;

DO $v182_restore_v176$
DECLARE
  v_definition TEXT;
  v_updated TEXT;
  v_lookup TEXT;
BEGIN
  v_definition := pg_catalog.pg_get_functiondef(
    'public.publish_timetable_version_unverified(bigint,bigint,bigint,bigint,date,text,bigint)'::regprocedure
  );

  -- Restore V176's academic-year row lock without depending on formatter
  -- indentation. The pattern is scoped to the academic-year predicate only.
  v_updated := regexp_replace(
    v_definition,
    E'(FROM public\\.academic_years ay)(.*?AND ay\\.status[[:space:]]*<>[[:space:]]*''closed'');',
    E'\\1\\2 FOR SHARE;',
    's'
  );
  v_lookup := substring(
    v_updated FROM position('FROM public.academic_years ay' IN v_updated)
  );
  IF v_updated=v_definition
     OR position('FROM public.academic_years ay' IN v_updated)=0
     OR position('FOR SHARE' IN split_part(v_lookup,'IF NOT FOUND',1))=0 THEN
    RAISE EXCEPTION 'V182 down could not safely restore the V176 academic-year lookup';
  END IF;

  EXECUTE v_updated;
END;
$v182_restore_v176$;
