-- V193: expose an owner-controlled source-workspace predicate so generic withdrawal/delete cannot invalidate an open editor.
DO $v193_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V193 must run as school_owner; current_user=%',current_user;
  END IF;
  IF to_regclass('public.timetable_published_edit_workspaces') IS NULL THEN
    RAISE EXCEPTION 'V193 requires V185 workspace storage';
  END IF;
END;
$v193_owner_check$;

CREATE FUNCTION public.has_active_timetable_published_edit_workspace_source(
  p_school_id BIGINT,
  p_academic_year_id BIGINT,
  p_source_version_id BIGINT
)
RETURNS BOOLEAN
LANGUAGE SQL
STABLE
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v193_source$
  SELECT EXISTS (
    SELECT 1 FROM public.timetable_published_edit_workspaces w
     WHERE w.school_id=p_school_id
       AND w.academic_year_id=p_academic_year_id
       AND w.source_version_id=p_source_version_id
       AND w.state='editing'
  )
$v193_source$;

ALTER FUNCTION public.has_active_timetable_published_edit_workspace_source(BIGINT,BIGINT,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.has_active_timetable_published_edit_workspace_source(BIGINT,BIGINT,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.has_active_timetable_published_edit_workspace_source(BIGINT,BIGINT,BIGINT) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.has_active_timetable_published_edit_workspace_source(BIGINT,BIGINT,BIGINT) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.has_active_timetable_published_edit_workspace_source(BIGINT,BIGINT,BIGINT) TO school_runtime,school_timetable_publisher;

DO $v193_assert$
BEGIN
  IF NOT has_function_privilege('school_runtime','public.has_active_timetable_published_edit_workspace_source(bigint,bigint,bigint)','EXECUTE')
     OR NOT has_function_privilege('school_timetable_publisher','public.has_active_timetable_published_edit_workspace_source(bigint,bigint,bigint)','EXECUTE')
     OR has_table_privilege('school_runtime','public.timetable_published_edit_workspaces','SELECT')
     OR has_function_privilege('school_timetable_publisher','public.has_active_timetable_published_edit_workspace_source(bigint,bigint,bigint)','EXECUTE')
     OR has_table_privilege('school_runtime','public.timetable_published_edit_workspaces','SELECT')
     OR (SELECT p.prosecdef AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
           AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%'
           FROM pg_catalog.pg_proc p
          WHERE p.oid='public.has_active_timetable_published_edit_workspace_source(bigint,bigint,bigint)'::regprocedure) IS DISTINCT FROM TRUE THEN
    RAISE EXCEPTION 'V193 active workspace source predicate security assertions failed';
  END IF;
END;
$v193_assert$;
