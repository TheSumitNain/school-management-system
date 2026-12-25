-- V182: restore the read-only academic-year lookup in the publication writer.
-- V176 reintroduced FOR SHARE after V162 intentionally removed it. Row-locking
-- SELECT requires UPDATE privilege, which school_owner deliberately does not
-- have on academic_years. The school schedule-write mutex already serializes
-- publication appends, so retain the V162 plain SELECT and least-privilege ACL.
DO $v182_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V182 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v182_owner_check$;

DO $v182_restore_read_only$
DECLARE
  v_definition TEXT;
  v_updated TEXT;
  v_lookup_statement TEXT;
BEGIN
  v_definition := pg_catalog.pg_get_functiondef(
    'public.publish_timetable_version_unverified(bigint,bigint,bigint,bigint,date,text,bigint)'::regprocedure
  );

  -- Remove FOR SHARE only from the academic-year SELECT. pg_get_functiondef
  -- preserves source comments and formatting, so validate the target statement
  -- rather than counting lock tokens across the entire function text.
  v_updated := regexp_replace(
    v_definition,
    '(FROM public[.]academic_years ay[^;]*)FOR SHARE[[:space:]]*;',
    E'\\1;',
    's'
  );
  v_lookup_statement := substring(
    v_updated FROM position('FROM public.academic_years ay' IN v_updated)
  );
  v_lookup_statement := split_part(v_lookup_statement, ';', 1);
  IF v_updated=v_definition
     OR position('FROM public.academic_years ay' IN v_updated)=0
     OR position('FOR SHARE' IN v_lookup_statement)>0 THEN
    RAISE EXCEPTION 'V182 could not safely restore the read-only academic-year lookup';
  END IF;

  EXECUTE v_updated;
END;
$v182_restore_read_only$;

DO $v182_assert$
DECLARE
  v_definition TEXT;
  v_lookup TEXT;
  v_owner TEXT;
  v_security_definer BOOLEAN;
  v_search_path TEXT;
  v_can_select BOOLEAN;
  v_can_update BOOLEAN;
  v_has_mutex BOOLEAN;
BEGIN
  SELECT pg_catalog.pg_get_functiondef(p.oid),
         pg_catalog.pg_get_userbyid(p.proowner),
         p.prosecdef,
         COALESCE(array_to_string(p.proconfig,','),'')
    INTO v_definition,v_owner,v_security_definer,v_search_path
    FROM pg_catalog.pg_proc p
   WHERE p.oid='public.publish_timetable_version_unverified(bigint,bigint,bigint,bigint,date,text,bigint)'::regprocedure;

  v_lookup := substring(v_definition FROM position('FROM public.academic_years ay' IN v_definition));
  v_lookup := split_part(v_lookup, ';', 1);
  SELECT has_table_privilege('school_owner','public.academic_years','SELECT'),
         has_table_privilege('school_owner','public.academic_years','UPDATE'),
         position('school schedule write mutex must be acquired before publishing a timetable version' IN v_definition)>0
    INTO v_can_select,v_can_update,v_has_mutex;

  IF v_definition IS NULL
     OR position('FROM public.academic_years ay' IN v_definition)=0
     OR position('FOR SHARE' IN v_lookup)>0
     OR v_owner IS DISTINCT FROM 'school_owner'
     OR v_security_definer IS DISTINCT FROM TRUE
     OR v_search_path NOT LIKE '%search_path=pg_catalog, public, pg_temp%'
     OR NOT v_can_select
     OR v_can_update
     OR NOT v_has_mutex THEN
    RAISE EXCEPTION 'V182 publication writer assertion failed (owner=%, security_definer=%, search_path=%, select=%, update=%, academic_lookup=%, academic_lock=%, mutex=%)',
      v_owner,v_security_definer,v_search_path,v_can_select,v_can_update,
      position('FROM public.academic_years ay' IN v_definition)>0,
      position('FOR SHARE' IN v_lookup)>0,v_has_mutex;
  END IF;
END;
$v182_assert$;

COMMENT ON FUNCTION public.publish_timetable_version_unverified(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT) IS
'Internal signed-publication append implementation. Preserves V176 immutable publication episodes and reads academic-year metadata without row locking; the school schedule-write mutex serializes publication appends and school_owner retains SELECT-only access to academic_years.';
