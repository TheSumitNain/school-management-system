-- V145: expose a narrow draft-only timetable-version metadata update.
-- Runtime receives EXECUTE only; all writes remain inside the owner-owned function.
DO $v145_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V145 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v145_owner_check$;

CREATE OR REPLACE FUNCTION public.update_timetable_version_draft(
  p_actor_principal_id BIGINT,
  p_school_id BIGINT,
  p_academic_year_id BIGINT,
  p_timetable_version_id BIGINT,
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
AS $v145_update$
DECLARE
  v_lock_key BIGINT;
  v_database_oid OID;
  v_version public.timetable_versions%ROWTYPE;
BEGIN
  IF p_actor_principal_id IS NULL OR p_actor_principal_id <= 0
     OR p_school_id IS NULL OR p_school_id <= 0
     OR p_academic_year_id IS NULL OR p_academic_year_id <= 0
     OR p_timetable_version_id IS NULL OR p_timetable_version_id <= 0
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
    RAISE EXCEPTION 'school schedule write mutex must be acquired before updating a timetable version'
      USING ERRCODE = '55000';
  END IF;

  SELECT v.* INTO v_version
    FROM public.timetable_versions v
   WHERE v.id = p_timetable_version_id
     AND v.school_id = p_school_id
     AND v.academic_year_id = p_academic_year_id
   FOR UPDATE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'timetable version not found' USING ERRCODE = 'P0002';
  END IF;
  IF v_version.status <> 'draft' THEN
    RAISE EXCEPTION 'only draft timetable versions can be edited; published versions are immutable'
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

  UPDATE public.timetable_versions
     SET scope_type = p_scope_type,
         section_id = p_section_id,
         day_scope_type = p_day_scope_type,
         weekday_mask = p_weekday_mask,
         priority = p_priority,
         name = btrim(p_name),
         updated_by_principal_id = p_actor_principal_id,
         updated_at = pg_catalog.now()
   WHERE id = p_timetable_version_id
     AND school_id = p_school_id
     AND academic_year_id = p_academic_year_id
     AND status = 'draft'
  RETURNING * INTO v_version;

  INSERT INTO public.audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
  VALUES(p_actor_principal_id,p_school_id,'school.timetable.version.updated','timetable_version',v_version.id::TEXT,'success',
         jsonb_build_object('name',v_version.name,'scope_type',v_version.scope_type,
                            'section_id',v_version.section_id,'day_scope_type',v_version.day_scope_type,
                            'weekday_mask',v_version.weekday_mask,'priority',v_version.priority));

  RETURN NEXT v_version;
  RETURN;
END;
$v145_update$;

ALTER FUNCTION public.update_timetable_version_draft(BIGINT,BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT) OWNER TO school_owner;
ALTER FUNCTION public.update_timetable_version_draft(BIGINT,BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT) SECURITY DEFINER;
ALTER FUNCTION public.update_timetable_version_draft(BIGINT,BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT) SET search_path = pg_catalog, public;
REVOKE ALL ON FUNCTION public.update_timetable_version_draft(BIGINT,BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT) FROM PUBLIC;

DO $v145_runtime_grants$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'school_runtime') THEN
    GRANT EXECUTE ON FUNCTION public.update_timetable_version_draft(BIGINT,BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT) TO school_runtime;
  END IF;
END;
$v145_runtime_grants$;

DO $v145_assert$
DECLARE
  v_owner_ok BOOLEAN;
BEGIN
  SELECT p.prosecdef
         AND pg_catalog.pg_get_userbyid(p.proowner) = 'school_owner'
         AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%'
    INTO v_owner_ok
    FROM pg_catalog.pg_proc p
    JOIN pg_catalog.pg_namespace n ON n.oid=p.pronamespace
   WHERE n.nspname='public'
     AND p.proname='update_timetable_version_draft'
     AND pg_catalog.pg_get_function_identity_arguments(p.oid) =
         'p_actor_principal_id bigint, p_school_id bigint, p_academic_year_id bigint, p_timetable_version_id bigint, p_scope_type text, p_section_id bigint, p_day_scope_type text, p_weekday_mask smallint, p_priority integer, p_name text';
  IF NOT COALESCE(v_owner_ok,FALSE) THEN
    RAISE EXCEPTION 'V145 draft update function must be school_owner SECURITY DEFINER with fixed search_path';
  END IF;
  IF EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname='school_runtime') THEN
    IF NOT has_function_privilege('school_runtime',
      'public.update_timetable_version_draft(bigint,bigint,bigint,bigint,text,bigint,text,smallint,integer,text)','EXECUTE') THEN
      RAISE EXCEPTION 'V145 school_runtime EXECUTE grant is missing';
    END IF;
    IF has_table_privilege('school_runtime','public.timetable_versions','UPDATE') THEN
      RAISE EXCEPTION 'V145 must not grant direct timetable_versions UPDATE to school_runtime';
    END IF;
  END IF;
END;
$v145_assert$;

COMMENT ON FUNCTION public.update_timetable_version_draft(BIGINT,BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT) IS
'Draft-only timetable version metadata update. Requires the school schedule mutex, preserves published-version immutability, and audits the change; runtime receives EXECUTE only.';
