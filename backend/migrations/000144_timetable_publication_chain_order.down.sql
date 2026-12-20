-- V144 rollback restores the V141 claim policy; only apply when no worker is running.
DO $v144_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V144 rollback must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v144_owner_check$;

CREATE OR REPLACE FUNCTION public.claim_due_timetable_publication_schedules(p_limit INTEGER DEFAULT 10)
RETURNS SETOF public.timetable_publication_schedules
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v141_claim$
BEGIN
  IF p_limit IS NULL OR p_limit<1 OR p_limit>50 THEN
    RAISE EXCEPTION 'invalid timetable publication claim limit' USING ERRCODE='22023';
  END IF;

  -- A worker may crash repeatedly without ever reaching the retry function.
  -- Expire those leases terminally instead of reclaiming them forever.
  UPDATE public.timetable_publication_schedules
     SET status='failed',
         last_error='Publication worker lease expired after the maximum number of attempts.',
         lease_token=NULL,lease_expires_at=NULL,
         completed_at=statement_timestamp(),updated_at=statement_timestamp()
   WHERE status='processing' AND lease_expires_at<statement_timestamp()
     AND attempts>=8;

  RETURN QUERY
  WITH due AS (
    SELECT s.id
      FROM public.timetable_publication_schedules s
      JOIN public.schools school ON school.id=s.school_id
     WHERE (
       (s.status='scheduled'
        AND s.next_attempt_at<=statement_timestamp()
        AND (statement_timestamp() AT TIME ZONE school.timezone)::DATE>=s.effective_from)
       OR (s.status='processing' AND s.lease_expires_at<statement_timestamp())
     )
     ORDER BY s.next_attempt_at,s.effective_from,s.id
     FOR UPDATE OF s SKIP LOCKED
     LIMIT p_limit
  )
  UPDATE public.timetable_publication_schedules s
     SET status='processing',attempts=s.attempts+1,
         lease_token=pg_catalog.gen_random_uuid(),
         lease_expires_at=statement_timestamp()+INTERVAL '2 minutes',
         updated_at=statement_timestamp()
    FROM due
   WHERE s.id=due.id
  RETURNING s.*;
END;
$v141_claim$;

ALTER FUNCTION public.claim_due_timetable_publication_schedules(INTEGER) OWNER TO school_owner;
REVOKE ALL ON FUNCTION public.claim_due_timetable_publication_schedules(INTEGER) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.claim_due_timetable_publication_schedules(INTEGER) TO school_runtime;
