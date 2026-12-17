-- V108: keep the API runtime role free of UPDATE privileges while allowing
-- guarded substitution triggers to take their required row locks and resolve
-- uncovered-period records atomically.
--
-- These functions are trigger-only entry points. Their bodies use fixed,
-- schema-qualified SQL (no dynamic SQL), and each retains a fixed search_path.
-- The trusted migration owner is the SECURITY DEFINER execution identity.
DO $v108_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V108 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v108_owner_check$;

ALTER FUNCTION public.lock_v61_staff_substitution_slot() OWNER TO school_owner;
ALTER FUNCTION public.lock_v61_staff_substitution_slot() SECURITY DEFINER;

ALTER FUNCTION public.validate_v60_staff_substitution() OWNER TO school_owner;
ALTER FUNCTION public.validate_v60_staff_substitution() SECURITY DEFINER;

ALTER FUNCTION public.validate_v62_substitute_principal() OWNER TO school_owner;
ALTER FUNCTION public.validate_v62_substitute_principal() SECURITY DEFINER;

ALTER FUNCTION public.guard_v105_staff_substitution_uncovered_period() OWNER TO school_owner;
ALTER FUNCTION public.guard_v105_staff_substitution_uncovered_period() SECURITY DEFINER;

ALTER FUNCTION public.audit_v105_staff_substitution_uncovered_period() OWNER TO school_owner;
ALTER FUNCTION public.audit_v105_staff_substitution_uncovered_period() SECURITY DEFINER;

ALTER FUNCTION public.resolve_v105_staff_substitution_uncovered_period() OWNER TO school_owner;
ALTER FUNCTION public.resolve_v105_staff_substitution_uncovered_period() SECURITY DEFINER;

ALTER FUNCTION public.guard_v106_staff_substitution_employment_end_date() OWNER TO school_owner;
ALTER FUNCTION public.guard_v106_staff_substitution_employment_end_date() SECURITY DEFINER;

ALTER FUNCTION public.guard_v107_staff_substitution_effective_leave_end() OWNER TO school_owner;
ALTER FUNCTION public.guard_v107_staff_substitution_effective_leave_end() SECURITY DEFINER;

-- The fixed search_path is part of the trust boundary. Keep it explicit even
-- though these functions already declare it in their CREATE statements.
ALTER FUNCTION public.lock_v61_staff_substitution_slot() SET search_path = pg_catalog, public;
ALTER FUNCTION public.validate_v60_staff_substitution() SET search_path = pg_catalog, public;
ALTER FUNCTION public.validate_v62_substitute_principal() SET search_path = pg_catalog, public;
ALTER FUNCTION public.guard_v105_staff_substitution_uncovered_period() SET search_path = pg_catalog, public;
ALTER FUNCTION public.audit_v105_staff_substitution_uncovered_period() SET search_path = pg_catalog, public;
ALTER FUNCTION public.resolve_v105_staff_substitution_uncovered_period() SET search_path = pg_catalog, public;
ALTER FUNCTION public.guard_v106_staff_substitution_employment_end_date() SET search_path = pg_catalog, public;
ALTER FUNCTION public.guard_v107_staff_substitution_effective_leave_end() SET search_path = pg_catalog, public;

COMMENT ON FUNCTION public.lock_v61_staff_substitution_slot() IS
'Trigger-only SECURITY DEFINER boundary for the V61 timetable row lock; runtime receives no timetable UPDATE privilege.';
COMMENT ON FUNCTION public.validate_v60_staff_substitution() IS
'Trigger-only SECURITY DEFINER boundary for V60/V92 eligibility locks and validation; runtime receives no protected-table UPDATE privilege.';
COMMENT ON FUNCTION public.validate_v62_substitute_principal() IS
'Trigger-only SECURITY DEFINER boundary for canonical principal status locking; runtime receives no auth_principals UPDATE privilege.';
COMMENT ON FUNCTION public.guard_v105_staff_substitution_uncovered_period() IS
'Trigger-only SECURITY DEFINER boundary for immutable uncovered-period guard and timetable row locking.';
COMMENT ON FUNCTION public.audit_v105_staff_substitution_uncovered_period() IS
'Trigger-only SECURITY DEFINER boundary for append-only uncovered-period audit writes.';
COMMENT ON FUNCTION public.resolve_v105_staff_substitution_uncovered_period() IS
'Trigger-only SECURITY DEFINER boundary for atomic resolution of an open uncovered period after substitution creation.';
COMMENT ON FUNCTION public.guard_v106_staff_substitution_employment_end_date() IS
'Trigger-only SECURITY DEFINER boundary for employment-end-date row locks and eligibility checks.';
COMMENT ON FUNCTION public.guard_v107_staff_substitution_effective_leave_end() IS
'Trigger-only SECURITY DEFINER boundary for approved-leave effective-end row locks and eligibility checks.';

DO $v108_assert$
DECLARE
  v_name text;
  v_expected text[] := ARRAY[
    'lock_v61_staff_substitution_slot',
    'validate_v60_staff_substitution',
    'validate_v62_substitute_principal',
    'guard_v105_staff_substitution_uncovered_period',
    'audit_v105_staff_substitution_uncovered_period',
    'resolve_v105_staff_substitution_uncovered_period',
    'guard_v106_staff_substitution_employment_end_date',
    'guard_v107_staff_substitution_effective_leave_end'
  ];
BEGIN
  FOREACH v_name IN ARRAY v_expected LOOP
    IF NOT EXISTS (
      SELECT 1
        FROM pg_catalog.pg_proc p
        JOIN pg_catalog.pg_namespace n ON n.oid=p.pronamespace
       WHERE n.nspname='public'
         AND p.proname=v_name
         AND p.prosecdef
         AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
         AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%'
    ) THEN
      RAISE EXCEPTION 'V108 SECURITY DEFINER owner/search_path assertion failed for public.%',v_name;
    END IF;
  END LOOP;
END;
$v108_assert$;
