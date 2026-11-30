-- V75: predefined staff leave catalogue and leave-aware staff attendance.
-- Leave type codes are system-managed; schools cannot create, rename or deactivate them.

ALTER TABLE public.staff_leave_types
    ADD COLUMN system_code VARCHAR(10);

CREATE UNIQUE INDEX uq_staff_leave_type_school_system_code
    ON public.staff_leave_types(school_id, system_code)
    WHERE system_code IS NOT NULL;

DO $v75_seed_existing_schools$
DECLARE
    v_school RECORD;
    v_actor BIGINT;
    v_type RECORD;
BEGIN
    FOR v_school IN SELECT id FROM public.schools ORDER BY id LOOP
        SELECT principal_id INTO v_actor
          FROM public.users
         WHERE school_id = v_school.id
         ORDER BY principal_id
         LIMIT 1;
        IF v_actor IS NULL THEN CONTINUE; END IF;

        UPDATE public.staff_leave_types
           SET is_active = FALSE, updated_at = NOW()
         WHERE school_id = v_school.id AND system_code IS NULL;

        FOR v_type IN
            SELECT * FROM (VALUES
                ('CL','Casual Leave'),('SL','Sick / Medical Leave'),('EL','Earned Leave'),
                ('SCL','Special Casual Leave'),('CO','Compensatory Off'),('ML','Maternity Leave'),
                ('PL','Paternity Leave'),('CCL','Child Care Leave'),('DL','Duty Leave'),('OL','Other Leave')
            ) AS catalogue(code,name)
        LOOP
            UPDATE public.staff_leave_types
               SET system_code=v_type.code,name=v_type.name,is_paid=TRUE,requires_approval=TRUE,
                   is_active=TRUE,updated_by_principal_id=v_actor,updated_at=NOW()
             WHERE school_id=v_school.id AND lower(btrim(name))=lower(v_type.name) AND system_code IS NULL;
            IF NOT FOUND THEN
                INSERT INTO public.staff_leave_types
                    (school_id,name,is_paid,requires_approval,is_active,created_by_principal_id,updated_by_principal_id,system_code)
                VALUES (v_school.id,v_type.name,TRUE,TRUE,TRUE,v_actor,v_actor,v_type.code)
                ON CONFLICT DO NOTHING;
            END IF;
        END LOOP;
    END LOOP;
END;
$v75_seed_existing_schools$;

CREATE OR REPLACE FUNCTION public.seed_staff_leave_types_for_school_user()
RETURNS TRIGGER LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public
AS $v75_seed_staff_leave_types$
DECLARE v_type RECORD;
BEGIN
    IF NEW.school_id IS NULL THEN RETURN NEW; END IF;
    PERFORM 1 FROM public.schools WHERE id=NEW.school_id FOR UPDATE;
    IF EXISTS (SELECT 1 FROM public.staff_leave_types WHERE school_id=NEW.school_id AND system_code IS NOT NULL) THEN
        RETURN NEW;
    END IF;
    UPDATE public.staff_leave_types SET is_active=FALSE,updated_at=NOW()
     WHERE school_id=NEW.school_id AND system_code IS NULL;
    FOR v_type IN
        SELECT * FROM (VALUES
            ('CL','Casual Leave'),('SL','Sick / Medical Leave'),('EL','Earned Leave'),
            ('SCL','Special Casual Leave'),('CO','Compensatory Off'),('ML','Maternity Leave'),
            ('PL','Paternity Leave'),('CCL','Child Care Leave'),('DL','Duty Leave'),('OL','Other Leave')
        ) AS catalogue(code,name)
    LOOP
        UPDATE public.staff_leave_types
           SET system_code=v_type.code,name=v_type.name,is_paid=TRUE,requires_approval=TRUE,
               is_active=TRUE,updated_by_principal_id=NEW.principal_id,updated_at=NOW()
         WHERE school_id=NEW.school_id AND lower(btrim(name))=lower(v_type.name) AND system_code IS NULL;
        IF NOT FOUND THEN
            INSERT INTO public.staff_leave_types
                (school_id,name,is_paid,requires_approval,is_active,created_by_principal_id,updated_by_principal_id,system_code)
            VALUES (NEW.school_id,v_type.name,TRUE,TRUE,TRUE,NEW.principal_id,NEW.principal_id,v_type.code)
            ON CONFLICT DO NOTHING;
        END IF;
    END LOOP;
    RETURN NEW;
END;
$v75_seed_staff_leave_types$;
REVOKE ALL ON FUNCTION public.seed_staff_leave_types_for_school_user() FROM PUBLIC;

CREATE TRIGGER trg_seed_staff_leave_types_for_school_user
AFTER INSERT ON public.users FOR EACH ROW
EXECUTE FUNCTION public.seed_staff_leave_types_for_school_user();

UPDATE public.permissions SET is_active=FALSE
 WHERE permission_key='staff.leave.manage_types';
DELETE FROM public.role_permissions rp USING public.permissions p
 WHERE rp.permission_id=p.id AND p.permission_key='staff.leave.manage_types';

CREATE OR REPLACE FUNCTION public.grant_staff_leave_holiday_permissions()
RETURNS TRIGGER LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public
AS $v75_grant_staff_leave_holiday_permissions$
DECLARE v_role_id BIGINT; v_count BIGINT;
BEGIN
 SELECT id INTO v_role_id FROM public.roles
 WHERE school_id=NEW.id AND principal_type='staff' AND scope_type='school'
   AND role_key='school_admin' AND is_system=TRUE;
 IF v_role_id IS NULL THEN RAISE EXCEPTION 'School Admin system role missing for school %',NEW.id; END IF;
 INSERT INTO public.role_permissions(role_id,permission_id)
 SELECT v_role_id,p.id FROM public.permissions p
 WHERE p.permission_key IN ('staff.leave.read','staff.leave.manage_requests','staff.leave.decide',
  'staff.holidays.read','staff.holidays.manage')
 AND p.scope_type='school' AND p.is_active=TRUE ON CONFLICT DO NOTHING;
 GET DIAGNOSTICS v_count=ROW_COUNT;
 IF v_count<>5 THEN RAISE EXCEPTION 'Expected 5 active leave/holiday permissions for school %, granted %',NEW.id,v_count; END IF;
 RETURN NEW;
END;
$v75_grant_staff_leave_holiday_permissions$;
REVOKE ALL ON FUNCTION public.grant_staff_leave_holiday_permissions() FROM PUBLIC;

ALTER TABLE public.staff_attendance_records
    DROP CONSTRAINT staff_attendance_records_status_check;
ALTER TABLE public.staff_attendance_records
    ADD CONSTRAINT ck_staff_attendance_status CHECK (status IN ('present','absent','late','half_day','leave')),
    ADD COLUMN leave_type_code VARCHAR(10),
    ADD COLUMN leave_duration_type VARCHAR(10),
    ADD CONSTRAINT ck_staff_attendance_leave_details CHECK (
        (status='leave' AND leave_type_code IN ('CL','SL','EL','SCL','CO','ML','PL','CCL','DL','OL')
          AND leave_duration_type IN ('full_day','half_day'))
        OR (status<>'leave' AND leave_type_code IS NULL AND leave_duration_type IS NULL)
    );

COMMENT ON COLUMN public.staff_attendance_records.leave_type_code IS
    'System-maintained leave catalogue code. Payroll owns paid/unpaid salary treatment.';
COMMENT ON COLUMN public.staff_attendance_records.leave_duration_type IS
    'Full-day or half-day leave duration; Monthly Summary displays both as L.';
