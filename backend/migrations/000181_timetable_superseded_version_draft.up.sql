-- V181: superseded publication versions become editable drafts, and future-dated
-- current publications can be withdrawn before their effective date.
DO $v181_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V181 must run as school_owner; current_user=%',current_user;
  END IF;
END;
$v181_owner_check$;

-- A signed withdrawal takes effect on the later of today and the publication's
-- own effective date. This lets an administrator edit a future-scheduled
-- publication without inventing an earlier lifecycle date.
DO $v181_withdraw_assertion$
DECLARE
  v_definition TEXT;
  v_updated TEXT;
  v_exists_position INTEGER;
  v_guard_tail TEXT;
  v_guard_tail_updated TEXT;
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
    'OR p_effective_school_date<>(statement_timestamp() AT TIME ZONE v_school_timezone)::DATE THEN',
    'THEN'
  );
  v_updated := replace(
    v_updated,
    'IF NOT FOUND OR p_effective_school_date<v_publication_effective_from THEN',
    'IF NOT FOUND OR p_effective_school_date<>GREATEST((statement_timestamp() AT TIME ZONE v_school_timezone)::DATE,v_publication_effective_from) THEN'
  );
  IF v_updated = v_definition
     OR position('p_effective_school_date<>(statement_timestamp() AT TIME ZONE v_school_timezone)::DATE' IN v_updated)>0
     OR position('p_effective_school_date<v_publication_effective_from' IN v_updated)>0 THEN
    RAISE EXCEPTION 'V181 could not safely update the withdrawal assertion date rule';
  END IF;
  EXECUTE v_updated;
END;
$v181_withdraw_assertion$;

-- Extend the existing immutable-version guard narrowly: a published version may
-- also become Draft when a real published successor points to its publication
-- event. Signed withdrawals may be recorded at a future effective date when
-- the selected publication itself has not started yet.
DO $v181_published_guard$
DECLARE
  v_definition TEXT;
  v_updated TEXT;
  v_exists_position INTEGER;
  v_guard_tail TEXT;
  v_guard_tail_updated TEXT;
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
    'AND withdrawal.effective_school_date=(withdrawal.recorded_at AT TIME ZONE school.timezone)::DATE',
    'AND withdrawal.effective_school_date=GREATEST((withdrawal.recorded_at AT TIME ZONE school.timezone)::DATE,publication.effective_from)'
  );
  -- Add a separate, narrowly-scoped successor transition branch before
  -- the signed-withdrawal branch. Keeping the two proofs independent avoids
  -- rewriting nested EXISTS closures inside the withdrawal predicate.
  v_updated := replace(
    v_updated,
    'IF OLD.status=''published'' THEN',
    '    IF OLD.status=''published'' THEN' || chr(10) ||
    '      IF TG_OP=''UPDATE''' || chr(10) ||
    '         AND NEW.status=''draft''' || chr(10) ||
    '         AND NEW.auto_publish IS FALSE' || chr(10) ||
    '         AND NEW.updated_by_principal_id IS NOT NULL' || chr(10) ||
    '         AND NEW.updated_at IS NOT NULL' || chr(10) ||
    '         AND (to_jsonb(NEW)-ARRAY[''status'',''auto_publish'',''updated_by_principal_id'',''updated_at'']::TEXT[])' || chr(10) ||
    '             IS NOT DISTINCT FROM' || chr(10) ||
    '             (to_jsonb(OLD)-ARRAY[''status'',''auto_publish'',''updated_by_principal_id'',''updated_at'']::TEXT[])' || chr(10) ||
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
    '      END IF;'
  );
  -- scope_key is a STORED generated column. PostgreSQL has not recomputed
  -- NEW.scope_key yet in a BEFORE UPDATE trigger, so compare its source
  -- section_id (which remains protected) rather than the transient NEW value.
  v_updated := replace(
    v_updated,
    'ARRAY[''status'',''auto_publish'',''updated_by_principal_id'',''updated_at'']::TEXT[]',
    'ARRAY[''status'',''auto_publish'',''updated_by_principal_id'',''updated_at'',''scope_key'']::TEXT[]'
  );
  IF v_updated=v_definition
     OR position('superseding_event' IN v_updated)=0
     OR position('scope_key' IN v_updated)=0
     OR position('      IF TG_OP=''UPDATE''' IN v_updated)=0 THEN
    RAISE EXCEPTION 'V181 could not safely add the independent published-successor guard branch';
  END IF;
  EXECUTE v_updated;
