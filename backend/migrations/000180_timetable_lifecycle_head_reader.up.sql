-- V180: expose the current lifecycle-chain head to the restricted publisher connection.
DO $v180_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V180 must run as school_owner; current_user=%',current_user;
  END IF;
END;
$v180_owner_check$;

CREATE FUNCTION public.read_timetable_publication_lifecycle_head(
  p_school_id BIGINT
)
RETURNS TABLE(lifecycle_head_id BIGINT)
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v180_lifecycle_head$
BEGIN
  IF p_school_id IS NULL OR p_school_id<=0 THEN
    RAISE EXCEPTION 'invalid timetable lifecycle head input' USING ERRCODE='23514';
  END IF;

  RETURN QUERY
  SELECT event.id
    FROM public.timetable_publication_lifecycle_events event
   WHERE event.school_id=p_school_id
     AND NOT EXISTS (
       SELECT 1
         FROM public.timetable_publication_lifecycle_events successor
        WHERE successor.school_id=event.school_id
          AND successor.predecessor_event_id=event.id
     );
END;
$v180_lifecycle_head$;

ALTER FUNCTION public.read_timetable_publication_lifecycle_head(BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.read_timetable_publication_lifecycle_head(BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.read_timetable_publication_lifecycle_head(BIGINT) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.read_timetable_publication_lifecycle_head(BIGINT) FROM PUBLIC,school_runtime,school_timetable_publisher;
GRANT EXECUTE ON FUNCTION public.read_timetable_publication_lifecycle_head(BIGINT) TO school_timetable_publisher;

DO $v180_assert$
DECLARE
  v_function_ok BOOLEAN;
BEGIN
  SELECT p.prosecdef
         AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
         AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%'
    INTO v_function_ok
    FROM pg_catalog.pg_proc p
   WHERE p.oid='public.read_timetable_publication_lifecycle_head(bigint)'::regprocedure;

  IF v_function_ok IS DISTINCT FROM TRUE
     OR NOT has_function_privilege('school_timetable_publisher',
          'public.read_timetable_publication_lifecycle_head(bigint)','EXECUTE')
     OR has_function_privilege('school_runtime',
          'public.read_timetable_publication_lifecycle_head(bigint)','EXECUTE')
     OR EXISTS (
       SELECT 1
         FROM pg_catalog.pg_proc p,
              LATERAL pg_catalog.aclexplode(COALESCE(p.proacl,pg_catalog.acldefault('f',p.proowner))) acl
        WHERE p.oid='public.read_timetable_publication_lifecycle_head(bigint)'::regprocedure
          AND acl.grantee=0
          AND acl.privilege_type='EXECUTE'
     ) THEN
    RAISE EXCEPTION 'V180 timetable lifecycle head reader security boundary is invalid';
  END IF;
END;
$v180_assert$;
