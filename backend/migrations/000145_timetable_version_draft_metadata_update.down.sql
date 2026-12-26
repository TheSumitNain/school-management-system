-- V145 rollback removes only the new entry point; no timetable data is changed.
DO $v145_down_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V145 rollback must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v145_down_owner_check$;

DO $v145_revoke_runtime$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname='school_runtime') THEN
    REVOKE EXECUTE ON FUNCTION public.update_timetable_version_draft(BIGINT,BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT) FROM school_runtime;
  END IF;
END;
$v145_revoke_runtime$;

DROP FUNCTION IF EXISTS public.update_timetable_version_draft(BIGINT,BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT);
