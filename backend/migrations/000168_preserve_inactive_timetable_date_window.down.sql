-- V168 rollback: restore the V168 rollback restores V167 date-window advancement behavior.
DO $v167_owner_check$ BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V167 must run as school_owner; current_user=%', current_user;
  END IF;
END; $v167_owner_check$;

CREATE OR REPLACE FUNCTION public.create_timetable_revision_from_inactive(
  p_actor_principal_id BIGINT,
  p_school_id BIGINT,
  p_source_version_id BIGINT
)
RETURNS SETOF public.timetable_versions
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $v167_clone$
DECLARE
  v_source public.timetable_versions%ROWTYPE;
  v_new public.timetable_versions%ROWTYPE;
  v_source_publication_id BIGINT;
  v_last_effective_date DATE;
  v_new_start DATE;
  v_new_end DATE;
  v_year_end DATE;
  v_duration INTEGER;
  v_set RECORD;
  v_period RECORD;
  v_new_set_id BIGINT;
  v_new_period_id BIGINT;
  v_set_map JSONB := '{}'::JSONB;
  v_period_map JSONB := '{}'::JSONB;
  v_source_set_count BIGINT;
  v_source_period_count BIGINT;
  v_source_entry_count BIGINT;
  v_cloned_set_count BIGINT;
  v_cloned_period_count BIGINT;
  v_cloned_entry_count BIGINT;