END;
$v181_published_guard$;

-- Once a newer publication is appended, its immediate published predecessor
-- remains immutable historical evidence but its editable version record is
-- transitioned to Draft. A withdrawn predecessor is already Draft and is not
-- touched. The trigger runs in the publication transaction.
CREATE FUNCTION public.draft_superseded_timetable_version()
RETURNS TRIGGER
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v181_superseded$
DECLARE
  v_previous_version_id BIGINT;
  v_previous_publication_id BIGINT;
  v_previous_status TEXT;
  v_new_version_id BIGINT;
BEGIN
  IF NEW.event_type<>'published' OR NEW.predecessor_event_id IS NULL THEN
    RETURN NEW;
  END IF;

  SELECT previous_publication.timetable_version_id,
         previous_publication.id,
         previous_version.status
    INTO v_previous_version_id,v_previous_publication_id,v_previous_status
    FROM public.timetable_publication_lifecycle_events previous_event
    JOIN public.timetable_publications previous_publication
      ON previous_publication.id=previous_event.publication_id
     AND previous_publication.school_id=previous_event.school_id
    JOIN public.timetable_versions previous_version
      ON previous_version.id=previous_publication.timetable_version_id
     AND previous_version.school_id=previous_publication.school_id
   WHERE previous_event.id=NEW.predecessor_event_id
     AND previous_event.school_id=NEW.school_id
     AND previous_event.event_type='published'
   FOR UPDATE OF previous_version;

  SELECT publication.timetable_version_id
    INTO v_new_version_id
    FROM public.timetable_publications publication
   WHERE publication.id=NEW.publication_id
     AND publication.school_id=NEW.school_id;

  IF v_previous_version_id IS NOT NULL
     AND v_previous_version_id<>v_new_version_id
     AND v_previous_status='published' THEN
    UPDATE public.timetable_versions
       SET status='draft',
           auto_publish=FALSE,
           updated_by_principal_id=NEW.actor_principal_id,
           updated_at=statement_timestamp()
     WHERE id=v_previous_version_id
       AND school_id=NEW.school_id
       AND status='published'
       AND NOT EXISTS (
         SELECT 1
           FROM public.timetable_version_archives archived_version
          WHERE archived_version.timetable_version_id=v_previous_version_id
       );

    IF FOUND THEN
      INSERT INTO public.audit_events(
        actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata
      ) VALUES (
        NEW.actor_principal_id,NEW.school_id,'school.timetable.version.superseded',
        'timetable_version',v_previous_version_id::TEXT,'success',
        jsonb_build_object(
          'superseded_publication_id',v_previous_publication_id,
          'superseded_by_publication_id',NEW.publication_id,
          'superseded_by_timetable_version_id',v_new_version_id,
          'historical_publication_preserved',TRUE
        )
      );
    END IF;
  END IF;

  RETURN NEW;
END;
$v181_superseded$;

ALTER FUNCTION public.draft_superseded_timetable_version() OWNER TO school_owner;
ALTER FUNCTION public.draft_superseded_timetable_version() SECURITY DEFINER;
ALTER FUNCTION public.draft_superseded_timetable_version() SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.draft_superseded_timetable_version() FROM PUBLIC,school_runtime,school_timetable_publisher;

CREATE TRIGGER trg_draft_superseded_timetable_version
AFTER INSERT ON public.timetable_publication_lifecycle_events
FOR EACH ROW EXECUTE FUNCTION public.draft_superseded_timetable_version();

