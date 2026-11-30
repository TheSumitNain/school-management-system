-- V78: ensure newly created schools receive global leave catalogue mappings.
-- V75 seeds school compatibility rows after the first school user is inserted;
-- V76 added global IDs but only backfilled rows that already existed. This
-- post-seed trigger maps those rows for schools created after V76.
UPDATE public.staff_leave_types school_type
   SET system_leave_type_id = global_type.id,
       name = global_type.name,
       is_active = global_type.is_active,
       requires_approval = TRUE
  FROM public.system_staff_leave_types global_type
 WHERE school_type.system_code = global_type.code
   AND school_type.system_leave_type_id IS NULL;

CREATE OR REPLACE FUNCTION public.map_staff_leave_types_to_global_catalogue()
RETURNS TRIGGER LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public
AS $v78_map_staff_leave_types$
BEGIN
    UPDATE public.staff_leave_types school_type
       SET system_leave_type_id = global_type.id,
           name = global_type.name,
           is_active = global_type.is_active,
           requires_approval = TRUE
      FROM public.system_staff_leave_types global_type
     WHERE school_type.school_id = NEW.school_id
       AND school_type.system_code = global_type.code
       AND school_type.system_leave_type_id IS NULL;
    RETURN NEW;
END;
$v78_map_staff_leave_types$;
REVOKE ALL ON FUNCTION public.map_staff_leave_types_to_global_catalogue() FROM PUBLIC;

-- PostgreSQL fires same-event triggers alphabetically. The zz_ prefix ensures
-- this runs after V75's trg_seed_staff_leave_types_for_school_user trigger.
CREATE TRIGGER trg_zz_map_staff_leave_types_to_global_catalogue
AFTER INSERT ON public.users
FOR EACH ROW EXECUTE FUNCTION public.map_staff_leave_types_to_global_catalogue();

-- V77 removes the obsolete mutation permission from existing school roles.
-- Replace the V59 school-creation grant function so future schools receive only
-- the five supported read/request/decision/holiday permissions.
CREATE OR REPLACE FUNCTION public.grant_staff_leave_holiday_permissions()
RETURNS TRIGGER LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public
AS $v78_grant_staff_leave_holiday_permissions$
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
    SELECT v_role_id,p.id
      FROM public.permissions p
     WHERE p.permission_key IN (
        'staff.leave.read','staff.leave.manage_requests','staff.leave.decide',
        'staff.holidays.read','staff.holidays.manage'
     )
       AND p.scope_type='school' AND p.is_active=TRUE
    ON CONFLICT DO NOTHING;

    SELECT COUNT(*) INTO v_count
      FROM public.role_permissions rp
      JOIN public.permissions p ON p.id=rp.permission_id
     WHERE rp.role_id=v_role_id
       AND p.permission_key IN (
        'staff.leave.read','staff.leave.manage_requests','staff.leave.decide',
        'staff.holidays.read','staff.holidays.manage'
       );
    IF v_count<>5 THEN
        RAISE EXCEPTION 'Expected 5 leave/holiday permissions for school %, granted %',NEW.id,v_count;
    END IF;
    RETURN NEW;
END;
$v78_grant_staff_leave_holiday_permissions$;
REVOKE ALL ON FUNCTION public.grant_staff_leave_holiday_permissions() FROM PUBLIC;
