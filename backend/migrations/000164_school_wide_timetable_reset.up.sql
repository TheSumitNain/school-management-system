-- V164: safely delete one timetable version and only its dependent records.
DO $v164_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V164 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v164_owner_check$;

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

  IF EXISTS (
    SELECT 1 FROM public.timetable_versions child
    WHERE child.school_id = p_school_id AND child.source_version_id = p_timetable_version_id
  ) THEN
    RAISE EXCEPTION 'delete newer timetable revisions before deleting this source version'
      USING ERRCODE = '55000';
  END IF;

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

ALTER FUNCTION public.delete_school_timetable_version(BIGINT, BIGINT, BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.delete_school_timetable_version(BIGINT, BIGINT, BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.delete_school_timetable_version(BIGINT, BIGINT, BIGINT) SET search_path = pg_catalog, public;
REVOKE ALL ON FUNCTION public.delete_school_timetable_version(BIGINT, BIGINT, BIGINT) FROM PUBLIC, school_timetable_publisher;
GRANT EXECUTE ON FUNCTION public.delete_school_timetable_version(BIGINT, BIGINT, BIGINT) TO school_runtime;

DO $v164_assert$
BEGIN
  IF NOT has_function_privilege('school_runtime','public.delete_school_timetable_version(bigint,bigint,bigint)','EXECUTE')
     OR has_function_privilege('school_timetable_publisher','public.delete_school_timetable_version(bigint,bigint,bigint)','EXECUTE')
     OR (SELECT p.prosecdef AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
           FROM pg_catalog.pg_proc p JOIN pg_catalog.pg_namespace n ON n.oid=p.pronamespace
          WHERE n.nspname='public' AND p.proname='delete_school_timetable_version'
            AND pg_catalog.pg_get_function_identity_arguments(p.oid)='bigint, bigint, bigint') IS DISTINCT FROM TRUE THEN
    RAISE EXCEPTION 'V164 timetable version deletion function security boundary is invalid';
  END IF;
END;
$v164_assert$;

COMMENT ON FUNCTION public.delete_school_timetable_version(BIGINT, BIGINT, BIGINT) IS
'Atomic deletion of one school timetable version and only its linked configuration, entries, substitution test records, schedules, alerts and latest publication ledger node. Older publication history is retained.';
