-- V155: enforce one valid Auto-publish schedule chain per school and date.
DO $v155_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V155 must run as school_owner; current_user=%',current_user;
  END IF;
END;
$v155_owner_check$;

-- Fail closed if pre-existing active jobs do not match the approved model.
DO $v155_preflight$
DECLARE
  v_invalid_ids BIGINT[];
  v_duplicate RECORD;
BEGIN
  SELECT array_agg(s.id ORDER BY s.id)
    INTO v_invalid_ids
    FROM public.timetable_publication_schedules s
    JOIN public.timetable_versions v
      ON v.id=s.timetable_version_id AND v.school_id=s.school_id
     AND v.academic_year_id=s.academic_year_id
   WHERE s.status IN ('scheduled','processing')
     AND (v.scope_type IS DISTINCT FROM 'school_default' OR v.section_id IS NOT NULL
       OR v.day_scope_type IS DISTINCT FROM 'all_week' OR v.weekday_mask IS DISTINCT FROM 127
       OR NOT v.auto_publish OR v.start_date IS NULL OR v.end_date IS NULL
       OR s.effective_from<>v.start_date
       OR s.effective_from<v.start_date OR s.effective_from>v.end_date);
  IF v_invalid_ids IS NOT NULL THEN
    RAISE EXCEPTION 'V155 blocked: active schedules violate school-wide Auto-publish rules; schedule IDs=%',v_invalid_ids
      USING ERRCODE='55000';
  END IF;

  SELECT school_id,effective_from,array_agg(id ORDER BY id) AS schedule_ids
    INTO v_duplicate
    FROM public.timetable_publication_schedules
   WHERE status IN ('scheduled','processing')
   GROUP BY school_id,effective_from
  HAVING count(*)>1
   ORDER BY school_id,effective_from
   LIMIT 1;
  IF FOUND THEN
    RAISE EXCEPTION 'V155 blocked: multiple active school schedules share effective date; school %, date %, schedule IDs %',
      v_duplicate.school_id,v_duplicate.effective_from,v_duplicate.schedule_ids
      USING ERRCODE='55000';
  END IF;
END;
$v155_preflight$;

CREATE UNIQUE INDEX ux_timetable_publication_schedule_school_effective_date
  ON public.timetable_publication_schedules(school_id,effective_from)
  WHERE status IN ('scheduled','processing');

CREATE OR REPLACE FUNCTION public.reject_conflicting_timetable_publication_schedule()
RETURNS TRIGGER
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path=pg_catalog,public
AS $v155_guard$
DECLARE
  v_version RECORD;
BEGIN
  SELECT v.scope_type,v.section_id,v.day_scope_type,v.weekday_mask,
         v.start_date,v.end_date,v.auto_publish
    INTO v_version
    FROM public.timetable_versions v
   WHERE v.id=NEW.timetable_version_id
     AND v.school_id=NEW.school_id
     AND v.academic_year_id=NEW.academic_year_id;

  IF NOT FOUND THEN
    RAISE EXCEPTION 'scheduled timetable version does not match its school and academic year'
      USING ERRCODE='23503';
  END IF;

  IF NEW.status IN ('scheduled','processing') THEN
    IF v_version.scope_type IS DISTINCT FROM 'school_default' OR v_version.section_id IS NOT NULL
       OR v_version.day_scope_type IS DISTINCT FROM 'all_week' OR v_version.weekday_mask IS DISTINCT FROM 127 THEN
      RAISE EXCEPTION 'only a school-wide All Week timetable can have an Auto-publish schedule'
        USING ERRCODE='23514';
    END IF;
    IF NOT v_version.auto_publish THEN
      RAISE EXCEPTION 'Auto-publish is OFF; a pending automatic schedule is not allowed'
        USING ERRCODE='23514';
    END IF;
    IF v_version.start_date IS NULL OR v_version.end_date IS NULL
       OR NEW.effective_from<>v_version.start_date
       OR NEW.effective_from<v_version.start_date OR NEW.effective_from>v_version.end_date THEN
      RAISE EXCEPTION 'Auto-publish schedule date must equal the timetable configured Start Date and remain within its date range'
        USING ERRCODE='23514';
    END IF;
    IF EXISTS (
      SELECT 1 FROM public.timetable_publication_schedules s
       WHERE s.school_id=NEW.school_id
         AND s.effective_from=NEW.effective_from
         AND s.status IN ('scheduled','processing')
         AND s.id IS DISTINCT FROM NEW.id
    ) THEN
      RAISE EXCEPTION 'another timetable is already scheduled for this school and effective date'
        USING ERRCODE='23505',
              CONSTRAINT='ux_timetable_publication_schedule_school_effective_date';
    END IF;
  END IF;
  RETURN NEW;
END;
$v155_guard$;

ALTER FUNCTION public.reject_conflicting_timetable_publication_schedule() OWNER TO school_owner;
ALTER FUNCTION public.reject_conflicting_timetable_publication_schedule() SECURITY DEFINER;
ALTER FUNCTION public.reject_conflicting_timetable_publication_schedule() SET search_path=pg_catalog,public;
REVOKE ALL ON FUNCTION public.reject_conflicting_timetable_publication_schedule() FROM PUBLIC,school_runtime,school_timetable_publisher;

DROP TRIGGER IF EXISTS trg_timetable_publication_schedule_scope_date_guard
  ON public.timetable_publication_schedules;
CREATE TRIGGER trg_timetable_publication_schedule_scope_date_guard
BEFORE INSERT OR UPDATE OF school_id,academic_year_id,timetable_version_id,effective_from,status
ON public.timetable_publication_schedules
FOR EACH ROW EXECUTE FUNCTION public.reject_conflicting_timetable_publication_schedule();

DO $v155_assert$
BEGIN
  IF has_table_privilege('school_runtime','public.timetable_publication_schedules','SELECT')
     OR has_table_privilege('school_runtime','public.timetable_publication_schedules','INSERT')
     OR has_table_privilege('school_runtime','public.timetable_publication_schedules','UPDATE')
     OR has_table_privilege('school_runtime','public.timetable_publication_schedules','DELETE')
     OR has_table_privilege('school_timetable_publisher','public.timetable_publication_schedules','SELECT')
     OR has_table_privilege('school_timetable_publisher','public.timetable_publication_schedules','INSERT')
     OR has_table_privilege('school_timetable_publisher','public.timetable_publication_schedules','UPDATE')
     OR has_table_privilege('school_timetable_publisher','public.timetable_publication_schedules','DELETE')
     OR NOT has_function_privilege('school_runtime','public.schedule_timetable_version_publication(bigint,bigint,bigint,bigint,date,text)','EXECUTE') THEN
    RAISE EXCEPTION 'V155 schedule write boundary is invalid';
  END IF;
  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_proc p
     WHERE p.oid='public.reject_conflicting_timetable_publication_schedule()'::regprocedure
       AND p.prosecdef AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
       AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%'
  ) THEN
    RAISE EXCEPTION 'V155 schedule guard must remain owner-controlled SECURITY DEFINER';
  END IF;
  IF NOT EXISTS (
    SELECT 1 FROM pg_catalog.pg_trigger t
     WHERE t.tgrelid='public.timetable_publication_schedules'::regclass
       AND t.tgname='trg_timetable_publication_schedule_scope_date_guard'
       AND NOT t.tgisinternal
  ) THEN
    RAISE EXCEPTION 'V155 school-wide schedule guard trigger is missing';
  END IF;
END;
$v155_assert$;
