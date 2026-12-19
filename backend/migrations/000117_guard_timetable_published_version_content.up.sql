-- V117: enforce the shared schedule mutex and published-version immutability
-- on every version-owned schedule relation. Legacy rows with NULL links remain
-- compatible, while all timetable period/entry writes still use the common
-- school-level mutex already acquired by the repository.
DO $v117_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V117 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v117_owner_check$;

CREATE OR REPLACE FUNCTION public.guard_v117_timetable_schedule_mutex()
RETURNS trigger
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $v117_mutex$
DECLARE
  v_school_id BIGINT;
  v_lock_key BIGINT;
  v_database_oid OID;
  v_is_trusted_owner BOOLEAN;
BEGIN
  SELECT r.rolsuper INTO v_is_trusted_owner
    FROM pg_catalog.pg_roles r WHERE r.rolname = session_user;

  IF COALESCE(v_is_trusted_owner, FALSE)
     OR pg_catalog.pg_has_role(session_user, 'school_owner', 'MEMBER') THEN
    IF TG_OP = 'DELETE' THEN RETURN OLD; END IF;
    RETURN NEW;
  END IF;

  IF TG_OP = 'DELETE' THEN v_school_id := OLD.school_id;
  ELSE v_school_id := NEW.school_id;
  END IF;

  IF v_school_id IS NULL OR v_school_id <= 0 THEN
    RAISE EXCEPTION 'schedule write requires a valid school scope' USING ERRCODE = '23514';
  END IF;

  v_lock_key := pg_catalog.hashtextextended('school-schedule-write:' || v_school_id::TEXT, 0);
  SELECT d.oid INTO v_database_oid
    FROM pg_catalog.pg_database d WHERE d.datname = pg_catalog.current_database();

  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_locks l
     WHERE l.locktype = 'advisory'
       AND l.pid = pg_catalog.pg_backend_pid()
       AND l.database = v_database_oid
       AND l.classid = ((v_lock_key >> 32) & 4294967295)::OID
       AND l.objid = (v_lock_key & 4294967295)::OID
       AND l.objsubid = 1 AND l.granted
  ) THEN
    RAISE EXCEPTION 'school schedule write mutex must be acquired before writing % for school %',
      TG_TABLE_NAME, v_school_id USING ERRCODE = '55000';
  END IF;

  IF TG_OP = 'DELETE' THEN RETURN OLD; END IF;
  RETURN NEW;
END;
$v117_mutex$;

ALTER FUNCTION public.guard_v117_timetable_schedule_mutex() OWNER TO school_owner;
ALTER FUNCTION public.guard_v117_timetable_schedule_mutex() SECURITY DEFINER;
ALTER FUNCTION public.guard_v117_timetable_schedule_mutex() SET search_path = pg_catalog, public;
REVOKE ALL ON FUNCTION public.guard_v117_timetable_schedule_mutex() FROM PUBLIC;

CREATE OR REPLACE FUNCTION public.guard_v117_published_timetable_content()
RETURNS trigger
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $v117_immutable$
DECLARE
  v_old_version_id BIGINT;
  v_new_version_id BIGINT;
  v_old_timing_set_id BIGINT;
  v_new_timing_set_id BIGINT;
