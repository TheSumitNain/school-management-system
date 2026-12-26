-- V158 rollback restores V156 acknowledgement semantics.
DO $v158_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V158 rollback must run as school_owner; current_user=%',current_user;
  END IF;
END;
$v158_owner_check$;

CREATE OR REPLACE FUNCTION public.acknowledge_timetable_publication_alert(
  p_actor_principal_id BIGINT,p_school_id BIGINT,p_alert_id BIGINT
)
RETURNS BOOLEAN
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v158_ack_rollback$
DECLARE v_updated INTEGER;
BEGIN
  IF p_actor_principal_id IS NULL OR p_actor_principal_id<=0 OR p_school_id IS NULL OR p_school_id<=0 OR p_alert_id IS NULL OR p_alert_id<=0 THEN
    RAISE EXCEPTION 'invalid timetable publication alert acknowledgement input' USING ERRCODE='23514';
  END IF;
  IF NOT EXISTS (
    SELECT 1
      FROM public.auth_principals ap
      JOIN public.users u ON u.principal_id=ap.id
      JOIN public.schools s ON s.id=u.school_id
     WHERE ap.id=p_actor_principal_id AND ap.principal_type='staff' AND ap.status='active'
       AND u.school_id=p_school_id AND u.status='active' AND s.status='active'
  ) THEN
    RAISE EXCEPTION 'timetable publication alert actor is not an active staff principal in this school' USING ERRCODE='42501';
  END IF;
  UPDATE public.timetable_publication_alerts
     SET acknowledged_at=statement_timestamp()
   WHERE id=p_alert_id AND school_id=p_school_id AND acknowledged_at IS NULL;
  GET DIAGNOSTICS v_updated=ROW_COUNT;
  RETURN v_updated=1;
END;
$v158_ack_rollback$;

ALTER FUNCTION public.acknowledge_timetable_publication_alert(BIGINT,BIGINT,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.acknowledge_timetable_publication_alert(BIGINT,BIGINT,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.acknowledge_timetable_publication_alert(BIGINT,BIGINT,BIGINT) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.acknowledge_timetable_publication_alert(BIGINT,BIGINT,BIGINT) FROM PUBLIC,school_timetable_publisher;
GRANT EXECUTE ON FUNCTION public.acknowledge_timetable_publication_alert(BIGINT,BIGINT,BIGINT) TO school_runtime;
