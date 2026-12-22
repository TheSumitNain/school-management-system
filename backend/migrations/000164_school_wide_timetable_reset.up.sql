-- V164: explicit, school-scoped destructive reset for dummy timetable data.
DO $v164_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V164 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v164_owner_check$;

CREATE OR REPLACE FUNCTION public.delete_all_school_timetable_data(
  p_actor_principal_id BIGINT,
  p_school_id BIGINT
)
RETURNS BOOLEAN
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $v164_reset$
DECLARE
  v_id BIGINT;
BEGIN
  IF p_actor_principal_id IS NULL OR p_actor_principal_id <= 0
     OR p_school_id IS NULL OR p_school_id <= 0 THEN
    RAISE EXCEPTION 'invalid timetable reset input' USING ERRCODE = '23514';
  END IF;

  IF NOT EXISTS (
    SELECT 1
      FROM public.users u
      JOIN public.schools s ON s.id = u.school_id
     WHERE u.principal_id = p_actor_principal_id
       AND u.school_id = p_school_id
       AND u.status = 'active'
       AND s.status = 'active'
  ) THEN
    RAISE EXCEPTION 'timetable reset actor is not active in this school' USING ERRCODE = '42501';
  END IF;

  -- Serialize the reset against timetable edits, substitution writes and the
  -- publication worker. The lock is transaction-scoped and remains held until
  -- the caller commits.
  PERFORM pg_catalog.pg_advisory_xact_lock(
    pg_catalog.hashtextextended('school-schedule-write:' || p_school_id::TEXT, 0)
  );

  -- Disable only the exact guards that reject an intentional reset. The
  -- schedule-mutex triggers remain enabled and are satisfied by the lock above;
  -- PostgreSQL's internal FK constraint triggers are never disabled.
  EXECUTE 'ALTER TABLE public.timetable_publications DISABLE TRIGGER trg_guard_timetable_publications_append_only';
  EXECUTE 'ALTER TABLE public.timetable_publication_school_lineage DISABLE TRIGGER trg_guard_timetable_publication_school_lineage_append_only';
  EXECUTE 'ALTER TABLE public.staff_substitutions DISABLE TRIGGER trg_guard_v60_staff_substitution_history';
  EXECUTE 'ALTER TABLE public.staff_substitution_uncovered_periods DISABLE TRIGGER trg_guard_v105_staff_substitution_uncovered_period';
  EXECUTE 'ALTER TABLE public.timetable_versions DISABLE TRIGGER trg_ab_v117_published_immutable_versions';
  EXECUTE 'ALTER TABLE public.timetable_timing_sets DISABLE TRIGGER trg_ab_v117_published_immutable_timing_sets';
  EXECUTE 'ALTER TABLE public.timetable_version_weekdays DISABLE TRIGGER trg_ab_v117_published_immutable_weekdays';
  EXECUTE 'ALTER TABLE public.timetable_periods DISABLE TRIGGER trg_ab_v117_published_immutable_periods';
  EXECUTE 'ALTER TABLE public.timetable_entries DISABLE TRIGGER trg_ab_v117_published_immutable_entries';

  -- Remove dependants before their timetable parents. This is school-wide
  -- across every academic year and includes legacy Weekly Timetable rows.
  DELETE FROM public.timetable_publication_alerts WHERE school_id = p_school_id;
  DELETE FROM public.timetable_publication_schedules WHERE school_id = p_school_id;
  DELETE FROM public.staff_substitution_uncovered_periods WHERE school_id = p_school_id;
  DELETE FROM public.staff_substitutions WHERE school_id = p_school_id;
  DELETE FROM public.timetable_entries WHERE school_id = p_school_id;
  DELETE FROM public.timetable_periods WHERE school_id = p_school_id;
  DELETE FROM public.timetable_version_weekdays WHERE school_id = p_school_id;
  DELETE FROM public.timetable_timing_sets WHERE school_id = p_school_id;

  -- Publication lineage and the publication ledger are self-referencing
  -- append-only chains. Delete from each chain's leaves towards its roots.
  LOOP
    SELECT l.publication_id INTO v_id
      FROM public.timetable_publication_school_lineage l
     WHERE l.school_id = p_school_id
       AND NOT EXISTS (
         SELECT 1 FROM public.timetable_publication_school_lineage child
          WHERE child.school_id = l.school_id
            AND child.predecessor_publication_id = l.publication_id
       )
     ORDER BY l.effective_from DESC, l.publication_id DESC
     LIMIT 1;
    EXIT WHEN NOT FOUND;
    DELETE FROM public.timetable_publication_school_lineage
     WHERE school_id = p_school_id AND publication_id = v_id;
  END LOOP;
  IF EXISTS (SELECT 1 FROM public.timetable_publication_school_lineage WHERE school_id = p_school_id) THEN
    RAISE EXCEPTION 'timetable publication lineage contains a cycle; reset rolled back' USING ERRCODE = '23514';
  END IF;

  LOOP
    SELECT p.id INTO v_id
      FROM public.timetable_publications p
     WHERE p.school_id = p_school_id
       AND NOT EXISTS (
         SELECT 1 FROM public.timetable_publications child
          WHERE child.school_id = p.school_id
            AND child.supersedes_publication_id = p.id
       )
     ORDER BY p.effective_from DESC, p.id DESC
     LIMIT 1;
    EXIT WHEN NOT FOUND;
    DELETE FROM public.timetable_publications
     WHERE school_id = p_school_id AND id = v_id;
  END LOOP;
  IF EXISTS (SELECT 1 FROM public.timetable_publications WHERE school_id = p_school_id) THEN
    RAISE EXCEPTION 'timetable publication ledger contains a cycle; reset rolled back' USING ERRCODE = '23514';
  END IF;

  -- Revisions may point to earlier source versions. Remove leaf revisions first.
  LOOP
    SELECT v.id INTO v_id
      FROM public.timetable_versions v
     WHERE v.school_id = p_school_id
       AND NOT EXISTS (
         SELECT 1 FROM public.timetable_versions child
          WHERE child.school_id = v.school_id
            AND child.source_version_id = v.id
       )
     ORDER BY v.created_at DESC, v.id DESC
     LIMIT 1;
    EXIT WHEN NOT FOUND;
    DELETE FROM public.timetable_versions
     WHERE school_id = p_school_id AND id = v_id;
  END LOOP;
  IF EXISTS (SELECT 1 FROM public.timetable_versions WHERE school_id = p_school_id) THEN
    RAISE EXCEPTION 'timetable version source chain contains a cycle; reset rolled back' USING ERRCODE = '23514';
  END IF;

  -- Restore only the exact guards disabled above before commit. Signing keys
  -- and consumed assertion nonces remain as security replay-protection state.
  EXECUTE 'ALTER TABLE public.timetable_versions ENABLE TRIGGER trg_ab_v117_published_immutable_versions';
  EXECUTE 'ALTER TABLE public.timetable_timing_sets ENABLE TRIGGER trg_ab_v117_published_immutable_timing_sets';
  EXECUTE 'ALTER TABLE public.timetable_version_weekdays ENABLE TRIGGER trg_ab_v117_published_immutable_weekdays';
  EXECUTE 'ALTER TABLE public.timetable_periods ENABLE TRIGGER trg_ab_v117_published_immutable_periods';
  EXECUTE 'ALTER TABLE public.timetable_entries ENABLE TRIGGER trg_ab_v117_published_immutable_entries';
  EXECUTE 'ALTER TABLE public.staff_substitutions ENABLE TRIGGER trg_guard_v60_staff_substitution_history';
  EXECUTE 'ALTER TABLE public.staff_substitution_uncovered_periods ENABLE TRIGGER trg_guard_v105_staff_substitution_uncovered_period';
  EXECUTE 'ALTER TABLE public.timetable_publications ENABLE TRIGGER trg_guard_timetable_publications_append_only';
  EXECUTE 'ALTER TABLE public.timetable_publication_school_lineage ENABLE TRIGGER trg_guard_timetable_publication_school_lineage_append_only';

  RETURN TRUE;
