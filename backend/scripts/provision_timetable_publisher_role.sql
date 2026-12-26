-- Create or validate the isolated timetable publisher login role.
-- Run only through the separately approved deployment-owner process.
-- This script intentionally creates no password. After creation, set it with
-- the psql interactive \\password command and store it in the secret manager.
-- Example:
--   psql ... -v database_name='school_management' \
--     -f backend/scripts/provision_timetable_publisher_role.sql
--   \\password school_timetable_publisher
\set ON_ERROR_STOP on

DO $role$
DECLARE
  v_role RECORD;
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_roles
     WHERE rolname=current_user AND (rolsuper OR rolcreaterole)
  ) THEN
    RAISE EXCEPTION 'publisher role provisioning requires a cluster role administrator';
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_roles
     WHERE rolname='school_timetable_publisher'
  ) THEN
    CREATE ROLE school_timetable_publisher
      LOGIN NOINHERIT NOSUPERUSER NOCREATEDB NOCREATEROLE
      NOREPLICATION NOBYPASSRLS CONNECTION LIMIT 8;
  END IF;

  SELECT rolsuper,rolinherit,rolcreaterole,rolcreatedb,rolreplication,
         rolbypassrls,rolcanlogin,rolconnlimit
    INTO v_role
    FROM pg_catalog.pg_roles
   WHERE rolname='school_timetable_publisher';

  IF v_role.rolsuper OR v_role.rolinherit OR v_role.rolcreaterole
     OR v_role.rolcreatedb OR v_role.rolreplication OR v_role.rolbypassrls
     OR NOT v_role.rolcanlogin OR v_role.rolconnlimit <> 8 THEN
    RAISE EXCEPTION 'existing school_timetable_publisher role does not match the approved least-privilege contract';
  END IF;

  IF EXISTS (
    SELECT 1
      FROM pg_catalog.pg_auth_members m
     WHERE m.member=(SELECT oid FROM pg_catalog.pg_roles WHERE rolname='school_timetable_publisher')
        OR m.roleid=(SELECT oid FROM pg_catalog.pg_roles WHERE rolname='school_timetable_publisher')
  ) THEN
    RAISE EXCEPTION 'school_timetable_publisher must have no role memberships in either direction';
  END IF;
END;
$role$;

GRANT CONNECT ON DATABASE :"database_name" TO school_timetable_publisher;
