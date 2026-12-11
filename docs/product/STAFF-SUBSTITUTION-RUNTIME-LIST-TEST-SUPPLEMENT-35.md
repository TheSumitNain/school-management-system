# Restricted Runtime List-Path Test — Supplement 35

**Date:** 2026-12-11  
**Batch:** 52

## Implementation added

Added `TestStaffSubstitutionRuntimeRoleCanListPostgresIntegration` to `backend/internal/repository/staff_substitution_runtime_role_integration_test.go`.

The test uses:
- `newPostgresIntegrationRepository` strictly as the privileged fixture/setup pool;
- a separately created pgxpool using `STAFF_SUBSTITUTION_RUNTIME_DB_USER` and `STAFF_SUBSTITUTION_RUNTIME_DB_PASSWORD`;
- `NewAcademicRepository(runtimePool)` for the actual `ListStaffSubstitutions` operation;
- a runtime identity assertion that checks `session_user=current_user` against the configured runtime login.

The fixture creates its school/user through the existing integration helper, then seeds the School Admin role assignment in a privileged transaction. The fixture-only seed bypasses triggers locally because the production School Admin assignment trigger correctly requires a Platform Admin actor. This is setup-only; no application operation is run with trigger bypass or elevated identity.

## Explicit gate

The test is opt-in via `STAFF_SUBSTITUTION_RUNTIME_LIST_TEST=1`. It remains skipped until the CI disposable database provisions and reviews the minimum SELECT grants. The current workflow still provisions only CONNECT and schema USAGE for `school_runtime`.

The attempted workflow edit to add the relation-level grants was blocked, so no grant change is represented as merged or applied. Do not set the opt-in flag until the grant step is safely added and the test passes.

Expected SELECT relations for this path:
- `auth_principals`, `users`, `schools`;
- `principal_roles`, `roles`, `role_permissions`, `permissions`;
- `role_permission_delegations`, `user_permission_overrides`;
- `staff_substitutions`.

No write grants are requested by this list-only test.

## Not yet proven

- The test has not run with the opt-in flag.
- Runtime list access is not yet CI-proven.
- Create/cancel/replace, audit INSERT, trigger DML, row-lock privilege requirements, permission revocation, and cross-tenant behavior remain unproven under the restricted runtime login.
- No production DB, migrations, or permanent grants were changed.

## Next step

Resolve the ephemeral CI least-privilege grant provisioning path, enable this single list test, run it under PostgreSQL 18, and only then proceed to create/audit INSERT privileges.
