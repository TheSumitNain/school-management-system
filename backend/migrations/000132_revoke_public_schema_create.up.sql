-- V132: remove the legacy PUBLIC CREATE grant on the public schema.
-- The dedicated publisher must never inherit schema-creation rights from PUBLIC.
DO $v132_preflight$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V132 must run as school_owner; current_user=%', current_user;
  END IF;
  IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname='school_timetable_publisher')
     OR NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname='school_runtime') THEN
    RAISE EXCEPTION 'V132 requires the provisioned publisher and runtime roles';
  END IF;
END;
$v132_preflight$;

REVOKE CREATE ON SCHEMA public FROM PUBLIC;
REVOKE CREATE ON SCHEMA public FROM school_runtime, school_timetable_publisher;

DO $v132_assertions$
BEGIN
  IF has_schema_privilege('school_timetable_publisher','public','CREATE')
     OR has_schema_privilege('school_runtime','public','CREATE') THEN
    RAISE EXCEPTION 'V132 failed to remove public-schema CREATE from publisher/runtime';
  END IF;
END;
$v132_assertions$;
