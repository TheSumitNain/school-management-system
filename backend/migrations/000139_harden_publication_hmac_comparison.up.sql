-- V139: remove data-dependent branches from the fixed-length HMAC comparison.
-- This is a source-level constant-time-style comparison improvement; PostgreSQL
-- PL/pgSQL timing is not claimed to be formally constant-time.
DO $v139_preflight$
DECLARE
  v_owner TEXT;
  v_security_definer BOOLEAN;
  v_config TEXT[];
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V139 must run as school_owner; current_user=%', current_user;
  END IF;
  SELECT pg_catalog.pg_get_userbyid(p.proowner),p.prosecdef,p.proconfig
    INTO v_owner,v_security_definer,v_config
    FROM pg_catalog.pg_proc p
   WHERE p.oid='public.consume_timetable_publication_assertion(text,bytea,bytea,timestamp with time zone,bytea,bigint,bigint,bigint,bigint,date,text,bigint)'::regprocedure;
  IF NOT FOUND OR v_owner IS DISTINCT FROM 'school_owner'
     OR v_security_definer IS DISTINCT FROM TRUE
     OR v_config IS DISTINCT FROM ARRAY['search_path=pg_catalog, public, pg_temp']::TEXT[] THEN
    RAISE EXCEPTION 'V139 verifier owner/security/search_path precondition failed';
  END IF;
END;
$v139_preflight$;

CREATE OR REPLACE FUNCTION public.consume_timetable_publication_assertion(
  p_key_id TEXT,
  p_key BYTEA,
  p_signature BYTEA,
  p_issued_at TIMESTAMPTZ,
  p_nonce BYTEA,
  p_actor_principal_id BIGINT,
  p_school_id BIGINT,
  p_academic_year_id BIGINT,
  p_timetable_version_id BIGINT,
  p_effective_from DATE,
  p_reason TEXT,
  p_expected_predecessor_publication_id BIGINT
)
RETURNS VOID
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public,pg_temp
AS $v130_assertion$
DECLARE
  v_fingerprint BYTEA;
  v_verify_until TIMESTAMPTZ;
  v_signing_enabled BOOLEAN;
  v_payload TEXT;
  v_field TEXT;
  v_expected BYTEA;
  v_signature_diff INTEGER := 0;
  v_byte_index INTEGER;
