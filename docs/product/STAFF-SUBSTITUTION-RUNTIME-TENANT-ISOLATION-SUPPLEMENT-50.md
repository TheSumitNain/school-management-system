# Restricted Runtime Cancel/Replace Tenant Isolation (Supplement 50)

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
