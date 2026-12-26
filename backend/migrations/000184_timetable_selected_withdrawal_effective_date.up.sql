-- V184: allow the signed Published-edit replacement date to be selected by the user.
DO $v184_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V184 must run as school_owner; current_user=%',current_user;
  END IF;
END;
$v184_owner_check$;

-- V181 pinned withdrawals to exactly max(today, source effective date). A
-- replacement may intentionally begin later. Keep the signed date bound to
-- both lower limits, while allowing the exact date chosen for the successor.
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
    'p_effective_school_date<>GREATEST((statement_timestamp() AT TIME ZONE v_school_timezone)::DATE,v_publication_effective_from)',
    'p_effective_school_date<GREATEST((statement_timestamp() AT TIME ZONE v_school_timezone)::DATE,v_publication_effective_from)'
  );
  IF v_updated=v_definition
     OR position('p_effective_school_date<GREATEST((statement_timestamp() AT TIME ZONE v_school_timezone)::DATE,v_publication_effective_from)' IN v_updated)=0
     OR position('p_effective_school_date<>GREATEST((statement_timestamp() AT TIME ZONE v_school_timezone)::DATE,v_publication_effective_from)' IN v_updated)>0 THEN
    RAISE EXCEPTION 'V184 could not safely relax the signed withdrawal effective-date lower bound';
  END IF;
  EXECUTE v_updated;
END;
$v184_withdrawal_assertion$;

-- The published-content guard independently verifies the same signed event.
-- It must accept the selected later date, but never a date before today or the
-- immutable source publication start.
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
    'withdrawal.effective_school_date=GREATEST((withdrawal.recorded_at AT TIME ZONE school.timezone)::DATE,publication.effective_from)',
    'withdrawal.effective_school_date>=GREATEST((withdrawal.recorded_at AT TIME ZONE school.timezone)::DATE,publication.effective_from)'
  );
  IF v_updated=v_definition
     OR position('withdrawal.effective_school_date>=GREATEST((withdrawal.recorded_at AT TIME ZONE school.timezone)::DATE,publication.effective_from)' IN v_updated)=0
     OR position('withdrawal.effective_school_date=GREATEST((withdrawal.recorded_at AT TIME ZONE school.timezone)::DATE,publication.effective_from)' IN replace(v_updated,'withdrawal.effective_school_date>=GREATEST',''))>0 THEN
    RAISE EXCEPTION 'V184 could not safely update the signed withdrawal published-content guard';
  END IF;
  EXECUTE v_updated;
END;
$v184_published_guard$;

DO $v184_assert$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_proc p
     WHERE p.oid='public.consume_timetable_publication_withdrawal_assertion(text,bytea,bytea,timestamp with time zone,bytea,bigint,bigint,bigint,bigint,date,text,bigint)'::regprocedure
       AND p.prosecdef
       AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
       AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%'
       AND pg_catalog.pg_get_functiondef(p.oid) LIKE '%p_effective_school_date<GREATEST%'
  ) OR NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_proc p
     WHERE p.oid='public.guard_v117_published_timetable_content()'::regprocedure
       AND p.prosecdef
       AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
       AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public, pg_temp%'
       AND pg_catalog.pg_get_functiondef(p.oid) LIKE '%withdrawal.effective_school_date>=GREATEST%'
  ) THEN
    RAISE EXCEPTION 'V184 signed withdrawal effective-date security or guard assertion failed';
  END IF;
END;
$v184_assert$;

COMMENT ON FUNCTION public.consume_timetable_publication_withdrawal_assertion(text,bytea,bytea,timestamp with time zone,bytea,bigint,bigint,bigint,bigint,date,text,bigint) IS
'V184: consumes a one-time signed withdrawal intent whose exact user-selected effective date is on/after school-local today and the source publication effective date; the caller binds it to the successor publication date in the same transaction.';