BEGIN
  IF TG_TABLE_NAME = 'timetable_versions' THEN
    IF TG_OP = 'INSERT' THEN
      IF NEW.status = 'published' THEN
        RAISE EXCEPTION 'timetable versions must be created as drafts' USING ERRCODE = '55000';
      END IF;
      RETURN NEW;
    END IF;

    IF OLD.status = 'published' THEN
      RAISE EXCEPTION 'published timetable versions are immutable; create a new revision'
        USING ERRCODE = '55000';
    END IF;

    IF TG_OP = 'UPDATE' AND NEW.status = 'published' THEN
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
          USING ERRCODE = '55000';
      END IF;
      IF NOT EXISTS (
        SELECT 1 FROM public.timetable_publications p
         WHERE p.timetable_version_id = NEW.id
           AND p.school_id = NEW.school_id
           AND p.academic_year_id = NEW.academic_year_id
      ) THEN
        RAISE EXCEPTION 'a timetable version requires an append-only publication record before publish'
          USING ERRCODE = '55000';
      END IF;
    END IF;

    IF TG_OP = 'DELETE' THEN RETURN OLD; END IF;
    RETURN NEW;
  END IF;

  IF TG_OP <> 'INSERT' THEN
    CASE TG_TABLE_NAME
      WHEN 'timetable_timing_sets' THEN v_old_version_id := OLD.timetable_version_id;
      WHEN 'timetable_version_weekdays' THEN v_old_version_id := OLD.timetable_version_id;
      WHEN 'timetable_periods' THEN v_old_timing_set_id := OLD.timing_set_id;
      WHEN 'timetable_entries' THEN v_old_version_id := OLD.timetable_version_id;
    END CASE;
  END IF;

  IF TG_OP <> 'DELETE' THEN
    CASE TG_TABLE_NAME
      WHEN 'timetable_timing_sets' THEN v_new_version_id := NEW.timetable_version_id;
      WHEN 'timetable_version_weekdays' THEN v_new_version_id := NEW.timetable_version_id;
      WHEN 'timetable_periods' THEN v_new_timing_set_id := NEW.timing_set_id;
      WHEN 'timetable_entries' THEN v_new_version_id := NEW.timetable_version_id;
    END CASE;
  END IF;

  IF v_old_timing_set_id IS NOT NULL THEN
    SELECT ts.timetable_version_id INTO v_old_version_id
      FROM public.timetable_timing_sets ts WHERE ts.id = v_old_timing_set_id;
  END IF;
  IF v_new_timing_set_id IS NOT NULL THEN
    SELECT ts.timetable_version_id INTO v_new_version_id
      FROM public.timetable_timing_sets ts WHERE ts.id = v_new_timing_set_id;
  END IF;

  IF EXISTS (
    SELECT 1 FROM public.timetable_versions v
     WHERE v.status = 'published'
       AND v.id = ANY (ARRAY[v_old_version_id, v_new_version_id]::BIGINT[])
  ) THEN
    RAISE EXCEPTION 'published timetable content is immutable; create a new draft revision'
      USING ERRCODE = '55000';
  END IF;

  IF TG_OP = 'DELETE' THEN RETURN OLD; END IF;
  RETURN NEW;
END;
$v117_immutable$;

ALTER FUNCTION public.guard_v117_published_timetable_content() OWNER TO school_owner;
ALTER FUNCTION public.guard_v117_published_timetable_content() SECURITY DEFINER;
ALTER FUNCTION public.guard_v117_published_timetable_content() SET search_path = pg_catalog, public;
REVOKE ALL ON FUNCTION public.guard_v117_published_timetable_content() FROM PUBLIC;

CREATE TRIGGER trg_aa_v117_schedule_mutex_timetable_versions
BEFORE INSERT OR UPDATE OR DELETE ON public.timetable_versions
FOR EACH ROW EXECUTE FUNCTION public.guard_v117_timetable_schedule_mutex();
CREATE TRIGGER trg_aa_v117_schedule_mutex_timetable_timing_sets
BEFORE INSERT OR UPDATE OR DELETE ON public.timetable_timing_sets
FOR EACH ROW EXECUTE FUNCTION public.guard_v117_timetable_schedule_mutex();
CREATE TRIGGER trg_aa_v117_schedule_mutex_timetable_version_weekdays
BEFORE INSERT OR UPDATE OR DELETE ON public.timetable_version_weekdays
FOR EACH ROW EXECUTE FUNCTION public.guard_v117_timetable_schedule_mutex();
CREATE TRIGGER trg_aa_v117_schedule_mutex_timetable_publications
BEFORE INSERT OR UPDATE OR DELETE ON public.timetable_publications
FOR EACH ROW EXECUTE FUNCTION public.guard_v117_timetable_schedule_mutex();
CREATE TRIGGER trg_aa_v117_schedule_mutex_timetable_periods
BEFORE INSERT OR UPDATE OR DELETE ON public.timetable_periods
FOR EACH ROW EXECUTE FUNCTION public.guard_v117_timetable_schedule_mutex();
CREATE TRIGGER trg_aa_v117_schedule_mutex_timetable_entries
BEFORE INSERT OR UPDATE OR DELETE ON public.timetable_entries
FOR EACH ROW EXECUTE FUNCTION public.guard_v117_timetable_schedule_mutex();

