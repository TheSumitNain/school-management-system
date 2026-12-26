-- V147 rollback restores runtime access to the previous metadata contracts.
DO $v147_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V147 rollback must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v147_owner_check$;
DO $v147_restore_grants$
BEGIN
  IF EXISTS(SELECT 1 FROM pg_catalog.pg_roles WHERE rolname='school_runtime') THEN
    GRANT EXECUTE ON FUNCTION public.create_timetable_version_draft(BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT) TO school_runtime;
    GRANT EXECUTE ON FUNCTION public.update_timetable_version_draft(BIGINT,BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT) TO school_runtime;
    REVOKE EXECUTE ON FUNCTION public.create_timetable_version_draft(BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT,DATE,DATE,BOOLEAN) FROM school_runtime;
    REVOKE EXECUTE ON FUNCTION public.update_timetable_version_draft(BIGINT,BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT,DATE,DATE,BOOLEAN) FROM school_runtime;
  END IF;
END;
$v147_restore_grants$;
DROP FUNCTION IF EXISTS public.create_timetable_version_draft(BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT,DATE,DATE,BOOLEAN);
DROP FUNCTION IF EXISTS public.update_timetable_version_draft(BIGINT,BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT,DATE,DATE,BOOLEAN);
