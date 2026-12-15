-- V122: narrow runtime entry points for draft timing-set and weekday configuration.
DO $v122_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V122 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v122_owner_check$;

CREATE OR REPLACE FUNCTION public.list_timetable_timing_sets(p_school_id BIGINT,p_academic_year_id BIGINT,p_version_id BIGINT)
RETURNS SETOF public.timetable_timing_sets
LANGUAGE SQL SECURITY DEFINER
SET search_path = pg_catalog, public
AS $v122_list_sets$
  SELECT ts.* FROM public.timetable_timing_sets ts
   WHERE ts.school_id=p_school_id AND ts.academic_year_id=p_academic_year_id
     AND ts.timetable_version_id=p_version_id
   ORDER BY ts.sort_order,ts.id
$v122_list_sets$;

CREATE OR REPLACE FUNCTION public.list_timetable_version_weekdays(p_school_id BIGINT,p_academic_year_id BIGINT,p_version_id BIGINT)
RETURNS SETOF public.timetable_version_weekdays
LANGUAGE SQL SECURITY DEFINER
SET search_path = pg_catalog, public
AS $v122_list_days$
  SELECT wd.* FROM public.timetable_version_weekdays wd
   WHERE wd.school_id=p_school_id AND wd.academic_year_id=p_academic_year_id
     AND wd.timetable_version_id=p_version_id
   ORDER BY wd.iso_weekday
$v122_list_days$;

CREATE OR REPLACE FUNCTION public.create_timetable_timing_set(
  p_actor_principal_id BIGINT,p_school_id BIGINT,p_academic_year_id BIGINT,
  p_version_id BIGINT,p_name TEXT,p_sort_order INTEGER
)
RETURNS SETOF public.timetable_timing_sets
LANGUAGE plpgsql SECURITY DEFINER
SET search_path = pg_catalog, public
AS $v122_create_set$
DECLARE
  v_lock_key BIGINT; v_database_oid OID; v_item public.timetable_timing_sets%ROWTYPE;
BEGIN
  IF p_actor_principal_id IS NULL OR p_actor_principal_id<=0 OR p_school_id IS NULL OR p_school_id<=0
     OR p_academic_year_id IS NULL OR p_academic_year_id<=0 OR p_version_id IS NULL OR p_version_id<=0
     OR p_name IS NULL OR length(btrim(p_name)) NOT BETWEEN 1 AND 80
     OR p_sort_order IS NULL OR p_sort_order<=0 THEN
    RAISE EXCEPTION 'invalid timetable timing set metadata' USING ERRCODE='23514';
  END IF;
  v_lock_key:=pg_catalog.hashtextextended('school-schedule-write:'||p_school_id::TEXT,0);
  SELECT d.oid INTO v_database_oid FROM pg_catalog.pg_database d WHERE d.datname=pg_catalog.current_database();
  IF NOT EXISTS(SELECT 1 FROM pg_catalog.pg_locks l WHERE l.locktype='advisory'
    AND l.pid=pg_catalog.pg_backend_pid() AND l.database=v_database_oid
    AND l.classid=((v_lock_key>>32)&4294967295)::OID AND l.objid=(v_lock_key&4294967295)::OID
    AND l.objsubid=1 AND l.granted) THEN
    RAISE EXCEPTION 'school schedule write mutex must be acquired before creating a timing set' USING ERRCODE='55000';
  END IF;
  PERFORM 1 FROM public.timetable_versions v
   WHERE v.id=p_version_id AND v.school_id=p_school_id AND v.academic_year_id=p_academic_year_id
     AND v.status='draft' FOR UPDATE;
  IF NOT FOUND THEN RAISE EXCEPTION 'draft timetable version not found' USING ERRCODE='23503'; END IF;
  INSERT INTO public.timetable_timing_sets(school_id,academic_year_id,timetable_version_id,name,sort_order,created_by_principal_id)
  VALUES(p_school_id,p_academic_year_id,p_version_id,btrim(p_name),p_sort_order,p_actor_principal_id)
  RETURNING * INTO v_item;
  INSERT INTO public.audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
  VALUES(p_actor_principal_id,p_school_id,'school.timetable.timing_set.created','timetable_timing_set',v_item.id::TEXT,'success',
    jsonb_build_object('version_id',p_version_id,'name',v_item.name,'sort_order',v_item.sort_order));
  RETURN NEXT v_item; RETURN;
