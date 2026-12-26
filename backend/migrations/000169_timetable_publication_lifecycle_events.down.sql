-- V169 rollback is permitted only before any signed lifecycle event or
-- withdrawal nonce has been recorded. Historical backfill is reproducible.
DO $v169_down_guard$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V169 rollback must run as school_owner; current_user=%',current_user;
  END IF;
  IF EXISTS (
    SELECT 1 FROM public.timetable_publication_lifecycle_events
     WHERE provenance<>'migration_backfill' OR event_type<>'published'
  ) OR EXISTS (
    SELECT 1 FROM public.timetable_publication_withdrawal_assertion_nonces
  ) THEN
    RAISE EXCEPTION 'V169 rollback blocked: signed lifecycle evidence exists; use a reviewed forward migration';
  END IF;
END;
$v169_down_guard$;

DROP TRIGGER IF EXISTS trg_guard_timetable_publication_withdrawal_nonce_append_only
  ON public.timetable_publication_withdrawal_assertion_nonces;
DROP TRIGGER IF EXISTS trg_guard_timetable_publication_withdrawal_nonce_truncate
  ON public.timetable_publication_withdrawal_assertion_nonces;
DROP TRIGGER IF EXISTS trg_guard_timetable_publication_lifecycle_truncate
  ON public.timetable_publication_lifecycle_events;
DROP TRIGGER IF EXISTS trg_guard_timetable_publication_lifecycle_append_only
  ON public.timetable_publication_lifecycle_events;
DROP FUNCTION IF EXISTS public.assert_timetable_publication_schedule_lease(BIGINT,UUID,BIGINT,BIGINT);
DROP FUNCTION IF EXISTS public.cancel_timetable_publication_schedules_for_withdrawal(BIGINT,BIGINT,BIGINT);
DROP FUNCTION IF EXISTS public.consume_timetable_publication_withdrawal_assertion(TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA,BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT);
DROP FUNCTION IF EXISTS public.publish_timetable_version_with_lifecycle(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT,TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA);
-- Restore the pre-V169 V129 permission boundary when rolling back before
-- signed lifecycle evidence exists.
GRANT EXECUTE ON FUNCTION public.publish_timetable_version(BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT,TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA)
  TO school_timetable_publisher;
DROP FUNCTION IF EXISTS public.withdraw_timetable_publication(TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA,BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT);
DROP FUNCTION IF EXISTS public.reject_timetable_publication_lifecycle_mutation();
DROP TABLE IF EXISTS public.timetable_publication_lifecycle_events;
DROP TABLE IF EXISTS public.timetable_publication_withdrawal_assertion_nonces;
DROP INDEX IF EXISTS public.ux_timetable_publications_id_school;
