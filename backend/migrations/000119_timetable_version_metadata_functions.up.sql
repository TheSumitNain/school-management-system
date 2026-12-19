-- V119: expose narrow SECURITY DEFINER entry points for version metadata.
-- The runtime role receives function EXECUTE, not direct table DML or sequence access.
DO $v119_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V119 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v119_owner_check$;

CREATE OR REPLACE FUNCTION public.list_timetable_versions(
  p_school_id BIGINT,
  p_academic_year_id BIGINT
)
RETURNS SETOF public.timetable_versions
LANGUAGE SQL
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $v119_list$
  SELECT v.*
    FROM public.timetable_versions v
   WHERE v.school_id = p_school_id
     AND v.academic_year_id = p_academic_year_id
   ORDER BY v.scope_type, v.scope_key, v.priority DESC, v.day_scope_type,
            v.weekday_mask, v.revision_number DESC, v.id DESC
$v119_list$;

ALTER FUNCTION public.list_timetable_versions(BIGINT, BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.list_timetable_versions(BIGINT, BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.list_timetable_versions(BIGINT, BIGINT) SET search_path = pg_catalog, public;
REVOKE ALL ON FUNCTION public.list_timetable_versions(BIGINT, BIGINT) FROM PUBLIC;

CREATE OR REPLACE FUNCTION public.create_timetable_version_draft(
  p_actor_principal_id BIGINT,
  p_school_id BIGINT,
  p_academic_year_id BIGINT,
  p_scope_type TEXT,
  p_section_id BIGINT,
  p_day_scope_type TEXT,
  p_weekday_mask SMALLINT,
  p_priority INTEGER,
  p_name TEXT
)
RETURNS SETOF public.timetable_versions
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $v119_create$
DECLARE
  v_lock_key BIGINT;
  v_database_oid OID;
  v_revision INTEGER;
  v_item public.timetable_versions%ROWTYPE;
BEGIN
  IF p_actor_principal_id IS NULL OR p_actor_principal_id <= 0
     OR p_school_id IS NULL OR p_school_id <= 0
     OR p_academic_year_id IS NULL OR p_academic_year_id <= 0
     OR p_name IS NULL OR length(btrim(p_name)) NOT BETWEEN 1 AND 120 THEN
    RAISE EXCEPTION 'invalid timetable version draft metadata' USING ERRCODE = '23514';
  END IF;

  v_lock_key := pg_catalog.hashtextextended('school-schedule-write:' || p_school_id::TEXT, 0);
  SELECT d.oid INTO v_database_oid
    FROM pg_catalog.pg_database d WHERE d.datname = pg_catalog.current_database();
  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_locks l
     WHERE l.locktype = 'advisory'
       AND l.pid = pg_catalog.pg_backend_pid()
       AND l.database = v_database_oid
       AND l.classid = ((v_lock_key >> 32) & 4294967295)::OID
       AND l.objid = (v_lock_key & 4294967295)::OID
       AND l.objsubid = 1 AND l.granted
  ) THEN
    RAISE EXCEPTION 'school schedule write mutex must be acquired before creating a timetable version'
      USING ERRCODE = '55000';
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM public.academic_years ay
     WHERE ay.id = p_academic_year_id
       AND ay.school_id = p_school_id
       AND ay.status <> 'closed'
  ) THEN
    RAISE EXCEPTION 'timetable academic year not found or closed' USING ERRCODE = '23503';
  END IF;

  IF p_scope_type = 'school_default' THEN
    IF p_section_id IS NOT NULL THEN
      RAISE EXCEPTION 'school-default timetable version cannot target a section' USING ERRCODE = '23514';
    END IF;
  ELSIF p_scope_type = 'section_override' THEN
    IF p_section_id IS NULL OR NOT EXISTS (
      SELECT 1 FROM public.sections s
       WHERE s.id = p_section_id AND s.school_id = p_school_id
         AND s.academic_year_id = p_academic_year_id
    ) THEN
      RAISE EXCEPTION 'section override timetable version requires a section in the same academic year'
        USING ERRCODE = '23503';
    END IF;
  ELSE
    RAISE EXCEPTION 'invalid timetable version scope' USING ERRCODE = '23514';
  END IF;

  IF (p_day_scope_type = 'all_week' AND p_weekday_mask <> 127)
     OR (p_day_scope_type = 'selected_weekdays' AND (p_weekday_mask < 1 OR p_weekday_mask > 126))
     OR p_day_scope_type NOT IN ('all_week','selected_weekdays') THEN
    RAISE EXCEPTION 'invalid timetable version weekday scope' USING ERRCODE = '23514';
  END IF;

  IF p_priority < -1000 OR p_priority > 1000 THEN
    RAISE EXCEPTION 'timetable version priority is outside the supported range' USING ERRCODE = '23514';
  END IF;

  SELECT COALESCE(MAX(v.revision_number),0)+1
    INTO v_revision
    FROM public.timetable_versions v
   WHERE v.school_id = p_school_id
     AND v.academic_year_id = p_academic_year_id
     AND v.scope_type = p_scope_type
     AND v.scope_key = COALESCE(p_section_id,0)
     AND v.day_scope_type = p_day_scope_type
     AND v.weekday_mask = p_weekday_mask;

  INSERT INTO public.timetable_versions
    (school_id,academic_year_id,scope_type,section_id,day_scope_type,weekday_mask,
     priority,name,revision_number,status,created_by_principal_id,updated_by_principal_id)
  VALUES
    (p_school_id,p_academic_year_id,p_scope_type,p_section_id,p_day_scope_type,p_weekday_mask,
     p_priority,btrim(p_name),v_revision,'draft',p_actor_principal_id,p_actor_principal_id)
  RETURNING * INTO v_item;

  INSERT INTO public.audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
  VALUES(p_actor_principal_id,p_school_id,'school.timetable.version.created','timetable_version',v_item.id::TEXT,'success',
         jsonb_build_object('name',v_item.name,'scope_type',v_item.scope_type,'section_id',v_item.section_id,
                            'day_scope_type',v_item.day_scope_type,'weekday_mask',v_item.weekday_mask,
                            'revision_number',v_item.revision_number));

  RETURN NEXT v_item;
  RETURN;
