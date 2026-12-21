-- V151 rollback: remove only the school-wide publication scope guard.
DO $v151_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V151 rollback must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v151_owner_check$;

DROP TRIGGER IF EXISTS trg_guard_school_wide_timetable_publication ON public.timetable_publications;
DROP FUNCTION IF EXISTS public.guard_school_wide_timetable_publication();


-- Restore V144's scope/day-chain ordering when rolling V151 back.
CREATE OR REPLACE FUNCTION public.claim_due_timetable_publication_schedules(p_limit INTEGER DEFAULT 10)
RETURNS SETOF public.timetable_publication_schedules
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v144_claim_restore$
BEGIN
  IF p_limit IS NULL OR p_limit<1 OR p_limit>50 THEN
    RAISE EXCEPTION 'invalid timetable publication claim limit' USING ERRCODE='22023';
  END IF;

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
       AND NOT EXISTS (
         SELECT 1
           FROM public.timetable_publication_schedules prior
           JOIN public.timetable_versions prior_version
             ON prior_version.id=prior.timetable_version_id
            AND prior_version.school_id=prior.school_id
            AND prior_version.academic_year_id=prior.academic_year_id
           JOIN public.timetable_versions current_version
             ON current_version.id=s.timetable_version_id
            AND current_version.school_id=s.school_id
            AND current_version.academic_year_id=s.academic_year_id
          WHERE prior.school_id=s.school_id
            AND prior.academic_year_id=s.academic_year_id
            AND prior.status IN ('scheduled','processing')
            AND prior.id<>s.id
            AND (prior.effective_from,prior.id)<(s.effective_from,s.id)
            AND prior_version.scope_type=current_version.scope_type
            AND prior_version.section_id IS NOT DISTINCT FROM current_version.section_id
            AND prior_version.day_scope_type=current_version.day_scope_type
            AND prior_version.weekday_mask=current_version.weekday_mask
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
$v144_claim_restore$;

ALTER FUNCTION public.claim_due_timetable_publication_schedules(INTEGER) OWNER TO school_owner;
ALTER FUNCTION public.claim_due_timetable_publication_schedules(INTEGER) SECURITY DEFINER;
ALTER FUNCTION public.claim_due_timetable_publication_schedules(INTEGER) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.claim_due_timetable_publication_schedules(INTEGER) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.claim_due_timetable_publication_schedules(INTEGER) TO school_runtime;


