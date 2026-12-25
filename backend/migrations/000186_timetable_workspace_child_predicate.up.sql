-- V186: expose a narrow owner-controlled workspace-child predicate to runtime.
DO $v186_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V186 must run as school_owner; current_user=%', current_user;
  END IF;
  IF to_regclass('public.timetable_published_edit_workspaces') IS NULL THEN
    RAISE EXCEPTION 'V186 requires V185 Published edit workspace storage';
  END IF;
END;
$v186_owner_check$;

CREATE OR REPLACE FUNCTION public.is_timetable_published_edit_workspace_child(
  p_school_id BIGINT,
  p_academic_year_id BIGINT,
  p_version_id BIGINT
)
RETURNS BOOLEAN
LANGUAGE SQL
STABLE
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v186_workspace_child$
  SELECT EXISTS (
    SELECT 1
      FROM public.timetable_published_edit_workspaces w
     WHERE w.school_id=p_school_id
       AND w.academic_year_id=p_academic_year_id
       AND w.child_version_id=p_version_id
  )
$v186_workspace_child$;

ALTER FUNCTION public.is_timetable_published_edit_workspace_child(BIGINT,BIGINT,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.is_timetable_published_edit_workspace_child(BIGINT,BIGINT,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.is_timetable_published_edit_workspace_child(BIGINT,BIGINT,BIGINT) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.is_timetable_published_edit_workspace_child(BIGINT,BIGINT,BIGINT) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.is_timetable_published_edit_workspace_child(BIGINT,BIGINT,BIGINT) TO school_runtime,school_timetable_publisher;

DO $v186_assert$
BEGIN
  IF NOT has_function_privilege('school_runtime','public.is_timetable_published_edit_workspace_child(bigint,bigint,bigint)','EXECUTE')
     OR NOT has_function_privilege('school_timetable_publisher','public.is_timetable_published_edit_workspace_child(bigint,bigint,bigint)','EXECUTE')
     OR has_table_privilege('school_runtime','public.timetable_published_edit_workspaces','SELECT')
     OR has_table_privilege('school_timetable_publisher','public.timetable_published_edit_workspaces','SELECT') THEN
    RAISE EXCEPTION 'V186 workspace-child predicate privilege assertions failed';
  END IF;
END;
$v186_assert$;
