-- V151: enforce the approved school-wide publication scope at the database boundary.
DO $v151_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V151 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v151_owner_check$;

-- Fail closed: historical rows are append-only and must never be silently
-- converted from section/day-specific publications into school-wide records.
DO $v151_preflight$
DECLARE
  v_bad_publication_ids BIGINT[];
BEGIN
  SELECT array_agg(id ORDER BY id)
    INTO v_bad_publication_ids
    FROM public.timetable_publications
   WHERE scope_type <> 'school_default'
      OR section_id IS NOT NULL
      OR day_scope_type <> 'all_week'
      OR weekday_mask <> 127;

  IF v_bad_publication_ids IS NOT NULL THEN
    RAISE EXCEPTION
      'V151 blocked: existing non-school-wide publication history requires explicit review; publication IDs=%',
      v_bad_publication_ids
      USING ERRCODE='55000';
  END IF;
END;
$v151_preflight$;

CREATE OR REPLACE FUNCTION public.guard_school_wide_timetable_publication()
RETURNS trigger
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v151_scope_guard$
DECLARE
  v_version RECORD;
BEGIN
  IF NEW.scope_type <> 'school_default'
     OR NEW.section_id IS NOT NULL
     OR NEW.day_scope_type <> 'all_week'
     OR NEW.weekday_mask <> 127 THEN
    RAISE EXCEPTION
      'only one school-wide All Week timetable can be published; section overrides and selected weekdays are not supported'
      USING ERRCODE='23514';
  END IF;

  SELECT scope_type,section_id,day_scope_type,weekday_mask
    INTO v_version
    FROM public.timetable_versions
   WHERE id=NEW.timetable_version_id
     AND school_id=NEW.school_id
     AND academic_year_id=NEW.academic_year_id;

  IF NOT FOUND
     OR v_version.scope_type <> 'school_default'
     OR v_version.section_id IS NOT NULL
     OR v_version.day_scope_type <> 'all_week'
     OR v_version.weekday_mask <> 127 THEN
    RAISE EXCEPTION
      'published timetable version must be School Default + All Week and contain allocations for all sections'
      USING ERRCODE='23514';
  END IF;
  RETURN NEW;
END;
$v151_scope_guard$;

ALTER FUNCTION public.guard_school_wide_timetable_publication() OWNER TO school_owner;
ALTER FUNCTION public.guard_school_wide_timetable_publication() SECURITY DEFINER;
ALTER FUNCTION public.guard_school_wide_timetable_publication() SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.guard_school_wide_timetable_publication() FROM PUBLIC,school_runtime,school_timetable_publisher;

DROP TRIGGER IF EXISTS trg_guard_school_wide_timetable_publication ON public.timetable_publications;
CREATE TRIGGER trg_guard_school_wide_timetable_publication
BEFORE INSERT ON public.timetable_publications
FOR EACH ROW EXECUTE FUNCTION public.guard_school_wide_timetable_publication();

DO $v151_assert$
DECLARE
  v_owner TEXT;
  v_secdef BOOLEAN;
  v_config TEXT[];
BEGIN
  SELECT pg_catalog.pg_get_userbyid(p.proowner),p.prosecdef,p.proconfig
    INTO v_owner,v_secdef,v_config
    FROM pg_catalog.pg_proc p
   WHERE p.oid='public.guard_school_wide_timetable_publication()'::regprocedure;
  IF v_owner<>'school_owner' OR NOT v_secdef
     OR COALESCE(array_to_string(v_config,','),'') NOT LIKE '%search_path=pg_catalog, public%' THEN
    RAISE EXCEPTION 'V151 school-wide scope guard security configuration is invalid';
  END IF;
  IF EXISTS (
    SELECT 1 FROM pg_catalog.pg_proc p,
      LATERAL pg_catalog.aclexplode(COALESCE(p.proacl,pg_catalog.acldefault('f',p.proowner))) acl
    WHERE p.oid='public.guard_school_wide_timetable_publication()'::regprocedure
      AND acl.grantee=0 AND acl.privilege_type='EXECUTE'
  ) THEN
    RAISE EXCEPTION 'V151 scope guard must not grant PUBLIC EXECUTE';
  END IF;
  IF (SELECT count(*) FROM pg_catalog.pg_trigger t
       WHERE t.tgrelid='public.timetable_publications'::regclass
         AND t.tgname='trg_guard_school_wide_timetable_publication'
         AND t.tgenabled='O' AND NOT t.tgisinternal) <> 1 THEN
    RAISE EXCEPTION 'V151 school-wide publication scope trigger is missing or disabled';
  END IF;
END;
$v151_assert$;

COMMENT ON FUNCTION public.guard_school_wide_timetable_publication() IS
'V151 rejects section-override and selected-weekday publication inserts; all sections must be represented in one School Default + All Week timetable version. Existing append-only publication history is never rewritten.';
