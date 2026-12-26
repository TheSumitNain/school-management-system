ALTER TABLE public.timetable_versions
  ADD COLUMN school_start_at TIME,
  ADD COLUMN school_end_at TIME,
  ADD CONSTRAINT ck_timetable_versions_school_hours CHECK (
    (school_start_at IS NULL AND school_end_at IS NULL)
    OR
    (school_start_at IS NOT NULL AND school_end_at IS NOT NULL
      AND school_start_at < school_end_at)
  );

COMMENT ON COLUMN public.timetable_versions.school_start_at IS
  'First bell / school start time shared by all working weekdays.';
COMMENT ON COLUMN public.timetable_versions.school_end_at IS
  'Dismissal bell / school end time shared by all working weekdays.';

-- The publisher needs only these two additional, non-sensitive columns to
-- revalidate the same timetable projection; all direct mutation remains denied.
GRANT SELECT (school_start_at,school_end_at)
  ON public.timetable_versions TO school_timetable_publisher;

CREATE OR REPLACE FUNCTION public.set_timetable_version_school_hours(
  p_actor_principal_id BIGINT,
  p_school_id BIGINT,
  p_academic_year_id BIGINT,
  p_timetable_version_id BIGINT,
  p_school_start_at TIME,
  p_school_end_at TIME
)
RETURNS SETOF public.timetable_versions
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public,pg_temp
AS $v201_school_hours$
DECLARE
  v_item public.timetable_versions%ROWTYPE;
BEGIN
  IF p_actor_principal_id IS NULL OR p_actor_principal_id<=0
     OR p_school_id IS NULL OR p_school_id<=0
     OR p_academic_year_id IS NULL OR p_academic_year_id<=0
     OR p_timetable_version_id IS NULL OR p_timetable_version_id<=0
     OR ((p_school_start_at IS NULL)<>(p_school_end_at IS NULL))
     OR (p_school_start_at IS NOT NULL AND p_school_start_at>=p_school_end_at) THEN
    RAISE EXCEPTION 'invalid school start/end time range'
      USING ERRCODE='22023';
  END IF;
  SELECT version.* INTO v_item
    FROM public.timetable_versions version
   WHERE version.id=p_timetable_version_id
     AND version.school_id=p_school_id
     AND version.academic_year_id=p_academic_year_id
   FOR UPDATE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'timetable version not found'
      USING ERRCODE='P0002';
  END IF;
  IF v_item.status<>'draft' THEN
    RAISE EXCEPTION 'school hours can be changed only while the timetable is Draft'
      USING ERRCODE='55000';
  END IF;
  UPDATE public.timetable_versions version
     SET school_start_at=p_school_start_at,
         school_end_at=p_school_end_at,
         updated_by_principal_id=p_actor_principal_id,
         updated_at=statement_timestamp()
   WHERE version.id=p_timetable_version_id
     AND version.school_id=p_school_id
     AND version.academic_year_id=p_academic_year_id
  RETURNING version.* INTO v_item;
  RETURN NEXT v_item;
  RETURN;
END;
$v201_school_hours$;
ALTER FUNCTION public.set_timetable_version_school_hours(BIGINT,BIGINT,BIGINT,BIGINT,TIME,TIME)
  OWNER TO school_owner;
ALTER FUNCTION public.set_timetable_version_school_hours(BIGINT,BIGINT,BIGINT,BIGINT,TIME,TIME)
  SECURITY DEFINER;
ALTER FUNCTION public.set_timetable_version_school_hours(BIGINT,BIGINT,BIGINT,BIGINT,TIME,TIME)
  SET search_path=pg_catalog,public,pg_temp;
REVOKE ALL ON FUNCTION public.set_timetable_version_school_hours(BIGINT,BIGINT,BIGINT,BIGINT,TIME,TIME)
  FROM PUBLIC,school_runtime,school_timetable_publisher;
