-- V165: protect the active timetable; archive inactive publications and allow independent draft deletion.
DO $v165_owner_check$ BEGIN
 IF current_user <> 'school_owner' THEN RAISE EXCEPTION 'V165 must run as school_owner; current_user=%',current_user; END IF;
END; $v165_owner_check$;
CREATE TABLE public.timetable_version_archives (
 school_id BIGINT NOT NULL, academic_year_id BIGINT NOT NULL, timetable_version_id BIGINT NOT NULL,
 archived_by_principal_id BIGINT NOT NULL, archived_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
 PRIMARY KEY(school_id,timetable_version_id),
 FOREIGN KEY(timetable_version_id,school_id,academic_year_id) REFERENCES public.timetable_versions(id,school_id,academic_year_id) ON DELETE RESTRICT,
 FOREIGN KEY(archived_by_principal_id,school_id) REFERENCES public.users(principal_id,school_id) ON DELETE RESTRICT
);
CREATE INDEX ix_timetable_version_archives_school_year ON public.timetable_version_archives(school_id,academic_year_id,archived_at DESC);
ALTER TABLE public.timetable_version_archives OWNER TO school_owner;
REVOKE ALL ON public.timetable_version_archives FROM PUBLIC,school_runtime,school_timetable_publisher;

CREATE OR REPLACE FUNCTION public.guard_v117_published_timetable_content()
RETURNS trigger
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $v117_immutable$
DECLARE
  v_old_version_id BIGINT;
  v_new_version_id BIGINT;
  v_old_timing_set_id BIGINT;
  v_new_timing_set_id BIGINT;
