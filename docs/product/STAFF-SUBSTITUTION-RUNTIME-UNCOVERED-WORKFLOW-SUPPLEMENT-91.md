# Staff Substitution Restricted-Runtime Uncovered Workflow — Supplement 91

**Date:** 2026-12-11  
**Branch:** `feature/academic-assignment-lifecycle`  
**Scope:** Prove the School Admin uncovered-decision write/read path using the actual disposable `school_runtime` login.

## Finding

The existing restricted-runtime lifecycle integration test proves that `school_runtime` can create, list, replace and cancel dated substitutions. It also proves that the V105 trigger can resolve an already-open uncovered decision as a side effect of substitution creation.

That did not prove the separate School Admin workflow that calls:

- `MarkStaffSubstitutionUncovered` — direct INSERT into `staff_substitution_uncovered_periods`, followed by a read of the inserted snapshot;
- `ListStaffSubstitutionUncoveredPage` — authorized, paginated read of uncovered-decision history.

The normal repository integration test exercises those methods with the privileged fixture connection, which is not a substitute for the restricted-login proof.

## Change

Added `backend/internal/repository/staff_substitution_runtime_uncovered_integration_test.go` with `TestStaffSubstitutionRuntimeRoleCanMarkAndListUncoveredPostgresIntegration`.

The test:

1. Creates its School Admin, teacher, Academic Year, class/section, subject, period, teacher-subject assignment and recurring timetable fixture through the privileged setup connection.
2. Connects a separate pool and verifies both `session_user` and `current_user` are exactly `school_runtime`.
3. Applies only disposable-test grants for the authorization read surface, uncovered-history SELECT and uncovered-decision INSERT. No persistent database or deployment grants are changed.
4. Calls the real repository Mark and List methods through the restricted pool.
5. Verifies the inserted decision is open and the returned history page contains the exact saved record.
6. Verifies a duplicate open decision maps to the expected conflict and does not add another marked audit event.
7. Verifies runtime cannot UPDATE or DELETE uncovered history, or UPDATE, DELETE or TRUNCATE append-only audit history.

The School Admin role assignment is seeded in its own privileged transaction with the trigger bypass scoped to that role-assignment insert only. All subsequent user/auth-principal and timetable fixture creation runs with normal triggers enabled.

## Validation findings and correction

Backend CI run `48779087644` confirmed the migration-owner separation, complete migration application, runtime privilege audit SQL, and protected-object ownership checks. Its PostgreSQL suite then failed at the new fixture's username guard: `runtime-uncovered-<UnixNano>` exceeded the application's 3–32 character username limit. This was a test-fixture formatting defect, not a runtime grant or repository behavior failure.

The fixture username now uses `ru-%x`, preserving a unique lowercase-hex suffix while staying within the database's username constraint. The correction is commit `b55540ed`.

Latest-head PR CI was queued for commit `b55540ed`:
- Backend CI run: `48779487407`
- Frontend CI run: `48779487382`

At the time of this update, GitHub had returned no jobs for either queued run. The corrected integration test is therefore **not yet validated**. Poll the latest-head runs and inspect any failure before accepting this evidence.

## Security boundary

This test does **not** approve a production GRANT set. Its explicit fixture grants describe the minimum direct privileges required by these two repository paths and allow CI to expose missing trigger dependencies. Production/deployment grant provisioning remains a separate, evidence-led task; do not apply these grants to `school_management` or any persistent database from this test.

The V105 trigger functions remain responsible for snapshot validation and audit creation. The test does not grant runtime direct UPDATE access to uncovered history or direct mutation access to audit history.

## Exit-gate effect

This closes one specific evidence gap only after the corrected restricted-runtime integration test passes. It does not close the overall Staff Substitution exit gate. Remaining work includes reviewing the complete effective grant matrix and deployment provisioning, checking trigger/ownership assertions against the final migration chain, obtaining successful latest-head backend/frontend CI, and completing authenticated School Admin acceptance.

No migration, persistent database, deployment configuration or production privilege change was made.
