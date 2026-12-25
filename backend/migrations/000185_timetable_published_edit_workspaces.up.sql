-- V185: establish the normalized, actor-bound storage boundary for Published edit workspaces.
DO $v185_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V185 must run as school_owner; current_user=%', current_user;
  END IF;
  IF to_regclass('public.timetable_versions') IS NULL
     OR to_regclass('public.timetable_publications') IS NULL
     OR to_regclass('public.timetable_publication_lifecycle_events') IS NULL
     OR to_regclass('public.timetable_version_archives') IS NULL THEN
    RAISE EXCEPTION 'V185 requires version, publication, lifecycle and archive foundations';
  END IF;
END;
$v185_owner_check$;

-- Make the publication-to-version identity available to the workspace's composite FK.
CREATE UNIQUE INDEX ux_timetable_publications_id_school_version
  ON public.timetable_publications(id,school_id,timetable_version_id);

-- The source lifecycle head is bound to the exact source publication, not merely
-- to an arbitrary event from the same school.
CREATE UNIQUE INDEX ux_timetable_publication_lifecycle_event_source
  ON public.timetable_publication_lifecycle_events(id,school_id,publication_id);

CREATE TABLE public.timetable_published_edit_workspaces (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  school_id BIGINT NOT NULL,
  academic_year_id BIGINT NOT NULL,
  source_version_id BIGINT NOT NULL,
  source_publication_id BIGINT NOT NULL,
  source_lifecycle_head_event_id BIGINT NOT NULL,
  child_version_id BIGINT NOT NULL,
  editor_principal_id BIGINT NOT NULL,
  state TEXT NOT NULL DEFAULT 'editing'
    CHECK (state IN ('editing','applied','discarded','expired')),
  content_revision BIGINT NOT NULL DEFAULT 1 CHECK (content_revision>0),
  apply_idempotency_key UUID NOT NULL DEFAULT gen_random_uuid(),
  created_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
  expires_at TIMESTAMPTZ NOT NULL,
  closed_at TIMESTAMPTZ,
  CONSTRAINT ck_timetable_edit_workspace_distinct_versions
    CHECK (source_version_id<>child_version_id),
  CONSTRAINT ck_timetable_edit_workspace_expiry
    CHECK (expires_at>created_at),
  CONSTRAINT ck_timetable_edit_workspace_closed_state
    CHECK ((state='editing' AND closed_at IS NULL)
        OR (state<>'editing' AND closed_at IS NOT NULL)),
  CONSTRAINT fk_timetable_edit_workspace_source_version
    FOREIGN KEY (source_version_id,school_id,academic_year_id)
    REFERENCES public.timetable_versions(id,school_id,academic_year_id) ON DELETE RESTRICT,
  CONSTRAINT fk_timetable_edit_workspace_child_version
    FOREIGN KEY (child_version_id,school_id,academic_year_id)
    REFERENCES public.timetable_versions(id,school_id,academic_year_id) ON DELETE RESTRICT,
  CONSTRAINT fk_timetable_edit_workspace_source_publication
    FOREIGN KEY (source_publication_id,school_id,source_version_id)
    REFERENCES public.timetable_publications(id,school_id,timetable_version_id) ON DELETE RESTRICT,
  CONSTRAINT fk_timetable_edit_workspace_source_head
    FOREIGN KEY (source_lifecycle_head_event_id,school_id,source_publication_id)
    REFERENCES public.timetable_publication_lifecycle_events(id,school_id,publication_id) ON DELETE RESTRICT,
  CONSTRAINT fk_timetable_edit_workspace_editor
    FOREIGN KEY (editor_principal_id,school_id)
    REFERENCES public.users(principal_id,school_id) ON DELETE RESTRICT,
  CONSTRAINT uq_timetable_edit_workspace_child UNIQUE(child_version_id),
  CONSTRAINT uq_timetable_edit_workspace_idempotency UNIQUE(school_id,editor_principal_id,apply_idempotency_key)
);

CREATE UNIQUE INDEX ux_timetable_edit_workspace_active_source
  ON public.timetable_published_edit_workspaces(school_id,source_publication_id)
  WHERE state='editing';

CREATE INDEX ix_timetable_edit_workspace_editor_state
  ON public.timetable_published_edit_workspaces(school_id,editor_principal_id,state,updated_at DESC);

