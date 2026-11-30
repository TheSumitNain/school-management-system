-- V75 rollback. Do not discard recorded staff leave attendance.
DO $v75_guard$
BEGIN
    IF EXISTS (SELECT 1 FROM public.staff_attendance_records WHERE status='leave') THEN
        RAISE EXCEPTION 'Cannot roll back V75 while staff leave attendance records exist';
    END IF;
END;
$v75_guard$;

ALTER TABLE public.staff_attendance_records
    DROP CONSTRAINT ck_staff_attendance_leave_details,
    DROP COLUMN leave_type_code,
    DROP COLUMN leave_duration_type,
    DROP CONSTRAINT ck_staff_attendance_status;
ALTER TABLE public.staff_attendance_records
    ADD CONSTRAINT staff_attendance_records_status_check CHECK (status IN ('present','absent','late','half_day'));

-- Retain the seeded catalogue so leave request history and school records are never deleted.
UPDATE public.permissions SET is_active=TRUE WHERE permission_key='staff.leave.manage_types';

CREATE OR REPLACE FUNCTION public.grant_staff_leave_holiday_permissions()
RETURNS TRIGGER LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public
AS $v75_restore_grant_staff_leave_holiday_permissions$
DECLARE v_role_id BIGINT; v_count BIGINT;
BEGIN
 SELECT id INTO v_role_id FROM public.roles
 WHERE school_id=NEW.id AND principal_type='staff' AND scope_type='school'
   AND role_key='school_admin' AND is_system=TRUE;
 IF v_role_id IS NULL THEN RAISE EXCEPTION 'School Admin system role missing for school %',NEW.id; END IF;
 INSERT INTO public.role_permissions(role_id,permission_id)
 SELECT v_role_id,p.id FROM public.permissions p
 WHERE p.permission_key IN ('staff.leave.read','staff.leave.manage_types','staff.leave.manage_requests',
  'staff.leave.decide','staff.holidays.read','staff.holidays.manage')
 AND p.scope_type='school' AND p.is_active=TRUE ON CONFLICT DO NOTHING;
 GET DIAGNOSTICS v_count=ROW_COUNT;
 IF v_count<>6 THEN RAISE EXCEPTION 'Expected 6 leave/holiday permissions for school %, granted %',NEW.id,v_count; END IF;
 RETURN NEW;
END;
$v75_restore_grant_staff_leave_holiday_permissions$;
REVOKE ALL ON FUNCTION public.grant_staff_leave_holiday_permissions() FROM PUBLIC;
