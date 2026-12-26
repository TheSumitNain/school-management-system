-- V121: initialize an explicit seven-day review calendar atomically with each draft.
-- Weekdays inside the version scope start as needs_review; days outside a
-- selected-weekday scope are explicitly out_of_scope. No day is assumed closed.
DO $v121_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V121 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v121_owner_check$;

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
AS $v121_create$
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

  -- Seed exactly one row for each ISO weekday in the same transaction.
  -- Scope membership is derived from the bit mask, but an in-scope day is
  -- deliberately left unresolved until a user chooses working/non_working.
  INSERT INTO public.timetable_version_weekdays
    (school_id,academic_year_id,timetable_version_id,iso_weekday,day_state,updated_by_principal_id)
  SELECT p_school_id,p_academic_year_id,v_item.id,d,
         CASE WHEN (p_weekday_mask::INTEGER & (1 << (d - 1))) <> 0
              THEN 'needs_review' ELSE 'out_of_scope' END,
         p_actor_principal_id
    FROM generate_series(1,7) AS weekdays(d);

  INSERT INTO public.audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
  VALUES(p_actor_principal_id,p_school_id,'school.timetable.version.created','timetable_version',v_item.id::TEXT,'success',
         jsonb_build_object('name',v_item.name,'scope_type',v_item.scope_type,'section_id',v_item.section_id,
                            'day_scope_type',v_item.day_scope_type,'weekday_mask',v_item.weekday_mask,
                            'revision_number',v_item.revision_number,'weekday_calendar_initialized',true));

  RETURN NEXT v_item;
  RETURN;
END;
$v121_create$;

ALTER FUNCTION public.create_timetable_version_draft(BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT) OWNER TO school_owner;
ALTER FUNCTION public.create_timetable_version_draft(BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT) SECURITY DEFINER;
ALTER FUNCTION public.create_timetable_version_draft(BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT) SET search_path = pg_catalog, public;
REVOKE ALL ON FUNCTION public.create_timetable_version_draft(BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT) FROM PUBLIC;

DO $v121_grants$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'school_runtime') THEN
    GRANT EXECUTE ON FUNCTION public.create_timetable_version_draft(BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT) TO school_runtime;
  END IF;
END;
$v121_grants$;

DO $v121_assert$
DECLARE
  v_owner TEXT;
  v_security_definer BOOLEAN;
  v_search_path TEXT;
  v_runtime_execute BOOLEAN := FALSE;
BEGIN
  SELECT pg_catalog.pg_get_userbyid(p.proowner),p.prosecdef,
         COALESCE(array_to_string(p.proconfig,','),'')
    INTO v_owner,v_security_definer,v_search_path
    FROM pg_catalog.pg_proc p
    WHERE p.oid='public.create_timetable_version_draft(bigint,bigint,bigint,text,bigint,text,smallint,integer,text)'::regprocedure;
  IF v_owner IS DISTINCT FROM 'school_owner' OR NOT v_security_definer
     OR v_search_path NOT LIKE '%search_path=pg_catalog, public%' THEN
    RAISE EXCEPTION 'V121 draft creation function ownership/security configuration is invalid';
  END IF;
  IF EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname='school_runtime') THEN
    SELECT has_function_privilege('school_runtime',
      'public.create_timetable_version_draft(bigint,bigint,bigint,text,bigint,text,smallint,integer,text)','EXECUTE')
      INTO v_runtime_execute;
    IF NOT v_runtime_execute THEN
      RAISE EXCEPTION 'V121 school_runtime execute grant is missing';
    END IF;
    IF has_table_privilege('school_runtime','public.timetable_version_weekdays','INSERT')
       OR has_table_privilege('school_runtime','public.timetable_version_weekdays','UPDATE')
       OR has_table_privilege('school_runtime','public.timetable_version_weekdays','DELETE') THEN
      RAISE EXCEPTION 'V121 must not grant direct weekday table DML to school_runtime';
    END IF;
  END IF;
END;
$v121_assert$;

COMMENT ON FUNCTION public.create_timetable_version_draft(BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT) IS
'Creates a draft timetable version and its complete seven-row weekday review calendar atomically. In-scope weekdays start needs_review; excluded weekdays start out_of_scope. Caller must hold the school schedule mutex.';