BEGIN
  IF p_actor_principal_id IS NULL OR p_actor_principal_id <= 0
     OR p_school_id IS NULL OR p_school_id <= 0
     OR p_source_version_id IS NULL OR p_source_version_id <= 0 THEN
    RAISE EXCEPTION 'invalid inactive timetable revision input' USING ERRCODE='23514';
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM public.users u JOIN public.schools s ON s.id=u.school_id
     WHERE u.principal_id=p_actor_principal_id AND u.school_id=p_school_id
       AND u.status='active' AND s.status='active'
  ) THEN
    RAISE EXCEPTION 'timetable revision actor is not active in this school' USING ERRCODE='42501';
  END IF;

  PERFORM pg_catalog.pg_advisory_xact_lock(
    pg_catalog.hashtextextended('school-schedule-write:' || p_school_id::TEXT, 0)
  );

  SELECT v.* INTO v_source
    FROM public.timetable_versions v
   WHERE v.id=p_source_version_id AND v.school_id=p_school_id
   FOR UPDATE;
  IF NOT FOUND OR v_source.status <> 'published' THEN
    RAISE EXCEPTION 'only a published inactive timetable can be copied' USING ERRCODE='55000';
  END IF;

  IF EXISTS (SELECT 1 FROM public.timetable_version_archives a
              WHERE a.school_id=p_school_id AND a.timetable_version_id=p_source_version_id) THEN
    RAISE EXCEPTION 'this inactive timetable has already been copied and archived' USING ERRCODE='55000';
  END IF;

  SELECT p.id INTO v_source_publication_id
    FROM public.timetable_publications p
   WHERE p.school_id=p_school_id AND p.academic_year_id=v_source.academic_year_id
     AND p.timetable_version_id=p_source_version_id;
  IF v_source_publication_id IS NULL THEN
    RAISE EXCEPTION 'published timetable has no publication ledger record; copy was blocked' USING ERRCODE='55000';
  END IF;

  IF NOT EXISTS (SELECT 1 FROM public.timetable_publication_school_lineage l
                  WHERE l.school_id=p_school_id AND l.publication_id=v_source_publication_id) THEN
    RAISE EXCEPTION 'timetable publication lineage is incomplete; copy was blocked' USING ERRCODE='55000';
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM public.timetable_publication_school_lineage child
     WHERE child.school_id=p_school_id AND child.predecessor_publication_id=v_source_publication_id
    UNION ALL
    SELECT 1 FROM public.timetable_publications child
     WHERE child.school_id=p_school_id AND child.supersedes_publication_id=v_source_publication_id
  ) THEN
    RAISE EXCEPTION 'currently published timetable cannot be copied as inactive; publish another timetable first' USING ERRCODE='55000';
  END IF;

  IF EXISTS (SELECT 1 FROM public.timetable_publication_schedules s
              WHERE s.school_id=p_school_id AND s.timetable_version_id=p_source_version_id
                AND s.status IN ('scheduled','processing')) THEN
    RAISE EXCEPTION 'cancel the pending Auto-publish schedule before creating a revision' USING ERRCODE='55000';
  END IF;

  SELECT ay.ends_on INTO v_year_end
    FROM public.academic_years ay
   WHERE ay.id=v_source.academic_year_id AND ay.school_id=p_school_id
     AND ay.status <> 'closed';
  IF v_year_end IS NULL THEN
    RAISE EXCEPTION 'timetable academic year is missing or closed' USING ERRCODE='23503';
  END IF;

  -- Legacy publications created before configured validity dates were
  -- enforced may still have a NULL End Date. Their effective window is
  -- unknown, so a finite clone date cannot be proven non-overlapping.
  -- Fail closed instead of silently ignoring those published versions.
  IF EXISTS (
    SELECT 1
      FROM public.timetable_publications p
      JOIN public.timetable_versions v
        ON v.id=p.timetable_version_id AND v.school_id=p.school_id
       AND v.academic_year_id=p.academic_year_id
     WHERE p.school_id=p_school_id
       AND v.status='published'
       AND v.end_date IS NULL
  ) THEN
    RAISE EXCEPTION 'a published timetable has no configured End Date; resolve its validity range before creating a revision'
      USING ERRCODE='55000';
  END IF;

  -- The signed publication chain is school-wide across academic years.
  -- Advance beyond every published validity window and active scheduled
  -- validity window, not merely the source academic year's local history.
  SELECT GREATEST(
           COALESCE((SELECT max(p.effective_from) FROM public.timetable_publications p
                      WHERE p.school_id=p_school_id), DATE '-infinity'),
           COALESCE((SELECT max(v.end_date) FROM public.timetable_versions v
                      WHERE v.school_id=p_school_id AND v.status='published'
                        AND v.end_date IS NOT NULL), DATE '-infinity'),
           COALESCE((SELECT max(GREATEST(s.effective_from,COALESCE(v.end_date,s.effective_from)))
                        FROM public.timetable_publication_schedules s
                        JOIN public.timetable_versions v
                          ON v.id=s.timetable_version_id AND v.school_id=s.school_id
                         AND v.academic_year_id=s.academic_year_id
                       WHERE s.school_id=p_school_id
                         AND s.status IN ('scheduled','processing')), DATE '-infinity')
         )
    INTO v_last_effective_date;
  IF v_last_effective_date = DATE '-infinity' THEN
    RAISE EXCEPTION 'publication history is unavailable; revision was not created' USING ERRCODE='55000';
  END IF;

  v_new_start := v_last_effective_date + 1;
  IF v_new_start > v_year_end THEN
    RAISE EXCEPTION 'no dates remain in this academic year after the latest published or scheduled timetable' USING ERRCODE='55000';
  END IF;
  v_duration := GREATEST(0, COALESCE(v_source.end_date - v_source.start_date, 0));
  v_new_end := LEAST(v_year_end, v_new_start + v_duration);

  SELECT * INTO v_new FROM public.create_timetable_version_draft(
    p_actor_principal_id, p_school_id, v_source.academic_year_id,
    v_source.scope_type, v_source.section_id, v_source.day_scope_type,
    v_source.weekday_mask, v_source.priority, v_source.name,
    v_new_start, v_new_end, FALSE
  );

  UPDATE public.timetable_versions
     SET source_version_id=p_source_version_id
   WHERE id=v_new.id AND school_id=p_school_id
  RETURNING * INTO v_new;

  FOR v_set IN
    SELECT ts.* FROM public.timetable_timing_sets ts
     WHERE ts.school_id=p_school_id AND ts.academic_year_id=v_source.academic_year_id
       AND ts.timetable_version_id=p_source_version_id
     ORDER BY ts.sort_order,ts.id
  LOOP
    INSERT INTO public.timetable_timing_sets
      (school_id,academic_year_id,timetable_version_id,name,sort_order,created_by_principal_id)
    VALUES (p_school_id,v_source.academic_year_id,v_new.id,v_set.name,v_set.sort_order,p_actor_principal_id)
    RETURNING id INTO v_new_set_id;
    v_set_map := pg_catalog.jsonb_set(v_set_map, ARRAY[v_set.id::TEXT], pg_catalog.to_jsonb(v_new_set_id), TRUE);
  END LOOP;

  UPDATE public.timetable_version_weekdays target
     SET day_state=source.day_state,
         timing_set_id=CASE WHEN source.timing_set_id IS NULL THEN NULL
                            ELSE (v_set_map ->> source.timing_set_id::TEXT)::BIGINT END,
         updated_by_principal_id=p_actor_principal_id,
         updated_at=statement_timestamp()
    FROM public.timetable_version_weekdays source
   WHERE source.school_id=p_school_id
     AND source.academic_year_id=v_source.academic_year_id
     AND source.timetable_version_id=p_source_version_id
     AND target.school_id=p_school_id
     AND target.academic_year_id=v_source.academic_year_id
     AND target.timetable_version_id=v_new.id
     AND target.iso_weekday=source.iso_weekday;

  FOR v_period IN
    SELECT p.*
      FROM public.timetable_periods p
      JOIN public.timetable_timing_sets ts ON ts.id=p.timing_set_id
     WHERE ts.school_id=p_school_id AND ts.academic_year_id=v_source.academic_year_id
       AND ts.timetable_version_id=p_source_version_id
     ORDER BY p.timing_set_id,p.period_number,p.id
  LOOP
    v_new_set_id := (v_set_map ->> v_period.timing_set_id::TEXT)::BIGINT;
    IF v_new_set_id IS NULL THEN
      RAISE EXCEPTION 'a source period has no copied timing set; revision copy was blocked' USING ERRCODE='55000';
    END IF;
    INSERT INTO public.timetable_periods
      (school_id,academic_year_id,period_number,name,starts_at,ends_at,is_break,timing_set_id)
    VALUES (p_school_id,v_source.academic_year_id,v_period.period_number,v_period.name,
            v_period.starts_at,v_period.ends_at,v_period.is_break,v_new_set_id)
    RETURNING id INTO v_new_period_id;
    v_period_map := pg_catalog.jsonb_set(v_period_map, ARRAY[v_period.id::TEXT], pg_catalog.to_jsonb(v_new_period_id), TRUE);
  END LOOP;

  INSERT INTO public.timetable_entries
    (school_id,academic_year_id,section_id,subject_id,teacher_principal_id,
     teacher_subject_assignment_id,period_id,day_of_week,room,
     created_by_principal_id,updated_by_principal_id,timetable_version_id)
  SELECT e.school_id,e.academic_year_id,e.section_id,e.subject_id,e.teacher_principal_id,
         e.teacher_subject_assignment_id,(v_period_map ->> e.period_id::TEXT)::BIGINT,e.day_of_week,e.room,
         p_actor_principal_id,p_actor_principal_id,v_new.id
    FROM public.timetable_entries e
   WHERE e.school_id=p_school_id AND e.academic_year_id=v_source.academic_year_id
     AND e.timetable_version_id=p_source_version_id
     AND v_period_map ->> e.period_id::TEXT IS NOT NULL
   ORDER BY e.id;

  SELECT count(*) INTO v_source_set_count FROM public.timetable_timing_sets
   WHERE school_id=p_school_id AND academic_year_id=v_source.academic_year_id AND timetable_version_id=p_source_version_id;
  SELECT count(*) INTO v_source_period_count FROM public.timetable_periods p
   JOIN public.timetable_timing_sets ts ON ts.id=p.timing_set_id
   WHERE ts.school_id=p_school_id AND ts.academic_year_id=v_source.academic_year_id AND ts.timetable_version_id=p_source_version_id;
  SELECT count(*) INTO v_source_entry_count FROM public.timetable_entries
   WHERE school_id=p_school_id AND academic_year_id=v_source.academic_year_id AND timetable_version_id=p_source_version_id;
  SELECT count(*) INTO v_cloned_set_count FROM public.timetable_timing_sets
   WHERE school_id=p_school_id AND academic_year_id=v_source.academic_year_id AND timetable_version_id=v_new.id;
  SELECT count(*) INTO v_cloned_period_count FROM public.timetable_periods p
   JOIN public.timetable_timing_sets ts ON ts.id=p.timing_set_id
   WHERE ts.school_id=p_school_id AND ts.academic_year_id=v_source.academic_year_id AND ts.timetable_version_id=v_new.id;
  SELECT count(*) INTO v_cloned_entry_count FROM public.timetable_entries
   WHERE school_id=p_school_id AND academic_year_id=v_source.academic_year_id AND timetable_version_id=v_new.id;

  IF v_source_set_count<>v_cloned_set_count OR v_source_period_count<>v_cloned_period_count
     OR v_source_entry_count<>v_cloned_entry_count
     OR (SELECT count(*) FROM public.timetable_version_weekdays WHERE school_id=p_school_id
          AND academic_year_id=v_source.academic_year_id AND timetable_version_id=p_source_version_id)
        <> (SELECT count(*) FROM public.timetable_version_weekdays WHERE school_id=p_school_id
          AND academic_year_id=v_source.academic_year_id AND timetable_version_id=v_new.id) THEN
    RAISE EXCEPTION 'timetable revision copy verification failed; original remains visible and unchanged' USING ERRCODE='55000';
  END IF;

  DELETE FROM public.timetable_publication_alerts a
   WHERE a.school_id=p_school_id
     AND (a.timetable_version_id=p_source_version_id
       OR a.publication_id=v_source_publication_id
       OR a.schedule_id IN (SELECT s.id FROM public.timetable_publication_schedules s
                             WHERE s.school_id=p_school_id AND s.timetable_version_id=p_source_version_id));

  INSERT INTO public.timetable_version_archives
    (school_id,academic_year_id,timetable_version_id,archived_by_principal_id)
  VALUES (p_school_id,v_source.academic_year_id,p_source_version_id,p_actor_principal_id);

  INSERT INTO public.audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
  VALUES
    (p_actor_principal_id,p_school_id,'school.timetable.version.cloned','timetable_version',v_new.id::TEXT,'success',
     jsonb_build_object('source_version_id',p_source_version_id,'revision_number',v_new.revision_number,
                        'start_date',v_new.start_date,'end_date',v_new.end_date,
                        'timing_sets',v_cloned_set_count,'periods',v_cloned_period_count,'entries',v_cloned_entry_count)),
    (p_actor_principal_id,p_school_id,'school.timetable.version.archived','timetable_version',p_source_version_id::TEXT,'success',
     jsonb_build_object('replacement_draft_version_id',v_new.id,'reason','inactive timetable copied to a new draft revision'));

  RETURN NEXT v_new;
