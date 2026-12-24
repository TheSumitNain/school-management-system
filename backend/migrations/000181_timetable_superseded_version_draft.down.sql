-- V181 rollback removes the automatic transition trigger and restores
-- the prior withdrawal assertion date rule. Existing superseded records stay
-- Draft: their publication history is immutable and must not be reactivated.
DO $v181_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V181 down must run as school_owner; current_user=%',current_user;
  END IF;
END;
$v181_owner_check$;

DROP TRIGGER IF EXISTS trg_draft_superseded_timetable_version
  ON public.timetable_publication_lifecycle_events;
DROP FUNCTION IF EXISTS public.draft_superseded_timetable_version();

DO $v181_withdraw_assertion_rollback$
DECLARE
  v_definition TEXT;
  v_updated TEXT;
BEGIN
  v_definition := pg_catalog.pg_get_functiondef(
    'public.consume_timetable_publication_withdrawal_assertion(text,bytea,bytea,timestamp with time zone,bytea,bigint,bigint,bigint,bigint,date,text,bigint)'::regprocedure
  );
  v_updated := replace(
    v_definition,
    'IF NOT FOUND OR p_effective_school_date<>GREATEST((statement_timestamp() AT TIME ZONE v_school_timezone)::DATE,v_publication_effective_from) THEN',
    'IF NOT FOUND OR p_effective_school_date<v_publication_effective_from THEN'
  );
  v_updated := replace(
    v_updated,
    'OR v_school_timezone IS NULL' || chr(10) || '     THEN',
    'OR v_school_timezone IS NULL' || chr(10) || '     OR p_effective_school_date<>(statement_timestamp() AT TIME ZONE v_school_timezone)::DATE THEN'
  );
  IF v_updated=v_definition
     OR position('p_effective_school_date<>GREATEST' IN v_updated)>0
     OR position('p_effective_school_date<>(statement_timestamp() AT TIME ZONE v_school_timezone)::DATE' IN v_updated)=0 THEN
    RAISE EXCEPTION 'V181 down could not safely restore the withdrawal assertion date rule';
  END IF;
  EXECUTE v_updated;
END;
$v181_withdraw_assertion_rollback$;
