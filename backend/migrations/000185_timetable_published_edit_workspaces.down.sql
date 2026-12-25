-- V185 rollback is allowed only before any workspace has been created.
DO $v185_down_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V185 down migration must run as school_owner; current_user=%',current_user;
  END IF;
  IF EXISTS (SELECT 1 FROM public.timetable_published_edit_workspaces) THEN
    RAISE EXCEPTION 'V185 cannot be rolled back while Published edit workspace records exist';
  END IF;
END;
$v185_down_check$;

DROP TRIGGER IF EXISTS trg_timetable_edit_workspace_auto_publish_guard ON public.timetable_versions;
DROP FUNCTION IF EXISTS public.guard_timetable_edit_workspace_auto_publish();
DROP FUNCTION IF EXISTS public.list_timetable_versions(BIGINT,BIGINT);

CREATE FUNCTION public.list_timetable_versions(
  p_school_id BIGINT,
  p_academic_year_id BIGINT
)
RETURNS SETOF public.timetable_versions
LANGUAGE SQL
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v185_down_list$
  SELECT v.*
    FROM public.timetable_versions v
   WHERE v.school_id=p_school_id AND v.academic_year_id=p_academic_year_id
     AND NOT EXISTS (
       SELECT 1 FROM public.timetable_version_archives a
        WHERE a.school_id=v.school_id AND a.timetable_version_id=v.id
     )
   ORDER BY v.scope_type,v.scope_key,v.priority DESC,v.day_scope_type,
            v.weekday_mask,v.revision_number DESC,v.id DESC
$v185_down_list$;
ALTER FUNCTION public.list_timetable_versions(BIGINT,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.list_timetable_versions(BIGINT,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.list_timetable_versions(BIGINT,BIGINT) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.list_timetable_versions(BIGINT,BIGINT) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.list_timetable_versions(BIGINT,BIGINT) TO school_runtime;

DROP TABLE public.timetable_published_edit_workspaces;
DROP INDEX public.ux_timetable_publication_lifecycle_event_source;
DROP INDEX public.ux_timetable_publications_id_school_version;
