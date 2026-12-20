-- V141: renewable publication leases and bounded transient retry scheduling.
DO $v141_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V141 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v141_owner_check$;

ALTER TABLE public.timetable_publication_schedules
  ADD COLUMN next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp();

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

CREATE OR REPLACE FUNCTION public.renew_timetable_publication_schedule_lease(
  p_schedule_id BIGINT,p_lease_token UUID
)
RETURNS BOOLEAN
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v141_renew$
DECLARE v_updated INTEGER;
BEGIN
  UPDATE public.timetable_publication_schedules
     SET lease_expires_at=statement_timestamp()+INTERVAL '2 minutes',
         updated_at=statement_timestamp()
   WHERE id=p_schedule_id AND status='processing' AND lease_token=p_lease_token
     AND lease_expires_at>statement_timestamp();
  GET DIAGNOSTICS v_updated=ROW_COUNT;
  RETURN v_updated=1;
END;
$v141_renew$;

CREATE OR REPLACE FUNCTION public.retry_timetable_publication_schedule(
  p_schedule_id BIGINT,p_lease_token UUID,p_error TEXT
)
RETURNS BOOLEAN
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v141_retry$
DECLARE v_updated INTEGER;
BEGIN
  IF p_error IS NULL OR length(btrim(p_error))=0 THEN
    RAISE EXCEPTION 'publication retry reason is required' USING ERRCODE='23514';
  END IF;
  UPDATE public.timetable_publication_schedules
     SET status=CASE WHEN attempts>=8 THEN 'failed' ELSE 'scheduled' END,
         last_error=left(btrim(p_error),2000),
         next_attempt_at=CASE WHEN attempts>=8 THEN next_attempt_at
           ELSE statement_timestamp()+make_interval(secs=>LEAST(3600,15.0*power(2.0,LEAST(attempts-1,8)))) END,
         lease_token=NULL,lease_expires_at=NULL,
         completed_at=CASE WHEN attempts>=8 THEN statement_timestamp() ELSE NULL END,
         updated_at=statement_timestamp()
   WHERE id=p_schedule_id AND status='processing' AND lease_token=p_lease_token
     AND lease_expires_at>statement_timestamp();
  GET DIAGNOSTICS v_updated=ROW_COUNT;
  RETURN v_updated=1;
END;
$v141_retry$;

DO $v141_secure_functions$
DECLARE fn RECORD;
BEGIN
  FOR fn IN SELECT * FROM (VALUES
    ('claim_due_timetable_publication_schedules(INTEGER)'),
    ('renew_timetable_publication_schedule_lease(BIGINT,UUID)'),
    ('retry_timetable_publication_schedule(BIGINT,UUID,TEXT)')
  ) AS f(signature)
  LOOP
    EXECUTE format('ALTER FUNCTION public.%s OWNER TO school_owner',fn.signature);
    EXECUTE format('REVOKE ALL ON FUNCTION public.%s FROM PUBLIC',fn.signature);
  END LOOP;
  IF EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname='school_runtime') THEN
    GRANT EXECUTE ON FUNCTION public.claim_due_timetable_publication_schedules(INTEGER) TO school_runtime;
    GRANT EXECUTE ON FUNCTION public.renew_timetable_publication_schedule_lease(BIGINT,UUID) TO school_runtime;
    GRANT EXECUTE ON FUNCTION public.retry_timetable_publication_schedule(BIGINT,UUID,TEXT) TO school_runtime;
  END IF;
END;
$v141_secure_functions$;

DO $v141_assert$
DECLARE v_count INTEGER;
BEGIN
  SELECT count(*) INTO v_count
    FROM pg_catalog.pg_proc p
    JOIN pg_catalog.pg_namespace n ON n.oid=p.pronamespace
   WHERE n.nspname='public'
     AND p.proname IN ('claim_due_timetable_publication_schedules',
       'renew_timetable_publication_schedule_lease','retry_timetable_publication_schedule')
     AND p.prosecdef AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
     AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%';
  IF v_count<>3 THEN RAISE EXCEPTION 'V141 expected three owner-controlled worker functions; found %',v_count; END IF;
  IF EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname='school_runtime')
     AND (has_table_privilege('school_runtime','public.timetable_publication_schedules','SELECT')
       OR has_table_privilege('school_runtime','public.timetable_publication_schedules','INSERT')
       OR has_table_privilege('school_runtime','public.timetable_publication_schedules','UPDATE')
       OR has_table_privilege('school_runtime','public.timetable_publication_schedules','DELETE')) THEN
    RAISE EXCEPTION 'V141 must not grant direct schedule-table access to school_runtime';
  END IF;
END;
$v141_assert$;
