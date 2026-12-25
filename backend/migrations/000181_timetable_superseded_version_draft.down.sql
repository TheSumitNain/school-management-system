-- V181 rollback removes the automatic transition trigger and restores
-- the prior withdrawal assertion date rule. Existing superseded records stay
-- Draft: their publication history is immutable and must not be reactivated.
DO $v181_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V181 down must run as school_owner; current_user=%',current_user;
  END IF;
END;
$v181_owner_check$;

DROP TRIGGER IF EXISTS trg_draft_superseded_timetable_version
  ON public.timetable_publication_lifecycle_events;
DROP FUNCTION IF EXISTS public.draft_superseded_timetable_version();

DO $v181_withdraw_assertion_rollback$
DECLARE
  v_definition TEXT;
  v_updated TEXT;
BEGIN
  v_definition := regexp_replace(
    replace(
      pg_catalog.pg_get_functiondef(
        'public.consume_timetable_publication_withdrawal_assertion(text,bytea,bytea,timestamp with time zone,bytea,bigint,bigint,bigint,bigint,date,text,bigint)'::regprocedure
      ),
      chr(13),
      ''
    ),
    E'(?m)^ ',
    ''
  );
  v_updated := replace(
    v_definition,
    'IF NOT FOUND OR p_effective_school_date<>GREATEST((statement_timestamp() AT TIME ZONE v_school_timezone)::DATE,v_publication_effective_from) THEN',
    'IF NOT FOUND OR p_effective_school_date<v_publication_effective_from THEN'
  );
  v_updated := replace(
    v_updated,
    'OR v_school_timezone IS NULL' || chr(10) || '     THEN',
    'OR v_school_timezone IS NULL' || chr(10) || '     OR p_effective_school_date<>(statement_timestamp() AT TIME ZONE v_school_timezone)::DATE THEN'
  );
  IF v_updated=v_definition
     OR position('p_effective_school_date<>GREATEST' IN v_updated)>0
     OR position('p_effective_school_date<>(statement_timestamp() AT TIME ZONE v_school_timezone)::DATE' IN v_updated)=0 THEN
    RAISE EXCEPTION 'V181 down could not safely restore the withdrawal assertion date rule';
  END IF;
  EXECUTE v_updated;
END;
$v181_withdraw_assertion_rollback$;

DO $v181_published_guard_rollback$
DECLARE
  v_definition TEXT;
  v_updated TEXT;
  v_successor_branch TEXT;
BEGIN
  v_definition := regexp_replace(
    replace(
      pg_catalog.pg_get_functiondef(
        'public.guard_v117_published_timetable_content()'::regprocedure
      ),
      chr(13),
      ''
    ),
    E'(?m)^ ',
    ''
  );
  v_updated := replace(
    v_definition,
    'AND withdrawal.effective_school_date=GREATEST((withdrawal.recorded_at AT TIME ZONE school.timezone)::DATE,publication.effective_from)',
    'AND withdrawal.effective_school_date=(withdrawal.recorded_at AT TIME ZONE school.timezone)::DATE'
  );
  v_successor_branch :=
    '      IF TG_OP=''UPDATE''' || chr(10) ||
    '         AND NEW.status=''draft''' || chr(10) ||
    '         AND NEW.auto_publish IS FALSE' || chr(10) ||
    '         AND NEW.updated_by_principal_id IS NOT NULL' || chr(10) ||
    '         AND NEW.updated_at IS NOT NULL' || chr(10) ||
    '         AND (to_jsonb(NEW)-ARRAY[''status'',''auto_publish'',''updated_by_principal_id'',''updated_at'',''scope_key'']::TEXT[])' || chr(10) ||
    '             IS NOT DISTINCT FROM' || chr(10) ||
    '             (to_jsonb(OLD)-ARRAY[''status'',''auto_publish'',''updated_by_principal_id'',''updated_at'',''scope_key'']::TEXT[])' || chr(10) ||
    '         AND EXISTS (' || chr(10) ||
    '           SELECT 1' || chr(10) ||
    '             FROM public.timetable_publication_lifecycle_events superseding_event' || chr(10) ||
    '             JOIN public.timetable_publication_lifecycle_events prior_publish_event' || chr(10) ||
    '               ON prior_publish_event.id=superseding_event.predecessor_event_id' || chr(10) ||
    '              AND prior_publish_event.school_id=superseding_event.school_id' || chr(10) ||
    '             JOIN public.timetable_publications prior_publication' || chr(10) ||
    '               ON prior_publication.id=prior_publish_event.publication_id' || chr(10) ||
    '              AND prior_publication.school_id=prior_publish_event.school_id' || chr(10) ||
    '            WHERE superseding_event.school_id=OLD.school_id' || chr(10) ||
    '              AND superseding_event.event_type=''published''' || chr(10) ||
    '              AND superseding_event.actor_principal_id=NEW.updated_by_principal_id' || chr(10) ||
    '              AND prior_publish_event.event_type=''published''' || chr(10) ||
    '              AND prior_publication.timetable_version_id=OLD.id' || chr(10) ||
    '              AND prior_publication.academic_year_id=OLD.academic_year_id' || chr(10) ||
    '              AND superseding_event.publication_id<>prior_publication.id' || chr(10) ||
    '         ) THEN' || chr(10) ||
    '        RETURN NEW;' || chr(10) ||
    '      END IF;';
  v_updated := replace(v_updated,v_successor_branch,'');
  -- Restore the pre-V181 comparison after removing scope_key from both branches.
  v_updated := replace(
    v_updated,
    'ARRAY[''status'',''auto_publish'',''updated_by_principal_id'',''updated_at'',''scope_key'']::TEXT[]',
    'ARRAY[''status'',''auto_publish'',''updated_by_principal_id'',''updated_at'']::TEXT[]'
  );
  IF v_updated=v_definition
     OR position('superseding_event' IN v_updated)>0
     OR position('withdrawal.effective_school_date=GREATEST' IN v_updated)>0
     OR position('scope_key' IN v_updated)>0 THEN
    RAISE EXCEPTION 'V181 down could not safely restore the published timetable immutability guard';
  END IF;
  EXECUTE v_updated;
END;
$v181_published_guard_rollback$;
