-- V166: keep timetable removal audit writes inside the narrowly scoped SECURITY DEFINER boundary.
DO $v166_owner_check$ BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V166 must run as school_owner; current_user=%', current_user;
  END IF;
END; $v166_owner_check$;

CREATE FUNCTION public.delete_school_timetable_version_with_audit(
  p_actor_principal_id BIGINT,
  p_school_id BIGINT,
  p_timetable_version_id BIGINT
)
RETURNS BOOLEAN
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $v166_delete_audited$
DECLARE
  v_status TEXT;
  v_deleted BOOLEAN;
  v_action TEXT;
BEGIN
  SELECT v.status INTO v_status
    FROM public.timetable_versions v
   WHERE v.id = p_timetable_version_id
     AND v.school_id = p_school_id
   FOR UPDATE;

  IF NOT FOUND THEN
    RETURN FALSE;
  END IF;

  v_deleted := public.delete_school_timetable_version(
    p_actor_principal_id, p_school_id, p_timetable_version_id
  );
  IF NOT v_deleted THEN
    RETURN FALSE;
  END IF;

  v_action := CASE WHEN v_status = 'published'
    THEN 'school.timetable.version.archived'
    ELSE 'school.timetable.version.deleted'
  END;

  INSERT INTO public.audit_events
    (actor_principal_id, school_id, action, resource_type, resource_id, outcome, metadata)
  VALUES
    (p_actor_principal_id, p_school_id, v_action, 'timetable_version',
     p_timetable_version_id::TEXT, 'success',
     jsonb_build_object('timetable_version_id', p_timetable_version_id));

  RETURN TRUE;
END;
$v166_delete_audited$;

ALTER FUNCTION public.delete_school_timetable_version_with_audit(BIGINT, BIGINT, BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.delete_school_timetable_version_with_audit(BIGINT, BIGINT, BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.delete_school_timetable_version_with_audit(BIGINT, BIGINT, BIGINT) SET search_path = pg_catalog, public;
REVOKE ALL ON FUNCTION public.delete_school_timetable_version_with_audit(BIGINT, BIGINT, BIGINT) FROM PUBLIC, school_timetable_publisher;
GRANT EXECUTE ON FUNCTION public.delete_school_timetable_version_with_audit(BIGINT, BIGINT, BIGINT) TO school_runtime;

DO $v166_assert$ BEGIN
  IF NOT has_function_privilege('school_runtime',
       'public.delete_school_timetable_version_with_audit(bigint,bigint,bigint)', 'EXECUTE')
     OR has_function_privilege('school_timetable_publisher',
       'public.delete_school_timetable_version_with_audit(bigint,bigint,bigint)', 'EXECUTE')
     OR (SELECT p.prosecdef AND pg_catalog.pg_get_userbyid(p.proowner) = 'school_owner'
           FROM pg_catalog.pg_proc p
          WHERE p.oid = 'public.delete_school_timetable_version_with_audit(bigint,bigint,bigint)'::regprocedure) IS DISTINCT FROM TRUE
  THEN
    RAISE EXCEPTION 'V166 timetable removal audit security boundary is invalid';
  END IF;
END; $v166_assert$;
