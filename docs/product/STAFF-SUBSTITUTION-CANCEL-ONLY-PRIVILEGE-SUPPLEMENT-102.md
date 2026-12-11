# Staff Substitution Cancel-Only Runtime Privilege Proof — Supplement 102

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
- Replace remains the combined mutation: it cancels the existing row and inserts a replacement in one transaction. Its current positive runtime test and rollback assertions remain, but a narrower operation-specific grant boundary review is still required.
- This test change must be validated by a completed backend PostgreSQL integration run and `go vet`; implementation is not equivalent to a passed test.

## Release decision

**Cancel-only and Replace privilege proofs: backend CI-validated on source head `d7a8e4a`.** This validates disposable integration tests only. Do not mark the runtime grant matrix production-approved until deployment provisioning is evidenced and deployment-equivalent restricted-role validation is complete.

## Related evidence

- `STAFF-SUBSTITUTION-OPERATION-GRANT-MATRIX-SUPPLEMENT-99.md`
- `STAFF-SUBSTITUTION-RUNTIME-GRANT-DEPENDENCY-SUPPLEMENT-33.md`
- `STAFF-SUBSTITUTION-RUNTIME-VALIDATION-EXIT-GATE-SUPPLEMENT-94.md`
- `backend/internal/repository/staff_substitution_runtime_role_integration_test.go`


## Current source-head verification — 11 Dec 2026

Backend CI run [48797727430](https://github.com/TheSumitNain/school-management-system/actions/runs/48797727430) passed on source head `d7a8e4ae1805b7330bbdb83d2214aad3117508bd`. The restricted-runtime Cancel proof verifies: substitution INSERT is absent; table-level UPDATE, DELETE and TRUNCATE are absent; UPDATE is available only on `status`, `cancelled_by_principal_id`, `cancelled_at` and `updated_at`; immutable/source columns remain non-updatable; and exactly one successful cancellation audit event is written. The full backend PostgreSQL integration suite and `go vet ./...` passed.

This validates the disposable integration test only. Frontend Playwright run [48797727527](https://github.com/TheSumitNain/school-management-system/actions/runs/48797727527) is still in progress at this checkpoint. Deployment provisioning and School Admin live acceptance remain separate release gates. Production grants are not approved.
