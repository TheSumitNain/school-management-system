-- Restore the legacy V59 School Admin grant when rolling V77 back.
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