BEGIN
  IF TG_TABLE_NAME = 'timetable_versions' THEN
    IF TG_OP = 'UPDATE' AND OLD.status = 'published'
       AND OLD.source_version_id IS NOT NULL AND NEW.source_version_id IS NULL
       AND (pg_catalog.to_jsonb(NEW) - 'source_version_id') =
           (pg_catalog.to_jsonb(OLD) - 'source_version_id') THEN
      RETURN NEW;
    END IF;
    IF TG_OP = 'INSERT' THEN
      IF NEW.status = 'published' THEN
        RAISE EXCEPTION 'timetable versions must be created as drafts' USING ERRCODE = '55000';
      END IF;
      RETURN NEW;
    END IF;

    IF OLD.status = 'published' THEN
      RAISE EXCEPTION 'published timetable versions are immutable; create a new revision'
        USING ERRCODE = '55000';
    END IF;

    IF TG_OP = 'UPDATE' AND NEW.status = 'published' THEN
      IF NEW.id IS DISTINCT FROM OLD.id
         OR NEW.school_id IS DISTINCT FROM OLD.school_id
         OR NEW.academic_year_id IS DISTINCT FROM OLD.academic_year_id
         OR NEW.scope_type IS DISTINCT FROM OLD.scope_type
         OR NEW.section_id IS DISTINCT FROM OLD.section_id
         OR NEW.day_scope_type IS DISTINCT FROM OLD.day_scope_type
         OR NEW.weekday_mask IS DISTINCT FROM OLD.weekday_mask
         OR NEW.priority IS DISTINCT FROM OLD.priority
         OR NEW.name IS DISTINCT FROM OLD.name
         OR NEW.revision_number IS DISTINCT FROM OLD.revision_number
         OR NEW.legacy_compatibility IS DISTINCT FROM OLD.legacy_compatibility
         OR NEW.source_version_id IS DISTINCT FROM OLD.source_version_id
         OR NEW.created_by_principal_id IS DISTINCT FROM OLD.created_by_principal_id
         OR NEW.created_at IS DISTINCT FROM OLD.created_at THEN
        RAISE EXCEPTION 'publishing cannot change timetable version content or scope'
          USING ERRCODE = '55000';
      END IF;
      IF NOT EXISTS (
        SELECT 1 FROM public.timetable_publications p
         WHERE p.timetable_version_id = NEW.id
           AND p.school_id = NEW.school_id
           AND p.academic_year_id = NEW.academic_year_id
      ) THEN
        RAISE EXCEPTION 'a timetable version requires an append-only publication record before publish'
          USING ERRCODE = '55000';
      END IF;
    END IF;

    IF TG_OP = 'DELETE' THEN RETURN OLD; END IF;
    RETURN NEW;
  END IF;

  IF TG_OP <> 'INSERT' THEN
    CASE TG_TABLE_NAME
      WHEN 'timetable_timing_sets' THEN v_old_version_id := OLD.timetable_version_id;
      WHEN 'timetable_version_weekdays' THEN v_old_version_id := OLD.timetable_version_id;
      WHEN 'timetable_periods' THEN v_old_timing_set_id := OLD.timing_set_id;
      WHEN 'timetable_entries' THEN v_old_version_id := OLD.timetable_version_id;
    END CASE;
  END IF;

  IF TG_OP <> 'DELETE' THEN
    CASE TG_TABLE_NAME
      WHEN 'timetable_timing_sets' THEN v_new_version_id := NEW.timetable_version_id;
      WHEN 'timetable_version_weekdays' THEN v_new_version_id := NEW.timetable_version_id;
      WHEN 'timetable_periods' THEN v_new_timing_set_id := NEW.timing_set_id;
      WHEN 'timetable_entries' THEN v_new_version_id := NEW.timetable_version_id;
    END CASE;
  END IF;

  IF v_old_timing_set_id IS NOT NULL THEN
    SELECT ts.timetable_version_id INTO v_old_version_id
      FROM public.timetable_timing_sets ts WHERE ts.id = v_old_timing_set_id;
  END IF;
  IF v_new_timing_set_id IS NOT NULL THEN
    SELECT ts.timetable_version_id INTO v_new_version_id
      FROM public.timetable_timing_sets ts WHERE ts.id = v_new_timing_set_id;
  END IF;

  IF EXISTS (
    SELECT 1 FROM public.timetable_versions v
     WHERE v.status = 'published'
       AND v.id = ANY (ARRAY[v_old_version_id, v_new_version_id]::BIGINT[])
  ) THEN
    RAISE EXCEPTION 'published timetable content is immutable; create a new draft revision'
      USING ERRCODE = '55000';
  END IF;

  IF TG_OP = 'DELETE' THEN RETURN OLD; END IF;
  RETURN NEW;
END;
$v117_immutable$;

ALTER FUNCTION public.guard_v117_published_timetable_content() OWNER TO school_owner;
ALTER FUNCTION public.guard_v117_published_timetable_content() SECURITY DEFINER;
ALTER FUNCTION public.guard_v117_published_timetable_content() SET search_path = pg_catalog, public;
REVOKE ALL ON FUNCTION public.guard_v117_published_timetable_content() FROM PUBLIC;
CREATE OR REPLACE FUNCTION public.list_timetable_versions(
  p_school_id BIGINT,
  p_academic_year_id BIGINT
)
RETURNS SETOF public.timetable_versions
LANGUAGE SQL
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $v119_list$
  SELECT v.*
    FROM public.timetable_versions v
   WHERE v.school_id = p_school_id
     AND v.academic_year_id = p_academic_year_id
     AND NOT EXISTS (SELECT 1 FROM public.timetable_version_archives a
                     WHERE a.school_id=v.school_id AND a.timetable_version_id=v.id)
   ORDER BY v.scope_type, v.scope_key, v.priority DESC, v.day_scope_type,
            v.weekday_mask, v.revision_number DESC, v.id DESC
$v119_list$;

