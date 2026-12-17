-- V77: remove the legacy school-level leave-type mutation grant.
-- The leave catalogue is system-owned; school principals may read it and
-- create/decide requests, but cannot mutate catalogue entries.
--
-- System-role bundles are immutable at runtime. This migration is the
-- controlled exception, matching the V24 migration pattern. golang-migrate's
-- PostgreSQL driver executes this file as one SQL batch (multi-statement mode
-- is not enabled by the migration runner), so a failure rolls back both the
-- temporary trigger change and the permission deletion.
ALTER TABLE public.role_permissions
    DISABLE TRIGGER trg_protect_system_role_permissions;

DELETE FROM public.role_permissions rp
USING public.roles r, public.permissions p
WHERE rp.role_id = r.id
  AND rp.permission_id = p.id
  AND p.permission_key = 'staff.leave.manage_types'
  AND r.principal_type = 'staff'
  AND r.scope_type = 'school';

ALTER TABLE public.role_permissions
    ENABLE TRIGGER trg_protect_system_role_permissions;
