-- V142: audited cancellation of scheduled (not currently processing) publications.
DO $v142_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V142 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v142_owner_check$;

CREATE OR REPLACE FUNCTION public.cancel_timetable_publication_schedule(
  p_actor_principal_id BIGINT,
  p_school_id BIGINT,
  p_schedule_id BIGINT
)
RETURNS BOOLEAN
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v142_cancel$
DECLARE
  v_updated INTEGER;
  v_version_id BIGINT;
  v_effective_from DATE;
BEGIN
  IF p_actor_principal_id IS NULL OR p_actor_principal_id<=0
     OR p_school_id IS NULL OR p_school_id<=0
     OR p_schedule_id IS NULL OR p_schedule_id<=0 THEN
    RAISE EXCEPTION 'invalid timetable publication cancellation input' USING ERRCODE='23514';
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM public.users u
     WHERE u.principal_id=p_actor_principal_id
       AND u.school_id=p_school_id
       AND u.status='active'
  ) THEN
    RAISE EXCEPTION 'timetable publication cancellation actor is not active in this school' USING ERRCODE='42501';
  END IF;

  UPDATE public.timetable_publication_schedules s
     SET status='cancelled',
         lease_token=NULL,
         lease_expires_at=NULL,
         completed_at=statement_timestamp(),
         updated_at=statement_timestamp()
   WHERE s.id=p_schedule_id
     AND s.school_id=p_school_id
     AND s.status='scheduled'
  RETURNING s.timetable_version_id,s.effective_from
       INTO v_version_id,v_effective_from;

  GET DIAGNOSTICS v_updated=ROW_COUNT;
  IF v_updated=1 THEN
    INSERT INTO public.audit_events(
      actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata
    ) VALUES (
      p_actor_principal_id,p_school_id,'school.timetable.publication.schedule_cancelled',
      'timetable_publication_schedule',p_schedule_id::TEXT,'success',
      jsonb_build_object(
        'timetable_version_id',v_version_id,
        'effective_from',v_effective_from,
        'cancellation_mode','scheduled_only'
      )
    );
  END IF;

  RETURN v_updated=1;
END;
$v142_cancel$;

ALTER FUNCTION public.cancel_timetable_publication_schedule(BIGINT,BIGINT,BIGINT) OWNER TO school_owner;
REVOKE ALL ON FUNCTION public.cancel_timetable_publication_schedule(BIGINT,BIGINT,BIGINT) FROM PUBLIC;
DO $v142_runtime_grant$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname='school_runtime') THEN
    GRANT EXECUTE ON FUNCTION public.cancel_timetable_publication_schedule(BIGINT,BIGINT,BIGINT) TO school_runtime;
    IF has_table_privilege('school_runtime','public.timetable_publication_schedules','SELECT')
       OR has_table_privilege('school_runtime','public.timetable_publication_schedules','INSERT')
       OR has_table_privilege('school_runtime','public.timetable_publication_schedules','UPDATE')
       OR has_table_privilege('school_runtime','public.timetable_publication_schedules','DELETE') THEN
      RAISE EXCEPTION 'V142 must not grant direct schedule-table access to school_runtime';
    END IF;
  END IF;
END;
$v142_runtime_grant$;

DO $v142_assert$
DECLARE v_owner TEXT; v_secure BOOLEAN; v_path TEXT;
BEGIN
  SELECT pg_catalog.pg_get_userbyid(p.proowner),p.prosecdef,
         COALESCE(array_to_string(p.proconfig,','),'')
    INTO v_owner,v_secure,v_path
    FROM pg_catalog.pg_proc p
    JOIN pg_catalog.pg_namespace n ON n.oid=p.pronamespace
   WHERE n.nspname='public'
     AND p.proname='cancel_timetable_publication_schedule'
     AND pg_catalog.pg_get_function_identity_arguments(p.oid)='p_actor_principal_id bigint, p_school_id bigint, p_schedule_id bigint';
  IF v_owner IS DISTINCT FROM 'school_owner' OR v_secure IS DISTINCT FROM TRUE
     OR v_path NOT LIKE '%search_path=pg_catalog, public%' THEN
    RAISE EXCEPTION 'V142 cancellation function security boundary is invalid';
  END IF;
END;
$v142_assert$;
