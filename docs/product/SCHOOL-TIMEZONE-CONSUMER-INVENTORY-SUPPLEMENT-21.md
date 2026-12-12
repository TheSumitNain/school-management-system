# School Timezone Consumer Inventory — Supplement 21

**Date:** 2026-12-09  
**Scope:** Application writer inventory for the guarded substitution lifecycle columns.

## Application writers confirmed on the feature branch

### Staff employment inactivation

`UserRepository.UpdateStaffProfile` is the application writer for `staff_profiles.employment_status`. It:
1. Performs non-locking target and permission preflight.
2. Acquires and verifies the school timezone row lock.
3. Acquires the shared refresh-principal advisory lock.
4. Acquires the per-school/per-staff leave-timeline advisory lock.
5. Revalidates/locks target user and auth principal.
6. Checks pending/approved leave conflicts.
7. Upserts `staff_profiles`; the V70 staff lifecycle trigger then runs as part of that row write.

This is an explicit pre-row school-lock path. It does not prove safety for arbitrary direct SQL updates.

### Staff login disable

`UserRepository.DisableStaffAccount`:
1. Performs a non-locking authorization/target preflight.
2. Acquires the school timezone row lock.
3. Acquires the refresh-principal advisory lock.
4. Revalidates and locks target user + principal.
5. Updates canonical `auth_principals.status`; V4 syncs `users.status`, and V67/V70 lifecycle triggers run as part of the canonical status update.

### Other account mutations

- `UpdateStaffAccount` changes username/token version, not status. The column-scoped lifecycle triggers are not expected to fire.
- `ResetStaffPassword` changes password/token version, not status.
- `EnableStaffAccount` changes disabled → active; V67/V70 guards are scoped to disabling/inactivation transitions, so this is not a current/future coverage guard path.
- Platform Admin lifecycle disable changes a principal whose type is `platform_admin`; the V70 staff-principal trigger condition excludes it.
- Platform Admin MFA/token-version updates do not change status and are not lifecycle-guard callers.

### Timetable and substitution writers

- Substitution creation and cancellation use the school timezone row lock before their target domain row operations.
- Timetable period save/reorder paths use school timezone verification before period-set advisory and timetable row locks. V63 still runs within the timetable UPDATE row path and takes a substitution slot advisory lock. The lock interaction remains a separate concurrency proof item.
- Teacher assignment end/revoke paths use the school timezone row lock before assignment and linked timetable row locks.
- Leave approval uses school timezone verification before leave timeline/request locks; V94 then obtains deterministic substitution slot locks from the leave-request UPDATE trigger.

## Writer inventory conclusion

The known application staff inactivation and staff login disable paths are coordinated with the tenant timezone lock before target row locks. This is useful but insufficient to authorize trigger rewrites: SQL clients with direct DML, migrations, administrative scripts, and future application writers are not governed by this repository-only call graph.

The migration/runtime DB credentials remain configured through the same `DB_USER` / `DB_PASSWORD` settings in API and migration entry points. The checked-in repository does not establish production grants, so it cannot certify whether runtime direct DML is restricted.

## Next gate

Before a global coordinated advisory gate or SECURITY DEFINER write-function boundary is implemented:
1. Confirm deployment-owner role/grant model and whether runtime direct DML is required.
2. Enumerate all SQL/maintenance clients outside the application repository.
3. Add CI identities for migration-owner and restricted runtime roles.
4. Test actual grants, trigger execution permissions, and app/direct-SQL concurrent writes.
5. Measure any cross-tenant serialization overhead before adopting a global gate.

No runtime or migration behavior changed in this inventory. No assumption is made that production currently runs with superuser privileges.