CREATE TRIGGER trg_ab_v117_published_immutable_versions
BEFORE INSERT OR UPDATE OR DELETE ON public.timetable_versions
FOR EACH ROW EXECUTE FUNCTION public.guard_v117_published_timetable_content();
CREATE TRIGGER trg_ab_v117_published_immutable_timing_sets
BEFORE INSERT OR UPDATE OR DELETE ON public.timetable_timing_sets
FOR EACH ROW EXECUTE FUNCTION public.guard_v117_published_timetable_content();
CREATE TRIGGER trg_ab_v117_published_immutable_weekdays
BEFORE INSERT OR UPDATE OR DELETE ON public.timetable_version_weekdays
FOR EACH ROW EXECUTE FUNCTION public.guard_v117_published_timetable_content();
CREATE TRIGGER trg_ab_v117_published_immutable_periods
BEFORE INSERT OR UPDATE OR DELETE ON public.timetable_periods
FOR EACH ROW EXECUTE FUNCTION public.guard_v117_published_timetable_content();
CREATE TRIGGER trg_ab_v117_published_immutable_entries
BEFORE INSERT OR UPDATE OR DELETE ON public.timetable_entries
FOR EACH ROW EXECUTE FUNCTION public.guard_v117_published_timetable_content();

COMMENT ON FUNCTION public.guard_v117_timetable_schedule_mutex() IS
'Trigger-only SECURITY DEFINER assertion for the shared school schedule transaction mutex across timetable version, timing, weekday, publication, period and entry writes; it never waits or acquires the mutex.';
COMMENT ON FUNCTION public.guard_v117_published_timetable_content() IS
'Trigger-only SECURITY DEFINER guard that rejects mutation of published timetable version content and requires publication lineage before a draft transitions to published.';

DO $v117_assert$
DECLARE
  v_functions INTEGER;
  v_triggers INTEGER;
BEGIN
  SELECT count(*) INTO v_functions
    FROM pg_catalog.pg_proc p
    JOIN pg_catalog.pg_namespace n ON n.oid=p.pronamespace
   WHERE n.nspname='public'
     AND p.proname IN ('guard_v117_timetable_schedule_mutex','guard_v117_published_timetable_content')
     AND p.prosecdef
     AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
     AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%';
  IF v_functions <> 2 THEN
    RAISE EXCEPTION 'V117 expected two school_owner SECURITY DEFINER guards with fixed search_path; found %', v_functions;
  END IF;

  SELECT count(*) INTO v_triggers
    FROM pg_catalog.pg_trigger t
    JOIN pg_catalog.pg_class c ON c.oid=t.tgrelid
    JOIN pg_catalog.pg_namespace n ON n.oid=c.relnamespace
   WHERE n.nspname='public'
     AND t.tgname LIKE 'trg_aa_v117_schedule_mutex_%'
     AND t.tgenabled='O' AND NOT t.tgisinternal;
  IF v_triggers <> 6 THEN
    RAISE EXCEPTION 'V117 expected six enabled schedule-mutex triggers; found %', v_triggers;
  END IF;

  SELECT count(*) INTO v_triggers
    FROM pg_catalog.pg_trigger t
    JOIN pg_catalog.pg_class c ON c.oid=t.tgrelid
    JOIN pg_catalog.pg_namespace n ON n.oid=c.relnamespace
   WHERE n.nspname='public'
     AND t.tgname LIKE 'trg_ab_v117_published_immutable_%'
     AND t.tgenabled='O' AND NOT t.tgisinternal;
  IF v_triggers <> 5 THEN
    RAISE EXCEPTION 'V117 expected five enabled published-immutability triggers; found %', v_triggers;
  END IF;
END;
$v117_assert$;
