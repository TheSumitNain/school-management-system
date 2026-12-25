-- V199: release successfully applied workspace children into the normal timetable lifecycle.
DO $v199_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V199 must run as school_owner; current_user=%',current_user;
  END IF;
  IF to_regclass('public.timetable_published_edit_workspaces') IS NULL
     OR to_regprocedure('public.is_timetable_published_edit_workspace_child(bigint,bigint,bigint)') IS NULL
     OR to_regprocedure('public.list_timetable_versions(bigint,bigint)') IS NULL THEN
    RAISE EXCEPTION 'V199 requires Published-edit workspace child predicate and version list';
  END IF;
END;
$v199_owner_check$;

CREATE OR REPLACE FUNCTION public.is_timetable_published_edit_workspace_child(
  p_school_id BIGINT,p_academic_year_id BIGINT,p_version_id BIGINT
)
RETURNS BOOLEAN
LANGUAGE SQL
STABLE
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v199_workspace_child$
  SELECT EXISTS (
    SELECT 1 FROM public.timetable_published_edit_workspaces w
     WHERE w.school_id=p_school_id
       AND w.academic_year_id=p_academic_year_id
       AND w.child_version_id=p_version_id
       AND w.state<>'applied'
  )
$v199_workspace_child$;

ALTER FUNCTION public.is_timetable_published_edit_workspace_child(BIGINT,BIGINT,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.is_timetable_published_edit_workspace_child(BIGINT,BIGINT,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.is_timetable_published_edit_workspace_child(BIGINT,BIGINT,BIGINT) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.is_timetable_published_edit_workspace_child(BIGINT,BIGINT,BIGINT) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.is_timetable_published_edit_workspace_child(BIGINT,BIGINT,BIGINT) TO school_runtime,school_timetable_publisher;

CREATE OR REPLACE FUNCTION public.list_timetable_versions(
  p_school_id BIGINT,p_academic_year_id BIGINT
)
RETURNS SETOF public.timetable_versions
LANGUAGE SQL
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v199_list$
  SELECT v.*
    FROM public.timetable_versions v
   WHERE v.school_id=p_school_id
     AND v.academic_year_id=p_academic_year_id
     AND NOT EXISTS (
       SELECT 1 FROM public.timetable_version_archives a
        WHERE a.school_id=v.school_id AND a.timetable_version_id=v.id
     )
     AND NOT EXISTS (
       SELECT 1 FROM public.timetable_published_edit_workspaces w
        WHERE w.school_id=v.school_id AND w.child_version_id=v.id
          AND w.state<>'applied'
     )
   ORDER BY v.scope_type,v.scope_key,v.priority DESC,v.day_scope_type,
            v.weekday_mask,v.revision_number DESC,v.id DESC
$v199_list$;

ALTER FUNCTION public.list_timetable_versions(BIGINT,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.list_timetable_versions(BIGINT,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.list_timetable_versions(BIGINT,BIGINT) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.list_timetable_versions(BIGINT,BIGINT) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.list_timetable_versions(BIGINT,BIGINT) TO school_runtime;

DO $v199_assert$
BEGIN
  IF NOT has_function_privilege('school_runtime','public.is_timetable_published_edit_workspace_child(bigint,bigint,bigint)','EXECUTE')
     OR NOT has_function_privilege('school_timetable_publisher','public.is_timetable_published_edit_workspace_child(bigint,bigint,bigint)','EXECUTE')
     OR NOT has_function_privilege('school_runtime','public.list_timetable_versions(bigint,bigint)','EXECUTE')
     OR has_table_privilege('school_runtime','public.timetable_published_edit_workspaces','SELECT')
     OR pg_catalog.regexp_replace(
          pg_catalog.pg_get_functiondef('public.is_timetable_published_edit_workspace_child(bigint,bigint,bigint)'::regprocedure),
          '[[:space:]]+', '', 'g'
        ) NOT LIKE '%state<>''applied''%'
     OR pg_catalog.regexp_replace(
          pg_catalog.pg_get_functiondef('public.list_timetable_versions(bigint,bigint)'::regprocedure),
          '[[:space:]]+', '', 'g'
        ) NOT LIKE '%w.state<>''applied''%' THEN
    RAISE EXCEPTION 'V199 applied-child release or workspace privilege assertions failed';
  END IF;
END;
$v199_assert$;

COMMENT ON FUNCTION public.is_timetable_published_edit_workspace_child(BIGINT,BIGINT,BIGINT) IS
'Returns true only while a workspace child remains staged, discarded or expired. After atomic Apply, the successor is released into the normal Published timetable lifecycle and may be listed, resolved and used by operational substitution workflows.';