GRANT EXECUTE ON FUNCTION public.set_timetable_version_school_hours(BIGINT,BIGINT,BIGINT,BIGINT,TIME,TIME)
  TO school_runtime;

CREATE TABLE public.timetable_same_record_edit_transactions (
  transaction_id BIGINT PRIMARY KEY CHECK (transaction_id>0),
  school_id BIGINT NOT NULL CHECK (school_id>0),
  academic_year_id BIGINT NOT NULL CHECK (academic_year_id>0),
  timetable_version_id BIGINT NOT NULL CHECK (timetable_version_id>0),
  actor_principal_id BIGINT NOT NULL CHECK (actor_principal_id>0),
  withdrawn_publication_id BIGINT NOT NULL CHECK (withdrawn_publication_id>0),
  withdrawal_effective_date DATE NOT NULL,
  reason TEXT NOT NULL CHECK (octet_length(convert_to(btrim(reason),'UTF8')) BETWEEN 1 AND 500),
  created_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp()
);
ALTER TABLE public.timetable_same_record_edit_transactions OWNER TO school_owner;
REVOKE ALL ON TABLE public.timetable_same_record_edit_transactions
  FROM PUBLIC,school_runtime,school_timetable_publisher;

CREATE OR REPLACE FUNCTION public.assert_timetable_same_record_edit_finished()
RETURNS TRIGGER
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public,pg_temp
AS $v201_same_record_guard$
BEGIN
  IF EXISTS (
    SELECT 1 FROM public.timetable_same_record_edit_transactions pending
     WHERE pending.transaction_id=NEW.transaction_id
  ) THEN
    RAISE EXCEPTION 'Published timetable edit must republish the same timetable before commit'
      USING ERRCODE='23514';
  END IF;
  RETURN NULL;
END;
$v201_same_record_guard$;
ALTER FUNCTION public.assert_timetable_same_record_edit_finished() OWNER TO school_owner;
ALTER FUNCTION public.assert_timetable_same_record_edit_finished() SECURITY DEFINER;
ALTER FUNCTION public.assert_timetable_same_record_edit_finished()
  SET search_path=pg_catalog,public,pg_temp;
REVOKE ALL ON FUNCTION public.assert_timetable_same_record_edit_finished()
  FROM PUBLIC,school_runtime,school_timetable_publisher;

CREATE CONSTRAINT TRIGGER timetable_same_record_edit_must_finish
AFTER INSERT ON public.timetable_same_record_edit_transactions
DEFERRABLE INITIALLY DEFERRED
FOR EACH ROW EXECUTE FUNCTION public.assert_timetable_same_record_edit_finished();

CREATE OR REPLACE FUNCTION public.prepare_timetable_version_same_record_edit(
  p_school_id BIGINT,
  p_academic_year_id BIGINT,
  p_timetable_version_id BIGINT
)
RETURNS TABLE(publication_id BIGINT, withdrawal_effective_date DATE, expected_lifecycle_head_id BIGINT)
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public,pg_temp
AS $v201_prepare_same_record$
DECLARE
  v_timezone TEXT;
  v_publication_id BIGINT;
  v_publication_effective_from DATE;
  v_academic_year_id BIGINT;
  v_effective_date DATE;
  v_lifecycle_head_id BIGINT;