END;
$v122_create_set$;

CREATE OR REPLACE FUNCTION public.set_timetable_version_weekday(
  p_actor_principal_id BIGINT,p_school_id BIGINT,p_academic_year_id BIGINT,
  p_version_id BIGINT,p_iso_weekday SMALLINT,p_day_state TEXT,p_timing_set_id BIGINT
)
RETURNS SETOF public.timetable_version_weekdays
LANGUAGE plpgsql SECURITY DEFINER
SET search_path = pg_catalog, public
AS $v122_set_day$
DECLARE
  v_lock_key BIGINT; v_database_oid OID; v_mask SMALLINT;
  v_item public.timetable_version_weekdays%ROWTYPE;
BEGIN
  IF p_actor_principal_id IS NULL OR p_actor_principal_id<=0 OR p_school_id IS NULL OR p_school_id<=0
     OR p_academic_year_id IS NULL OR p_academic_year_id<=0 OR p_version_id IS NULL OR p_version_id<=0
     OR p_iso_weekday NOT BETWEEN 1 AND 7
     OR p_day_state NOT IN ('out_of_scope','needs_review','working','non_working') THEN
    RAISE EXCEPTION 'invalid timetable weekday state' USING ERRCODE='23514';
  END IF;
  v_lock_key:=pg_catalog.hashtextextended('school-schedule-write:'||p_school_id::TEXT,0);
  SELECT d.oid INTO v_database_oid FROM pg_catalog.pg_database d WHERE d.datname=pg_catalog.current_database();
  IF NOT EXISTS(SELECT 1 FROM pg_catalog.pg_locks l WHERE l.locktype='advisory'
    AND l.pid=pg_catalog.pg_backend_pid() AND l.database=v_database_oid
    AND l.classid=((v_lock_key>>32)&4294967295)::OID AND l.objid=(v_lock_key&4294967295)::OID
    AND l.objsubid=1 AND l.granted) THEN
    RAISE EXCEPTION 'school schedule write mutex must be acquired before changing a weekday' USING ERRCODE='55000';
  END IF;
  SELECT v.weekday_mask INTO v_mask FROM public.timetable_versions v
   WHERE v.id=p_version_id AND v.school_id=p_school_id AND v.academic_year_id=p_academic_year_id
     AND v.status='draft' FOR UPDATE;
  IF NOT FOUND THEN RAISE EXCEPTION 'draft timetable version not found' USING ERRCODE='23503'; END IF;
  IF ((v_mask::INTEGER & (1 << (p_iso_weekday-1)))<>0 AND p_day_state='out_of_scope')
     OR ((v_mask::INTEGER & (1 << (p_iso_weekday-1)))=0 AND p_day_state<>'out_of_scope') THEN
    RAISE EXCEPTION 'weekday state does not match the timetable version weekday scope' USING ERRCODE='23514';
  END IF;
  IF p_day_state='working' THEN
    IF p_timing_set_id IS NULL OR NOT EXISTS(SELECT 1 FROM public.timetable_timing_sets ts
      WHERE ts.id=p_timing_set_id AND ts.school_id=p_school_id AND ts.academic_year_id=p_academic_year_id
        AND ts.timetable_version_id=p_version_id) THEN
      RAISE EXCEPTION 'working weekday requires a timing set from the same timetable version' USING ERRCODE='23503';
    END IF;
  ELSIF p_timing_set_id IS NOT NULL THEN
    RAISE EXCEPTION 'only a working weekday may reference a timing set' USING ERRCODE='23514';
  END IF;
  UPDATE public.timetable_version_weekdays wd
     SET day_state=p_day_state,timing_set_id=p_timing_set_id,
         updated_by_principal_id=p_actor_principal_id,updated_at=statement_timestamp()
   WHERE wd.timetable_version_id=p_version_id AND wd.school_id=p_school_id
     AND wd.academic_year_id=p_academic_year_id AND wd.iso_weekday=p_iso_weekday
  RETURNING * INTO v_item;
  IF NOT FOUND THEN RAISE EXCEPTION 'weekday calendar row not found; create the version through the supported draft operation' USING ERRCODE='23503'; END IF;
  INSERT INTO public.audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
  VALUES(p_actor_principal_id,p_school_id,'school.timetable.weekday.updated','timetable_version_weekday',
    p_version_id::TEXT||':'||p_iso_weekday::TEXT,'success',
    jsonb_build_object('version_id',p_version_id,'iso_weekday',p_iso_weekday,'day_state',p_day_state,'timing_set_id',p_timing_set_id));
  RETURN NEXT v_item; RETURN;
