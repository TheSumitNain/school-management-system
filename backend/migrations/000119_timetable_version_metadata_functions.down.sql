DO $v119_down_preflight$
BEGIN
  IF EXISTS (SELECT 1 FROM public.timetable_versions) THEN
    RAISE EXCEPTION 'V119 rollback refused: timetable version data exists; preserve version history and use a forward migration';
  END IF;
END;
$v119_down_preflight$;

DO $v119_revoke_runtime$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname='school_runtime') THEN
    REVOKE EXECUTE ON FUNCTION public.list_timetable_versions(BIGINT,BIGINT) FROM school_runtime;
    REVOKE EXECUTE ON FUNCTION public.create_timetable_version_draft(BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT) FROM school_runtime;
  END IF;
END;
$v119_revoke_runtime$;

DROP FUNCTION IF EXISTS public.create_timetable_version_draft(BIGINT,BIGINT,BIGINT,TEXT,BIGINT,TEXT,SMALLINT,INTEGER,TEXT);
DROP FUNCTION IF EXISTS public.list_timetable_versions(BIGINT,BIGINT);
