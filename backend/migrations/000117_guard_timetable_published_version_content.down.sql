DO $v117_down_preflight$
BEGIN
  IF EXISTS (SELECT 1 FROM public.timetable_publications)
     OR EXISTS (SELECT 1 FROM public.timetable_versions)
     OR EXISTS (SELECT 1 FROM public.timetable_periods WHERE timing_set_id IS NOT NULL)
     OR EXISTS (SELECT 1 FROM public.timetable_entries WHERE timetable_version_id IS NOT NULL) THEN
    RAISE EXCEPTION 'V117 rollback refused: versioned timetable data exists; preserve published history and use a forward migration';
  END IF;
END;
$v117_down_preflight$;

DROP TRIGGER IF EXISTS trg_ab_v117_published_immutable_entries ON public.timetable_entries;
DROP TRIGGER IF EXISTS trg_ab_v117_published_immutable_periods ON public.timetable_periods;
DROP TRIGGER IF EXISTS trg_ab_v117_published_immutable_weekdays ON public.timetable_version_weekdays;
DROP TRIGGER IF EXISTS trg_ab_v117_published_immutable_timing_sets ON public.timetable_timing_sets;
DROP TRIGGER IF EXISTS trg_ab_v117_published_immutable_versions ON public.timetable_versions;

DROP TRIGGER IF EXISTS trg_aa_v117_schedule_mutex_timetable_entries ON public.timetable_entries;
DROP TRIGGER IF EXISTS trg_aa_v117_schedule_mutex_timetable_periods ON public.timetable_periods;
DROP TRIGGER IF EXISTS trg_aa_v117_schedule_mutex_timetable_publications ON public.timetable_publications;
DROP TRIGGER IF EXISTS trg_aa_v117_schedule_mutex_timetable_version_weekdays ON public.timetable_version_weekdays;
DROP TRIGGER IF EXISTS trg_aa_v117_schedule_mutex_timetable_timing_sets ON public.timetable_timing_sets;
DROP TRIGGER IF EXISTS trg_aa_v117_schedule_mutex_timetable_versions ON public.timetable_versions;

DROP FUNCTION IF EXISTS public.guard_v117_published_timetable_content();
DROP FUNCTION IF EXISTS public.guard_v117_timetable_schedule_mutex();
