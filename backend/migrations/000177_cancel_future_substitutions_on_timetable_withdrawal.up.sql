-- V177: cancel future dated substitution covers when their publication episode is withdrawn.
DO $v177_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V177 must run as school_owner; current_user=%', current_user;
  END IF;
  IF to_regclass('public.timetable_publication_lifecycle_events') IS NULL
     OR to_regclass('public.timetable_publications') IS NULL
     OR to_regclass('public.timetable_entries') IS NULL
     OR to_regclass('public.staff_substitutions') IS NULL
     OR to_regclass('public.audit_events') IS NULL THEN
    RAISE EXCEPTION 'V177 requires timetable lifecycle, entry, substitution and audit tables';
  END IF;
  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_trigger
     WHERE tgrelid='public.staff_substitutions'::regclass
       AND tgname='trg_guard_v60_staff_substitution_history'
       AND NOT tgisinternal
  ) THEN
    RAISE EXCEPTION 'V177 requires the append-only staff substitution history guard';
  END IF;
END;
$v177_owner_check$;

CREATE FUNCTION public.cancel_future_staff_substitutions_on_timetable_withdrawal()
RETURNS TRIGGER
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v177_cancel$
DECLARE
  v_timetable_version_id BIGINT;
BEGIN
  IF NEW.event_type <> 'withdrawn' THEN
    RETURN NEW;
  END IF;

  SELECT publication.timetable_version_id
    INTO v_timetable_version_id
    FROM public.timetable_publications publication
   WHERE publication.id=NEW.publication_id
     AND publication.school_id=NEW.school_id;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'V177 withdrawal event references a missing publication'
      USING ERRCODE='23503';
  END IF;

  -- Preserve every substitution row as history. Only covers on/after the
  -- withdrawal's school-local effective date are cancelled; past covers remain
  -- untouched as evidence of the timetable that was applied on those dates.
  WITH cancelled AS (
    UPDATE public.staff_substitutions substitution
       SET status='cancelled',
           cancelled_by_principal_id=NEW.actor_principal_id,
           cancelled_at=NEW.recorded_at,
           updated_at=NEW.recorded_at
     WHERE substitution.school_id=NEW.school_id
       AND substitution.status='active'
       AND substitution.cover_date>=NEW.effective_school_date
       AND EXISTS (
         SELECT 1
           FROM public.timetable_entries entry
          WHERE entry.id=substitution.timetable_entry_id
            AND entry.school_id=substitution.school_id
            AND entry.timetable_version_id=v_timetable_version_id
       )
    RETURNING substitution.id,substitution.timetable_entry_id,
              substitution.cover_date,substitution.original_teacher_principal_id,
              substitution.substitute_teacher_principal_id
  )
  INSERT INTO public.audit_events(
    actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata
  )
  SELECT NEW.actor_principal_id,NEW.school_id,'staff.substitution.cancelled',
         'staff_substitution',cancelled.id::TEXT,'success',
         jsonb_build_object(
           'reason','timetable_publication_withdrawn',
           'timetable_version_id',v_timetable_version_id,
           'publication_id',NEW.publication_id,
           'timetable_entry_id',cancelled.timetable_entry_id,
           'cover_date',cancelled.cover_date,
           'original_teacher_principal_id',cancelled.original_teacher_principal_id,
           'substitute_teacher_principal_id',cancelled.substitute_teacher_principal_id
         )
    FROM cancelled;

  RETURN NEW;
END;
$v177_cancel$;

ALTER FUNCTION public.cancel_future_staff_substitutions_on_timetable_withdrawal() OWNER TO school_owner;
ALTER FUNCTION public.cancel_future_staff_substitutions_on_timetable_withdrawal() SECURITY DEFINER;
ALTER FUNCTION public.cancel_future_staff_substitutions_on_timetable_withdrawal() SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.cancel_future_staff_substitutions_on_timetable_withdrawal()
  FROM PUBLIC,school_runtime,school_timetable_publisher;

CREATE TRIGGER trg_cancel_future_staff_substitutions_on_timetable_withdrawal
AFTER INSERT ON public.timetable_publication_lifecycle_events
FOR EACH ROW
WHEN (NEW.event_type='withdrawn')
EXECUTE FUNCTION public.cancel_future_staff_substitutions_on_timetable_withdrawal();

DO $v177_assert$
BEGIN
  IF (SELECT p.prosecdef
              AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
              AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%'
       FROM pg_catalog.pg_proc p
      WHERE p.oid='public.cancel_future_staff_substitutions_on_timetable_withdrawal()'::regprocedure) IS DISTINCT FROM TRUE
     OR NOT EXISTS (
       SELECT 1 FROM pg_catalog.pg_trigger
        WHERE tgrelid='public.timetable_publication_lifecycle_events'::regclass
          AND tgname='trg_cancel_future_staff_substitutions_on_timetable_withdrawal'
          AND NOT tgisinternal
     ) THEN
    RAISE EXCEPTION 'V177 withdrawal substitution cancellation trigger security or installation is invalid';
  END IF;
  IF has_function_privilege('school_runtime','public.cancel_future_staff_substitutions_on_timetable_withdrawal()','EXECUTE')
     OR has_function_privilege('school_timetable_publisher','public.cancel_future_staff_substitutions_on_timetable_withdrawal()','EXECUTE') THEN
    RAISE EXCEPTION 'V177 trigger function must not be directly executable by runtime roles';
  END IF;
END;
$v177_assert$;

COMMENT ON FUNCTION public.cancel_future_staff_substitutions_on_timetable_withdrawal() IS
'V177: when a signed publication withdrawal is appended, cancel only active dated substitutions from the withdrawal school date onward, append one audit event per cancelled cover, and preserve all past substitution and uncovered-period history.';
