-- Restore the original V117 blanket immutability guard.
CREATE OR REPLACE FUNCTION public.guard_v117_published_timetable_content()
RETURNS trigger
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v117_immutable$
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
      RAISE EXCEPTION 'published timetable versions are immutable; create a new revision'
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
$v117_immutable$;

ALTER FUNCTION public.guard_v117_published_timetable_content() OWNER TO school_owner;
ALTER FUNCTION public.guard_v117_published_timetable_content() SECURITY DEFINER;
ALTER FUNCTION public.guard_v117_published_timetable_content() SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.guard_v117_published_timetable_content() FROM PUBLIC,school_runtime,school_timetable_publisher;

COMMENT ON FUNCTION public.guard_v117_published_timetable_content() IS
'Trigger-only SECURITY DEFINER guard that rejects mutation of published timetable version content and requires publication lineage before a draft transitions to published.';
