# Restricted Runtime Cancel/Replace Tenant Isolation (Supplement 50)

> **Runtime privilege evidence reconciliation (12 Dec 2026):** This supplement's dated CI status, pending-work list and grant statements are a historical checkpoint, not the current release decision. The current backend evidence is run [48932310680](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310680), PASS on application source head `528df2243cd37527968cf2b6a549af0f35ecda76`, including the full Go/PostgreSQL integration suite and `go vet`. For the consolidated operation-by-operation disposable-fixture privilege boundary, use [Supplement 99](STAFF-SUBSTITUTION-OPERATION-GRANT-MATRIX-SUPPLEMENT-99.md); current CI and release gates remain in the [current-status ledger](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Do not use this historical note as a production grant instruction or independent proof that every scenario in this supplement has been separately re-certified.


**Date:** 2026-12-11  
**Batch:** 66  
**Status:** Test implementation committed; backend CI validation pending.

## Scope

Extend the restricted `school_runtime` Create/Cancel/Replace integration fixture with cross-tenant denial checks. The fixture creates a second disposable school using the privileged setup connection, then attempts to cancel and replace the first school's newly created substitution while supplying the second school's ID.

## Expected behaviour

Both repository calls must return `ErrStaffSubstitutionAccessDenied` before changing the source tenant's substitution:

- `CancelStaffSubstitution(actor, otherSchoolID, sourceSubstitutionID)`
- `ReplaceStaffSubstitution(actor, otherSchoolID, sourceSubstitutionID, replacementTeacherID, ...)`

The privileged assertion pool then verifies:

- The source substitution remains `active`.
- Its original assignment audit count remains exactly one.
- No cross-tenant lifecycle audit event is written.

## Execution boundary

- The two lifecycle calls execute through the separate `school_runtime` pool.
- The second-school fixture and assertions use the privileged setup pool only.
- The test creates no persistent grant or migration and does not touch production data.

## Validation

- Implementation commit: `faf9f8c2e791532435766e48355d5f3e53851ee8`.
- Backend CI is required to prove the new assertions against PostgreSQL. Do not mark this supplement validated until the runtime integration test and `go vet` pass.
