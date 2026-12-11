-- Assert selected protected objects were created under the dedicated
-- migration owner. Read-only; intended for the disposable PostgreSQL CI DB.
SELECT set_config('app.expected_migration_owner', :'migration_role', false);

DO $ownership_check$
DECLARE
    expected_owner TEXT := current_setting('app.expected_migration_owner');
    actual_owner TEXT;
    relation_name TEXT;
    function_name TEXT;
    expected_security_definer BOOLEAN;
    actual_security_definer BOOLEAN;
    role_is_superuser BOOLEAN;
    role_can_login BOOLEAN;
BEGIN
    SELECT rolsuper, rolcanlogin
      INTO role_is_superuser, role_can_login
      FROM pg_catalog.pg_roles
     WHERE rolname = expected_owner;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'expected migration role % does not exist', expected_owner;
    END IF;
    IF role_is_superuser OR role_can_login THEN
        RAISE EXCEPTION 'migration owner % must be NOLOGIN and non-superuser', expected_owner;
    END IF;

    FOREACH relation_name IN ARRAY ARRAY[
        'audit_events',
        'staff_substitutions',
        'staff_substitution_uncovered_periods'
    ]
    LOOP
        SELECT pg_catalog.pg_get_userbyid(c.relowner)
          INTO actual_owner
          FROM pg_catalog.pg_class c
          JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
         WHERE n.nspname = 'public'
           AND c.relname = relation_name
           AND c.relkind IN ('r', 'p');

        IF NOT FOUND THEN
            RAISE EXCEPTION 'expected protected table public.% does not exist', relation_name;
        END IF;
        IF actual_owner IS DISTINCT FROM expected_owner THEN
            RAISE EXCEPTION 'owner of public.% is %, expected %',
                relation_name, actual_owner, expected_owner;
        END IF;
    END LOOP;

    FOR function_name, expected_security_definer IN
        SELECT *
          FROM (VALUES
            ('provision_school_system_roles', TRUE),
            ('grant_staff_substitution_permissions', TRUE),
            ('reject_audit_event_mutation', FALSE),
            ('guard_v105_staff_substitution_uncovered_period', FALSE),
            ('guard_v106_staff_substitution_employment_end_date', FALSE),
            ('guard_v107_staff_substitution_effective_leave_end', FALSE)
          ) AS expected_functions(name, is_security_definer)
    LOOP
        SELECT pg_catalog.pg_get_userbyid(p.proowner), p.prosecdef
          INTO actual_owner, actual_security_definer
          FROM pg_catalog.pg_proc p
          JOIN pg_catalog.pg_namespace n ON n.oid = p.pronamespace
         WHERE n.nspname = 'public'
           AND p.proname = function_name;

        IF NOT FOUND THEN
            RAISE EXCEPTION 'expected protected function public.% does not exist', function_name;
        END IF;
        IF actual_owner IS DISTINCT FROM expected_owner THEN
            RAISE EXCEPTION 'owner of public.%() is %, expected %',
                function_name, actual_owner, expected_owner;
        END IF;
        IF actual_security_definer IS DISTINCT FROM expected_security_definer THEN
            RAISE EXCEPTION 'SECURITY DEFINER flag for public.%() is %, expected %',
                function_name, actual_security_definer, expected_security_definer;
        END IF;
    END LOOP;
END;
$ownership_check$;
