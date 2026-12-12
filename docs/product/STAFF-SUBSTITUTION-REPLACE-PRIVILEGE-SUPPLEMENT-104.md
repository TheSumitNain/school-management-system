# Staff Substitution Replace Runtime Privilege Proof — Supplement 104

> **Evidence checkpoint notice (12 Dec 2026):** The dated CI paragraphs below describe earlier source heads and are retained as history. The authoritative backend results are source-head run [48932310680](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310680) and docs-checkpoint run [48936494113](https://github.com/TheSumitNain/school-management-system/actions/runs/48936494113), both PASS with the full Go/PostgreSQL integration suite and `go vet`; the latter revalidated the unchanged application source `528df224`. This later full-suite result supersedes the older CI checkpoint for current backend status; it does not independently certify production grants. Production provisioning remains blocked pending the real deployment-owner artifact/procedure and deployment-equivalent restricted-runtime proof. Browser, authenticated School Admin and Windows acceptance remain separate open gates.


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

That earlier frontend checkpoint is historical. On PR head `0d4dabaf54bc0c347d2e69e43b98b182f38f9a43`, backend run [48807424519](https://github.com/TheSumitNain/school-management-system/actions/runs/48807424519) passed the full PostgreSQL integration suite and `go vet`; frontend run [48807424515](https://github.com/TheSumitNain/school-management-system/actions/runs/48807424515) passed build and Chromium setup but Playwright was not yet complete. The subsequent documentation head `bf214dcfdbdc34746f9ebff7b7b3cb9f1b406265` has fresh backend run [48808332392](https://github.com/TheSumitNain/school-management-system/actions/runs/48808332392) and frontend run [48808332175](https://github.com/TheSumitNain/school-management-system/actions/runs/48808332175) in progress at the latest checkpoint. These are disposable CI proofs, not production grant approval. Deployment-equivalent provisioning and School Admin live acceptance remain open.
