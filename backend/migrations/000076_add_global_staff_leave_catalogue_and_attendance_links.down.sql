-- V76 rollback is deliberately guarded. Never discard global catalogue references
-- or canonical links while leave/attendance history depends on them.
DO $v76_guard$
BEGIN
    IF EXISTS (SELECT 1 FROM public.staff_attendance_records WHERE leave_request_id IS NOT NULL)
       OR EXISTS (SELECT 1 FROM public.staff_leave_requests WHERE system_leave_type_id IS NOT NULL)
       OR EXISTS (SELECT 1 FROM public.staff_leave_types WHERE system_leave_type_id IS NOT NULL) THEN
        RAISE EXCEPTION 'V76 rollback refused: global leave catalogue or canonical attendance links are in use; preserve history and use a forward migration';
    END IF;
END;
$v76_guard$;

DROP TRIGGER trg_validate_staff_attendance_canonical_leave ON public.staff_attendance_records;
DROP FUNCTION public.validate_staff_attendance_canonical_leave();
ALTER TABLE public.staff_attendance_records
    DROP CONSTRAINT fk_staff_attendance_canonical_leave,
    DROP COLUMN leave_request_id;
DROP INDEX public.ix_staff_leave_request_global_catalogue;
ALTER TABLE public.staff_leave_requests
    DROP CONSTRAINT uq_staff_leave_request_id_school_staff,
    DROP CONSTRAINT fk_staff_leave_request_global_catalogue,
    DROP COLUMN system_leave_type_id;
DROP INDEX public.uq_staff_leave_type_school_global_catalogue;
ALTER TABLE public.staff_leave_types
    DROP CONSTRAINT fk_staff_leave_type_global_catalogue,
    DROP COLUMN system_leave_type_id;
DROP TRIGGER trg_guard_system_staff_leave_type_mutation ON public.system_staff_leave_types;
DROP FUNCTION public.guard_system_staff_leave_type_mutation();
DROP TABLE public.system_staff_leave_types;
