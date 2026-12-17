DO $v116_down_preflight$
BEGIN
    IF EXISTS (SELECT 1 FROM public.timetable_publications)
       OR EXISTS (SELECT 1 FROM public.timetable_version_weekdays)
       OR EXISTS (SELECT 1 FROM public.timetable_timing_sets)
       OR EXISTS (SELECT 1 FROM public.timetable_versions)
       OR EXISTS (SELECT 1 FROM public.timetable_periods WHERE timing_set_id IS NOT NULL)
       OR EXISTS (SELECT 1 FROM public.timetable_entries WHERE timetable_version_id IS NOT NULL) THEN
        RAISE EXCEPTION 'V116 rollback refused: timetable versioning data or links exist; preserve history and write a forward migration';
    END IF;
END;
$v116_down_preflight$;

DROP TRIGGER IF EXISTS trg_guard_timetable_publications_append_only
    ON public.timetable_publications;
DROP FUNCTION IF EXISTS public.reject_timetable_publication_mutation();

DROP INDEX IF EXISTS public.ix_timetable_entries_version;
DROP INDEX IF EXISTS public.ix_timetable_periods_timing_set;

ALTER TABLE public.timetable_entries
    DROP CONSTRAINT IF EXISTS timetable_entries_version_scope_fkey,
    DROP COLUMN IF EXISTS timetable_version_id;

ALTER TABLE public.timetable_periods
    DROP CONSTRAINT IF EXISTS timetable_periods_timing_set_scope_fkey,
    DROP COLUMN IF EXISTS timing_set_id;

DROP TABLE IF EXISTS public.timetable_publications;
DROP TABLE IF EXISTS public.timetable_version_weekdays;
DROP TABLE IF EXISTS public.timetable_timing_sets;
DROP TABLE IF EXISTS public.timetable_versions;