CREATE OR REPLACE FUNCTION public.list_timetable_versions_with_state(
  p_school_id BIGINT, p_academic_year_id BIGINT
)
RETURNS TABLE (
  id BIGINT, school_id BIGINT, academic_year_id BIGINT, scope_type TEXT, section_id BIGINT,
  day_scope_type TEXT, weekday_mask SMALLINT, priority INTEGER, name VARCHAR(120),
  revision_number INTEGER, status TEXT, legacy_compatibility BOOLEAN, source_version_id BIGINT,
  created_by_principal_id BIGINT, updated_by_principal_id BIGINT, created_at TIMESTAMPTZ,
  updated_at TIMESTAMPTZ, start_date TEXT, end_date TEXT, auto_publish BOOLEAN,
  is_currently_published BOOLEAN
)
LANGUAGE SQL
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $v165_list_state$
  SELECT v.id,v.school_id,v.academic_year_id,v.scope_type,v.section_id,v.day_scope_type,
         v.weekday_mask,v.priority,v.name,v.revision_number,v.status,v.legacy_compatibility,
         v.source_version_id,v.created_by_principal_id,v.updated_by_principal_id,v.created_at,v.updated_at,
         pg_catalog.to_char(v.start_date,'YYYY-MM-DD'),pg_catalog.to_char(v.end_date,'YYYY-MM-DD'),v.auto_publish,
         (v.status='published' AND (
           NOT EXISTS (SELECT 1 FROM public.timetable_publications p
                       WHERE p.school_id=v.school_id AND p.timetable_version_id=v.id)
           OR EXISTS (SELECT 1 FROM public.timetable_publications p
                      WHERE p.school_id=v.school_id AND p.timetable_version_id=v.id
                        AND NOT EXISTS (SELECT 1 FROM public.timetable_publication_school_lineage child
                                        WHERE child.school_id=p.school_id AND child.predecessor_publication_id=p.id)
                        AND NOT EXISTS (SELECT 1 FROM public.timetable_publications child
                                        WHERE child.school_id=p.school_id AND child.supersedes_publication_id=p.id))
         ))
    FROM public.list_timetable_versions(p_school_id,p_academic_year_id) v
