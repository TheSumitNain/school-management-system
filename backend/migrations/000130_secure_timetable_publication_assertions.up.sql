-- V130: bind timetable publication to a signed assertion and consume a one-time nonce.
-- This migration intentionally does not create pgcrypto or provision keys/roles.
-- Deployment must preinstall pgcrypto and provision only SHA-256 key fingerprints
-- through the approved secret-management/DB-owner procedure.
DO $v130_preflight$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V130 must run as school_owner; current_user=%', current_user;
  END IF;
  IF to_regprocedure('public.hmac(bytea,bytea,text)') IS NULL
     OR to_regprocedure('public.digest(bytea,text)') IS NULL THEN
    RAISE EXCEPTION 'V130 requires pgcrypto hmac and digest functions in schema public';
  END IF;
  IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname='school_timetable_publisher') THEN
    RAISE EXCEPTION 'V130 requires the separately provisioned school_timetable_publisher role';
  END IF;
  IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname='school_runtime') THEN
    RAISE EXCEPTION 'V130 requires the existing school_runtime role';
  END IF;
END;
$v130_preflight$;

CREATE TABLE public.timetable_publication_signing_keys (
  key_id TEXT PRIMARY KEY,
  key_fingerprint BYTEA NOT NULL CHECK (octet_length(key_fingerprint)=32),
  signing_enabled BOOLEAN NOT NULL DEFAULT FALSE,
  verify_until TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
  CHECK ((signing_enabled AND verify_until IS NULL) OR (NOT signing_enabled AND verify_until IS NOT NULL))
);

CREATE UNIQUE INDEX ux_timetable_publication_one_signing_key
  ON public.timetable_publication_signing_keys(signing_enabled)
  WHERE signing_enabled;

CREATE TABLE public.timetable_publication_assertion_nonces (
  nonce BYTEA PRIMARY KEY CHECK (octet_length(nonce)=32),
  key_id TEXT NOT NULL REFERENCES public.timetable_publication_signing_keys(key_id),
  issued_at TIMESTAMPTZ NOT NULL,
  consumed_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
  actor_principal_id BIGINT NOT NULL,
  school_id BIGINT NOT NULL,
  academic_year_id BIGINT NOT NULL,
  timetable_version_id BIGINT NOT NULL
);

CREATE INDEX ix_timetable_publication_assertion_nonces_consumed_at
  ON public.timetable_publication_assertion_nonces(consumed_at);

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
SET search_path=pg_catalog,public
AS $v130_assertion$
DECLARE
  v_fingerprint BYTEA;
  v_verify_until TIMESTAMPTZ;
  v_signing_enabled BOOLEAN;
  v_payload TEXT;
  v_field TEXT;
  v_expected BYTEA;
  v_signature_matches BOOLEAN := TRUE;
  v_byte_index INTEGER;
BEGIN
  IF p_key_id IS NULL OR p_key_id !~ '^[A-Za-z0-9_.-]{1,64}
     OR p_key IS NULL OR octet_length(p_key)<>32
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
     OR (NOT v_signing_enabled AND (v_verify_until IS NULL OR v_verify_until < statement_timestamp())) THEN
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
  -- Compare every signature byte; do not stop at the first mismatch.
  FOR v_byte_index IN 0..31 LOOP
    IF get_byte(v_expected,v_byte_index) <> get_byte(p_signature,v_byte_index) THEN
      v_signature_matches := FALSE;
    END IF;
  END LOOP;
  IF NOT v_signature_matches THEN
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
ALTER FUNCTION public.consume_timetable_publication_assertion(TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA,BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.consume_timetable_publication_assertion(TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA,BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT) FROM PUBLIC;

ALTER FUNCTION public.publish_timetable_version(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT)
  RENAME TO publish_timetable_version_unverified;
REVOKE ALL ON FUNCTION public.publish_timetable_version_unverified(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT) FROM PUBLIC,school_runtime,school_timetable_publisher;
DO $v130_revoke_runtime$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname='school_runtime') THEN
    REVOKE ALL ON FUNCTION public.publish_timetable_version_unverified(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT) FROM school_runtime;
  END IF;
