-- V175: allow only the exact signed lifecycle withdrawal to transition a
-- published version back to Draft. All content/scope edits remain blocked.
DO $v175_preflight$
BEGIN
  IF to_regclass('public.timetable_publication_lifecycle_events') IS NULL
     OR to_regclass('public.timetable_publication_withdrawal_assertion_nonces') IS NULL
     OR to_regprocedure('public.withdraw_timetable_publication(text,bytea,bytea,timestamp with time zone,bytea,bigint,bigint,bigint,bigint,date,text,bigint)') IS NULL THEN
    RAISE EXCEPTION 'V175 requires the V169 signed withdrawal lifecycle boundary';
  END IF;
  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_trigger trigger_row
    JOIN pg_catalog.pg_class relation ON relation.oid=trigger_row.tgrelid
    JOIN pg_catalog.pg_namespace namespace ON namespace.oid=relation.relnamespace
    WHERE namespace.nspname='public'
      AND relation.relname='timetable_versions'
      AND trigger_row.tgname='trg_ab_v117_published_immutable_versions'
      AND trigger_row.tgenabled='O' AND NOT trigger_row.tgisinternal
  ) THEN
    RAISE EXCEPTION 'V175 requires the enabled V117 published-version immutability trigger';
  END IF;
END;
$v175_preflight$;

CREATE OR REPLACE FUNCTION public.guard_v117_published_timetable_content()
RETURNS trigger
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public,pg_temp
AS $v175_immutable$
DECLARE
  v_old_version_id BIGINT;
  v_new_version_id BIGINT;
  v_old_timing_set_id BIGINT;
  v_new_timing_set_id BIGINT;
BEGIN
  IF TG_TABLE_NAME='timetable_versions' THEN
    IF TG_OP='INSERT' THEN
      IF NEW.status='published' THEN
        RAISE EXCEPTION 'timetable versions must be created as drafts' USING ERRCODE='55000';
      END IF;
      RETURN NEW;
    END IF;

    IF OLD.status='published' THEN
      IF TG_OP='UPDATE'
         AND NEW.status='draft'
         AND NEW.auto_publish IS FALSE
         AND NEW.updated_by_principal_id IS NOT NULL
         AND NEW.updated_at IS NOT NULL
         AND (to_jsonb(NEW)-ARRAY['status','auto_publish','updated_by_principal_id','updated_at']::TEXT[])
             IS NOT DISTINCT FROM
             (to_jsonb(OLD)-ARRAY['status','auto_publish','updated_by_principal_id','updated_at']::TEXT[])
         AND EXISTS (
           SELECT 1
             FROM public.timetable_publication_lifecycle_events withdrawal
             JOIN public.timetable_publications publication
               ON publication.id=withdrawal.publication_id
              AND publication.school_id=withdrawal.school_id
             JOIN public.timetable_publication_lifecycle_events published_episode
               ON published_episode.publication_id=withdrawal.publication_id
              AND published_episode.school_id=withdrawal.school_id
              AND published_episode.event_type='published'
             JOIN public.timetable_publication_withdrawal_assertion_nonces nonce
               ON nonce.nonce=withdrawal.assertion_nonce
              AND nonce.key_id=withdrawal.assertion_key_id
              AND nonce.issued_at=withdrawal.assertion_issued_at
              AND nonce.actor_principal_id=withdrawal.actor_principal_id
              AND nonce.school_id=withdrawal.school_id
              AND nonce.timetable_version_id=OLD.id
              AND nonce.publication_id=withdrawal.publication_id
              AND nonce.expected_lifecycle_head_id IS NOT DISTINCT FROM withdrawal.predecessor_event_id
             JOIN public.schools school ON school.id=withdrawal.school_id
            WHERE withdrawal.school_id=OLD.school_id
              AND withdrawal.event_type='withdrawn'
              AND withdrawal.provenance='signed'
              AND withdrawal.assertion_key_id IS NOT NULL
              AND withdrawal.assertion_issued_at IS NOT NULL
              AND withdrawal.assertion_nonce IS NOT NULL
              AND withdrawal.actor_principal_id=NEW.updated_by_principal_id
              AND withdrawal.recorded_at=NEW.updated_at
              AND withdrawal.effective_school_date=(withdrawal.recorded_at AT TIME ZONE school.timezone)::DATE
              AND publication.timetable_version_id=OLD.id
              AND publication.academic_year_id=OLD.academic_year_id
              AND withdrawal.id>published_episode.id
              AND NOT EXISTS (
                SELECT 1 FROM public.timetable_publication_lifecycle_events successor
                 WHERE successor.school_id=withdrawal.school_id
                   AND successor.predecessor_event_id=withdrawal.id
              )
              AND NOT EXISTS (
                SELECT 1
                  FROM public.timetable_publication_lifecycle_events later_publish
                  JOIN public.timetable_publications later_publication
                    ON later_publication.id=later_publish.publication_id
                   AND later_publication.school_id=later_publish.school_id
                 WHERE later_publish.school_id=withdrawal.school_id
                   AND later_publish.event_type='published'
                   AND later_publication.timetable_version_id=OLD.id
                   AND later_publish.id>(
                     SELECT published.id
                       FROM public.timetable_publication_lifecycle_events published
                      WHERE published.school_id=withdrawal.school_id
                        AND published.publication_id=withdrawal.publication_id
                        AND published.event_type='published'
                   )
              )
         ) THEN
        RETURN NEW;
      END IF;
      RAISE EXCEPTION 'published timetable versions are immutable; only a signed lifecycle withdrawal may move one to Draft'
        USING ERRCODE='55000';
    END IF;

    IF TG_OP='UPDATE' AND NEW.status='published' THEN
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
          USING ERRCODE='55000';
      END IF;
      IF NOT EXISTS (
        SELECT 1 FROM public.timetable_publications publication
         WHERE publication.timetable_version_id=NEW.id
           AND publication.school_id=NEW.school_id
           AND publication.academic_year_id=NEW.academic_year_id
      ) THEN
        RAISE EXCEPTION 'a timetable version requires an append-only publication record before publish'
          USING ERRCODE='55000';
      END IF;
    END IF;

    IF TG_OP='DELETE' THEN RETURN OLD; END IF;
    RETURN NEW;
  END IF;

  IF TG_OP<>'INSERT' THEN
    CASE TG_TABLE_NAME
      WHEN 'timetable_timing_sets' THEN v_old_version_id:=OLD.timetable_version_id;
      WHEN 'timetable_version_weekdays' THEN v_old_version_id:=OLD.timetable_version_id;
      WHEN 'timetable_periods' THEN v_old_timing_set_id:=OLD.timing_set_id;
      WHEN 'timetable_entries' THEN v_old_version_id:=OLD.timetable_version_id;
    END CASE;
  END IF;
  IF TG_OP<>'DELETE' THEN
    CASE TG_TABLE_NAME
      WHEN 'timetable_timing_sets' THEN v_new_version_id:=NEW.timetable_version_id;
      WHEN 'timetable_version_weekdays' THEN v_new_version_id:=NEW.timetable_version_id;
      WHEN 'timetable_periods' THEN v_new_timing_set_id:=NEW.timing_set_id;
      WHEN 'timetable_entries' THEN v_new_version_id:=NEW.timetable_version_id;
    END CASE;
  END IF;
  IF v_old_timing_set_id IS NOT NULL THEN
    SELECT timing_set.timetable_version_id INTO v_old_version_id
      FROM public.timetable_timing_sets timing_set WHERE timing_set.id=v_old_timing_set_id;
  END IF;
  IF v_new_timing_set_id IS NOT NULL THEN
    SELECT timing_set.timetable_version_id INTO v_new_version_id
      FROM public.timetable_timing_sets timing_set WHERE timing_set.id=v_new_timing_set_id;
  END IF;
  IF EXISTS (
    SELECT 1 FROM public.timetable_versions version
     WHERE version.status='published'
       AND version.id=ANY(ARRAY[v_old_version_id,v_new_version_id]::BIGINT[])
  ) THEN
    RAISE EXCEPTION 'published timetable content is immutable; create a new draft revision'
      USING ERRCODE='55000';
  END IF;
  IF TG_OP='DELETE' THEN RETURN OLD; END IF;
  RETURN NEW;