$v165_list_state$;
ALTER FUNCTION public.list_timetable_versions_with_state(BIGINT,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.list_timetable_versions_with_state(BIGINT,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.list_timetable_versions_with_state(BIGINT,BIGINT) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.list_timetable_versions_with_state(BIGINT,BIGINT) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.list_timetable_versions_with_state(BIGINT,BIGINT) TO school_runtime;

CREATE OR REPLACE FUNCTION public.delete_school_timetable_version(
  p_actor_principal_id BIGINT,
  p_school_id BIGINT,
  p_timetable_version_id BIGINT
)
RETURNS BOOLEAN
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $v164_delete$
DECLARE
  v_status TEXT;
  v_publication_ids BIGINT[];
BEGIN
  IF p_actor_principal_id IS NULL OR p_actor_principal_id <= 0
     OR p_school_id IS NULL OR p_school_id <= 0
     OR p_timetable_version_id IS NULL OR p_timetable_version_id <= 0 THEN
    RAISE EXCEPTION 'invalid timetable version deletion input' USING ERRCODE = '23514';
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM public.users u
    JOIN public.schools s ON s.id = u.school_id
    WHERE u.principal_id = p_actor_principal_id AND u.school_id = p_school_id
      AND u.status = 'active' AND s.status = 'active'
  ) THEN
    RAISE EXCEPTION 'timetable deletion actor is not active in this school' USING ERRCODE = '42501';
  END IF;

  PERFORM pg_catalog.pg_advisory_xact_lock(
    pg_catalog.hashtextextended('school-schedule-write:' || p_school_id::TEXT, 0)
  );

  SELECT v.status INTO v_status
  FROM public.timetable_versions v
  WHERE v.id = p_timetable_version_id AND v.school_id = p_school_id
  FOR UPDATE;
  IF NOT FOUND THEN RETURN FALSE; END IF;

  -- Lock the schedule rows before checking worker state. The worker claims with
  -- FOR UPDATE SKIP LOCKED, so it cannot claim this version during deletion.
  PERFORM 1
  FROM public.timetable_publication_schedules s
  WHERE s.school_id = p_school_id AND s.timetable_version_id = p_timetable_version_id
  ORDER BY s.id
  FOR UPDATE;

  IF EXISTS (
    SELECT 1 FROM public.timetable_publication_schedules s
    WHERE s.school_id = p_school_id AND s.timetable_version_id = p_timetable_version_id
      AND s.status = 'processing'
  ) THEN
    RAISE EXCEPTION 'a publication worker is processing this timetable; wait for it to finish before deleting'
      USING ERRCODE = '55000';
  END IF;

  SELECT COALESCE(array_agg(p.id ORDER BY p.id), ARRAY[]::BIGINT[])
  INTO v_publication_ids
  FROM public.timetable_publications p
  WHERE p.school_id = p_school_id AND p.timetable_version_id = p_timetable_version_id;

  IF v_status = 'published' AND cardinality(v_publication_ids) = 0 THEN
    RAISE EXCEPTION 'published timetable has no publication ledger record; deletion was blocked'
      USING ERRCODE = '55000';
  END IF;

  IF v_status = 'published' THEN
    IF EXISTS (SELECT 1 FROM public.timetable_publications p
      WHERE p.school_id=p_school_id AND p.id=ANY(v_publication_ids)
        AND NOT EXISTS (SELECT 1 FROM public.timetable_publication_school_lineage l
                        WHERE l.school_id=p_school_id AND l.publication_id=p.id)) THEN
      RAISE EXCEPTION 'timetable publication lineage is incomplete; deletion was blocked' USING ERRCODE='55000';
    END IF;
    IF EXISTS (
      SELECT 1 FROM public.timetable_publications p
      JOIN public.timetable_publication_school_lineage l ON l.school_id=p.school_id AND l.publication_id=p.id
      WHERE p.school_id=p_school_id AND p.id=ANY(v_publication_ids)
        AND NOT EXISTS (SELECT 1 FROM public.timetable_publication_school_lineage child
                        WHERE child.school_id=l.school_id AND child.predecessor_publication_id=l.publication_id)
        AND NOT EXISTS (SELECT 1 FROM public.timetable_publications child
                        WHERE child.school_id=p.school_id AND child.supersedes_publication_id=p.id)
    ) THEN
      RAISE EXCEPTION 'currently published timetable cannot be removed; publish another timetable first' USING ERRCODE='55000';
    END IF;
    INSERT INTO public.timetable_version_archives
      (school_id,academic_year_id,timetable_version_id,archived_by_principal_id)
    VALUES (p_school_id,(SELECT academic_year_id FROM public.timetable_versions WHERE id=p_timetable_version_id AND school_id=p_school_id),
            p_timetable_version_id,p_actor_principal_id)
    ON CONFLICT (school_id,timetable_version_id) DO NOTHING;
    DELETE FROM public.timetable_publication_alerts a
     WHERE a.school_id=p_school_id AND (a.timetable_version_id=p_timetable_version_id
       OR a.schedule_id IN (SELECT s.id FROM public.timetable_publication_schedules s WHERE s.school_id=p_school_id AND s.timetable_version_id=p_timetable_version_id)
       OR a.publication_id=ANY(v_publication_ids));
    DELETE FROM public.timetable_publication_schedules s
     WHERE s.school_id=p_school_id AND s.timetable_version_id=p_timetable_version_id;
    RETURN TRUE;
  END IF;
  IF v_status = 'draft' AND cardinality(v_publication_ids) > 0 THEN
    RAISE EXCEPTION 'draft timetable unexpectedly has publication history; deletion was blocked'
      USING ERRCODE = '55000';
  END IF;

  IF cardinality(v_publication_ids) > 0 THEN
    IF EXISTS (
      SELECT 1 FROM public.timetable_publication_school_lineage l
      WHERE l.school_id = p_school_id AND l.publication_id = ANY(v_publication_ids)
        AND EXISTS (
          SELECT 1 FROM public.timetable_publication_school_lineage child
          WHERE child.school_id = l.school_id AND child.predecessor_publication_id = l.publication_id
        )
    ) OR EXISTS (
      SELECT 1 FROM public.timetable_publications child
      WHERE child.school_id = p_school_id AND child.supersedes_publication_id = ANY(v_publication_ids)
    ) THEN
      RAISE EXCEPTION 'only the latest published timetable can be deleted; delete newer published timetables first'
        USING ERRCODE = '55000';
    END IF;

    IF EXISTS (
      SELECT 1 FROM public.timetable_publications p
      WHERE p.id = ANY(v_publication_ids)
        AND NOT EXISTS (
          SELECT 1 FROM public.timetable_publication_school_lineage l
          WHERE l.publication_id = p.id AND l.school_id = p_school_id
        )
    ) THEN
      RAISE EXCEPTION 'timetable publication lineage is incomplete; deletion was blocked'
        USING ERRCODE = '55000';
    END IF;
  END IF;

  UPDATE public.timetable_versions SET source_version_id=NULL
   WHERE school_id=p_school_id AND source_version_id=p_timetable_version_id;

  -- Temporarily disable only named immutable/history guards. Mutex and FK triggers stay enabled.
  EXECUTE 'ALTER TABLE public.timetable_versions DISABLE TRIGGER trg_ab_v117_published_immutable_versions';
  EXECUTE 'ALTER TABLE public.timetable_timing_sets DISABLE TRIGGER trg_ab_v117_published_immutable_timing_sets';
  EXECUTE 'ALTER TABLE public.timetable_version_weekdays DISABLE TRIGGER trg_ab_v117_published_immutable_weekdays';
  EXECUTE 'ALTER TABLE public.timetable_periods DISABLE TRIGGER trg_ab_v117_published_immutable_periods';
  EXECUTE 'ALTER TABLE public.timetable_entries DISABLE TRIGGER trg_ab_v117_published_immutable_entries';
  EXECUTE 'ALTER TABLE public.timetable_publications DISABLE TRIGGER trg_guard_timetable_publications_append_only';
  EXECUTE 'ALTER TABLE public.timetable_publication_school_lineage DISABLE TRIGGER trg_guard_timetable_publication_school_lineage_append_only';
  EXECUTE 'ALTER TABLE public.staff_substitutions DISABLE TRIGGER trg_guard_v60_staff_substitution_history';
  EXECUTE 'ALTER TABLE public.staff_substitution_uncovered_periods DISABLE TRIGGER trg_guard_v105_staff_substitution_uncovered_period';

  DELETE FROM public.timetable_publication_alerts a
  WHERE a.school_id = p_school_id
    AND (a.timetable_version_id = p_timetable_version_id
      OR a.schedule_id IN (SELECT s.id FROM public.timetable_publication_schedules s
                           WHERE s.school_id = p_school_id
                             AND (s.timetable_version_id = p_timetable_version_id
                               OR s.publication_id = ANY(v_publication_ids)))
      OR a.publication_id = ANY(v_publication_ids));

  DELETE FROM public.staff_substitution_uncovered_periods u
  WHERE u.school_id = p_school_id
    AND u.timetable_entry_id IN (SELECT e.id FROM public.timetable_entries e
      WHERE e.school_id = p_school_id AND e.timetable_version_id = p_timetable_version_id);

  DELETE FROM public.staff_substitutions s
  WHERE s.school_id = p_school_id
    AND s.timetable_entry_id IN (SELECT e.id FROM public.timetable_entries e
      WHERE e.school_id = p_school_id AND e.timetable_version_id = p_timetable_version_id);

  DELETE FROM public.timetable_entries
  WHERE school_id = p_school_id AND timetable_version_id = p_timetable_version_id;

  DELETE FROM public.timetable_periods p
  WHERE p.school_id = p_school_id
    AND p.timing_set_id IN (SELECT ts.id FROM public.timetable_timing_sets ts
      WHERE ts.school_id = p_school_id AND ts.timetable_version_id = p_timetable_version_id);

  DELETE FROM public.timetable_version_weekdays
  WHERE school_id = p_school_id AND timetable_version_id = p_timetable_version_id;

  DELETE FROM public.timetable_timing_sets
  WHERE school_id = p_school_id AND timetable_version_id = p_timetable_version_id;

  DELETE FROM public.timetable_publication_schedules
  WHERE school_id = p_school_id
    AND (timetable_version_id = p_timetable_version_id
      OR publication_id = ANY(v_publication_ids));

  IF cardinality(v_publication_ids) > 0 THEN
    DELETE FROM public.timetable_publication_school_lineage
    WHERE school_id = p_school_id AND publication_id = ANY(v_publication_ids);
    DELETE FROM public.timetable_publications
    WHERE school_id = p_school_id AND id = ANY(v_publication_ids);
  END IF;

  DELETE FROM public.timetable_versions
  WHERE school_id = p_school_id AND id = p_timetable_version_id;

  EXECUTE 'ALTER TABLE public.staff_substitution_uncovered_periods ENABLE TRIGGER trg_guard_v105_staff_substitution_uncovered_period';
  EXECUTE 'ALTER TABLE public.staff_substitutions ENABLE TRIGGER trg_guard_v60_staff_substitution_history';
  EXECUTE 'ALTER TABLE public.timetable_publication_school_lineage ENABLE TRIGGER trg_guard_timetable_publication_school_lineage_append_only';
  EXECUTE 'ALTER TABLE public.timetable_publications ENABLE TRIGGER trg_guard_timetable_publications_append_only';
  EXECUTE 'ALTER TABLE public.timetable_entries ENABLE TRIGGER trg_ab_v117_published_immutable_entries';
  EXECUTE 'ALTER TABLE public.timetable_periods ENABLE TRIGGER trg_ab_v117_published_immutable_periods';
  EXECUTE 'ALTER TABLE public.timetable_version_weekdays ENABLE TRIGGER trg_ab_v117_published_immutable_weekdays';
  EXECUTE 'ALTER TABLE public.timetable_timing_sets ENABLE TRIGGER trg_ab_v117_published_immutable_timing_sets';
  EXECUTE 'ALTER TABLE public.timetable_versions ENABLE TRIGGER trg_ab_v117_published_immutable_versions';

  RETURN TRUE;
END;
$v164_delete$;
ALTER FUNCTION public.delete_school_timetable_version(BIGINT,BIGINT,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.delete_school_timetable_version(BIGINT,BIGINT,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.delete_school_timetable_version(BIGINT,BIGINT,BIGINT) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.delete_school_timetable_version(BIGINT,BIGINT,BIGINT) FROM PUBLIC,school_timetable_publisher;
GRANT EXECUTE ON FUNCTION public.delete_school_timetable_version(BIGINT,BIGINT,BIGINT) TO school_runtime;
COMMENT ON TABLE public.timetable_version_archives IS 'Archive registry for inactive published versions; immutable content and signed publication history are retained.';
COMMENT ON FUNCTION public.delete_school_timetable_version(BIGINT,BIGINT,BIGINT) IS 'Deletes draft timetable versions and linked records; archives superseded published versions; refuses deletion of current publication tip.';
DO $v165_assert$ BEGIN
 IF NOT has_function_privilege('school_runtime','public.delete_school_timetable_version(bigint,bigint,bigint)','EXECUTE')
 OR has_function_privilege('school_timetable_publisher','public.delete_school_timetable_version(bigint,bigint,bigint)','EXECUTE')
 OR (SELECT p.prosecdef AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner' FROM pg_catalog.pg_proc p WHERE p.oid='public.delete_school_timetable_version(bigint,bigint,bigint)'::regprocedure) IS DISTINCT FROM TRUE
 THEN RAISE EXCEPTION 'V165 timetable deletion security boundary is invalid'; END IF;
END; $v165_assert$;
