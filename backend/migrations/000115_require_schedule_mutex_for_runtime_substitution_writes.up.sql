-- V115: require the application schedule mutex on direct runtime writes to
-- substitution and uncovered-decision history. The trigger checks the lock
-- already held by the current backend; it never waits for or acquires it.
DO $v115_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V115 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v115_owner_check$;

CREATE OR REPLACE FUNCTION public.guard_v115_school_schedule_write_mutex()
RETURNS trigger
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $v115_guard$
DECLARE
  v_school_id BIGINT;
  v_lock_key BIGINT;
  v_database_oid OID;
  v_is_trusted_owner BOOLEAN;
BEGIN
  -- Privileged migration/owner sessions seed fixtures and perform controlled
  -- maintenance. The restricted API login is neither superuser nor a member
  -- of school_owner and must follow the repository lock prefix.
  SELECT r.rolsuper
    INTO v_is_trusted_owner
    FROM pg_catalog.pg_roles r
   WHERE r.rolname = session_user;
  IF COALESCE(v_is_trusted_owner, FALSE)
     OR pg_catalog.pg_has_role(session_user, 'school_owner', 'MEMBER') THEN
    RETURN NEW;
  END IF;

  v_school_id := NEW.school_id;
  IF v_school_id IS NULL OR v_school_id <= 0 THEN
    RAISE EXCEPTION 'schedule write requires a valid school scope'
      USING ERRCODE = '23514';
  END IF;

  v_lock_key := pg_catalog.hashtextextended(
    'school-schedule-write:' || v_school_id::TEXT,
    0
  );
  SELECT d.oid
    INTO v_database_oid
    FROM pg_catalog.pg_database d
   WHERE d.datname = pg_catalog.current_database();

  IF NOT EXISTS (
    SELECT 1
      FROM pg_catalog.pg_locks l
     WHERE l.locktype = 'advisory'
       AND l.pid = pg_catalog.pg_backend_pid()
       AND l.database = v_database_oid
       AND l.classid = ((v_lock_key >> 32) & 4294967295)::OID
       AND l.objid = (v_lock_key & 4294967295)::OID
       AND l.objsubid = 1
       AND l.granted
  ) THEN
    RAISE EXCEPTION 'school schedule write mutex must be acquired before writing % for school %',
      TG_TABLE_NAME, v_school_id
      USING ERRCODE = '55000';
  END IF;

  RETURN NEW;
END;
$v115_guard$;

ALTER FUNCTION public.guard_v115_school_schedule_write_mutex() OWNER TO school_owner;
ALTER FUNCTION public.guard_v115_school_schedule_write_mutex() SECURITY DEFINER;
ALTER FUNCTION public.guard_v115_school_schedule_write_mutex() SET search_path = pg_catalog, public;
REVOKE ALL ON FUNCTION public.guard_v115_school_schedule_write_mutex() FROM PUBLIC;

-- Trigger names sort before V60/V61/V105 guards. A direct runtime statement
-- without the outer mutex is rejected before those row-locking trigger paths.
CREATE TRIGGER trg_aa_v115_school_schedule_mutex_staff_substitutions
BEFORE INSERT OR UPDATE ON public.staff_substitutions
FOR EACH ROW EXECUTE FUNCTION public.guard_v115_school_schedule_write_mutex();

CREATE TRIGGER trg_aa_v115_school_schedule_mutex_uncovered_periods
BEFORE INSERT OR UPDATE ON public.staff_substitution_uncovered_periods
FOR EACH ROW EXECUTE FUNCTION public.guard_v115_school_schedule_write_mutex();

COMMENT ON FUNCTION public.guard_v115_school_schedule_write_mutex() IS
'Trigger-only SECURITY DEFINER assertion: restricted runtime writes to substitution/uncovered history require the repository to hold the school schedule transaction mutex first; the trigger never waits or acquires the mutex.';

DO $v115_assert$
DECLARE
  v_owner TEXT;
  v_security_definer BOOLEAN;
  v_config TEXT[];
  v_trigger_count INTEGER;
BEGIN
  SELECT pg_catalog.pg_get_userbyid(p.proowner), p.prosecdef, p.proconfig
    INTO v_owner, v_security_definer, v_config
    FROM pg_catalog.pg_proc p
    JOIN pg_catalog.pg_namespace n ON n.oid = p.pronamespace
   WHERE n.nspname = 'public'
     AND p.proname = 'guard_v115_school_schedule_write_mutex';

  IF v_owner IS DISTINCT FROM 'school_owner'
     OR v_security_definer IS DISTINCT FROM TRUE
     OR COALESCE(array_to_string(v_config, ','), '') NOT LIKE '%search_path=pg_catalog, public%' THEN
    RAISE EXCEPTION 'V115 trigger guard owner/security/search_path assertion failed';
  END IF;

  SELECT count(*)
    INTO v_trigger_count
    FROM pg_catalog.pg_trigger t
    JOIN pg_catalog.pg_class c ON c.oid = t.tgrelid
    JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
   WHERE n.nspname = 'public'
     AND t.tgname IN (
       'trg_aa_v115_school_schedule_mutex_staff_substitutions',
       'trg_aa_v115_school_schedule_mutex_uncovered_periods'
     )
     AND t.tgenabled = 'O'
     AND NOT t.tgisinternal;

  IF v_trigger_count <> 2 THEN
    RAISE EXCEPTION 'V115 expected two enabled schedule mutex assertion triggers; found %', v_trigger_count;
  END IF;
END;
$v115_assert$;
