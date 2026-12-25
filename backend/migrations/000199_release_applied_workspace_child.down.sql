-- V199 down is blocked after any workspace child has been successfully applied.
DO $v199_down_guard$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V199 down must run as school_owner; current_user=%',current_user;
  END IF;
  IF EXISTS (SELECT 1 FROM public.timetable_published_edit_workspaces WHERE state='applied') THEN
    RAISE EXCEPTION 'V199 rollback blocked: applied workspace children are active timetable history';
  END IF;
END;
$v199_down_guard$;

CREATE OR REPLACE FUNCTION public.is_timetable_published_edit_workspace_child(
  p_school_id BIGINT,p_academic_year_id BIGINT,p_version_id BIGINT
)
RETURNS BOOLEAN
LANGUAGE SQL
STABLE
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v199_down_child$
  SELECT EXISTS (
    SELECT 1 FROM public.timetable_published_edit_workspaces w
     WHERE w.school_id=p_school_id AND w.academic_year_id=p_academic_year_id
       AND w.child_version_id=p_version_id
  )
$v199_down_child$;

CREATE OR REPLACE FUNCTION public.list_timetable_versions(p_school_id BIGINT,p_academic_year_id BIGINT)
RETURNS SETOF public.timetable_versions
LANGUAGE SQL
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v199_down_list$
  SELECT v.* FROM public.timetable_versions v
   WHERE v.school_id=p_school_id AND v.academic_year_id=p_academic_year_id
     AND NOT EXISTS (SELECT 1 FROM public.timetable_version_archives a WHERE a.school_id=v.school_id AND a.timetable_version_id=v.id)
     AND NOT EXISTS (SELECT 1 FROM public.timetable_published_edit_workspaces w WHERE w.school_id=v.school_id AND w.child_version_id=v.id)
   ORDER BY v.scope_type,v.scope_key,v.priority DESC,v.day_scope_type,v.weekday_mask,v.revision_number DESC,v.id DESC
$v199_down_list$;
ALTER FUNCTION public.is_timetable_published_edit_workspace_child(BIGINT,BIGINT,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.is_timetable_published_edit_workspace_child(BIGINT,BIGINT,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.is_timetable_published_edit_workspace_child(BIGINT,BIGINT,BIGINT) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.is_timetable_published_edit_workspace_child(BIGINT,BIGINT,BIGINT) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.is_timetable_published_edit_workspace_child(BIGINT,BIGINT,BIGINT) TO school_runtime,school_timetable_publisher;
ALTER FUNCTION public.list_timetable_versions(BIGINT,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.list_timetable_versions(BIGINT,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.list_timetable_versions(BIGINT,BIGINT) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.list_timetable_versions(BIGINT,BIGINT) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.list_timetable_versions(BIGINT,BIGINT) TO school_runtime;
