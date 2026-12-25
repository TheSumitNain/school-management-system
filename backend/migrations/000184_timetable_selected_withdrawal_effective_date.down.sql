-- V184 down: restore the V181 exact max(today, source start) withdrawal date.
DO $v184_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V184 down must run as school_owner; current_user=%',current_user;
  END IF;
END;
$v184_owner_check$;

DO $v184_withdrawal_assertion$
DECLARE
  v_definition TEXT;
  v_updated TEXT;
BEGIN
  v_definition := pg_catalog.pg_get_functiondef(
    'public.consume_timetable_publication_withdrawal_assertion(text,bytea,bytea,timestamp with time zone,bytea,bigint,bigint,bigint,bigint,date,text,bigint)'::regprocedure
  );
  v_updated := replace(
    v_definition,
    'p_effective_school_date<GREATEST((statement_timestamp() AT TIME ZONE v_school_timezone)::DATE,v_publication_effective_from)',
    'p_effective_school_date<>GREATEST((statement_timestamp() AT TIME ZONE v_school_timezone)::DATE,v_publication_effective_from)'
  );
  IF v_updated=v_definition
     OR position('p_effective_school_date<>GREATEST((statement_timestamp() AT TIME ZONE v_school_timezone)::DATE,v_publication_effective_from)' IN v_updated)=0 THEN
    RAISE EXCEPTION 'V184 down could not restore the V181 withdrawal assertion';
  END IF;
  EXECUTE v_updated;
END;
$v184_withdrawal_assertion$;

DO $v184_published_guard$
DECLARE
  v_definition TEXT;
  v_updated TEXT;
BEGIN
  v_definition := pg_catalog.pg_get_functiondef(
    'public.guard_v117_published_timetable_content()'::regprocedure
  );
  v_updated := replace(
    v_definition,
    'withdrawal.effective_school_date>=GREATEST((withdrawal.recorded_at AT TIME ZONE school.timezone)::DATE,publication.effective_from)',
    'withdrawal.effective_school_date=GREATEST((withdrawal.recorded_at AT TIME ZONE school.timezone)::DATE,publication.effective_from)'
  );
  IF v_updated=v_definition
     OR position('withdrawal.effective_school_date=GREATEST((withdrawal.recorded_at AT TIME ZONE school.timezone)::DATE,publication.effective_from)' IN v_updated)=0 THEN
    RAISE EXCEPTION 'V184 down could not restore the V181 published-content guard';
  END IF;
  EXECUTE v_updated;
END;
$v184_published_guard$;