END;
$v130_revoke_runtime$;

CREATE OR REPLACE FUNCTION public.publish_timetable_version(
  p_actor_principal_id BIGINT,
  p_school_id BIGINT,
  p_academic_year_id BIGINT,
  p_timetable_version_id BIGINT,
  p_effective_from DATE,
  p_reason TEXT,
  p_expected_predecessor_publication_id BIGINT,
  p_key_id TEXT,
  p_key BYTEA,
  p_signature BYTEA,
  p_issued_at TIMESTAMPTZ,
  p_nonce BYTEA
)
RETURNS SETOF public.timetable_publications
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v130_publish$
BEGIN
  PERFORM public.consume_timetable_publication_assertion(
    p_key_id,p_key,p_signature,p_issued_at,p_nonce,
    p_actor_principal_id,p_school_id,p_academic_year_id,p_timetable_version_id,
    p_effective_from,p_reason,p_expected_predecessor_publication_id
  );
  RETURN QUERY SELECT * FROM public.publish_timetable_version_unverified(
    p_actor_principal_id,p_school_id,p_academic_year_id,p_timetable_version_id,
    p_effective_from,p_reason,p_expected_predecessor_publication_id
  );
END;
$v130_publish$;

ALTER FUNCTION public.publish_timetable_version(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT,TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA) OWNER TO school_owner;
ALTER FUNCTION public.publish_timetable_version(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT,TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA) SECURITY DEFINER;
ALTER FUNCTION public.publish_timetable_version(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT,TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.publish_timetable_version(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT,TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.publish_timetable_version(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT,TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA) TO school_timetable_publisher;

-- Publisher reads only the columns needed for live RBAC and impact revalidation.
-- Sensitive user credentials, unrelated profile fields, and all direct DML stay denied.
GRANT USAGE ON SCHEMA public TO school_timetable_publisher;
GRANT EXECUTE ON FUNCTION public.lock_school_timezone_row(BIGINT) TO school_timetable_publisher;
GRANT EXECUTE ON FUNCTION public.get_timetable_version_readiness(BIGINT,BIGINT,BIGINT) TO school_timetable_publisher;

GRANT SELECT (id,principal_type,status) ON public.auth_principals TO school_timetable_publisher;
GRANT SELECT (principal_id,school_id,username,status) ON public.users TO school_timetable_publisher;
GRANT SELECT (id,timezone,status) ON public.schools TO school_timetable_publisher;
GRANT SELECT (principal_id,role_id,revoked_at) ON public.principal_roles TO school_timetable_publisher;
GRANT SELECT (id,school_id,scope_type,principal_type,role_key,is_system) ON public.roles TO school_timetable_publisher;
GRANT SELECT (role_id,permission_id,delegation_id) ON public.role_permissions TO school_timetable_publisher;
GRANT SELECT (id,permission_key,is_active) ON public.permissions TO school_timetable_publisher;
GRANT SELECT (id,school_id,permission_id,can_assign_to_roles,can_override_users,revoked_at) ON public.role_permission_delegations TO school_timetable_publisher;
GRANT SELECT (principal_id,school_id,staff_type,employment_status,employment_end_date) ON public.staff_profiles TO school_timetable_publisher;
GRANT SELECT (principal_id,school_id,permission_id,effect,delegation_id) ON public.user_permission_overrides TO school_timetable_publisher;
GRANT SELECT (id,school_id,starts_on,ends_on,status) ON public.academic_years TO school_timetable_publisher;
GRANT SELECT (id,school_id,academic_year_id,scope_type,section_id,day_scope_type,weekday_mask,priority,name,revision_number,status,legacy_compatibility,source_version_id,created_by_principal_id,updated_by_principal_id,created_at,updated_at) ON public.timetable_versions TO school_timetable_publisher;
GRANT SELECT (id,school_id,academic_year_id,scope_type,section_id,day_scope_type,weekday_mask,priority,timetable_version_id,effective_from,supersedes_publication_id) ON public.timetable_publications TO school_timetable_publisher;
GRANT SELECT (id,school_id,academic_year_id,display_order,name,class_id) ON public.sections TO school_timetable_publisher;
GRANT SELECT (id,school_id,name) ON public.classes TO school_timetable_publisher;
GRANT SELECT (id,school_id,name) ON public.subjects TO school_timetable_publisher;
GRANT SELECT (id,school_id,academic_year_id,period_number,name,starts_at,ends_at) ON public.timetable_periods TO school_timetable_publisher;
GRANT SELECT (id,school_id,academic_year_id,section_id,subject_id,teacher_principal_id,teacher_subject_assignment_id,period_id,day_of_week,room,created_by_principal_id,updated_by_principal_id,created_at,updated_at,timetable_version_id) ON public.timetable_entries TO school_timetable_publisher;
GRANT SELECT (id,school_id,academic_year_id,section_id,subject_id,teacher_principal_id,revoked_at,effective_from,effective_to) ON public.teacher_subject_assignments TO school_timetable_publisher;
GRANT SELECT (school_id,timetable_entry_id,cover_date,status) ON public.staff_substitutions TO school_timetable_publisher;
GRANT SELECT (school_id,timetable_entry_id,cover_date,status) ON public.staff_substitution_uncovered_periods TO school_timetable_publisher;

REVOKE ALL ON TABLE public.timetable_publication_signing_keys FROM PUBLIC,school_runtime,school_timetable_publisher;
REVOKE ALL ON TABLE public.timetable_publication_assertion_nonces FROM PUBLIC,school_runtime,school_timetable_publisher;

DO $v130_assert$
BEGIN
  IF has_function_privilege('school_runtime','public.publish_timetable_version(bigint,bigint,bigint,bigint,date,text,bigint,text,bytea,bytea,timestamp with time zone,bytea)','EXECUTE')
     OR NOT has_function_privilege('school_timetable_publisher','public.publish_timetable_version(bigint,bigint,bigint,bigint,date,text,bigint,text,bytea,bytea,timestamp with time zone,bytea)','EXECUTE')
     OR NOT has_function_privilege('school_timetable_publisher','public.lock_school_timezone_row(bigint)','EXECUTE')
     OR NOT has_function_privilege('school_timetable_publisher','public.get_timetable_version_readiness(bigint,bigint,bigint)','EXECUTE')
     OR has_table_privilege('school_timetable_publisher','public.timetable_publication_signing_keys','SELECT')
     OR has_table_privilege('school_timetable_publisher','public.timetable_publication_assertion_nonces','INSERT')
     OR has_table_privilege('school_timetable_publisher','public.users','SELECT')
     OR has_table_privilege('school_timetable_publisher','public.users','UPDATE')
     OR has_table_privilege('school_timetable_publisher','public.timetable_entries','INSERT')
     OR has_table_privilege('school_timetable_publisher','public.timetable_entries','UPDATE')
     OR NOT has_column_privilege('school_timetable_publisher','public.users','username','SELECT')
     OR NOT has_column_privilege('school_timetable_publisher','public.timetable_entries','teacher_principal_id','SELECT') THEN
    RAISE EXCEPTION 'V130 publisher function and least-privilege column-read boundary is invalid';
  END IF;
END;
$v130_assert$;

COMMENT ON TABLE public.timetable_publication_signing_keys IS
'Stores only SHA-256 fingerprints of publication HMAC keys; plaintext signing keys remain in the deployment secret manager.';
COMMENT ON TABLE public.timetable_publication_assertion_nonces IS
'Durable one-time nonce ledger. Rows must be retained for replay prevention and audit; do not truncate during routine cleanup.';


     OR p_key IS NULL OR octet_length(p_key)<>32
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
     OR (NOT v_signing_enabled AND (v_verify_until IS NULL OR v_verify_until < statement_timestamp())) THEN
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
  -- Compare every signature byte; do not stop at the first mismatch.
  FOR v_byte_index IN 0..31 LOOP
    IF get_byte(v_expected,v_byte_index) <> get_byte(p_signature,v_byte_index) THEN
      v_signature_matches := FALSE;
    END IF;
  END LOOP;
  IF NOT v_signature_matches THEN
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
ALTER FUNCTION public.consume_timetable_publication_assertion(TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA,BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.consume_timetable_publication_assertion(TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA,BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT) FROM PUBLIC;

ALTER FUNCTION public.publish_timetable_version(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT)
  RENAME TO publish_timetable_version_unverified;
REVOKE ALL ON FUNCTION public.publish_timetable_version_unverified(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT) FROM PUBLIC,school_runtime,school_timetable_publisher;
DO $v130_revoke_runtime$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname='school_runtime') THEN
    REVOKE ALL ON FUNCTION public.publish_timetable_version_unverified(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT) FROM school_runtime;
  END IF;
END;
$v130_revoke_runtime$;

CREATE OR REPLACE FUNCTION public.publish_timetable_version(
  p_actor_principal_id BIGINT,
  p_school_id BIGINT,
  p_academic_year_id BIGINT,
  p_timetable_version_id BIGINT,
  p_effective_from DATE,
  p_reason TEXT,
  p_expected_predecessor_publication_id BIGINT,
  p_key_id TEXT,
  p_key BYTEA,
  p_signature BYTEA,
  p_issued_at TIMESTAMPTZ,
  p_nonce BYTEA
)
RETURNS SETOF public.timetable_publications
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v130_publish$
BEGIN
  PERFORM public.consume_timetable_publication_assertion(
    p_key_id,p_key,p_signature,p_issued_at,p_nonce,
    p_actor_principal_id,p_school_id,p_academic_year_id,p_timetable_version_id,
    p_effective_from,p_reason,p_expected_predecessor_publication_id
  );
  RETURN QUERY SELECT * FROM public.publish_timetable_version_unverified(
    p_actor_principal_id,p_school_id,p_academic_year_id,p_timetable_version_id,
    p_effective_from,p_reason,p_expected_predecessor_publication_id
  );
END;
$v130_publish$;

ALTER FUNCTION public.publish_timetable_version(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT,TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA) OWNER TO school_owner;
ALTER FUNCTION public.publish_timetable_version(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT,TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA) SECURITY DEFINER;
ALTER FUNCTION public.publish_timetable_version(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT,TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.publish_timetable_version(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT,TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.publish_timetable_version(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT,TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA) TO school_timetable_publisher;

-- Publisher reads only the columns needed for live RBAC and impact revalidation.
-- Sensitive user credentials, unrelated profile fields, and all direct DML stay denied.
GRANT USAGE ON SCHEMA public TO school_timetable_publisher;
GRANT EXECUTE ON FUNCTION public.lock_school_timezone_row(BIGINT) TO school_timetable_publisher;
GRANT EXECUTE ON FUNCTION public.get_timetable_version_readiness(BIGINT,BIGINT,BIGINT) TO school_timetable_publisher;

GRANT SELECT (id,principal_type,status) ON public.auth_principals TO school_timetable_publisher;
GRANT SELECT (principal_id,school_id,username,status) ON public.users TO school_timetable_publisher;
GRANT SELECT (id,timezone,status) ON public.schools TO school_timetable_publisher;
GRANT SELECT (principal_id,role_id,revoked_at) ON public.principal_roles TO school_timetable_publisher;
GRANT SELECT (id,school_id,scope_type,principal_type,role_key,is_system) ON public.roles TO school_timetable_publisher;
GRANT SELECT (role_id,permission_id,delegation_id) ON public.role_permissions TO school_timetable_publisher;
GRANT SELECT (id,permission_key,is_active) ON public.permissions TO school_timetable_publisher;
GRANT SELECT (id,school_id,permission_id,can_assign_to_roles,can_override_users,revoked_at) ON public.role_permission_delegations TO school_timetable_publisher;
GRANT SELECT (principal_id,school_id,staff_type,employment_status,employment_end_date) ON public.staff_profiles TO school_timetable_publisher;
GRANT SELECT (principal_id,school_id,permission_id,effect,delegation_id) ON public.user_permission_overrides TO school_timetable_publisher;
GRANT SELECT (id,school_id,starts_on,ends_on,status) ON public.academic_years TO school_timetable_publisher;
GRANT SELECT (id,school_id,academic_year_id,scope_type,section_id,day_scope_type,weekday_mask,priority,name,revision_number,status,legacy_compatibility,source_version_id,created_by_principal_id,updated_by_principal_id,created_at,updated_at) ON public.timetable_versions TO school_timetable_publisher;
GRANT SELECT (id,school_id,academic_year_id,scope_type,section_id,day_scope_type,weekday_mask,priority,timetable_version_id,effective_from,supersedes_publication_id) ON public.timetable_publications TO school_timetable_publisher;
GRANT SELECT (id,school_id,academic_year_id,display_order,name,class_id) ON public.sections TO school_timetable_publisher;
GRANT SELECT (id,school_id,name) ON public.classes TO school_timetable_publisher;
GRANT SELECT (id,school_id,name) ON public.subjects TO school_timetable_publisher;
GRANT SELECT (id,school_id,academic_year_id,period_number,name,starts_at,ends_at) ON public.timetable_periods TO school_timetable_publisher;
GRANT SELECT (id,school_id,academic_year_id,section_id,subject_id,teacher_principal_id,teacher_subject_assignment_id,period_id,day_of_week,room,created_by_principal_id,updated_by_principal_id,created_at,updated_at,timetable_version_id) ON public.timetable_entries TO school_timetable_publisher;
GRANT SELECT (id,school_id,academic_year_id,section_id,subject_id,teacher_principal_id,revoked_at,effective_from,effective_to) ON public.teacher_subject_assignments TO school_timetable_publisher;
GRANT SELECT (school_id,timetable_entry_id,cover_date,status) ON public.staff_substitutions TO school_timetable_publisher;
GRANT SELECT (school_id,timetable_entry_id,cover_date,status) ON public.staff_substitution_uncovered_periods TO school_timetable_publisher;

REVOKE ALL ON TABLE public.timetable_publication_signing_keys FROM PUBLIC,school_runtime,school_timetable_publisher;
REVOKE ALL ON TABLE public.timetable_publication_assertion_nonces FROM PUBLIC,school_runtime,school_timetable_publisher;

DO $v130_assert$
BEGIN
  IF has_function_privilege('school_runtime','public.publish_timetable_version(bigint,bigint,bigint,bigint,date,text,bigint,text,bytea,bytea,timestamp with time zone,bytea)','EXECUTE')
     OR NOT has_function_privilege('school_timetable_publisher','public.publish_timetable_version(bigint,bigint,bigint,bigint,date,text,bigint,text,bytea,bytea,timestamp with time zone,bytea)','EXECUTE')
     OR NOT has_function_privilege('school_timetable_publisher','public.lock_school_timezone_row(bigint)','EXECUTE')
     OR NOT has_function_privilege('school_timetable_publisher','public.get_timetable_version_readiness(bigint,bigint,bigint)','EXECUTE')
     OR has_table_privilege('school_timetable_publisher','public.timetable_publication_signing_keys','SELECT')
     OR has_table_privilege('school_timetable_publisher','public.timetable_publication_assertion_nonces','INSERT')
     OR has_table_privilege('school_timetable_publisher','public.users','SELECT')
     OR has_table_privilege('school_timetable_publisher','public.users','UPDATE')
     OR has_table_privilege('school_timetable_publisher','public.timetable_entries','INSERT')
     OR has_table_privilege('school_timetable_publisher','public.timetable_entries','UPDATE')
     OR NOT has_column_privilege('school_timetable_publisher','public.users','username','SELECT')
     OR NOT has_column_privilege('school_timetable_publisher','public.timetable_entries','teacher_principal_id','SELECT') THEN
    RAISE EXCEPTION 'V130 publisher function and least-privilege column-read boundary is invalid';
  END IF;
END;
$v130_assert$;

COMMENT ON TABLE public.timetable_publication_signing_keys IS
'Stores only SHA-256 fingerprints of publication HMAC keys; plaintext signing keys remain in the deployment secret manager.';
COMMENT ON TABLE public.timetable_publication_assertion_nonces IS
'Durable one-time nonce ledger. Rows must be retained for replay prevention and audit; do not truncate during routine cleanup.';

