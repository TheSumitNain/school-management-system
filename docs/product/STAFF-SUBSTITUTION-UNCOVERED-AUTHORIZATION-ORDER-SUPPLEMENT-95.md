# Staff Substitution Uncovered Authorization-Order Correction — Supplement 95

**Date:** 2026-12-11  
**Branch:** `feature/academic-assignment-lifecycle`  
**Scope:** Ensure uncovered-period Mark and List follow the feature's authorization-before-input-validation contract.

## Finding

During the route/tenant authorization audit, the uncovered repository methods were found to validate workflow-specific inputs before resolving the caller's effective permission:

- `MarkStaffSubstitutionUncovered` checked timetable entry ID, date and reason before beginning its transaction and calling `staffSubstitutionAuthorize`.
- `ListStaffSubstitutionUncoveredPage` checked pagination bounds and date filters before authorization.

The operations still authorized before the actual INSERT/SELECT, and valid-input unauthorized tests already denied correctly. However, malformed input could receive a validation error before the permission gate, unlike the main substitution Create/Cancel/List paths. This was an authorization-order inconsistency, not a cross-tenant data leak.

## Correction

Both uncovered methods now:

1. Validate only repository/actor/school identity prerequisites needed to safely start the operation.
2. Begin the transaction and resolve the effective `staff.substitutions.manage` or `staff.substitutions.read` permission.
3. Validate workflow-specific IDs, dates, reason text or pagination only after authorization succeeds.
4. Perform no uncovered history INSERT/SELECT before the authorization gate.

The authorization-order integration test now checks unauthorized Mark and List calls with both valid and malformed workflow inputs. The malformed Mark case uses an invalid timetable entry ID, invalid date and empty reason; the malformed List case uses an invalid date range and invalid pagination. Both must return `ErrStaffSubstitutionAccessDenied`.

## Validation status

Code commits:
- Repository correction: `017e03e62e16dbdd59c82b602a25b5a531cb78b5`.
- Integration regression assertions: `f2aa33c6e483ecd972adbf09da9f93c3e5e9ea0f`.

These changes were committed to the feature branch. Latest-head backend CI must pass before this correction is counted as validated. No persistent grants, migrations, schema changes or deployment configuration were changed.

## Exit-gate effect

This closes the uncovered workflow authorization-order source gap once CI confirms it. It does not close the Staff Substitution release gate: the complete effective grant matrix, deployment provisioning review, non-cancelled frontend Playwright run and authenticated School Admin acceptance remain outstanding.