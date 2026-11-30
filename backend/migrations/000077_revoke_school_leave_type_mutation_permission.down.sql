-- Restore the legacy V59 School Admin grant when rolling V77 back.
-- The system-role protection trigger must be bypassed only for this controlled
-- migration write, then restored before the migration completes.
ALTER TABLE public.role_permissions
    DISABLE TRIGGER trg_protect_system_role_permissions;

INSERT INTO public.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM public.roles r
JOIN public.permissions p
  ON p.permission_key = 'staff.leave.manage_types'
 AND p.scope_type = 'school'
 AND p.is_active = TRUE
WHERE r.principal_type = 'staff'
  AND r.scope_type = 'school'
  AND r.role_key = 'school_admin'
  AND r.is_system = TRUE
ON CONFLICT DO NOTHING;

ALTER TABLE public.role_permissions
    ENABLE TRIGGER trg_protect_system_role_permissions;
