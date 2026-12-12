# Restricted Runtime Cancel and Replace Integration Tests (Supplement 48)

> **Runtime privilege evidence reconciliation (12 Dec 2026):** This supplement's dated CI status, pending-work list and grant statements are a historical checkpoint, not the current release decision. The current backend evidence is run [48932310680](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310680), PASS on application source head `528df2243cd37527968cf2b6a549af0f35ecda76`, including the full Go/PostgreSQL integration suite and `go vet`. For the consolidated operation-by-operation disposable-fixture privilege boundary, use [Supplement 99](STAFF-SUBSTITUTION-OPERATION-GRANT-MATRIX-SUPPLEMENT-99.md), together with the operation-specific Cancel/Replace proofs in [102](STAFF-SUBSTITUTION-CANCEL-ONLY-PRIVILEGE-SUPPLEMENT-102.md) and [104](STAFF-SUBSTITUTION-REPLACE-PRIVILEGE-SUPPLEMENT-104.md). Do not use this historical note as a production grant instruction or independent proof that every scenario in this supplement has been separately re-certified. Production provisioning, browser acceptance, School Admin live acceptance and Windows validation remain governed by the [current-status ledger](STAFF-SUBSTITUTION-CURRENT-STATUS.md).


**Date:** 2026-12-11  
**Batch:** 64  
**Status:** Test implementation committed; first CI attempt exposed a fixture compile error; correction committed and revalidation pending.

## Scope

Extend the existing two-pool positive Create integration fixture to exercise the real Cancel and Replace repository methods using the separate `school_runtime` login. The privileged setup pool remains responsible only for fixtures, disposable grants, and post-operation assertions. Repository operations execute through the runtime pool and use the authenticated school calendar.

## Exact runtime grants

The fixture grants the runtime role:
- SELECT on the authorization/read dependencies, `staff_profiles`, `staff_substitutions`, `timetable_entries`, `teacher_subject_assignments`, and `staff_leave_requests`.
- INSERT on `staff_substitutions` and append-only `audit_events`.
- Column-level UPDATE on `staff_substitutions(status,cancelled_by_principal_id,cancelled_at,updated_at)`, the exact four lifecycle columns changed by Cancel/Replace.

It does not grant table-level UPDATE on `staff_substitutions`, UPDATE on protected timetable/staff/user/teacher-assignment/leave/uncovered-period relations, or UPDATE/DELETE/TRUNCATE on `audit_events`. No schema/database CREATE, object ownership, or `school_owner` membership is granted.

The integration assertions separately inspect:
- No table-level UPDATE on protected relations.
- No column-level UPDATE on protected relations.
- The four allowed lifecycle columns are the only UPDATE columns on `staff_substitutions`.
- Audit immutability and trigger SECURITY DEFINER owner/search_path boundary.

## Positive workflow exercised

Within one real runtime fixture:
1. Create an active substitution using `CreateStaffSubstitution`; verify the returned row and exactly one assignment audit event.
2. Replace it using `ReplaceStaffSubstitution`; verify the old row is cancelled and the new row is active with the new substitute.
3. Cancel the replacement using `CancelStaffSubstitution`; verify its final status is cancelled.
4. Verify the full workflow emitted exactly four expected assignment/cancellation audit events.

## Idempotency / duplicate-operation checks

After successful cancellation:
- Repeating Cancel must return `ErrStaffSubstitutionNotFound`.
- Replacing the now-cancelled row must return `ErrStaffSubstitutionNotFound`.
- The fixture must still contain exactly two substitution rows for the timetable/date.
- The lifecycle audit count must remain exactly four; rejected repeats must not create audit events.

These assertions verify that repeated requests do not silently duplicate lifecycle transitions or audit records.

## Important limits

This batch does not yet prove:
- rollback after a forced failure in the replacement INSERT trigger or second audit INSERT;
- past-date Cancel/Replace rejection through the restricted runtime path;
- cross-tenant Cancel/Replace denial;
- approved-leave and V105 uncovered-period resolution in a replacement fixture.

Those remain separate follow-up cases; do not describe them as covered by this test.

## Validation

- Positive lifecycle test extension: `6c40ceae94b82abb69196c5416e2eefd1cb3f8b9`.
- Runtime direct-DML denial assertions: `0b5cb0665259b442272f193a38c66ea31b93e50f`.
- Assertions explicitly deny UPDATE of substitution reason/teacher fields, DELETE on substitutions, and UPDATE/DELETE/TRUNCATE on audit events. They execute against the runtime pool before the repository lifecycle calls.
- CI run `48727147764` executed migration-owner provisioning, migration login/owner separation, all migrations, runtime privilege audit, and protected-object ownership assertions successfully.
- The backend test step then failed at compile time: `replacementID` was referenced in the Create/Cancel/Replace fixture without being declared/seeded in that fixture. No repository lifecycle assertion executed in that run; `go vet` was skipped.
- Corrected the fixture to create a third replacement teacher and seed its teacher-subject assignment: commit `fb5a0a776d170bca780aef3ef81d679c335962e2`.
- The corrected commit still requires a fresh backend CI run. Do not mark the batch validated until the disposable runtime tests and `go vet` pass.
- No production grants or persistent database changes.
