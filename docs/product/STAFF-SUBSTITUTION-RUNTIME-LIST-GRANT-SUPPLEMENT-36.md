# Restricted Runtime List Test — Disposable Grant Execution (Supplement 36)

> **Runtime privilege evidence reconciliation (12 Dec 2026):** This supplement's dated CI status, pending-work list and grant statements are a historical checkpoint, not the current release decision. The current backend evidence is run [48932310680](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310680), PASS on application source head `528df2243cd37527968cf2b6a549af0f35ecda76`, including the full Go/PostgreSQL integration suite and `go vet`. For the consolidated operation-by-operation disposable-fixture privilege boundary, use [Supplement 99](STAFF-SUBSTITUTION-OPERATION-GRANT-MATRIX-SUPPLEMENT-99.md); current CI and release gates remain in the [current-status ledger](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Do not use this historical note as a production grant instruction or independent proof that every scenario in this supplement has been separately re-certified.


**Date:** 2026-12-11  
**Batch:** 53

## Change

The opt-in flag was removed from the restricted runtime list-path test. When the existing integration suite is enabled and the dedicated `school_runtime` credentials are present, the test now provisions the narrow SELECT grants itself through the privileged setup pool.

The test first requires the exact disposable login name `school_runtime`. The existing fixture helper independently rejects any database name other than `school_management_test`. Only after these guards does the test issue:

```sql
GRANT SELECT ON TABLE
  auth_principals, users, schools, principal_roles, roles, role_permissions,
  permissions, role_permission_delegations, user_permission_overrides,
  staff_profiles, staff_substitutions
TO school_runtime;
```

No write, sequence, schema CREATE, database CREATE, ownership, or migration-owner membership is granted.

## Runtime execution

The actual `ListStaffSubstitutions` call uses a separate pgxpool configured with the runtime credentials. It checks `session_user=current_user=school_runtime` before constructing `NewAcademicRepository(runtimePool)`. The runtime pool does not seed or clean fixtures.

The list path uses live authorization and the repository's school/date predicates. The School Admin test fixture is seeded by the privileged setup connection with trigger bypass local to that setup transaction only; application operations do not use trigger bypass.

## CI status

This change is designed to run automatically in the existing backend CI step, which already supplies the disposable runtime credentials. The latest workflow-run lookup did not yet return a run for this commit; therefore no pass is claimed until the corresponding GitHub Actions job completes.

## Remaining scope

A successful list test will prove only read access for this one operation. It does not prove write privileges, audit INSERT, row-lock semantics, trigger side effects, cancellation/replacement, permission revocation, or cross-tenant isolation. Those remain separate acceptance stages.

No migration, production grant, or persistent DB change was made.
