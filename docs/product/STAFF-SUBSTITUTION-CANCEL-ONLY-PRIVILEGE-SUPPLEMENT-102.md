# Staff Substitution Cancel-Only Runtime Privilege Proof — Supplement 102

> **Evidence checkpoint notice (12 Dec 2026):** The dated CI paragraphs below describe earlier source heads and are retained as history. The authoritative backend results are source-head run [48932310680](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310680) and docs-checkpoint run [48936494113](https://github.com/TheSumitNain/school-management-system/actions/runs/48936494113), both PASS with the full Go/PostgreSQL integration suite and `go vet`; the latter revalidated the unchanged application source `528df224`. This later full-suite result supersedes the older CI checkpoint for current backend status; it does not independently certify production grants. Production provisioning remains blocked pending the real deployment-owner artifact/procedure and deployment-equivalent restricted-runtime proof. Browser, authenticated School Admin and Windows acceptance remain separate open gates.


**Date:** 2026-12-11  
**Branch:** `feature/academic-assignment-lifecycle`  
**Source checkpoint:** `f3a056146988008456a61417815fe158d79a0591`; strengthened by Batch 104  
**Scope:** Prove that the real Cancel operation does not require permission to INSERT another `staff_substitutions` row.

## Change

In `TestStaffSubstitutionRuntimeRoleCanCreatePostgresIntegration`, after the restricted-runtime Replace operation creates a replacement row, the test:

1. Revokes `INSERT` on `staff_substitutions` from `school_runtime`.
2. Leaves the required `INSERT` privilege on `audit_events` and the narrow cancellation UPDATE columns in place.
3. Checks through the actual runtime connection that `has_table_privilege(current_user, 'public.staff_substitutions', 'INSERT')` is false.
4. Calls the real `CancelStaffSubstitution` repository method.
5. Verifies the replacement row reaches terminal `cancelled` status.

This is an operation-level negative privilege proof, not a static grant inspection alone. It complements the earlier Create proof (Create succeeds without lifecycle UPDATE) and candidate proof (candidate query succeeds without lifecycle write grants).

## Current operation-level evidence

| Operation | Negative privilege proof | Positive runtime execution |
|---|---|---|
| Candidate lookup | No lifecycle INSERT or narrow UPDATE | Real candidate query returns expected eligible teachers |
| Create | No table-level UPDATE on `staff_substitutions` | Real Create inserts the expected active row |
| Cancel | No INSERT on `staff_substitutions`; audit INSERT and narrow lifecycle UPDATE retained | Real Cancel succeeds and terminal status is verified |
| Replace | Batch 104 asserts no table-level UPDATE, immutable-column UPDATE, DELETE or TRUNCATE; only four lifecycle UPDATE columns plus substitution/audit INSERT | Real Replace succeeds; old row cancelled, replacement active; exactly one cancellation and one assignment audit event |

## Safety / limits

- No persistent database GRANT, migration, schema, deployment secret or production role was changed.
- This test runs in the disposable PostgreSQL integration fixture with separate privileged setup and restricted runtime connections.
- Replace remains a combined mutation: it cancels the existing row and inserts a replacement in one transaction. Batch 104 subsequently added and backend-CI-validated its operation-specific grant boundary: only the four lifecycle UPDATE columns are allowed; immutable-column UPDATE, table-level UPDATE, DELETE and TRUNCATE are denied, while the required substitution/audit INSERT privileges are explicit. See the matrix supplement.
- This test change must be validated by a completed backend PostgreSQL integration run and `go vet`; implementation is not equivalent to a passed test.

## Release decision

**Cancel-only and Replace privilege proofs: backend CI-validated on source head `d7a8e4a`.** This validates disposable integration tests only. Do not mark the runtime grant matrix production-approved until deployment provisioning is evidenced and deployment-equivalent restricted-role validation is complete.

## Related evidence

- `STAFF-SUBSTITUTION-OPERATION-GRANT-MATRIX-SUPPLEMENT-99.md`
- `STAFF-SUBSTITUTION-RUNTIME-GRANT-DEPENDENCY-SUPPLEMENT-33.md`
- `STAFF-SUBSTITUTION-RUNTIME-VALIDATION-EXIT-GATE-SUPPLEMENT-94.md`
- `backend/internal/repository/staff_substitution_runtime_role_integration_test.go`


## Current source-head verification — 11 Dec 2026

Historical backend CI run [48797727430](https://github.com/TheSumitNain/school-management-system/actions/runs/48797727430) passed on source head `d7a8e4ae1805b7330bbdb83d2214aad3117508bd`. The current PR-head backend run is recorded below. The restricted-runtime Cancel proof verifies: substitution INSERT is absent; table-level UPDATE, DELETE and TRUNCATE are absent; UPDATE is available only on `status`, `cancelled_by_principal_id`, `cancelled_at` and `updated_at`; immutable/source columns remain non-updatable; and exactly one successful cancellation audit event is written. The full backend PostgreSQL integration suite and `go vet ./...` passed.

This validates the disposable integration fixture only. The later PR-head backend run [48807424519](https://github.com/TheSumitNain/school-management-system/actions/runs/48807424519) also passed on head `0d4dabaf54bc0c347d2e69e43b98b182f38f9a43`, including migration-owner/runtime separation, full Go/PostgreSQL integration and `go vet`. Frontend Playwright run [48807424515](https://github.com/TheSumitNain/school-management-system/actions/runs/48807424515) had build and Chromium setup pass, while the full browser suite remained in progress at the latest checkpoint. Deployment provisioning and School Admin live acceptance remain separate release gates. Production grants are not approved.