END;
$v122_set_day$;

DO $v122_functions$
DECLARE f RECORD;
BEGIN
  FOR f IN SELECT * FROM (VALUES
    ('public.list_timetable_timing_sets(bigint,bigint,bigint)'::REGPROCEDURE),
    ('public.list_timetable_version_weekdays(bigint,bigint,bigint)'::REGPROCEDURE),
    ('public.create_timetable_timing_set(bigint,bigint,bigint,bigint,text,integer)'::REGPROCEDURE),
    ('public.set_timetable_version_weekday(bigint,bigint,bigint,bigint,smallint,text,bigint)'::REGPROCEDURE)
  ) AS x(oid)
  LOOP
    EXECUTE format('ALTER FUNCTION %s OWNER TO school_owner',f.oid);
    EXECUTE format('ALTER FUNCTION %s SECURITY DEFINER',f.oid);
    EXECUTE format('ALTER FUNCTION %s SET search_path = pg_catalog, public',f.oid);
    EXECUTE format('REVOKE ALL ON FUNCTION %s FROM PUBLIC',f.oid);
    IF EXISTS(SELECT 1 FROM pg_catalog.pg_roles WHERE rolname='school_runtime') THEN
      EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO school_runtime',f.oid);
    END IF;
  END LOOP;
END;
$v122_functions$;

DO $v122_assert$
DECLARE n INTEGER;
BEGIN
  SELECT count(*) INTO n FROM pg_catalog.pg_proc p
  WHERE p.oid IN (
    'public.list_timetable_timing_sets(bigint,bigint,bigint)'::regprocedure,
    'public.list_timetable_version_weekdays(bigint,bigint,bigint)'::regprocedure,
    'public.create_timetable_timing_set(bigint,bigint,bigint,bigint,text,integer)'::regprocedure,
    'public.set_timetable_version_weekday(bigint,bigint,bigint,bigint,smallint,text,bigint)'::regprocedure)
    AND p.prosecdef AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
    AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%';
  IF n<>4 THEN RAISE EXCEPTION 'V122 expected four secured timetable configuration functions; found %',n; END IF;
  IF EXISTS(SELECT 1 FROM pg_catalog.pg_roles WHERE rolname='school_runtime') AND (
    has_table_privilege('school_runtime','public.timetable_timing_sets','INSERT')
    OR has_table_privilege('school_runtime','public.timetable_timing_sets','UPDATE')
    OR has_table_privilege('school_runtime','public.timetable_version_weekdays','INSERT')
    OR has_table_privilege('school_runtime','public.timetable_version_weekdays','UPDATE')) THEN
    RAISE EXCEPTION 'V122 must not grant direct runtime DML on timetable configuration tables';
  END IF;
END;
$v122_assert$;

COMMENT ON FUNCTION public.create_timetable_timing_set(BIGINT,BIGINT,BIGINT,BIGINT,TEXT,INTEGER) IS
'Creates a timing set only for a same-school/year draft version. Requires the shared schedule mutex; runtime EXECUTE only.';
COMMENT ON FUNCTION public.set_timetable_version_weekday(BIGINT,BIGINT,BIGINT,BIGINT,SMALLINT,TEXT,BIGINT) IS
'Updates one explicit weekday of a draft version. Enforces weekday mask and same-version timing-set ownership; requires the shared schedule mutex.';