END;
$v164_reset$;

ALTER FUNCTION public.delete_all_school_timetable_data(BIGINT, BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.delete_all_school_timetable_data(BIGINT, BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.delete_all_school_timetable_data(BIGINT, BIGINT) SET search_path = pg_catalog, public;
REVOKE ALL ON FUNCTION public.delete_all_school_timetable_data(BIGINT, BIGINT) FROM PUBLIC, school_timetable_publisher;
GRANT EXECUTE ON FUNCTION public.delete_all_school_timetable_data(BIGINT, BIGINT) TO school_runtime;

DO $v164_assert$
BEGIN
  IF NOT has_function_privilege('school_runtime','public.delete_all_school_timetable_data(bigint,bigint)','EXECUTE')
     OR has_function_privilege('school_timetable_publisher','public.delete_all_school_timetable_data(bigint,bigint)','EXECUTE')
     OR (SELECT p.prosecdef AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
           FROM pg_catalog.pg_proc p
           JOIN pg_catalog.pg_namespace n ON n.oid=p.pronamespace
          WHERE n.nspname='public' AND p.proname='delete_all_school_timetable_data'
            AND pg_catalog.pg_get_function_identity_arguments(p.oid)='bigint, bigint') IS DISTINCT FROM TRUE THEN
    RAISE EXCEPTION 'V164 timetable reset function security boundary is invalid';
  END IF;
END;
$v164_assert$;

COMMENT ON FUNCTION public.delete_all_school_timetable_data(BIGINT, BIGINT) IS
'Explicit, atomic, school-wide reset of all timetable versions, legacy schedules, publication history, schedules and substitution test data. Called only by timetable.manage handlers; retains publication signing keys and replay-protection nonces.';
