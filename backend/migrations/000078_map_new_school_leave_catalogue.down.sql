-- V78 rollback: remove the new-school mapping trigger and restore the
-- legacy six-permission School Admin grant function. Existing global mappings
-- are retained because V76 canonical requests may already reference them.
DROP TRIGGER IF EXISTS trg_zz_map_staff_leave_types_to_global_catalogue ON public.users;
DROP FUNCTION IF EXISTS public.map_staff_leave_types_to_global_catalogue();

CREATE OR REPLACE FUNCTION public.grant_staff_leave_holiday_permissions()
RETURNS TRIGGER LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public
AS $v78_down_grant_staff_leave_holiday_permissions$
DECLARE
    v_role_id BIGINT;
    v_count BIGINT;
BEGIN
    SELECT id INTO v_role_id
      FROM public.roles
     WHERE school_id=NEW.id AND principal_type='staff' AND scope_type='school'
       AND role_key='school_admin' AND is_system=TRUE;
    IF v_role_id IS NULL THEN
        RAISE EXCEPTION 'School Admin system role missing for school %',NEW.id;
    END IF;
    INSERT INTO public.role_permissions(role_id,permission_id)
    SELECT v_role_id,p.id FROM public.permissions p
     WHERE p.permission_key IN ('staff.leave.read','staff.leave.manage_types','staff.leave.manage_requests',
        'staff.leave.decide','staff.holidays.read','staff.holidays.manage')
       AND p.scope_type='school' AND p.is_active=TRUE
    ON CONFLICT DO NOTHING;
    SELECT COUNT(*) INTO v_count FROM public.role_permissions rp
      JOIN public.permissions p ON p.id=rp.permission_id
     WHERE rp.role_id=v_role_id
       AND p.permission_key IN ('staff.leave.read','staff.leave.manage_types','staff.leave.manage_requests',
        'staff.leave.decide','staff.holidays.read','staff.holidays.manage');
    IF v_count<>6 THEN
        RAISE EXCEPTION 'Expected 6 leave/holiday permissions for school %, granted %',NEW.id,v_count;
    END IF;
    RETURN NEW;
END;
$v78_down_grant_staff_leave_holiday_permissions$;
REVOKE ALL ON FUNCTION public.grant_staff_leave_holiday_permissions() FROM PUBLIC;
