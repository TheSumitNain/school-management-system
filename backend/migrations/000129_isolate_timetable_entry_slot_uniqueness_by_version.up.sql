-- V129: isolate timetable slot uniqueness by legacy rows and immutable draft version.
-- V26's unqualified unique indexes span every row in timetable_entries. Once
-- multiple version-owned drafts coexist, those indexes incorrectly prevent a
-- draft from containing the same section/teacher slot as another version.
DO $v129_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V129 must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v129_owner_check$;

DROP INDEX public.ux_timetable_entries_section_slot;
DROP INDEX public.ux_timetable_entries_teacher_slot;

-- Preserve the complete legacy NULL-version uniqueness contract.
CREATE UNIQUE INDEX ux_timetable_entries_section_slot
    ON public.timetable_entries (school_id, academic_year_id, section_id, day_of_week, period_id)
    WHERE timetable_version_id IS NULL;

CREATE UNIQUE INDEX ux_timetable_entries_teacher_slot
    ON public.timetable_entries (school_id, academic_year_id, teacher_principal_id, day_of_week, period_id)
    WHERE timetable_version_id IS NULL;

-- Each immutable draft/published version is internally conflict-free, while
-- separate versions may stage alternative schedules for the same weekly slot.
CREATE UNIQUE INDEX ux_timetable_entries_version_section_slot
    ON public.timetable_entries (school_id, academic_year_id, timetable_version_id, section_id, day_of_week, period_id)
    WHERE timetable_version_id IS NOT NULL;

CREATE UNIQUE INDEX ux_timetable_entries_version_teacher_slot
    ON public.timetable_entries (school_id, academic_year_id, timetable_version_id, teacher_principal_id, day_of_week, period_id)
    WHERE timetable_version_id IS NOT NULL;

DO $v129_assert$
DECLARE
  v_count INTEGER;
BEGIN
  SELECT count(*) INTO v_count
    FROM pg_catalog.pg_index i
    JOIN pg_catalog.pg_class idx ON idx.oid=i.indexrelid
    JOIN pg_catalog.pg_namespace n ON n.oid=idx.relnamespace
   WHERE n.nspname='public'
     AND idx.relname IN (
       'ux_timetable_entries_section_slot',
       'ux_timetable_entries_teacher_slot',
       'ux_timetable_entries_version_section_slot',
       'ux_timetable_entries_version_teacher_slot'
     )
     AND i.indisunique AND i.indisvalid
     AND pg_catalog.pg_get_expr(i.indpred,i.indrelid) IN (
       '(timetable_version_id IS NULL)',
       '(timetable_version_id IS NOT NULL)'
     );
  IF v_count <> 4 THEN
    RAISE EXCEPTION 'V129 expected four valid partial unique timetable slot indexes; found %',v_count;
  END IF;
END;
$v129_assert$;

COMMENT ON INDEX public.ux_timetable_entries_section_slot IS
'Legacy NULL-version timetable entries remain unique by section weekly slot; version-owned drafts are isolated in their own partial indexes.';
COMMENT ON INDEX public.ux_timetable_entries_teacher_slot IS
'Legacy NULL-version timetable entries remain unique by teacher weekly slot; version-owned drafts are isolated in their own partial indexes.';
COMMENT ON INDEX public.ux_timetable_entries_version_section_slot IS
'Prevents section weekly-slot collisions within one timetable version without blocking parallel draft versions.';
COMMENT ON INDEX public.ux_timetable_entries_version_teacher_slot IS
'Prevents teacher weekly-slot collisions within one timetable version without blocking parallel draft versions.';
