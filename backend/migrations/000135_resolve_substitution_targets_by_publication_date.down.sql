-- V135 down restores the exact conservative V127 versioned-entry guard.
DO $v135_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V135 down must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v135_owner_check$;

DROP TRIGGER IF EXISTS trg_guard_000_v127_uncovered_version_scope ON public.staff_substitution_uncovered_periods;
DROP TRIGGER IF EXISTS trg_guard_v127_substitution_version_scope ON public.staff_substitutions;

CREATE OR REPLACE FUNCTION public.guard_v127_substitution_version_scope()
RETURNS trigger
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $v127$
DECLARE v_version_id BIGINT;
BEGIN
 SELECT te.timetable_version_id INTO v_version_id
 FROM public.timetable_entries te
 WHERE te.id=NEW.timetable_entry_id AND te.school_id=NEW.school_id
 FOR SHARE;
 IF v_version_id IS NOT NULL THEN
  RAISE EXCEPTION 'versioned timetable entries cannot receive substitutions before publication is effective'
   USING ERRCODE='23514';
 END IF;
 RETURN NEW;
END;
$v127$;

ALTER FUNCTION public.guard_v127_substitution_version_scope() OWNER TO school_owner;
ALTER FUNCTION public.guard_v127_substitution_version_scope() SECURITY DEFINER;
ALTER FUNCTION public.guard_v127_substitution_version_scope() SET search_path = pg_catalog, public;
REVOKE ALL ON FUNCTION public.guard_v127_substitution_version_scope() FROM PUBLIC;

CREATE TRIGGER trg_guard_v127_substitution_version_scope
BEFORE INSERT OR UPDATE OF school_id,timetable_entry_id
ON public.staff_substitutions
FOR EACH ROW EXECUTE FUNCTION public.guard_v127_substitution_version_scope();

CREATE TRIGGER trg_guard_000_v127_uncovered_version_scope
BEFORE INSERT OR UPDATE OF school_id,timetable_entry_id
ON public.staff_substitution_uncovered_periods
FOR EACH ROW EXECUTE FUNCTION public.guard_v127_substitution_version_scope();

DROP FUNCTION IF EXISTS public.v135_timetable_entry_is_operational_on_date(BIGINT,BIGINT,DATE);

DO $v135_restore_grant$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname='school_runtime') THEN
    REVOKE SELECT (id, school_id, academic_year_id, starts_at, ends_at)
      ON TABLE public.timetable_periods FROM school_runtime;
    GRANT EXECUTE ON FUNCTION public.guard_v127_substitution_version_scope() TO school_runtime;
  END IF;
END;
$v135_restore_grant$;
