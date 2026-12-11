# Staff Substitution Replace Runtime Privilege Proof — Supplement 104

**Date:** 2026-12-11  
**Branch:** `feature/academic-assignment-lifecycle`  
**Source commit:** `cf90647db7a8f361002aa9ed8c6735ebe264e52f`  
**Scope:** Exact least-privilege write boundary and audit effects of atomic Replace.

## New integration assertions

Immediately before the real restricted-runtime Replace operation, `TestStaffSubstitutionRuntimeRoleCanCreatePostgresIntegration` now verifies through the actual `school_runtime` connection:

- INSERT on `staff_substitutions` and `audit_events` is available.
- Table-level UPDATE on `staff_substitutions` is absent.
- UPDATE is available only for `status`, `cancelled_by_principal_id`, `cancelled_at`, and `updated_at`.
- UPDATE is absent for immutable/source columns: tenant, timetable, period, date, teacher identities, approved-leave link, reason and creator.
- DELETE and TRUNCATE on `staff_substitutions` are absent.

After successful Replace, the assertion connection verifies exactly one `staff.substitution.cancelled` audit event for the old row and exactly one `staff.substitution.assigned` event for the replacement. Existing postconditions verify the old row is cancelled and the replacement is active with the selected substitute.

The existing failure path remains: a trigger-rejected replacement leaves the old row active, creates no replacement row, and adds no cancellation audit event.

## Operation-level privilege matrix

| Operation | Required writes | Explicitly unnecessary |
|---|---|---|
| Candidate lookup | None | Lifecycle INSERT and UPDATE |
| Create | INSERT substitution + audit | Lifecycle UPDATE, DELETE, TRUNCATE |
| Replace | INSERT substitution + audit; UPDATE on four lifecycle columns | Table-level UPDATE, immutable-column UPDATE, DELETE, TRUNCATE |
| Cancel | INSERT audit; UPDATE on four lifecycle columns | Substitution INSERT, table-level UPDATE, DELETE, TRUNCATE |

## Validation boundary

These assertions are disposable PostgreSQL integration evidence only. Backend CI run `48797727430` passed on source head `d7a8e4a`, including these assertions. They do not change persistent grants or approve production provisioning. Frontend Playwright acceptance and production deployment provisioning remain separate exit gates.

## Related documents

- `STAFF-SUBSTITUTION-OPERATION-GRANT-MATRIX-SUPPLEMENT-99.md`
- `STAFF-SUBSTITUTION-CANCEL-ONLY-PRIVILEGE-SUPPLEMENT-102.md`
- `STAFF-SUBSTITUTION-RUNTIME-GRANT-DEPENDENCY-SUPPLEMENT-33.md`
- `STAFF-SUBSTITUTION-RUNTIME-VALIDATION-EXIT-GATE-SUPPLEMENT-94.md`


## Current source-head CI verification — 11 Dec 2026

Backend CI run [48797727430](https://github.com/TheSumitNain/school-management-system/actions/runs/48797727430) passed on source head `d7a8e4ae1805b7330bbdb83d2214aad3117508bd`. It validates the restricted-runtime Replace boundary and audit metadata assertions: only the four lifecycle UPDATE columns are granted; table-level UPDATE, DELETE, TRUNCATE and immutable/source-column UPDATE are denied; the old-row cancellation event has successful outcome and replacement metadata; and the new-row assignment event references the replaced substitution ID. The full backend PostgreSQL integration suite and `go vet ./...` passed.

Frontend Playwright run [48797727527](https://github.com/TheSumitNain/school-management-system/actions/runs/48797727527) remains in progress at this checkpoint. These are disposable CI proofs, not production grant approval. Deployment-equivalent provisioning and School Admin live acceptance remain open.
