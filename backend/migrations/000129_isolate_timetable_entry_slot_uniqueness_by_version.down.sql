-- V129 rollback restores V26's global uniqueness only when no slot is
-- duplicated across different timetable versions.
DO $v129_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V129 down migration must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v129_owner_check$;

DO $v129_rollback_guard$
BEGIN
  IF EXISTS (
    SELECT 1 FROM public.timetable_entries
     GROUP BY school_id,academic_year_id,section_id,day_of_week,period_id
    HAVING count(*)>1
  ) OR EXISTS (
    SELECT 1 FROM public.timetable_entries
     GROUP BY school_id,academic_year_id,teacher_principal_id,day_of_week,period_id
    HAVING count(*)>1
  ) THEN
    RAISE EXCEPTION 'V129 cannot roll back: timetable versions contain parallel section or teacher slots that violate V26 global uniqueness';
  END IF;
END;
$v129_rollback_guard$;

DROP INDEX public.ux_timetable_entries_version_section_slot;
DROP INDEX public.ux_timetable_entries_version_teacher_slot;
DROP INDEX public.ux_timetable_entries_section_slot;
DROP INDEX public.ux_timetable_entries_teacher_slot;

CREATE UNIQUE INDEX ux_timetable_entries_section_slot
    ON public.timetable_entries (school_id,academic_year_id,section_id,day_of_week,period_id);
CREATE UNIQUE INDEX ux_timetable_entries_teacher_slot
    ON public.timetable_entries (school_id,academic_year_id,teacher_principal_id,day_of_week,period_id);
