-- V159: allow the owner-controlled draft update function to validate its academic year.
-- Runtime keeps its existing table privileges; this grant is only for the SECURITY DEFINER owner.
DO $v159_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V159 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v159_owner_check$;

GRANT SELECT ON TABLE public.academic_years TO school_owner;

DO $v159_assert$
DECLARE
  v_update_function_ok BOOLEAN;
BEGIN
  SELECT p.prosecdef
         AND pg_catalog.pg_get_userbyid(p.proowner) = 'school_owner'
         AND COALESCE(array_to_string(p.proconfig, ','), '') LIKE '%search_path=pg_catalog, public%'
    INTO v_update_function_ok
    FROM pg_catalog.pg_proc p
    JOIN pg_catalog.pg_namespace n ON n.oid = p.pronamespace
   WHERE n.nspname = 'public'
     AND p.proname = 'update_timetable_version_draft'
     AND p.proargtypes = '20 20 20 20 25 20 25 21 23 25 1082 1082 16'::oidvector;

  IF NOT COALESCE(v_update_function_ok, FALSE) THEN
    RAISE EXCEPTION 'V159 expected the date-aware owner-controlled timetable draft update function';
  END IF;
  IF NOT has_table_privilege('school_owner', 'public.academic_years', 'SELECT') THEN
    RAISE EXCEPTION 'V159 school_owner SELECT privilege on academic_years is missing';
  END IF;
END;
$v159_assert$;
