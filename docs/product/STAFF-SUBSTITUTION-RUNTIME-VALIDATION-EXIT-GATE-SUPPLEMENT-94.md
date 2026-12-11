## Latest create-only privilege checkpoint — Batch 101

- Source commit: `1e027dc3a3c8b714ca9aa164cb48703726f69bff`.
- The restricted runtime integration test now runs candidate lookup after revoking lifecycle writes, then restores only INSERT privileges and executes Create while explicitly asserting no UPDATE privilege on `staff_substitutions`. Narrow cancellation UPDATE columns are granted only before subsequent Cancel/Replace checks.
- Backend run [48790302160](https://github.com/TheSumitNain/school-management-system/actions/runs/48790302160) was initially cancelled before job setup; rerun requested and currently pending.
- Frontend run [48790302099](https://github.com/TheSumitNain/school-management-system/actions/runs/48790302099) was rerun after cancellation and is in progress/queued for its job.
- New privilege assertions: implemented, not yet CI-validated. Do not close the backend gate until PostgreSQL integration and `go vet` finish successfully.

## Latest candidate grant-isolation test checkpoint — Batch 100

- Source commit: `9cd20fc0ded06c6e476fdf3a28eec1828eebfd6b`.
- Added a SELECT-only candidate lookup phase by revoking lifecycle INSERT/narrow UPDATE grants during the existing restricted-runtime integration test, asserting their absence, executing the real candidate query, then restoring lifecycle grants for subsequent mutation checks.
- Backend run [48790036892](https://github.com/TheSumitNain/school-management-system/actions/runs/48790036892) and frontend run [48790036735](https://github.com/TheSumitNain/school-management-system/actions/runs/48790036735) were rerun; both were queued at the latest check. No completed result is available yet.
- Candidate grant-isolation test: implemented, CI pending. Do not count it as passed until the backend PostgreSQL integration suite and `go vet` complete successfully.

# Staff Substitution Runtime Validation and Exit-Gate Update — Supplement 94

**Date:** 2026-12-11  
**Branch:** `feature/academic-assignment-lifecycle`  
**Scope:** Record the latest restricted-runtime backend CI result and keep remaining release gates explicit.

## Verified backend result

The PR head validated in the follow-on runtime candidate/authorization batch is `3d58604d075e8960077c1eea91d20bc1fadb26d2`. It includes the restricted-runtime candidate query proof and authorization-before-validation regressions.

Backend PR run [48788094336](https://github.com/TheSumitNain/school-management-system/actions/runs/48788094336) completed successfully. Its job completed all of these steps:

1. Provisioned the disposable migration-owner role.
2. Verified migration-login and owner-role separation.
3. Applied the complete migration chain as the disposable owner.
4. Validated the read-only runtime privilege-audit SQL using the restricted runtime login.
5. Asserted protected application objects are owned by the migration role.
6. Ran backend tests, including PostgreSQL integration tests.
7. Ran `go vet`.

This run validates the candidate-availability SQL under `school_runtime` (including its Academic Year and workload/leave dependencies), as well as the malformed-input authorization-order assertions for candidate lookup and uncovered Mark/List.

The integration suite also validates the corrected `TestStaffSubstitutionRuntimeRoleCanMarkAndListUncoveredPostgresIntegration` fixture and the feature-specific live role-revocation assertion in `TestStaffSubstitutionRuntimeRoleCanCreatePostgresIntegration`.

## Frontend CI result

Frontend PR run [48788094463](https://github.com/TheSumitNain/school-management-system/actions/runs/48788094463) did not complete: its original attempt and retry were cancelled. Latest-head run [48789039013](https://github.com/TheSumitNain/school-management-system/actions/runs/48789039013) passed TypeScript/Vite build and Chromium setup, but Playwright was subsequently cancelled. A job rerun has been requested; at the latest poll, GitHub had not yet returned a new frontend job result. Do not mark frontend CI green.

Therefore:
- Previous cancelled attempts: no completed browser acceptance result.
- Latest-head TypeScript/Vite build and Chromium setup: passed.
- Latest-head Playwright browser acceptance: cancelled; rerun requested and job result pending.
- Frontend CI: not green.
- Do not infer the full frontend suite is passing from the build result.

## Security interpretation

The restricted-role tests use disposable `school_management_test` infrastructure and candidate grants. They do not authorize any persistent GRANT, migration, deployment configuration change, or production database mutation.

The runtime boundary remains:
- Runtime identity is `school_runtime`, distinct from `school_owner`.
- Runtime must not own application objects or reach the owner role through `SET ROLE`.
- Uncovered history allows only the proven direct SELECT/INSERT workflow; runtime UPDATE/DELETE/TRUNCATE remain denied.
- Audit history remains append-only for runtime; direct UPDATE/DELETE/TRUNCATE remain denied.
- Role revocation is checked on a subsequent request through the same still-open runtime pool.

## Remaining Staff Substitution exit gates

Backend CI closes the current restricted-runtime test-validation gap, but does not close the feature release gate. Remaining work:

1. Complete the effective minimum-grant matrix for every supported list/create/cancel/replace/uncovered operation, including all trigger and audit side effects.
2. Review deployment provisioning against that proven matrix; do not apply candidate grants until every required path is covered and the deployment mechanism is understood.
3. Finish route authorization and tenant-isolation review, including negative cross-school cases for every write/read workflow.
4. Obtain a non-cancelled frontend CI run with the Playwright suite completed; resolve any genuine failures rather than treating cancellation as a pass.
5. Complete authenticated School Admin acceptance for the full substitution workflow and permission-denial cases.
6. Publish a final evidence-backed acceptance report and only then close the Staff Substitution gate.

## Explicit non-goals for this batch

- No persistent database grants were changed.
- No migration or schema changes were made.
- No production/deployment role configuration was changed.
- Timetable main implementation remains blocked until the Staff Substitution exit gate is closed.