END;
$v175_immutable$;

ALTER FUNCTION public.guard_v117_published_timetable_content() OWNER TO school_owner;
ALTER FUNCTION public.guard_v117_published_timetable_content() SECURITY DEFINER;
ALTER FUNCTION public.guard_v117_published_timetable_content() SET search_path=pg_catalog,public,pg_temp;
REVOKE ALL ON FUNCTION public.guard_v117_published_timetable_content() FROM PUBLIC,school_runtime,school_timetable_publisher;

COMMENT ON FUNCTION public.guard_v117_published_timetable_content() IS
'V175 trigger-only SECURITY DEFINER guard: published content remains immutable; only a narrow same-record Published-to-Draft transition backed by the exact signed, consumed, chain-head withdrawal event is permitted.';

DO $v175_assert$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_proc proc
     WHERE proc.oid='public.guard_v117_published_timetable_content()'::regprocedure
       AND proc.prosecdef AND pg_catalog.pg_get_userbyid(proc.proowner)='school_owner'
       AND COALESCE(array_to_string(proc.proconfig,','),'') LIKE '%search_path=pg_catalog, public, pg_temp%'
  ) OR NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_trigger trigger_row
    JOIN pg_catalog.pg_class relation ON relation.oid=trigger_row.tgrelid
    JOIN pg_catalog.pg_namespace namespace ON namespace.oid=relation.relnamespace
     WHERE namespace.nspname='public' AND relation.relname='timetable_versions'
       AND trigger_row.tgname='trg_ab_v117_published_immutable_versions'
       AND trigger_row.tgenabled='O' AND NOT trigger_row.tgisinternal
  ) OR has_function_privilege('school_runtime','public.guard_v117_published_timetable_content()','EXECUTE')
    OR has_function_privilege('school_timetable_publisher','public.guard_v117_published_timetable_content()','EXECUTE') THEN
    RAISE EXCEPTION 'V175 published-content withdrawal authorization boundary is invalid';
  END IF;
END;
$v175_assert$;