END;
$v167_clone$;

ALTER FUNCTION public.create_timetable_revision_from_inactive(BIGINT,BIGINT,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.create_timetable_revision_from_inactive(BIGINT,BIGINT,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.create_timetable_revision_from_inactive(BIGINT,BIGINT,BIGINT) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.create_timetable_revision_from_inactive(BIGINT,BIGINT,BIGINT) FROM PUBLIC,school_timetable_publisher;
GRANT EXECUTE ON FUNCTION public.create_timetable_revision_from_inactive(BIGINT,BIGINT,BIGINT) TO school_runtime;

DO $v167_assert$ BEGIN
  IF NOT has_function_privilege('school_runtime','public.create_timetable_revision_from_inactive(bigint,bigint,bigint)','EXECUTE')
     OR has_function_privilege('school_timetable_publisher','public.create_timetable_revision_from_inactive(bigint,bigint,bigint)','EXECUTE')
     OR (SELECT p.prosecdef
                  AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
                  AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%'
           FROM pg_catalog.pg_proc p
          WHERE p.oid='public.create_timetable_revision_from_inactive(bigint,bigint,bigint)'::regprocedure) IS DISTINCT FROM TRUE
  THEN RAISE EXCEPTION 'V167 timetable revision clone security boundary is invalid'; END IF;
END; $v167_assert$;

COMMENT ON FUNCTION public.create_timetable_revision_from_inactive(BIGINT,BIGINT,BIGINT) IS
'Atomically clones all version-owned weekdays, timing sets, periods and allocations from a superseded publication into a new editable draft, shifts its inclusive date window beyond every published validity window and active scheduled validity window, disables Auto-publish on the copy, verifies copied row counts, and archives the source only after success.';