BEGIN
  IF session_user NOT IN ('school_runtime','school_owner','school_migrator','postgres') THEN
    RAISE EXCEPTION 'same-record edit preparation is available only to the runtime application role'
      USING ERRCODE='42501';
  END IF;
  IF p_school_id IS NULL OR p_school_id<=0 OR p_academic_year_id IS NULL OR p_academic_year_id<=0
     OR p_timetable_version_id IS NULL OR p_timetable_version_id<=0 THEN
    RAISE EXCEPTION 'invalid same-record timetable edit preparation input'
      USING ERRCODE='22023';
  END IF;

  PERFORM pg_catalog.pg_advisory_xact_lock(
    pg_catalog.hashtextextended('school-schedule-write:'||p_school_id::TEXT,0)
  );
  SELECT school.timezone INTO v_timezone
    FROM public.schools school
   WHERE school.id=p_school_id
   FOR SHARE;
  IF NOT FOUND OR v_timezone IS NULL OR btrim(v_timezone)='' THEN
    RAISE EXCEPTION 'school timezone is unavailable for same-record timetable edit'
      USING ERRCODE='23503';
  END IF;

  SELECT publication.id,publication.effective_from,version.academic_year_id
    INTO v_publication_id,v_publication_effective_from,v_academic_year_id
    FROM public.timetable_versions version
    JOIN public.timetable_publications publication
      ON publication.timetable_version_id=version.id
     AND publication.school_id=version.school_id
    JOIN public.timetable_publication_lifecycle_events published
      ON published.school_id=publication.school_id
     AND published.publication_id=publication.id
     AND published.event_type='published'
   WHERE version.id=p_timetable_version_id
     AND version.school_id=p_school_id
     AND version.academic_year_id=p_academic_year_id
     AND version.status='published'
     AND NOT EXISTS (
       SELECT 1
         FROM public.timetable_publication_lifecycle_events withdrawn
        WHERE withdrawn.school_id=publication.school_id
          AND withdrawn.publication_id=publication.id
          AND withdrawn.event_type='withdrawn'
     )
   ORDER BY publication.id DESC
   LIMIT 1
   FOR UPDATE OF version,publication;
  IF NOT FOUND OR v_academic_year_id IS DISTINCT FROM p_academic_year_id THEN
    RAISE EXCEPTION 'selected timetable is no longer the active Published record'
      USING ERRCODE='55000';
  END IF;

  SELECT event.id INTO v_lifecycle_head_id
    FROM public.timetable_publication_lifecycle_events event
   WHERE event.school_id=p_school_id
     AND NOT EXISTS (
       SELECT 1
         FROM public.timetable_publication_lifecycle_events successor
        WHERE successor.school_id=event.school_id
          AND successor.predecessor_event_id=event.id
     );
  IF NOT FOUND OR v_lifecycle_head_id IS NULL OR v_lifecycle_head_id<=0 THEN
    RAISE EXCEPTION 'timetable publication lifecycle head is unavailable'
      USING ERRCODE='55000';
  END IF;

  v_effective_date:=GREATEST(
    (statement_timestamp() AT TIME ZONE v_timezone)::DATE,
    v_publication_effective_from
  );
  RETURN QUERY SELECT v_publication_id,v_effective_date,v_lifecycle_head_id;
END;
$v201_prepare_same_record$;

ALTER FUNCTION public.prepare_timetable_version_same_record_edit(BIGINT,BIGINT,BIGINT)
  OWNER TO school_owner;
ALTER FUNCTION public.prepare_timetable_version_same_record_edit(BIGINT,BIGINT,BIGINT)
  SECURITY DEFINER;
ALTER FUNCTION public.prepare_timetable_version_same_record_edit(BIGINT,BIGINT,BIGINT)
  SET search_path=pg_catalog,public,pg_temp;
REVOKE ALL ON FUNCTION public.prepare_timetable_version_same_record_edit(BIGINT,BIGINT,BIGINT)
  FROM PUBLIC,school_runtime,school_timetable_publisher;
GRANT EXECUTE ON FUNCTION public.prepare_timetable_version_same_record_edit(BIGINT,BIGINT,BIGINT)
  TO school_runtime;

