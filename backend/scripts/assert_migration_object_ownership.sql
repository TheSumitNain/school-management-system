-- Assert selected protected objects were created under the dedicated
-- migration owner. Read-only; intended for the disposable PostgreSQL CI DB.
SELECT set_config('app.expected_migration_owner', :'migration_role', false);
SELECT set_config('app.expected_migration_login', :'migration_login', false);

DO $ownership_check$
DECLARE
    expected_owner TEXT := current_setting('app.expected_migration_owner');
    actual_owner TEXT;
    relation_name TEXT;
    function_name TEXT;
    expected_security_definer BOOLEAN;
    actual_security_definer BOOLEAN;
    actual_function_config TEXT[];
    role_is_superuser BOOLEAN;
    role_can_login BOOLEAN;
    login_is_superuser BOOLEAN;
    login_can_login BOOLEAN;
    login_can_createdb BOOLEAN;
    login_can_createrole BOOLEAN;
    membership_can_set BOOLEAN;
    membership_can_inherit BOOLEAN;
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

    SELECT rolsuper, rolcanlogin, rolcreatedb, rolcreaterole
      INTO login_is_superuser, login_can_login, login_can_createdb, login_can_createrole
      FROM pg_catalog.pg_roles
     WHERE rolname = current_setting('app.expected_migration_login');

    IF NOT FOUND THEN
        RAISE EXCEPTION 'expected migration login % does not exist',
            current_setting('app.expected_migration_login');
    END IF;
    IF login_is_superuser OR NOT login_can_login OR login_can_createdb OR login_can_createrole THEN
        RAISE EXCEPTION 'migration login % must be LOGIN, non-superuser, NOCREATEDB and NOCREATEROLE',
            current_setting('app.expected_migration_login');
    END IF;

    SELECT m.set_option, m.inherit_option
      INTO membership_can_set, membership_can_inherit
      FROM pg_catalog.pg_auth_members m
      JOIN pg_catalog.pg_roles granted_role ON granted_role.oid = m.roleid
      JOIN pg_catalog.pg_roles member_role ON member_role.oid = m.member
     WHERE granted_role.rolname = expected_owner
       AND member_role.rolname = current_setting('app.expected_migration_login');

    IF NOT FOUND OR NOT membership_can_set OR membership_can_inherit THEN
        RAISE EXCEPTION 'migration login % must have SET TRUE and INHERIT FALSE membership for %',
            current_setting('app.expected_migration_login'), expected_owner;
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
            ('lock_v61_staff_substitution_slot', TRUE),
            ('validate_v60_staff_substitution', TRUE),
            ('validate_v62_substitute_principal', TRUE),
            ('guard_v105_staff_substitution_uncovered_period', TRUE),
            ('audit_v105_staff_substitution_uncovered_period', TRUE),
            ('resolve_v105_staff_substitution_uncovered_period', TRUE),
            ('guard_v106_staff_substitution_employment_end_date', TRUE),
            ('guard_v107_staff_substitution_effective_leave_end', TRUE),
            ('guard_v109_staff_substitution_employment_period_update', TRUE),
            ('guard_v110_staff_substitution_joining_date', TRUE)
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

    -- V130/V133 retain the private signed append wrapper, while V169 routes
    -- publication through the lifecycle wrapper and moves publisher EXECUTE there.
    SELECT pg_catalog.pg_get_userbyid(p.proowner),p.prosecdef,p.proconfig
      INTO actual_owner,actual_security_definer,actual_function_config
      FROM pg_catalog.pg_proc p
     WHERE p.oid = 'public.publish_timetable_version(bigint,bigint,bigint,bigint,date,text,bigint,text,bytea,bytea,timestamp with time zone,bytea)'::pg_catalog.regprocedure;
    IF NOT FOUND OR actual_owner IS DISTINCT FROM expected_owner OR NOT actual_security_definer THEN
        RAISE EXCEPTION 'V130 private signed publication wrapper owner or SECURITY DEFINER boundary is invalid';
    END IF;
    IF NOT ('search_path=pg_catalog, public, pg_temp' = ANY(COALESCE(actual_function_config, ARRAY[]::TEXT[]))) THEN
        RAISE EXCEPTION 'V133 private signed publication wrapper must pin search_path to pg_catalog, public, pg_temp';
    END IF;
    IF has_function_privilege('school_runtime','public.publish_timetable_version(bigint,bigint,bigint,bigint,date,text,bigint,text,bytea,bytea,timestamp with time zone,bytea)','EXECUTE')
       OR has_function_privilege('school_timetable_publisher','public.publish_timetable_version(bigint,bigint,bigint,bigint,date,text,bigint,text,bytea,bytea,timestamp with time zone,bytea)','EXECUTE') THEN
        RAISE EXCEPTION 'V169 private publication wrapper must be inaccessible to runtime and publisher';
    END IF;

    SELECT pg_catalog.pg_get_userbyid(p.proowner),p.prosecdef,p.proconfig
      INTO actual_owner,actual_security_definer,actual_function_config
      FROM pg_catalog.pg_proc p
     WHERE p.oid = 'public.publish_timetable_version_with_lifecycle(bigint,bigint,bigint,bigint,date,text,bigint,text,bytea,bytea,timestamp with time zone,bytea)'::pg_catalog.regprocedure;
    IF NOT FOUND OR actual_owner IS DISTINCT FROM expected_owner OR NOT actual_security_definer THEN
        RAISE EXCEPTION 'V169 lifecycle publication wrapper owner or SECURITY DEFINER boundary is invalid';
    END IF;
    IF NOT ('search_path=pg_catalog, public' = ANY(COALESCE(actual_function_config, ARRAY[]::TEXT[]))) THEN
        RAISE EXCEPTION 'V169 lifecycle publication wrapper must pin search_path to pg_catalog, public';
    END IF;
    IF has_function_privilege('school_runtime','public.publish_timetable_version_with_lifecycle(bigint,bigint,bigint,bigint,date,text,bigint,text,bytea,bytea,timestamp with time zone,bytea)','EXECUTE')
       OR NOT has_function_privilege('school_timetable_publisher','public.publish_timetable_version_with_lifecycle(bigint,bigint,bigint,bigint,date,text,bigint,text,bytea,bytea,timestamp with time zone,bytea)','EXECUTE') THEN
        RAISE EXCEPTION 'V169 lifecycle publication wrapper grants are invalid';
    END IF;

    SELECT pg_catalog.pg_get_userbyid(p.proowner),p.prosecdef,p.proconfig
      INTO actual_owner,actual_security_definer,actual_function_config
      FROM pg_catalog.pg_proc p
     WHERE p.oid = 'public.publish_timetable_version_unverified(bigint,bigint,bigint,bigint,date,text,bigint)'::pg_catalog.regprocedure;
    IF NOT FOUND OR actual_owner IS DISTINCT FROM expected_owner OR NOT actual_security_definer THEN
        RAISE EXCEPTION 'private V129 publication writer owner or SECURITY DEFINER boundary is invalid';
    END IF;
    IF NOT ('search_path=pg_catalog, public, pg_temp' = ANY(COALESCE(actual_function_config, ARRAY[]::TEXT[]))) THEN
        RAISE EXCEPTION 'V133 private V129 writer must pin search_path to pg_catalog, public, pg_temp';
    END IF;
    IF has_function_privilege('school_runtime','public.publish_timetable_version_unverified(bigint,bigint,bigint,bigint,date,text,bigint)','EXECUTE')
       OR has_function_privilege('school_timetable_publisher','public.publish_timetable_version_unverified(bigint,bigint,bigint,bigint,date,text,bigint)','EXECUTE') THEN
        RAISE EXCEPTION 'private V129 publication writer must not be executable by runtime or publisher';
    END IF;

    SELECT pg_catalog.pg_get_userbyid(p.proowner),p.prosecdef,p.proconfig
      INTO actual_owner,actual_security_definer,actual_function_config
      FROM pg_catalog.pg_proc p
     WHERE p.oid = 'public.consume_timetable_publication_assertion(text,bytea,bytea,timestamp with time zone,bytea,bigint,bigint,bigint,bigint,date,text,bigint)'::pg_catalog.regprocedure;
    IF NOT FOUND OR actual_owner IS DISTINCT FROM expected_owner OR NOT actual_security_definer THEN
        RAISE EXCEPTION 'V130 assertion verifier owner or SECURITY DEFINER boundary is invalid';
    END IF;
    IF NOT ('search_path=pg_catalog, public, pg_temp' = ANY(COALESCE(actual_function_config, ARRAY[]::TEXT[]))) THEN
        RAISE EXCEPTION 'V133 assertion verifier must pin search_path to pg_catalog, public, pg_temp';
    END IF;
    IF has_function_privilege('school_runtime','public.consume_timetable_publication_assertion(text,bytea,bytea,timestamp with time zone,bytea,bigint,bigint,bigint,bigint,date,text,bigint)','EXECUTE')
       OR has_function_privilege('school_timetable_publisher','public.consume_timetable_publication_assertion(text,bytea,bytea,timestamp with time zone,bytea,bigint,bigint,bigint,bigint,date,text,bigint)','EXECUTE') THEN
        RAISE EXCEPTION 'V130 assertion verifier must remain private to its owner-controlled wrapper';
    END IF;
END;
$ownership_check$;