BEGIN
  IF p_key_id IS NULL OR p_key_id !~ '^[A-Za-z0-9_.-]{1,64}$'
     OR p_signature IS NULL OR octet_length(p_signature)<>32
     OR p_issued_at IS NULL OR p_nonce IS NULL OR octet_length(p_nonce)<>32
     OR p_nonce=decode(repeat('00',32),'hex')
     OR p_actor_principal_id IS NULL OR p_actor_principal_id<=0
     OR p_school_id IS NULL OR p_school_id<=0
     OR p_academic_year_id IS NULL OR p_academic_year_id<=0
     OR p_timetable_version_id IS NULL OR p_timetable_version_id<=0 OR p_effective_from IS NULL
     OR (p_expected_predecessor_publication_id IS NOT NULL AND p_expected_predecessor_publication_id<=0)
     OR p_reason IS NULL
     OR octet_length(convert_to(btrim(p_reason),'UTF8')) NOT BETWEEN 1 AND 500 THEN
    RAISE EXCEPTION 'invalid timetable publication assertion' USING ERRCODE='PZ001';
  END IF;

  SELECT key_fingerprint,signing_enabled,verify_until
    INTO v_fingerprint,v_signing_enabled,v_verify_until
    FROM public.timetable_publication_signing_keys
   WHERE key_id=p_key_id
   FOR SHARE;
  IF NOT FOUND OR v_fingerprint IS DISTINCT FROM public.digest(p_key,'sha256')
     OR (NOT v_signing_enabled AND (v_verify_until IS NULL OR v_verify_until <= statement_timestamp())) THEN
    RAISE EXCEPTION 'invalid timetable publication assertion' USING ERRCODE='PZ001';
  END IF;

  IF p_issued_at < statement_timestamp()-INTERVAL '2 minutes'
     OR p_issued_at > statement_timestamp()+INTERVAL '30 seconds' THEN
    RAISE EXCEPTION 'invalid timetable publication assertion' USING ERRCODE='PZ001';
  END IF;

  v_payload := '';
  FOREACH v_field IN ARRAY ARRAY[
    'SMS-TIMETABLE-PUBLISH-AUTH-V1',
    p_key_id,
    'publish_timetable_version',
    'timetable.manage',
    p_actor_principal_id::TEXT,
    p_school_id::TEXT,
    p_academic_year_id::TEXT,
    p_timetable_version_id::TEXT,
    to_char(p_effective_from,'YYYY-MM-DD'),
    btrim(p_reason)
  ] LOOP
    v_payload := v_payload || octet_length(convert_to(v_field,'UTF8'))::TEXT || ':' || v_field;
  END LOOP;
  IF p_expected_predecessor_publication_id IS NULL THEN
    v_payload := v_payload || '-1:';
  ELSE
    v_field := p_expected_predecessor_publication_id::TEXT;
    v_payload := v_payload || octet_length(convert_to(v_field,'UTF8'))::TEXT || ':' || v_field;
  END IF;
  v_field := extract(epoch FROM p_issued_at)::BIGINT::TEXT;
  v_payload := v_payload || octet_length(convert_to(v_field,'UTF8'))::TEXT || ':' || v_field;
  v_field := encode(p_nonce,'hex');
  v_payload := v_payload || octet_length(convert_to(v_field,'UTF8'))::TEXT || ':' || v_field;

  v_expected := public.hmac(convert_to(v_payload,'UTF8'),p_key,'sha256');
  -- Fixed-length XOR/OR accumulation avoids data-dependent per-byte branches.
  FOR v_byte_index IN 0..31 LOOP
    v_signature_diff := v_signature_diff |
      (get_byte(v_expected,v_byte_index) # get_byte(p_signature,v_byte_index));
  END LOOP;
  IF v_signature_diff <> 0 THEN
    RAISE EXCEPTION 'invalid timetable publication assertion' USING ERRCODE='PZ001';
  END IF;

  INSERT INTO public.timetable_publication_assertion_nonces(
    nonce,key_id,issued_at,actor_principal_id,school_id,academic_year_id,timetable_version_id
  ) VALUES (
    p_nonce,p_key_id,p_issued_at,p_actor_principal_id,p_school_id,p_academic_year_id,p_timetable_version_id
  );
EXCEPTION
  WHEN unique_violation THEN
    RAISE EXCEPTION 'invalid timetable publication assertion' USING ERRCODE='PZ001';
END;
$v130_assertion$;

ALTER FUNCTION public.consume_timetable_publication_assertion(TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA,BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.consume_timetable_publication_assertion(TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA,BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.consume_timetable_publication_assertion(TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA,BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT) SET search_path=pg_catalog,public,pg_temp;

DO $v139_assert$
DECLARE
  v_owner TEXT;
  v_security_definer BOOLEAN;
  v_config TEXT[];
  v_definition TEXT;
BEGIN
  SELECT pg_catalog.pg_get_userbyid(p.proowner),p.prosecdef,p.proconfig,
         pg_catalog.pg_get_functiondef(p.oid)
    INTO v_owner,v_security_definer,v_config,v_definition
    FROM pg_catalog.pg_proc p
   WHERE p.oid='public.consume_timetable_publication_assertion(text,bytea,bytea,timestamp with time zone,bytea,bigint,bigint,bigint,bigint,date,text,bigint)'::regprocedure;
  IF v_owner IS DISTINCT FROM 'school_owner'
     OR v_security_definer IS DISTINCT FROM TRUE
     OR v_config IS DISTINCT FROM ARRAY['search_path=pg_catalog, public, pg_temp']::TEXT[] THEN
    RAISE EXCEPTION 'V139 verifier security contract changed unexpectedly';
  END IF;
  IF position('V_SIGNATURE_DIFF := V_SIGNATURE_DIFF |' IN upper(v_definition))=0
     OR position('GET_BYTE(V_EXPECTED,V_BYTE_INDEX) # GET_BYTE(P_SIGNATURE,V_BYTE_INDEX)' IN upper(v_definition))=0
     OR position('IF GET_BYTE(V_EXPECTED' IN upper(v_definition))>0 THEN
    RAISE EXCEPTION 'V139 verifier does not use fixed-length XOR/OR signature accumulation';
  END IF;
END;
$v139_assert$;