CREATE OR REPLACE FUNCTION public.begin_timetable_version_same_record_edit(
  p_key_id TEXT,p_key BYTEA,p_signature BYTEA,p_issued_at TIMESTAMPTZ,p_nonce BYTEA,
  p_actor_principal_id BIGINT,p_school_id BIGINT,p_timetable_version_id BIGINT,
  p_publication_id BIGINT,p_withdrawal_effective_date DATE,p_reason TEXT,
  p_expected_lifecycle_head_id BIGINT
)
RETURNS BIGINT
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public,pg_temp
AS $v201_begin_same_record$
DECLARE
  v_version public.timetable_versions%ROWTYPE;
  v_event_id BIGINT;
BEGIN
  IF session_user NOT IN ('school_runtime','school_owner','school_migrator','postgres') THEN
    RAISE EXCEPTION 'same-record timetable edit is available only to the runtime application role'
      USING ERRCODE='42501';
  END IF;
  IF p_school_id IS NULL OR p_school_id<=0 OR p_timetable_version_id IS NULL OR p_timetable_version_id<=0
     OR p_actor_principal_id IS NULL OR p_actor_principal_id<=0
     OR p_publication_id IS NULL OR p_publication_id<=0
     OR p_withdrawal_effective_date IS NULL
     OR p_expected_lifecycle_head_id IS NULL OR p_expected_lifecycle_head_id<=0
     OR p_reason IS NULL OR octet_length(convert_to(btrim(p_reason),'UTF8')) NOT BETWEEN 1 AND 500 THEN
    RAISE EXCEPTION 'invalid same-record timetable edit identity or lifecycle head'
      USING ERRCODE='22023';
  END IF;
  PERFORM pg_catalog.pg_advisory_xact_lock(
    pg_catalog.hashtextextended('school-schedule-write:'||p_school_id::TEXT,0)
  );
  SELECT version.* INTO v_version
    FROM public.timetable_versions version
   WHERE version.id=p_timetable_version_id AND version.school_id=p_school_id
   FOR UPDATE;
  IF NOT FOUND OR v_version.status<>'published' OR v_version.academic_year_id IS NULL THEN
    RAISE EXCEPTION 'same-record edit requires the selected Published timetable'
      USING ERRCODE='55000';
  END IF;
  INSERT INTO public.timetable_same_record_edit_transactions(
    transaction_id,school_id,academic_year_id,timetable_version_id,actor_principal_id,
    withdrawn_publication_id,withdrawal_effective_date,reason
  ) VALUES (
    pg_catalog.txid_current(),p_school_id,v_version.academic_year_id,p_timetable_version_id,
    p_actor_principal_id,p_publication_id,p_withdrawal_effective_date,btrim(p_reason)
  );
  SELECT public.withdraw_timetable_publication(
    p_key_id,p_key,p_signature,p_issued_at,p_nonce,p_actor_principal_id,p_school_id,
    p_timetable_version_id,p_publication_id,p_withdrawal_effective_date,btrim(p_reason),
    p_expected_lifecycle_head_id
  ) INTO v_event_id;
  RETURN v_event_id;
END;
$v201_begin_same_record$;
ALTER FUNCTION public.begin_timetable_version_same_record_edit(
  TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA,BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT
) OWNER TO school_owner;
ALTER FUNCTION public.begin_timetable_version_same_record_edit(
  TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA,BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT
) SECURITY DEFINER;
ALTER FUNCTION public.begin_timetable_version_same_record_edit(
  TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA,BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT
) SET search_path=pg_catalog,public,pg_temp;
REVOKE ALL ON FUNCTION public.begin_timetable_version_same_record_edit(
  TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA,BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT
) FROM PUBLIC,school_runtime,school_timetable_publisher;
GRANT EXECUTE ON FUNCTION public.begin_timetable_version_same_record_edit(
  TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA,BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT
) TO school_runtime;

