# Staff Substitution API Route Authorization and Tenant-Isolation Execution — Supplement 97

> **Historical evidence note.** This supplement records a focused authorization/tenant-security scenario and the evidence checkpoint available when it was written. Current backend CI and release-gate decisions are maintained in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Dated pending-validation wording below must not be treated as the live dashboard.

**Date:** 2026-12-11  
**Branch:** `feature/academic-assignment-lifecycle`  
**Scope:** Record execution evidence for route-level authorization and the existing real foreign-record isolation integration test, while separating the newest unvalidated postcondition additions.

## Route authorization coverage

`backend/cmd/api/main_test.go` contains the seven-route permission matrix in `TestStaffLeaveAndSubstitutionRoutesEnforceDedicatedLivePermissions`:

- Both read routes require `staff.substitutions.read`.
- All five manage routes require `staff.substitutions.manage`.
- Missing permission returns 403.
- The opposite read/manage permission alone also returns 403.
- The exact required permission reaches the handler (503 from the deliberately unavailable test service).

`TestStaffSubstitutionRoutesRejectMissingAndInvalidAuthentication` exercises all seven registered routes with both a missing token and an invalid bearer token; every case expects 401.

Backend PR run [48788094336](https://github.com/TheSumitNain/school-management-system/actions/runs/48788094336) passed the full backend test step and `go vet` on commit `3d58604d075e8960077c1eea91d20bc1fadb26d2`. This executes the route authorization/authentication tests as they existed at that checkpoint.

## Actual foreign-record isolation coverage

`TestStaffSubstitutionRejectsActualForeignSchoolRecordsPostgresIntegration` uses real generated identifiers from a second tenant and a home-school actor. The existing assertions cover list exclusion, foreign substitution cancel/replace denial, uncovered-history exclusion, foreign timetable ID rejection for uncovered Mark, and foreign timetable ID rejection for candidate lookup.

The same backend CI run passed the PostgreSQL integration suite with the baseline foreign-record test. A later Batch 96 change adds explicit postcondition assertions that the foreign substitution remains active, no replacement row is created, and no home-school uncovered row is inserted. Those additional assertions were committed as `db5fb2e4f6c2c5b765c98364dd463ecfab766e00` **after** run 48788094336 and are not yet covered by that CI result.

## Current validation boundary

- Route-level permission/authentication tests: executed and passed at checkpoint `3d58604d075e8960077c1eea91d20bc1fadb26d2`.
- Baseline real foreign-record isolation integration test: executed and passed at that same checkpoint.
- Batch 96 additional no-side-effect postconditions: committed, execution pending.
- No persistent grants, migrations, schema or deployment configuration were changed.
- Staff Substitution release gate remains open pending latest backend execution, completed Playwright, effective grant/deployment review and authenticated School Admin acceptance.