-- Bring existing records into the same state. The publication and lifecycle
-- rows are not changed or deleted; only the superseded editable version state
-- is updated.
WITH candidates AS (
  SELECT DISTINCT ON (version.id)
         version.id AS version_id,
         version.school_id,
         successor_event.actor_principal_id,
         publication.id AS superseded_publication_id,
         successor_event.publication_id AS successor_publication_id
    FROM public.timetable_versions version
    JOIN public.timetable_publications publication
      ON publication.timetable_version_id=version.id
     AND publication.school_id=version.school_id
    JOIN public.timetable_publication_lifecycle_events published_event
      ON published_event.publication_id=publication.id
     AND published_event.school_id=publication.school_id
     AND published_event.event_type='published'
    JOIN public.timetable_publication_lifecycle_events successor_event
      ON successor_event.predecessor_event_id=published_event.id
     AND successor_event.school_id=published_event.school_id
     AND successor_event.event_type='published'
    JOIN public.timetable_publications successor_publication
      ON successor_publication.id=successor_event.publication_id
     AND successor_publication.school_id=successor_event.school_id
   WHERE version.status='published'
     AND successor_publication.timetable_version_id<>version.id
     AND NOT EXISTS (
       SELECT 1
         FROM public.timetable_version_archives archived_version
        WHERE archived_version.timetable_version_id=version.id
     )
   ORDER BY version.id,published_event.id DESC
), superseded AS (
  UPDATE public.timetable_versions version
     SET status='draft',
         auto_publish=FALSE,
         updated_by_principal_id=candidate.actor_principal_id,
         updated_at=statement_timestamp()
    FROM candidates candidate
   WHERE version.id=candidate.version_id
     AND version.school_id=candidate.school_id
     AND version.status='published'
  RETURNING version.id,version.school_id
)
INSERT INTO public.audit_events(
  actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata
)
SELECT candidate.actor_principal_id,
       superseded.school_id,
       'school.timetable.version.superseded',
       'timetable_version',
       superseded.id::TEXT,
       'success',
       jsonb_build_object(
         'reason','V181_existing_superseded_publication_backfill',
         'superseded_publication_id',candidate.superseded_publication_id,
         'superseded_by_publication_id',candidate.successor_publication_id,
         'historical_publication_preserved',TRUE
       )
  FROM superseded
  JOIN candidates candidate ON candidate.version_id=superseded.id;

DO $v181_assert$
DECLARE
  v_trigger_ok BOOLEAN;
  v_function_ok BOOLEAN;
  v_guard_ok BOOLEAN;
  v_withdraw_assertion_ok BOOLEAN;
BEGIN
  SELECT p.prosecdef
         AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
         AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public, pg_temp%'
         AND pg_catalog.pg_get_functiondef(p.oid) LIKE '%superseding_event%'
         AND pg_catalog.pg_get_functiondef(p.oid) LIKE '%GREATEST%'
         AND pg_catalog.pg_get_functiondef(p.oid) LIKE '%scope_key%'
    INTO v_guard_ok
    FROM pg_catalog.pg_proc p
   WHERE p.oid='public.guard_v117_published_timetable_content()'::regprocedure;

  SELECT p.prosecdef
         AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
         AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%'
         AND pg_catalog.pg_get_functiondef(p.oid) LIKE '%p_effective_school_date<>GREATEST%'
    INTO v_withdraw_assertion_ok
    FROM pg_catalog.pg_proc p
   WHERE p.oid='public.consume_timetable_publication_withdrawal_assertion(text,bytea,bytea,timestamp with time zone,bytea,bigint,bigint,bigint,bigint,date,text,bigint)'::regprocedure;

  SELECT t.tgenabled='O'
    INTO v_trigger_ok
    FROM pg_catalog.pg_trigger t
   WHERE t.tgrelid='public.timetable_publication_lifecycle_events'::regclass
     AND t.tgname='trg_draft_superseded_timetable_version'
     AND NOT t.tgisinternal;

  SELECT p.prosecdef
         AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
         AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%'
    INTO v_function_ok
    FROM pg_catalog.pg_proc p
   WHERE p.oid='public.draft_superseded_timetable_version()'::regprocedure;

  IF v_trigger_ok IS DISTINCT FROM TRUE
     OR v_function_ok IS DISTINCT FROM TRUE
     OR v_guard_ok IS DISTINCT FROM TRUE
     OR v_withdraw_assertion_ok IS DISTINCT FROM TRUE
     OR has_function_privilege('school_runtime','public.draft_superseded_timetable_version()','EXECUTE')
     OR has_function_privilege('school_timetable_publisher','public.draft_superseded_timetable_version()','EXECUTE')
     OR EXISTS (
       SELECT 1
         FROM pg_catalog.pg_proc p,
              LATERAL pg_catalog.aclexplode(COALESCE(p.proacl,pg_catalog.acldefault('f',p.proowner))) acl
        WHERE p.oid='public.draft_superseded_timetable_version()'::regprocedure
          AND acl.grantee=0
          AND acl.privilege_type='EXECUTE'
     ) THEN
    RAISE EXCEPTION 'V181 superseded timetable lifecycle security boundary is invalid';
  END IF;
END;
$v181_assert$;