CREATE OR REPLACE FUNCTION public.finish_timetable_version_same_record_edit(
  p_actor_principal_id BIGINT,p_school_id BIGINT,p_academic_year_id BIGINT,
  p_timetable_version_id BIGINT,p_effective_from DATE,p_reason TEXT,
  p_expected_predecessor_publication_id BIGINT,p_key_id TEXT,p_key BYTEA,
  p_signature BYTEA,p_issued_at TIMESTAMPTZ,p_nonce BYTEA
)
RETURNS SETOF public.timetable_publications
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public,pg_temp
AS $v201_finish_same_record$
DECLARE
  v_pending public.timetable_same_record_edit_transactions%ROWTYPE;
  v_publication public.timetable_publications%ROWTYPE;
  v_deleted BIGINT;
BEGIN
  IF session_user NOT IN ('school_runtime','school_owner','school_migrator','postgres') THEN
    RAISE EXCEPTION 'same-record timetable edit is available only to the runtime application role'
      USING ERRCODE='42501';
  END IF;
  IF p_school_id IS NULL OR p_school_id<=0 OR p_academic_year_id IS NULL OR p_academic_year_id<=0
     OR p_timetable_version_id IS NULL OR p_timetable_version_id<=0
     OR p_actor_principal_id IS NULL OR p_actor_principal_id<=0
     OR p_effective_from IS NULL OR p_expected_predecessor_publication_id IS NULL
     OR p_expected_predecessor_publication_id<=0
     OR p_reason IS NULL OR octet_length(convert_to(btrim(p_reason),'UTF8')) NOT BETWEEN 1 AND 500 THEN
    RAISE EXCEPTION 'invalid same-record timetable edit publication input'
      USING ERRCODE='22023';
  END IF;
  PERFORM pg_catalog.pg_advisory_xact_lock(
    pg_catalog.hashtextextended('school-schedule-write:'||p_school_id::TEXT,0)
  );
  SELECT pending.* INTO v_pending
    FROM public.timetable_same_record_edit_transactions pending
   WHERE pending.transaction_id=pg_catalog.txid_current()
     AND pending.school_id=p_school_id
     AND pending.academic_year_id=p_academic_year_id
     AND pending.timetable_version_id=p_timetable_version_id
     AND pending.actor_principal_id=p_actor_principal_id
   FOR UPDATE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'same-record timetable edit has no matching signed withdrawal in this transaction'
      USING ERRCODE='55000';
  END IF;
  IF v_pending.withdrawn_publication_id<>p_expected_predecessor_publication_id
     OR p_effective_from<v_pending.withdrawal_effective_date
     OR v_pending.reason<>btrim(p_reason) THEN
    RAISE EXCEPTION 'same-record timetable edit publication does not match its withdrawal'
      USING ERRCODE='55000';
  END IF;
  SELECT publication.* INTO v_publication
    FROM public.publish_timetable_version_with_lifecycle(
      p_actor_principal_id,p_school_id,p_academic_year_id,p_timetable_version_id,
      p_effective_from,btrim(p_reason),p_expected_predecessor_publication_id,
      p_key_id,p_key,p_signature,p_issued_at,p_nonce
    ) publication;
  IF NOT FOUND OR v_publication.timetable_version_id<>p_timetable_version_id THEN
    RAISE EXCEPTION 'same-record timetable edit did not republish the original timetable'
      USING ERRCODE='55000';
  END IF;
  IF NOT EXISTS (
    SELECT 1 FROM public.timetable_versions version
     WHERE version.id=p_timetable_version_id AND version.school_id=p_school_id
       AND version.academic_year_id=p_academic_year_id AND version.status='published'
  ) THEN
    RAISE EXCEPTION 'same-record timetable edit did not restore Published status'
      USING ERRCODE='55000';
  END IF;
  DELETE FROM public.timetable_same_record_edit_transactions pending
   WHERE pending.transaction_id=pg_catalog.txid_current()
     AND pending.school_id=p_school_id
     AND pending.timetable_version_id=p_timetable_version_id
  RETURNING pending.transaction_id INTO v_deleted;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'same-record timetable edit completion marker could not be cleared'
      USING ERRCODE='55000';
  END IF;
  RETURN NEXT v_publication;
  RETURN;
