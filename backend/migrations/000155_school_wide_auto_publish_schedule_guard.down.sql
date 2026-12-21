-- V155 rollback restores V143's scoped pending-schedule guard.
DO $v155_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V155 rollback must run as school_owner; current_user=%',current_user;
  END IF;
END;
$v155_owner_check$;

DROP TRIGGER IF EXISTS trg_timetable_publication_schedule_scope_date_guard
  ON public.timetable_publication_schedules;
DROP INDEX IF EXISTS public.ux_timetable_publication_schedule_school_effective_date;

CREATE OR REPLACE FUNCTION public.reject_conflicting_timetable_publication_schedule()
RETURNS TRIGGER
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v143_guard$
DECLARE
  v_scope_type TEXT;
  v_section_id BIGINT;
  v_day_scope_type TEXT;
  v_weekday_mask INTEGER;
BEGIN
  SELECT v.scope_type,v.section_id,v.day_scope_type,v.weekday_mask
    INTO v_scope_type,v_section_id,v_day_scope_type,v_weekday_mask
    FROM public.timetable_versions v
   WHERE v.id=NEW.timetable_version_id
     AND v.school_id=NEW.school_id
     AND v.academic_year_id=NEW.academic_year_id;

  IF NOT FOUND THEN
    RAISE EXCEPTION 'scheduled timetable version does not match its school and academic year'
      USING ERRCODE='23503';
  END IF;

  IF NEW.status IN ('scheduled','processing') AND EXISTS (
    SELECT 1
      FROM public.timetable_publication_schedules s
      JOIN public.timetable_versions existing_version
        ON existing_version.id=s.timetable_version_id
       AND existing_version.school_id=s.school_id
       AND existing_version.academic_year_id=s.academic_year_id
     WHERE s.school_id=NEW.school_id
       AND s.academic_year_id=NEW.academic_year_id
       AND s.effective_from=NEW.effective_from
       AND s.status IN ('scheduled','processing')
       AND s.timetable_version_id<>NEW.timetable_version_id
       AND existing_version.scope_type=v_scope_type
       AND existing_version.section_id IS NOT DISTINCT FROM v_section_id
       AND existing_version.day_scope_type=v_day_scope_type
       AND existing_version.weekday_mask=v_weekday_mask
  ) THEN
    RAISE EXCEPTION 'another timetable version is already scheduled for this publication scope and effective date'
      USING ERRCODE='23505',
            CONSTRAINT='ux_timetable_publication_schedule_scope_effective_date';
  END IF;

  RETURN NEW;
END;
$v143_guard$;

ALTER FUNCTION public.reject_conflicting_timetable_publication_schedule() OWNER TO school_owner;
REVOKE ALL ON FUNCTION public.reject_conflicting_timetable_publication_schedule() FROM PUBLIC;
CREATE TRIGGER trg_timetable_publication_schedule_scope_date_guard
BEFORE INSERT ON public.timetable_publication_schedules
FOR EACH ROW EXECUTE FUNCTION public.reject_conflicting_timetable_publication_schedule();
