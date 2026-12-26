-- V188: expose an actor-bound opaque workspace snapshot without revealing the child version ID.
DO $v188_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V188 must run as school_owner; current_user=%',current_user;
  END IF;
  IF to_regprocedure('public.open_timetable_published_edit_workspace(bigint,bigint,bigint,bigint)') IS NULL THEN
    RAISE EXCEPTION 'V188 requires V187 workspace opening';
  END IF;
END;
$v188_owner_check$;

CREATE FUNCTION public.read_timetable_published_edit_workspace(
  p_actor_principal_id BIGINT,
  p_school_id BIGINT,
  p_workspace_id UUID
)
RETURNS TABLE(snapshot JSONB)
LANGUAGE SQL
STABLE
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v188_read$
  SELECT jsonb_build_object(
    'id',w.id,
    'school_id',w.school_id,
    'academic_year_id',w.academic_year_id,
    'source_version_id',w.source_version_id,
    'source_publication_id',w.source_publication_id,
    'source_lifecycle_head_event_id',w.source_lifecycle_head_event_id,
    'content_revision',w.content_revision,
    'state',w.state,
    'expires_at',w.expires_at,
    'version',jsonb_build_object(
      'name',v.name,
      'scope_type',v.scope_type,
      'section_id',v.section_id,
      'day_scope_type',v.day_scope_type,
      'weekday_mask',v.weekday_mask,
      'priority',v.priority,
      'revision_number',v.revision_number,
      'start_date',v.start_date,
      'end_date',v.end_date,
      'auto_publish',v.auto_publish
    ),
    'weekdays',(
      SELECT COALESCE(jsonb_agg(jsonb_build_object(
        'iso_weekday',d.iso_weekday,'day_state',d.day_state,'timing_set_id',d.timing_set_id
      ) ORDER BY d.iso_weekday),'[]'::jsonb)
        FROM public.timetable_version_weekdays d
       WHERE d.school_id=w.school_id AND d.academic_year_id=w.academic_year_id
         AND d.timetable_version_id=w.child_version_id
    ),
    'timing_sets',(
      SELECT COALESCE(jsonb_agg(jsonb_build_object(
        'id',ts.id,'name',ts.name,'sort_order',ts.sort_order
      ) ORDER BY ts.sort_order,ts.id),'[]'::jsonb)
        FROM public.timetable_timing_sets ts
       WHERE ts.school_id=w.school_id AND ts.academic_year_id=w.academic_year_id
         AND ts.timetable_version_id=w.child_version_id
    ),
    'periods',(
      SELECT COALESCE(jsonb_agg(jsonb_build_object(
        'id',p.id,'period_number',p.period_number,'name',p.name,
        'starts_at',to_char(p.starts_at,'HH24:MI'),
        'ends_at',to_char(p.ends_at,'HH24:MI'),
        'is_break',p.is_break,'timing_set_id',p.timing_set_id
      ) ORDER BY ts.sort_order,ts.id,p.period_number,p.id),'[]'::jsonb)
        FROM public.timetable_periods p
        JOIN public.timetable_timing_sets ts
          ON ts.id=p.timing_set_id AND ts.school_id=p.school_id
         AND ts.academic_year_id=p.academic_year_id
       WHERE ts.school_id=w.school_id AND ts.academic_year_id=w.academic_year_id
         AND ts.timetable_version_id=w.child_version_id
    ),
    'entries',(
      SELECT COALESCE(jsonb_agg(jsonb_build_object(
        'id',te.id,'school_id',te.school_id,'academic_year_id',te.academic_year_id,
        'section_id',te.section_id,'section_name',s.name,'class_name',c.name,
        'subject_id',te.subject_id,'subject_name',sub.name,
        'teacher_principal_id',te.teacher_principal_id,'teacher_username',u.username,
        'teacher_subject_assignment_id',te.teacher_subject_assignment_id,
        'period_id',te.period_id,'period_number',p.period_number,'period_name',p.name,
        'starts_at',to_char(p.starts_at,'HH24:MI'),'ends_at',to_char(p.ends_at,'HH24:MI'),
        'day_of_week',te.day_of_week,'room',te.room,
        'has_substitution_history',EXISTS(
          SELECT 1 FROM public.staff_substitutions ss
           WHERE ss.timetable_entry_id=te.id AND ss.school_id=te.school_id
        ),
        'created_at',te.created_at,'updated_at',te.updated_at
      ) ORDER BY te.day_of_week,p.period_number,s.display_order,s.name),'[]'::jsonb)
        FROM public.timetable_entries te
        JOIN public.sections s ON s.id=te.section_id AND s.school_id=te.school_id
         AND s.academic_year_id=te.academic_year_id
        JOIN public.classes c ON c.id=s.class_id AND c.school_id=s.school_id
        JOIN public.subjects sub ON sub.id=te.subject_id AND sub.school_id=te.school_id
        JOIN public.users u ON u.principal_id=te.teacher_principal_id AND u.school_id=te.school_id
        JOIN public.timetable_periods p ON p.id=te.period_id AND p.school_id=te.school_id
         AND p.academic_year_id=te.academic_year_id
       WHERE te.school_id=w.school_id AND te.academic_year_id=w.academic_year_id
         AND te.timetable_version_id=w.child_version_id
    )
  )
    FROM public.timetable_published_edit_workspaces w
    JOIN public.timetable_versions v
      ON v.id=w.child_version_id AND v.school_id=w.school_id
     AND v.academic_year_id=w.academic_year_id
   WHERE w.id=p_workspace_id
     AND w.school_id=p_school_id
     AND w.editor_principal_id=p_actor_principal_id
     AND w.state='editing'
     AND w.expires_at>statement_timestamp()
$v188_read$;

ALTER FUNCTION public.read_timetable_published_edit_workspace(BIGINT,BIGINT,UUID) OWNER TO school_owner;
ALTER FUNCTION public.read_timetable_published_edit_workspace(BIGINT,BIGINT,UUID) SECURITY DEFINER;
ALTER FUNCTION public.read_timetable_published_edit_workspace(BIGINT,BIGINT,UUID) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.read_timetable_published_edit_workspace(BIGINT,BIGINT,UUID) FROM PUBLIC,school_timetable_publisher;
GRANT EXECUTE ON FUNCTION public.read_timetable_published_edit_workspace(BIGINT,BIGINT,UUID) TO school_runtime;

DO $v188_assert$
BEGIN
  IF NOT has_function_privilege('school_runtime','public.read_timetable_published_edit_workspace(bigint,bigint,uuid)','EXECUTE')
     OR has_function_privilege('school_timetable_publisher','public.read_timetable_published_edit_workspace(bigint,bigint,uuid)','EXECUTE')
     OR has_table_privilege('school_runtime','public.timetable_published_edit_workspaces','SELECT')
     OR (SELECT p.prosecdef AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
           AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%'
           FROM pg_catalog.pg_proc p
          WHERE p.oid='public.read_timetable_published_edit_workspace(bigint,bigint,uuid)'::regprocedure) IS DISTINCT FROM TRUE THEN
    RAISE EXCEPTION 'V188 workspace snapshot read security assertions failed';
  END IF;
END;
$v188_assert$;

COMMENT ON FUNCTION public.read_timetable_published_edit_workspace(BIGINT,BIGINT,UUID) IS
'Returns an editor-owned workspace snapshot through its opaque UUID. The child version ID is intentionally omitted; child-owned timing-set, period and allocation IDs are scoped to this workspace.';
