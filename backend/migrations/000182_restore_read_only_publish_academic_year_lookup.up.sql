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
BEGIN
  v_definition := pg_catalog.pg_get_functiondef(
    'public.publish_timetable_version_unverified(bigint,bigint,bigint,bigint,date,text,bigint)'::regprocedure
  );

  -- pg_get_functiondef indentation can differ between supported PostgreSQL
  -- minor versions. Match the exact academic-year predicate semantically,
  -- while leaving every other row lock and publication guard untouched.
  v_updated := regexp_replace(
    v_definition,
    E'(FROM public\\.academic_years ay\\s+WHERE ay\\.id=p_academic_year_id AND ay\\.school_id=p_school_id\\s+AND ay\\.status\\s*<>\\s*''closed'')\\s+FOR SHARE;',
    E'\\1;',
    'g'
  );
  IF v_updated=v_definition
     OR position('FROM public.academic_years ay' IN v_updated)=0
     OR position('FOR SHARE' IN split_part(
          substring(v_updated FROM position('FROM public.academic_years ay' IN v_updated)),
          'IF NOT FOUND',1
        ))>0 THEN
    RAISE EXCEPTION 'V182 could not safely restore the read-only academic-year lookup';
  END IF;

  EXECUTE v_updated;
END;
$v182_restore_read_only$;

DO $v182_assert$
DECLARE
  v_definition TEXT;
  v_lookup TEXT;
BEGIN
  SELECT pg_catalog.pg_get_functiondef(p.oid)
    INTO v_definition
    FROM pg_catalog.pg_proc p
   WHERE p.oid='public.publish_timetable_version_unverified(bigint,bigint,bigint,bigint,date,text,bigint)'::regprocedure
     AND p.prosecdef
     AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
     AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public, pg_temp%';

  v_lookup := substring(v_definition FROM position('FROM public.academic_years ay' IN v_definition));
  IF v_definition IS NULL
     OR position('FROM public.academic_years ay' IN v_definition)=0
     OR position('FOR SHARE' IN split_part(v_lookup,'IF NOT FOUND',1))>0
     OR NOT has_table_privilege('school_owner','public.academic_years','SELECT')
     OR has_table_privilege('school_owner','public.academic_years','UPDATE')
     OR position('school schedule write mutex must be acquired before publishing a timetable version' IN v_definition)=0 THEN
    RAISE EXCEPTION 'V182 publication writer read-only academic-year or security-boundary assertion failed';
  END IF;
END;
$v182_assert$;

COMMENT ON FUNCTION public.publish_timetable_version_unverified(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT) IS
'Internal signed-publication append implementation. Preserves V176 immutable publication episodes and reads academic-year metadata without row locking; the school schedule-write mutex serializes publication appends and school_owner retains SELECT-only access to academic_years.';
