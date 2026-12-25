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
  v_read_only_lookup TEXT := E'FROM public.academic_years ay\n   WHERE ay.id=p_academic_year_id AND ay.school_id=p_school_id\n     AND ay.status<>\'closed\';';
  v_locked_lookup TEXT := E'FROM public.academic_years ay\n   WHERE ay.id=p_academic_year_id AND ay.school_id=p_school_id\n     AND ay.status<>\'closed\'\n   FOR SHARE;';
BEGIN
  v_definition := pg_catalog.pg_get_functiondef(
    'public.publish_timetable_version_unverified(bigint,bigint,bigint,bigint,date,text,bigint)'::regprocedure
  );
  IF position(v_read_only_lookup IN v_definition)=0 THEN
    RAISE EXCEPTION 'V182 down expected the V182 read-only academic-year lookup';
  END IF;
  v_updated := replace(v_definition,v_read_only_lookup,v_locked_lookup);
  IF v_updated=v_definition THEN
    RAISE EXCEPTION 'V182 down could not restore the V176 academic-year lookup';
  END IF;
  EXECUTE v_updated;
END;
$v182_restore_v176$;