ALTER TABLE public.timetable_published_edit_workspaces OWNER TO school_owner;
REVOKE ALL ON public.timetable_published_edit_workspaces FROM PUBLIC,school_runtime,school_timetable_publisher;

-- Normal timetable listing must never expose a staged child as a separate
-- user-facing timetable. Direct workspace routes will use the opaque UUID.
CREATE OR REPLACE FUNCTION public.list_timetable_versions(
  p_school_id BIGINT,
  p_academic_year_id BIGINT
)
RETURNS SETOF public.timetable_versions
LANGUAGE SQL
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v185_list$
  SELECT v.*
    FROM public.timetable_versions v
   WHERE v.school_id=p_school_id
     AND v.academic_year_id=p_academic_year_id
     AND NOT EXISTS (
       SELECT 1 FROM public.timetable_version_archives a
        WHERE a.school_id=v.school_id AND a.timetable_version_id=v.id
     )
     AND NOT EXISTS (
       SELECT 1 FROM public.timetable_published_edit_workspaces w
        WHERE w.school_id=v.school_id AND w.child_version_id=v.id
     )
   ORDER BY v.scope_type,v.scope_key,v.priority DESC,v.day_scope_type,
            v.weekday_mask,v.revision_number DESC,v.id DESC
$v185_list$;
ALTER FUNCTION public.list_timetable_versions(BIGINT,BIGINT) OWNER TO school_owner;
ALTER FUNCTION public.list_timetable_versions(BIGINT,BIGINT) SECURITY DEFINER;
ALTER FUNCTION public.list_timetable_versions(BIGINT,BIGINT) SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.list_timetable_versions(BIGINT,BIGINT) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.list_timetable_versions(BIGINT,BIGINT) TO school_runtime;

-- A hidden child can never acquire an Auto-publish schedule through metadata edits.
CREATE FUNCTION public.guard_timetable_edit_workspace_auto_publish()
RETURNS trigger
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v185_auto_publish_guard$
BEGIN
  IF NEW.auto_publish AND EXISTS (
    SELECT 1 FROM public.timetable_published_edit_workspaces w
     WHERE w.school_id=NEW.school_id AND w.child_version_id=NEW.id
       AND w.state='editing'
  ) THEN
    RAISE EXCEPTION 'Published edit workspace cannot enable Auto-publish'
      USING ERRCODE='55000';
  END IF;
  RETURN NEW;
END;
$v185_auto_publish_guard$;
ALTER FUNCTION public.guard_timetable_edit_workspace_auto_publish() OWNER TO school_owner;
ALTER FUNCTION public.guard_timetable_edit_workspace_auto_publish() SECURITY DEFINER;
ALTER FUNCTION public.guard_timetable_edit_workspace_auto_publish() SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.guard_timetable_edit_workspace_auto_publish() FROM PUBLIC,school_runtime,school_timetable_publisher;
CREATE TRIGGER trg_timetable_edit_workspace_auto_publish_guard
BEFORE INSERT OR UPDATE OF auto_publish ON public.timetable_versions
FOR EACH ROW EXECUTE FUNCTION public.guard_timetable_edit_workspace_auto_publish();

DO $v185_assert$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_class c JOIN pg_catalog.pg_namespace n ON n.oid=c.relnamespace
     WHERE n.nspname='public' AND c.relname='timetable_published_edit_workspaces' AND c.relkind='r'
  ) OR NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_trigger t
     WHERE t.tgrelid='public.timetable_versions'::regclass
       AND t.tgname='trg_timetable_edit_workspace_auto_publish_guard' AND NOT t.tgisinternal
  ) OR NOT has_function_privilege('school_runtime','public.list_timetable_versions(bigint,bigint)','EXECUTE')
     OR has_table_privilege('school_runtime','public.timetable_published_edit_workspaces','SELECT') THEN
    RAISE EXCEPTION 'V185 workspace storage/list isolation/privilege assertions failed';
  END IF;
END;
$v185_assert$;

COMMENT ON TABLE public.timetable_published_edit_workspaces IS
'Private actor-bound staging workspace for editing an immutable Published timetable. Child version is hidden from normal list; workspace table is owner-only. Apply must atomically append signed source withdrawal and successor publication before closing the workspace.';
