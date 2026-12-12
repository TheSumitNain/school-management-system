# Runtime List-Only Privilege Scope (Supplement 56)

> **Runtime privilege evidence reconciliation (12 Dec 2026):** This supplement's dated CI status, pending-work list and grant statements are a historical checkpoint, not the current release decision. The current backend evidence is run [48932310680](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310680), PASS on application source head `528df2243cd37527968cf2b6a549af0f35ecda76`, including the full Go/PostgreSQL integration suite and `go vet`. For the consolidated operation-by-operation disposable-fixture privilege boundary, use [Supplement 99](STAFF-SUBSTITUTION-OPERATION-GRANT-MATRIX-SUPPLEMENT-99.md); current CI and release gates remain in the [current-status ledger](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Do not use this historical note as a production grant instruction or independent proof that every scenario in this supplement has been separately re-certified.


**Date:** 2026-12-11  
**Batch:** 72  
**Status:** Correction committed; CI validation pending.

## Finding

Backend CI run `48730165790` reached the Go/PostgreSQL test step and failed in:

`TestStaffSubstitutionRuntimeRoleListsNonEmptyPostgresIntegration`

The exact assertion at the failure point required `school_runtime` to have column-level UPDATE on:

- `staff_substitutions.status`
- `cancelled_by_principal_id`
- `cancelled_at`
- `updated_at`

That requirement was misplaced. This test grants only SELECT and exercises only `ListStaffSubstitutions`; it intentionally proves a read-only, non-empty list path. It must not require cancellation write privileges.

## Correction

Commit `900692db577e3d42882fac94019efb118b3f893e` removes only the cancellation-column UPDATE assertion from the list-only test.

The correction preserves the intended boundaries:

- The list-only fixture grants SELECT and verifies that the runtime can read exactly its trigger-validated tenant row.
- The lifecycle fixture separately grants narrow column-level UPDATE on the four cancellation columns needed by the real Cancel/Replace repository paths.
- The lifecycle fixture continues to assert that runtime has no table-level UPDATE on `staff_substitutions`, no UPDATE on protected related tables, and no UPDATE on immutable substitution columns.
- Audit events remain append-only for the runtime identity.

## Why this is not a permission relaxation

No GRANT, REVOKE, migration, trigger, or production database was changed. No runtime capability was added. The correction removes an invalid expectation from a read-only test; the actual Cancel/Replace privilege assertions remain in the dedicated lifecycle test.

## Validation

- Backend run `48730165790`: failed at the misplaced list-only assertion; migrations, runtime privilege audit, and protected-object ownership checks passed. `go vet` was skipped after the test failure.
- Corrective code commit: `900692db577e3d42882fac94019efb118b3f893e`.
- Fresh backend CI must complete the full PostgreSQL integration suite and `go vet` before this batch is marked validated.
