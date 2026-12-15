-- V127: draft/versioned timetable entries are not operational substitution targets.
DO $v127_owner_check$ BEGIN
 IF current_user <> 'school_owner' THEN RAISE EXCEPTION 'V127 must run as school_owner; current_user=%',current_user; END IF;
END; $v127_owner_check$;

CREATE OR REPLACE FUNCTION public.guard_v127_substitution_version_scope()
RETURNS trigger
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $v127$
DECLARE v_version_id BIGINT;
BEGIN
 SELECT te.timetable_version_id INTO v_version_id
 FROM public.timetable_entries te
 WHERE te.id=NEW.timetable_entry_id AND te.school_id=NEW.school_id
 FOR SHARE;
 IF v_version_id IS NOT NULL THEN
  RAISE EXCEPTION 'versioned timetable entries cannot receive substitutions before publication is effective'
   USING ERRCODE='23514';
 END IF;
 RETURN NEW;
END;
$v127$;

ALTER FUNCTION public.guard_v127_substitution_version_scope() OWNER TO school_owner;
ALTER FUNCTION public.guard_v127_substitution_version_scope() SECURITY DEFINER;
ALTER FUNCTION public.guard_v127_substitution_version_scope() SET search_path = pg_catalog, public;
REVOKE ALL ON FUNCTION public.guard_v127_substitution_version_scope() FROM PUBLIC;

CREATE TRIGGER trg_guard_v127_substitution_version_scope
BEFORE INSERT OR UPDATE OF school_id,timetable_entry_id
ON public.staff_substitutions
FOR EACH ROW EXECUTE FUNCTION public.guard_v127_substitution_version_scope();

-- Run before V105's snapshot trigger so draft-version entries cannot become
-- dated uncovered-period records either.
CREATE TRIGGER trg_guard_000_v127_uncovered_version_scope
BEFORE INSERT OR UPDATE OF school_id,timetable_entry_id
ON public.staff_substitution_uncovered_periods
FOR EACH ROW EXECUTE FUNCTION public.guard_v127_substitution_version_scope();

DO $v127_grant$ BEGIN
 IF EXISTS(SELECT 1 FROM pg_catalog.pg_roles WHERE rolname='school_runtime') THEN
  GRANT EXECUTE ON FUNCTION public.guard_v127_substitution_version_scope() TO school_runtime;
 END IF;
END; $v127_grant$;

DO $v127_assert$
DECLARE v_owner TEXT; v_secdef BOOLEAN; v_config TEXT[];
BEGIN
 SELECT pg_catalog.pg_get_userbyid(p.proowner),p.prosecdef,p.proconfig INTO v_owner,v_secdef,v_config
 FROM pg_catalog.pg_proc p WHERE p.oid='public.guard_v127_substitution_version_scope()'::regprocedure;
 IF v_owner<>'school_owner' OR NOT v_secdef OR COALESCE(array_to_string(v_config,','),'') NOT LIKE '%search_path=pg_catalog, public%' THEN
  RAISE EXCEPTION 'V127 substitution guard security ownership/configuration is invalid';
 END IF;
 IF EXISTS(SELECT 1 FROM pg_catalog.pg_proc p,LATERAL pg_catalog.aclexplode(COALESCE(p.proacl,pg_catalog.acldefault('f',p.proowner))) acl
  WHERE p.oid='public.guard_v127_substitution_version_scope()'::regprocedure AND acl.grantee=0 AND acl.privilege_type='EXECUTE') THEN
  RAISE EXCEPTION 'V127 substitution guard must not grant PUBLIC EXECUTE';
 END IF;
 IF EXISTS(SELECT 1 FROM pg_catalog.pg_roles WHERE rolname='school_runtime')
 AND NOT has_function_privilege('school_runtime','public.guard_v127_substitution_version_scope()','EXECUTE') THEN
  RAISE EXCEPTION 'school_runtime must execute V127 substitution guard';
 END IF;
END; $v127_assert$;

COMMENT ON FUNCTION public.guard_v127_substitution_version_scope() IS
'Prevents substitution records from targeting draft/versioned timetable entries until a publication effective-date resolver makes them operational.';
