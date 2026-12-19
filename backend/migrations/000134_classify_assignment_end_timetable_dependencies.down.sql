-- V134 rollback restores the V90 invoker-security trigger function and its
-- broad dependency predicate. It never deletes assignment dates, publication
-- history, or timetable content.
DO $v134_owner_check$
BEGIN
  IF current_user <> 'school_owner' THEN
    RAISE EXCEPTION 'V134 rollback must run as school_owner; current_user=%', current_user;
  END IF;
END;
$v134_owner_check$;

CREATE OR REPLACE FUNCTION public.guard_v90_teacher_assignment_end_dependencies()
RETURNS trigger
LANGUAGE plpgsql
SECURITY INVOKER
SET search_path = pg_catalog, public
AS $v90$
BEGIN
    IF (
        (NEW.effective_to IS DISTINCT FROM OLD.effective_to AND NEW.effective_to IS NOT NULL)
        OR (OLD.revoked_at IS NULL AND NEW.revoked_at IS NOT NULL)
    ) AND EXISTS (
        SELECT 1
          FROM public.timetable_entries te
         WHERE te.teacher_subject_assignment_id = OLD.id
    ) THEN
        RAISE EXCEPTION 'teacher assignment has weekly timetable dependencies; resolve them before ending or revoking'
            USING ERRCODE = '23514',
                  CONSTRAINT = 'teacher_assignment_end_timetable_dependencies';
    END IF;
    RETURN NEW;
END;
$v90$;

ALTER FUNCTION public.guard_v90_teacher_assignment_end_dependencies()
  OWNER TO school_owner;
ALTER FUNCTION public.guard_v90_teacher_assignment_end_dependencies()
  SECURITY INVOKER;
ALTER FUNCTION public.guard_v90_teacher_assignment_end_dependencies()
  SET search_path = pg_catalog, public;
GRANT EXECUTE ON FUNCTION public.guard_v90_teacher_assignment_end_dependencies() TO PUBLIC;

COMMENT ON FUNCTION public.guard_v90_teacher_assignment_end_dependencies() IS
'Weekly timetable dependencies must be explicitly resolved before a Subject Teacher assignment is ended or revoked.';

DROP FUNCTION public.v134_assignment_end_has_active_published_dependency(BIGINT,BIGINT,BIGINT,DATE);
