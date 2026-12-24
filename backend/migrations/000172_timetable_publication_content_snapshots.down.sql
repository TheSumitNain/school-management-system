-- V172 rollback: remove only the new unpublished snapshot infrastructure.
DO $v172_down_owner$
BEGIN
 IF current_user<>'school_owner' THEN RAISE EXCEPTION 'V172 down must run as school_owner'; END IF;
 IF EXISTS(SELECT 1 FROM public.timetable_publication_content_snapshots) THEN
  RAISE EXCEPTION 'V172 down refuses to discard immutable publication content snapshots';
 END IF;
END;
$v172_down_owner$;
DROP TRIGGER IF EXISTS trg_zz_capture_timetable_publication_content_snapshot ON public.timetable_publications;
DROP TRIGGER IF EXISTS trg_guard_timetable_publication_content_snapshot_update_delete ON public.timetable_publication_content_snapshots;
DROP TRIGGER IF EXISTS trg_guard_timetable_publication_content_snapshot_truncate ON public.timetable_publication_content_snapshots;
DROP FUNCTION IF EXISTS public.capture_timetable_publication_content_snapshot();
DROP FUNCTION IF EXISTS public.capture_timetable_publication_content_snapshot_for_publication(BIGINT);
DROP FUNCTION IF EXISTS public.reject_timetable_publication_content_snapshot_mutation();
DROP TABLE IF EXISTS public.timetable_publication_content_snapshots;
ALTER TABLE public.timetable_publications
 DROP CONSTRAINT IF EXISTS uq_timetable_publications_id_school_academic_year;
