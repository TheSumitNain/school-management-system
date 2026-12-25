REVOKE SELECT (school_start_at,school_end_at)
  ON public.timetable_versions FROM school_timetable_publisher;

DO $v201_rollback_guard$
BEGIN
  IF EXISTS (
    SELECT 1 FROM public.timetable_versions
     WHERE school_start_at IS NOT NULL OR school_end_at IS NOT NULL
  ) THEN
    RAISE EXCEPTION 'cannot roll back V201 after school start/end hours have been configured';
  END IF;
END;
$v201_rollback_guard$;

REVOKE EXECUTE ON FUNCTION public.read_timetable_publication_content_snapshot(BIGINT,BIGINT)
  FROM school_timetable_publisher;
DROP FUNCTION IF EXISTS public.prepare_timetable_version_same_record_edit(BIGINT,BIGINT,BIGINT);
DROP FUNCTION IF EXISTS public.finish_timetable_version_same_record_edit(
  BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT,TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA
);
DROP FUNCTION IF EXISTS public.begin_timetable_version_same_record_edit(
  TEXT,BYTEA,BYTEA,TIMESTAMPTZ,BYTEA,BIGINT,BIGINT,BIGINT,BIGINT,DATE,TEXT,BIGINT
);
DROP TRIGGER IF EXISTS timetable_same_record_edit_must_finish
  ON public.timetable_same_record_edit_transactions;
DROP FUNCTION IF EXISTS public.assert_timetable_same_record_edit_finished();
DROP TABLE IF EXISTS public.timetable_same_record_edit_transactions;

DROP FUNCTION IF EXISTS public.resolve_timetable_section_scope(BIGINT,BIGINT,BIGINT);
DROP FUNCTION IF EXISTS public.list_timetable_sections_for_scope(BIGINT,BIGINT);
DROP FUNCTION IF EXISTS public.set_timetable_version_school_hours(BIGINT,BIGINT,BIGINT,BIGINT,TIME,TIME);

ALTER TABLE public.timetable_versions
  DROP CONSTRAINT IF EXISTS ck_timetable_versions_school_hours,
  DROP COLUMN IF EXISTS school_start_at,
  DROP COLUMN IF EXISTS school_end_at;