END;
$v201_finish_same_record$;
ALTER FUNCTION public.finish_timetable_version_same_record_edit(
  BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT,TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA
) OWNER TO school_owner;
ALTER FUNCTION public.finish_timetable_version_same_record_edit(
  BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT,TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA
) SECURITY DEFINER;
ALTER FUNCTION public.finish_timetable_version_same_record_edit(
  BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT,TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA
) SET search_path=pg_catalog,public,pg_temp;
REVOKE ALL ON FUNCTION public.finish_timetable_version_same_record_edit(
  BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT,TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA
) FROM PUBLIC,school_runtime,school_timetable_publisher;
GRANT EXECUTE ON FUNCTION public.finish_timetable_version_same_record_edit(
  BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT,TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA
) TO school_runtime;

CREATE OR REPLACE FUNCTION public.require_timetable_school_hours_before_publish()
RETURNS TRIGGER
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public,pg_temp
AS $v201_publish_hours$
BEGIN
  IF NEW.status='published' AND OLD.status IS DISTINCT FROM 'published'
     AND (NEW.school_start_at IS NULL OR NEW.school_end_at IS NULL) THEN
    RAISE EXCEPTION 'configure School Start and School End times before publishing this timetable'
      USING ERRCODE='23514';
  END IF;
  RETURN NEW;
END;
$v201_publish_hours$;
ALTER FUNCTION public.require_timetable_school_hours_before_publish() OWNER TO school_owner;
ALTER FUNCTION public.require_timetable_school_hours_before_publish() SECURITY DEFINER;
ALTER FUNCTION public.require_timetable_school_hours_before_publish()
  SET search_path=pg_catalog,public,pg_temp;
REVOKE ALL ON FUNCTION public.require_timetable_school_hours_before_publish()
  FROM PUBLIC,school_runtime,school_timetable_publisher;
CREATE TRIGGER trg_require_timetable_school_hours_before_publish
BEFORE UPDATE OF status ON public.timetable_versions
FOR EACH ROW EXECUTE FUNCTION public.require_timetable_school_hours_before_publish();

CREATE OR REPLACE FUNCTION public.list_timetable_sections_for_scope(
  p_school_id BIGINT,
  p_academic_year_id BIGINT
)
RETURNS TABLE(section_id BIGINT,class_id BIGINT,section_name TEXT,display_order INTEGER,class_name TEXT)
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path=pg_catalog,public,pg_temp
AS $v201_sections$
  SELECT section.id,section.class_id,section.name,section.display_order,class.name
    FROM public.sections section
    JOIN public.classes class
      ON class.id=section.class_id AND class.school_id=section.school_id
   WHERE section.school_id=p_school_id
     AND section.academic_year_id=p_academic_year_id
   ORDER BY section.display_order,section.name,section.id
