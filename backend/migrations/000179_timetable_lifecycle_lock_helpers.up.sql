-- V179: keep timetable lifecycle row locks inside narrow SECURITY DEFINER helpers.
DO $v179_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V179 must run as school_owner; current_user=%',current_user;
  END IF;
END;
$v179_owner_check$;

CREATE FUNCTION public.lock_timetable_version_for_lifecycle(
  p_school_id BIGINT,
  p_timetable_version_id BIGINT
)
RETURNS TABLE(status TEXT)
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v179_version_lock$
DECLARE
  v_status TEXT;
BEGIN
  IF p_school_id IS NULL OR p_school_id<=0
     OR p_timetable_version_id IS NULL OR p_timetable_version_id<=0 THEN
    RAISE EXCEPTION 'invalid timetable lifecycle lock input' USING ERRCODE='23514';
  END IF;

  SELECT version.status INTO v_status
    FROM public.timetable_versions version
   WHERE version.id=p_timetable_version_id
     AND version.school_id=p_school_id
   FOR UPDATE;

  IF NOT FOUND THEN
    RETURN;
  END IF;

  RETURN QUERY SELECT v_status;
END;
$v179_version_lock$;

CREATE FUNCTION public.lock_timetable_publication_for_withdrawal(
  p_school_id BIGINT,
  p_timetable_version_id BIGINT
)
RETURNS TABLE(publication_id BIGINT)
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v179_publication_lock$
DECLARE
  v_publication_id BIGINT;
BEGIN
  IF p_school_id IS NULL OR p_school_id<=0
     OR p_timetable_version_id IS NULL OR p_timetable_version_id<=0 THEN
    RAISE EXCEPTION 'invalid timetable withdrawal lock input' USING ERRCODE='23514';
  END IF;

  SELECT publication.id INTO v_publication_id
    FROM public.timetable_publications publication
    JOIN public.timetable_versions version
      ON version.id=publication.timetable_version_id
     AND version.school_id=publication.school_id
    JOIN public.timetable_publication_lifecycle_events published
      ON published.school_id=publication.school_id
     AND published.publication_id=publication.id
     AND published.event_type='published'
   WHERE publication.school_id=p_school_id
     AND publication.timetable_version_id=p_timetable_version_id
     AND version.status='published'
     AND NOT EXISTS (
       SELECT 1
         FROM public.timetable_publication_lifecycle_events withdrawn
        WHERE withdrawn.school_id=publication.school_id
          AND withdrawn.publication_id=publication.id
          AND withdrawn.event_type='withdrawn'
     )
   ORDER BY publication.id DESC
   LIMIT 1
   FOR UPDATE OF publication,version;

  IF NOT FOUND THEN
    RETURN;
  END IF;

  RETURN QUERY SELECT v_publication_id;
END;
$v179_publication_lock$;

ALTER FUNCTION public.lock_timetable_version_for_lifecycle(BIGINT,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.lock_timetable_version_for_lifecycle(BIGINT,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.lock_timetable_version_for_lifecycle(BIGINT,BIGINT) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.lock_timetable_version_for_lifecycle(BIGINT,BIGINT) FROM PUBLIC,school_runtime,school_timetable_publisher;
GRANT EXECUTE ON FUNCTION public.lock_timetable_version_for_lifecycle(BIGINT,BIGINT) TO school_timetable_publisher;

ALTER FUNCTION public.lock_timetable_publication_for_withdrawal(BIGINT,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.lock_timetable_publication_for_withdrawal(BIGINT,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.lock_timetable_publication_for_withdrawal(BIGINT,BIGINT) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.lock_timetable_publication_for_withdrawal(BIGINT,BIGINT) FROM PUBLIC,school_runtime,school_timetable_publisher;
GRANT EXECUTE ON FUNCTION public.lock_timetable_publication_for_withdrawal(BIGINT,BIGINT) TO school_timetable_publisher;

DO $v179_assert$
DECLARE
  v_version_lock_ok BOOLEAN;
  v_publication_lock_ok BOOLEAN;
BEGIN
  SELECT p.prosecdef AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
         AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%'
    INTO v_version_lock_ok
    FROM pg_catalog.pg_proc p
   WHERE p.oid='public.lock_timetable_version_for_lifecycle(bigint,bigint)'::regprocedure;

  SELECT p.prosecdef AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
         AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%'
    INTO v_publication_lock_ok
    FROM pg_catalog.pg_proc p
   WHERE p.oid='public.lock_timetable_publication_for_withdrawal(bigint,bigint)'::regprocedure;

  IF v_version_lock_ok IS DISTINCT FROM TRUE
     OR v_publication_lock_ok IS DISTINCT FROM TRUE
     OR NOT has_function_privilege('school_timetable_publisher',
          'public.lock_timetable_version_for_lifecycle(bigint,bigint)','EXECUTE')
     OR NOT has_function_privilege('school_timetable_publisher',
          'public.lock_timetable_publication_for_withdrawal(bigint,bigint)','EXECUTE')
     OR has_function_privilege('school_runtime',
          'public.lock_timetable_version_for_lifecycle(bigint,bigint)','EXECUTE')
     OR has_function_privilege('school_runtime',
          'public.lock_timetable_publication_for_withdrawal(bigint,bigint)','EXECUTE')
     OR EXISTS (
       SELECT 1
         FROM pg_catalog.pg_proc p,
              LATERAL pg_catalog.aclexplode(COALESCE(p.proacl,pg_catalog.acldefault('f',p.proowner))) acl
        WHERE p.oid IN (
          'public.lock_timetable_version_for_lifecycle(bigint,bigint)'::regprocedure,
          'public.lock_timetable_publication_for_withdrawal(bigint,bigint)'::regprocedure
        )
          AND acl.grantee=0
          AND acl.privilege_type='EXECUTE'
     ) THEN
    RAISE EXCEPTION 'V179 timetable lifecycle lock security boundary is invalid';
  END IF;
END;
$v179_assert$;
