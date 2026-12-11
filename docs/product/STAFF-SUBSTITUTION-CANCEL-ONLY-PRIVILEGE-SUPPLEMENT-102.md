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

**Cancel-only privilege proof: implemented. Replace privilege boundary: Batch 104 assertions added; CI pending.** Do not mark the runtime grant matrix production-approved until both operation-level proofs pass in CI and deployment provisioning is evidenced.

## Related evidence

- `STAFF-SUBSTITUTION-OPERATION-GRANT-MATRIX-SUPPLEMENT-99.md`
- `STAFF-SUBSTITUTION-RUNTIME-GRANT-DEPENDENCY-SUPPLEMENT-33.md`
- `STAFF-SUBSTITUTION-RUNTIME-VALIDATION-EXIT-GATE-SUPPLEMENT-94.md`
- `backend/internal/repository/staff_substitution_runtime_role_integration_test.go`
