-- V149: keep Auto-publish metadata and its durable pending schedule in sync.
DO $v149_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V149 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v149_owner_check$;

CREATE OR REPLACE FUNCTION public.sync_timetable_version_auto_publish_schedule()
RETURNS TRIGGER
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v149_sync$
DECLARE
  v_actor BIGINT;
  v_schedule_id BIGINT;
  v_schedule_date DATE;
  v_schedule_status TEXT;
  v_cancelled BOOLEAN;
BEGIN
  IF TG_OP='UPDATE'
     AND NEW.start_date IS NOT DISTINCT FROM OLD.start_date
     AND NEW.end_date IS NOT DISTINCT FROM OLD.end_date
     AND NEW.auto_publish IS NOT DISTINCT FROM OLD.auto_publish THEN
    RETURN NEW;
  END IF;

  v_actor := COALESCE(NEW.updated_by_principal_id,NEW.created_by_principal_id);
  IF v_actor IS NULL OR v_actor<=0 THEN
    RAISE EXCEPTION 'Auto-publish schedule requires a valid timetable editor'
      USING ERRCODE='23514';
  END IF;

  SELECT s.id,s.effective_from,s.status
    INTO v_schedule_id,v_schedule_date,v_schedule_status
    FROM public.timetable_publication_schedules s
   WHERE s.school_id=NEW.school_id
     AND s.timetable_version_id=NEW.id
     AND s.status IN ('scheduled','processing')
   ORDER BY s.id DESC
   LIMIT 1
   FOR UPDATE;

  IF NOT NEW.auto_publish THEN
    -- Only a true ON -> OFF transition is an explicit cancellation request.
    IF TG_OP='UPDATE' AND OLD.auto_publish AND v_schedule_id IS NOT NULL THEN
      IF v_schedule_status<>'scheduled' THEN
        RAISE EXCEPTION 'Auto-publish schedule is already processing and cannot be turned off yet'
          USING ERRCODE='55000';
      END IF;
      SELECT public.cancel_timetable_publication_schedule(v_actor,NEW.school_id,v_schedule_id)
        INTO v_cancelled;
      IF NOT v_cancelled THEN
        RAISE EXCEPTION 'Auto-publish schedule could not be cancelled; reload timetable status and try again'
          USING ERRCODE='55000';
      END IF;
    END IF;
    RETURN NEW;
  END IF;

  IF NEW.start_date IS NULL OR NEW.end_date IS NULL OR NEW.end_date<NEW.start_date THEN
    RAISE EXCEPTION 'Auto-publish requires a valid configured Start Date and End Date'
      USING ERRCODE='23514';
  END IF;

  IF v_schedule_id IS NOT NULL THEN
    IF v_schedule_status='processing' THEN
      RAISE EXCEPTION 'Auto-publish schedule is already processing; its configured Start Date cannot be changed now'
        USING ERRCODE='55000';
    END IF;
    IF v_schedule_date=NEW.start_date THEN
      RETURN NEW;
    END IF;
    -- Editing Start Date while Auto-publish remains ON is a schedule edit:
    -- cancel the old pending row, then create its replacement atomically.
    SELECT public.cancel_timetable_publication_schedule(v_actor,NEW.school_id,v_schedule_id)
      INTO v_cancelled;
    IF NOT v_cancelled THEN
      RAISE EXCEPTION 'Existing Auto-publish schedule could not be rescheduled'
        USING ERRCODE='55000';
    END IF;
  END IF;

  PERFORM public.schedule_timetable_version_publication(
    v_actor,NEW.school_id,NEW.academic_year_id,NEW.id,NEW.start_date,
    left('Auto-publish configured for timetable: ' || NEW.name,500)
  );
  RETURN NEW;
END;
$v149_sync$;

ALTER FUNCTION public.sync_timetable_version_auto_publish_schedule() OWNER TO school_owner;
REVOKE ALL ON FUNCTION public.sync_timetable_version_auto_publish_schedule() FROM PUBLIC,school_runtime,school_timetable_publisher;

CREATE TRIGGER trg_timetable_version_auto_publish_schedule_sync
AFTER INSERT OR UPDATE ON public.timetable_versions
FOR EACH ROW
EXECUTE FUNCTION public.sync_timetable_version_auto_publish_schedule();


-- API cancellation must not bypass the explicit Auto-publish OFF control.
-- The metadata-sync trigger first changes auto_publish to FALSE, then invokes
-- the same audited cancellation function, so that explicit path remains valid.
CREATE OR REPLACE FUNCTION public.guard_auto_publish_schedule_manual_cancellation()
RETURNS TRIGGER
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v149_cancel_guard$
BEGIN
  IF OLD.status='scheduled' AND NEW.status='cancelled'
     AND EXISTS (
       SELECT 1 FROM public.timetable_versions v
        WHERE v.id=OLD.timetable_version_id
          AND v.school_id=OLD.school_id
          AND v.auto_publish=TRUE
     ) THEN
    RAISE EXCEPTION 'Auto-publish schedule can only be cancelled by turning Auto-publish OFF in the timetable editor'
      USING ERRCODE='55000';
  END IF;
  RETURN NEW;
END;
$v149_cancel_guard$;

ALTER FUNCTION public.guard_auto_publish_schedule_manual_cancellation() OWNER TO school_owner;
REVOKE ALL ON FUNCTION public.guard_auto_publish_schedule_manual_cancellation() FROM PUBLIC,school_runtime,school_timetable_publisher;

CREATE TRIGGER trg_timetable_auto_publish_explicit_off_only
BEFORE UPDATE OF status ON public.timetable_publication_schedules
FOR EACH ROW
EXECUTE FUNCTION public.guard_auto_publish_schedule_manual_cancellation();

DO $v149_assert$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_trigger t
    JOIN pg_catalog.pg_class c ON c.oid=t.tgrelid
    JOIN pg_catalog.pg_namespace n ON n.oid=c.relnamespace
    WHERE n.nspname='public' AND c.relname='timetable_publication_schedules'
      AND t.tgname='trg_timetable_auto_publish_explicit_off_only'
      AND NOT t.tgisinternal
  ) THEN
    RAISE EXCEPTION 'V149 explicit Auto-publish OFF cancellation guard was not installed';
  END IF;
  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_trigger t
    JOIN pg_catalog.pg_class c ON c.oid=t.tgrelid
    JOIN pg_catalog.pg_namespace n ON n.oid=c.relnamespace
    WHERE n.nspname='public' AND c.relname='timetable_versions'
      AND t.tgname='trg_timetable_version_auto_publish_schedule_sync'
      AND NOT t.tgisinternal
  ) THEN
    RAISE EXCEPTION 'V149 Auto-publish schedule synchronization trigger was not installed';
  END IF;
  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_proc p
    JOIN pg_catalog.pg_namespace n ON n.oid=p.pronamespace
    WHERE n.nspname='public' AND p.proname='sync_timetable_version_auto_publish_schedule'
      AND p.prosecdef AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
      AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%'
  ) THEN
    RAISE EXCEPTION 'V149 synchronization function must remain owner-controlled SECURITY DEFINER';
  END IF;
END;
$v149_assert$;

COMMENT ON FUNCTION public.sync_timetable_version_auto_publish_schedule() IS
'Atomically creates the pending schedule when Auto-publish is enabled, cancels only the pending schedule on explicit OFF, and replaces a pending schedule when its configured Start Date is edited.';
