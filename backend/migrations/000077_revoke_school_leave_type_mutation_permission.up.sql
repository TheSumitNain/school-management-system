-- V77: remove the legacy school-level leave-type mutation grant.
-- The leave catalogue is system-owned; school principals may read it and
-- create/decide requests, but cannot mutate catalogue entries.
DELETE FROM public.role_permissions rp
USING public.roles r, public.permissions p
WHERE rp.role_id = r.id
  AND rp.permission_id = p.id
  AND p.permission_key = 'staff.leave.manage_types'
  AND r.principal_type = 'staff'
  AND r.scope_type = 'school';