$v201_sections$;
ALTER FUNCTION public.list_timetable_sections_for_scope(BIGINT,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.list_timetable_sections_for_scope(BIGINT,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.list_timetable_sections_for_scope(BIGINT,BIGINT)
  SET search_path=pg_catalog,public,pg_temp;
REVOKE ALL ON FUNCTION public.list_timetable_sections_for_scope(BIGINT,BIGINT)
  FROM PUBLIC,school_runtime,school_timetable_publisher;
GRANT EXECUTE ON FUNCTION public.list_timetable_sections_for_scope(BIGINT,BIGINT)
  TO school_runtime;

CREATE OR REPLACE FUNCTION public.resolve_timetable_section_scope(
  p_school_id BIGINT,
  p_academic_year_id BIGINT,
  p_section_id BIGINT
)
RETURNS BIGINT
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path=pg_catalog,public,pg_temp
AS $v201_section_scope$
  SELECT COALESCE((
    SELECT section.section_id
      FROM public.list_timetable_sections_for_scope(p_school_id,p_academic_year_id) section
     WHERE section.section_id=p_section_id
     LIMIT 1
  ),0)
$v201_section_scope$;
ALTER FUNCTION public.resolve_timetable_section_scope(BIGINT,BIGINT,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.resolve_timetable_section_scope(BIGINT,BIGINT,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.resolve_timetable_section_scope(BIGINT,BIGINT,BIGINT)
  SET search_path=pg_catalog,public,pg_temp;
REVOKE ALL ON FUNCTION public.resolve_timetable_section_scope(BIGINT,BIGINT,BIGINT)
  FROM PUBLIC,school_runtime,school_timetable_publisher;
GRANT EXECUTE ON FUNCTION public.resolve_timetable_section_scope(BIGINT,BIGINT,BIGINT)
  TO school_runtime;

-- The publisher reads only verified immutable content snapshots. It never
-- receives direct access to the snapshot table.
GRANT EXECUTE ON FUNCTION public.read_timetable_publication_content_snapshot(BIGINT,BIGINT)
  TO school_timetable_publisher;

DO $v201_assert$
BEGIN
  IF NOT EXISTS (
       SELECT 1 FROM pg_catalog.pg_proc function_row
       JOIN pg_catalog.pg_namespace namespace_row ON namespace_row.oid=function_row.pronamespace
        WHERE namespace_row.nspname='public'
          AND function_row.proname='prepare_timetable_version_same_record_edit'
          AND function_row.proargtypes::TEXT='20 20 20'
          AND function_row.prosecdef
          AND pg_catalog.pg_get_userbyid(function_row.proowner)='school_owner'
          AND pg_catalog.has_function_privilege('school_runtime',function_row.oid,'EXECUTE')
     )
     OR EXISTS (
       SELECT 1
         FROM pg_catalog.pg_proc function_row
         JOIN pg_catalog.pg_namespace namespace_row ON namespace_row.oid=function_row.pronamespace
         CROSS JOIN LATERAL pg_catalog.aclexplode(
           COALESCE(function_row.proacl,pg_catalog.acldefault('f',function_row.proowner))
         ) acl
        WHERE namespace_row.nspname='public'
          AND function_row.proname='prepare_timetable_version_same_record_edit'
          AND function_row.proargtypes::TEXT='20 20 20'
          AND (
            pg_catalog.has_function_privilege('school_timetable_publisher',function_row.oid,'EXECUTE')
            OR (acl.grantee=0 AND acl.privilege_type='EXECUTE')
          )
     ) THEN
    RAISE EXCEPTION 'V201 same-record preparation reader must be a runtime-only SECURITY DEFINER boundary';
  END IF;
  IF pg_catalog.has_table_privilege('school_runtime','public.timetable_same_record_edit_transactions','SELECT')
     OR pg_catalog.has_table_privilege('school_runtime','public.timetable_same_record_edit_transactions','INSERT')
     OR pg_catalog.has_table_privilege('school_runtime','public.timetable_same_record_edit_transactions','UPDATE')
     OR pg_catalog.has_table_privilege('school_runtime','public.timetable_same_record_edit_transactions','DELETE')
     OR pg_catalog.has_table_privilege('school_timetable_publisher','public.timetable_same_record_edit_transactions','SELECT')
     OR pg_catalog.has_table_privilege('school_timetable_publisher','public.timetable_same_record_edit_transactions','INSERT')
     OR pg_catalog.has_table_privilege('school_timetable_publisher','public.timetable_same_record_edit_transactions','UPDATE')
     OR pg_catalog.has_table_privilege('school_timetable_publisher','public.timetable_same_record_edit_transactions','DELETE') THEN
    RAISE EXCEPTION 'V201 same-record edit marker must remain inaccessible to runtime and publisher';
  END IF;
  IF NOT pg_catalog.has_function_privilege('school_runtime',
       'public.begin_timetable_version_same_record_edit(text,bytea,bytea,timestamptz,bytea,bigint,bigint,bigint,bigint,date,text,bigint)','EXECUTE')
     OR pg_catalog.has_function_privilege('school_timetable_publisher',
       'public.begin_timetable_version_same_record_edit(text,bytea,bytea,timestamptz,bytea,bigint,bigint,bigint,bigint,date,text,bigint)','EXECUTE')
     OR NOT pg_catalog.has_function_privilege('school_runtime',
       'public.finish_timetable_version_same_record_edit(bigint,bigint,bigint,bigint,date,text,bigint,text,bytea,bytea,timestamptz,bytea)','EXECUTE')
     OR pg_catalog.has_function_privilege('school_timetable_publisher',
       'public.finish_timetable_version_same_record_edit(bigint,bigint,bigint,bigint,date,text,bigint,text,bytea,bytea,timestamptz,bytea)','EXECUTE') THEN
    RAISE EXCEPTION 'V201 same-record edit wrappers must be runtime-only SECURITY DEFINER boundaries';
  END IF;
  IF NOT EXISTS (
       SELECT 1
         FROM pg_catalog.pg_proc function_row
         JOIN pg_catalog.pg_namespace namespace_row
           ON namespace_row.oid=function_row.pronamespace
        WHERE namespace_row.nspname='public'
          AND function_row.proname='set_timetable_version_school_hours'
          AND function_row.proargtypes::TEXT='20 20 20 20 1083 1083'
          AND pg_catalog.has_function_privilege('school_runtime',function_row.oid,'EXECUTE')
     )
     OR EXISTS (
       SELECT 1
         FROM pg_catalog.pg_proc function_row
         JOIN pg_catalog.pg_namespace namespace_row
           ON namespace_row.oid=function_row.pronamespace
        WHERE namespace_row.nspname='public'
          AND function_row.proname='set_timetable_version_school_hours'
          AND function_row.proargtypes::TEXT='20 20 20 20 1083 1083'
          AND pg_catalog.has_function_privilege('school_timetable_publisher',function_row.oid,'EXECUTE')
     )
     OR pg_catalog.has_table_privilege('school_runtime',
       'public.timetable_versions','UPDATE') THEN
    RAISE EXCEPTION 'V201 school-hours mutation boundary is not least-privilege';
  END IF;
  IF NOT pg_catalog.has_function_privilege('school_runtime',
       'public.list_timetable_sections_for_scope(bigint,bigint)','EXECUTE')
     OR pg_catalog.has_table_privilege('school_runtime','public.sections','SELECT')
     OR pg_catalog.has_table_privilege('school_runtime','public.classes','SELECT') THEN
    RAISE EXCEPTION 'V201 section lookup must use its SECURITY DEFINER reader';
  END IF;
  IF NOT pg_catalog.has_function_privilege('school_timetable_publisher',
       'public.read_timetable_publication_content_snapshot(bigint,bigint)','EXECUTE')
     OR pg_catalog.has_table_privilege('school_timetable_publisher',
       'public.timetable_publication_content_snapshots','SELECT') THEN
    RAISE EXCEPTION 'V201 publisher snapshot read boundary is invalid';
  END IF;
  IF NOT pg_catalog.has_column_privilege('school_timetable_publisher',
       'public.timetable_versions','school_start_at','SELECT')
     OR NOT pg_catalog.has_column_privilege('school_timetable_publisher',
       'public.timetable_versions','school_end_at','SELECT')
     OR pg_catalog.has_column_privilege('school_timetable_publisher',
       'public.timetable_versions','school_start_at','UPDATE')
     OR pg_catalog.has_column_privilege('school_timetable_publisher',
       'public.timetable_versions','school_end_at','UPDATE') THEN
    RAISE EXCEPTION 'V201 publisher school-hours SELECT allowlist is invalid';
  END IF;
END;
$v201_assert$;