END;
$v119_create$;

ALTER FUNCTION public.create_timetable_version_draft(BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT) OWNER TO school_owner;
ALTER FUNCTION public.create_timetable_version_draft(BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT) SECURITY DEFINER;
ALTER FUNCTION public.create_timetable_version_draft(BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT) SET search_path = pg_catalog, public;
REVOKE ALL ON FUNCTION public.create_timetable_version_draft(BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT) FROM PUBLIC;

DO $v119_runtime_grants$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'school_runtime') THEN
    GRANT EXECUTE ON FUNCTION public.list_timetable_versions(BIGINT,BIGINT) TO school_runtime;
    GRANT EXECUTE ON FUNCTION public.create_timetable_version_draft(BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT) TO school_runtime;
  END IF;
END;
$v119_runtime_grants$;

DO $v119_assert$
DECLARE
  v_function_count INTEGER;
  v_runtime_list BOOLEAN := FALSE;
  v_runtime_create BOOLEAN := FALSE;
BEGIN
  SELECT count(*) INTO v_function_count
    FROM pg_catalog.pg_proc p
    JOIN pg_catalog.pg_namespace n ON n.oid=p.pronamespace
   WHERE n.nspname='public'
     AND p.proname IN ('list_timetable_versions','create_timetable_version_draft')
     AND p.prosecdef
     AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
     AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%';
  IF v_function_count <> 2 THEN
    RAISE EXCEPTION 'V119 expected two school_owner SECURITY DEFINER version functions; found %', v_function_count;
  END IF;

  IF EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname='school_runtime') THEN
    SELECT has_function_privilege('school_runtime','public.list_timetable_versions(bigint,bigint)','EXECUTE'),
           has_function_privilege('school_runtime','public.create_timetable_version_draft(bigint,bigint,bigint,text,bigint,text,smallint,integer,text)','EXECUTE')
      INTO v_runtime_list,v_runtime_create;
    IF NOT v_runtime_list OR NOT v_runtime_create THEN
      RAISE EXCEPTION 'V119 school_runtime version function grants are incomplete';
    END IF;
    IF has_table_privilege('school_runtime','public.timetable_versions','INSERT')
       OR has_table_privilege('school_runtime','public.timetable_versions','UPDATE')
       OR has_table_privilege('school_runtime','public.timetable_versions','DELETE') THEN
      RAISE EXCEPTION 'V119 must not grant direct timetable_versions DML to school_runtime';
    END IF;
  END IF;
END;
$v119_assert$;
