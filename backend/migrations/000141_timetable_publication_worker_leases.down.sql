-- V141 rollback: restore V140 claim behavior and remove worker lease helpers.
DO $v141_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V141 rollback must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v141_owner_check$;

DROP FUNCTION IF EXISTS public.retry_timetable_publication_schedule(BIGINT,UUID,TEXT);
DROP FUNCTION IF EXISTS public.renew_timetable_publication_schedule_lease(BIGINT,UUID);

CREATE OR REPLACE FUNCTION public.claim_due_timetable_publication_schedules(p_limit INTEGER DEFAULT 10)
RETURNS SETOF public.timetable_publication_schedules
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v141_restore_claim$
BEGIN
  IF p_limit IS NULL OR p_limit<1 OR p_limit>50 THEN
    RAISE EXCEPTION 'invalid timetable publication claim limit' USING ERRCODE='22023';
  END IF;
  RETURN QUERY
  WITH due AS (
    SELECT s.id
      FROM public.timetable_publication_schedules s
      JOIN public.schools school ON school.id=s.school_id
     WHERE (
       (s.status='scheduled' AND (statement_timestamp() AT TIME ZONE school.timezone)::DATE>=s.effective_from)
       OR (s.status='processing' AND s.lease_expires_at<statement_timestamp())
     )
     ORDER BY s.effective_from,s.id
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
$ v141_restore_claim$;

ALTER TABLE public.timetable_publication_schedules DROP COLUMN next_attempt_at;
