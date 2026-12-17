-- V123: controlled timing-set rename and display-order updates for draft versions.
DO $v123_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V123 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v123_owner_check$;

CREATE OR REPLACE FUNCTION public.update_timetable_timing_set(
  p_actor_principal_id BIGINT,
  p_school_id BIGINT,
  p_academic_year_id BIGINT,
  p_version_id BIGINT,
  p_timing_set_id BIGINT,
  p_name TEXT,
  p_sort_order INTEGER
)
RETURNS SETOF public.timetable_timing_sets
LANGUAGE plpgsql SECURITY DEFINER
SET search_path = pg_catalog, public
AS $v123_update_timing_set$
DECLARE
  v_lock_key BIGINT;
  v_database_oid OID;
  v_old_name TEXT;
  v_old_sort_order INTEGER;
  v_item public.timetable_timing_sets%ROWTYPE;
BEGIN
  IF p_actor_principal_id IS NULL OR p_actor_principal_id <= 0
     OR p_school_id IS NULL OR p_school_id <= 0
     OR p_academic_year_id IS NULL OR p_academic_year_id <= 0
     OR p_version_id IS NULL OR p_version_id <= 0
     OR p_timing_set_id IS NULL OR p_timing_set_id <= 0
     OR p_name IS NULL OR length(btrim(p_name)) NOT BETWEEN 1 AND 80
     OR p_sort_order IS NULL OR p_sort_order <= 0 THEN
    RAISE EXCEPTION 'invalid timetable timing set metadata' USING ERRCODE = '23514';
  END IF;

  v_lock_key := pg_catalog.hashtextextended('school-schedule-write:' || p_school_id::TEXT, 0);
  SELECT d.oid INTO v_database_oid FROM pg_catalog.pg_database d
   WHERE d.datname = pg_catalog.current_database();
  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_locks l
     WHERE l.locktype = 'advisory'
       AND l.pid = pg_catalog.pg_backend_pid()
       AND l.database = v_database_oid
       AND l.classid = ((v_lock_key >> 32) & 4294967295)::OID
       AND l.objid = (v_lock_key & 4294967295)::OID
       AND l.objsubid = 1 AND l.granted
  ) THEN
    RAISE EXCEPTION 'school schedule write mutex must be acquired before updating a timing set' USING ERRCODE = '55000';
  END IF;

  PERFORM 1 FROM public.timetable_versions v
   WHERE v.id = p_version_id AND v.school_id = p_school_id
     AND v.academic_year_id = p_academic_year_id AND v.status = 'draft'
   FOR UPDATE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'draft timetable version not found' USING ERRCODE = '23503';
  END IF;

  SELECT ts.name, ts.sort_order INTO v_old_name, v_old_sort_order
    FROM public.timetable_timing_sets ts
   WHERE ts.id = p_timing_set_id AND ts.school_id = p_school_id
     AND ts.academic_year_id = p_academic_year_id
     AND ts.timetable_version_id = p_version_id
   FOR UPDATE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'timing set does not belong to the requested draft version' USING ERRCODE = '23503';
  END IF;

  UPDATE public.timetable_timing_sets
     SET name = btrim(p_name), sort_order = p_sort_order
   WHERE id = p_timing_set_id AND school_id = p_school_id
     AND academic_year_id = p_academic_year_id
     AND timetable_version_id = p_version_id
  RETURNING * INTO v_item;

  INSERT INTO public.audit_events(actor_principal_id, school_id, action, resource_type, resource_id, outcome, metadata)
  VALUES (p_actor_principal_id, p_school_id, 'school.timetable.timing_set.updated',
          'timetable_timing_set', v_item.id::TEXT, 'success',
          jsonb_build_object('version_id', p_version_id,
            'old_name', v_old_name, 'name', v_item.name,
            'old_sort_order', v_old_sort_order, 'sort_order', v_item.sort_order));
  RETURN NEXT v_item;
  RETURN;
END;
$v123_update_timing_set$;

ALTER FUNCTION public.update_timetable_timing_set(BIGINT,BIGINT,BIGINT,BIGINT,BIGINT,TEXT,INTEGER) OWNER TO school_owner;
ALTER FUNCTION public.update_timetable_timing_set(BIGINT,BIGINT,BIGINT,BIGINT,BIGINT,TEXT,INTEGER) SECURITY DEFINER;
ALTER FUNCTION public.update_timetable_timing_set(BIGINT,BIGINT,BIGINT,BIGINT,BIGINT,TEXT,INTEGER) SET search_path = pg_catalog, public;
REVOKE ALL ON FUNCTION public.update_timetable_timing_set(BIGINT,BIGINT,BIGINT,BIGINT,BIGINT,TEXT,INTEGER) FROM PUBLIC;
DO $v123_grants$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'school_runtime') THEN
    GRANT EXECUTE ON FUNCTION public.update_timetable_timing_set(BIGINT,BIGINT,BIGINT,BIGINT,BIGINT,TEXT,INTEGER) TO school_runtime;
    IF has_table_privilege('school_runtime','public.timetable_timing_sets','UPDATE') THEN
      RAISE EXCEPTION 'V123 must not grant direct runtime UPDATE on timetable timing sets';
    END IF;
  END IF;
END;
$v123_grants$;

DO $v123_assert$
DECLARE v_ok BOOLEAN;
BEGIN
  SELECT p.prosecdef
         AND pg_catalog.pg_get_userbyid(p.proowner) = 'school_owner'
         AND COALESCE(array_to_string(p.proconfig, ','), '') LIKE '%search_path=pg_catalog, public%'
    INTO v_ok
    FROM pg_catalog.pg_proc p
   WHERE p.oid = 'public.update_timetable_timing_set(bigint,bigint,bigint,bigint,bigint,text,integer)'::regprocedure;
  IF NOT COALESCE(v_ok, FALSE) THEN
    RAISE EXCEPTION 'V123 timing-set update function owner/security configuration is invalid';
  END IF;
  IF EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'school_runtime')
     AND NOT has_function_privilege('school_runtime',
       'public.update_timetable_timing_set(bigint,bigint,bigint,bigint,bigint,text,integer)', 'EXECUTE') THEN
    RAISE EXCEPTION 'V123 school_runtime must receive EXECUTE on timing-set update function';
  END IF;
END;
$v123_assert$;

COMMENT ON FUNCTION public.update_timetable_timing_set(BIGINT,BIGINT,BIGINT,BIGINT,BIGINT,TEXT,INTEGER) IS
'Renames and reorders a timing set only within its same-school/year draft version. Requires the school timezone lock and shared schedule mutex; runtime EXECUTE only.';
