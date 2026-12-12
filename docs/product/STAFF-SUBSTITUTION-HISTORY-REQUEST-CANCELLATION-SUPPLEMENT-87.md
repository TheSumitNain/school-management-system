# Staff Substitution History Request Cancellation — Supplement 87

> **Historical evidence note.** This supplement records a focused UI/query lifecycle contract and the validation checkpoint available when it was written. The present browser CI result and release-gate state are maintained in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Pending, queued, cancelled or in-progress wording below is not the live dashboard.

## Goal

Changing a date filter while a later history page is still loading must cancel the obsolete request. A late response for the old filter/page must not appear in the new result.

## Query cancellation contract

- Substitution history query functions pass TanStack Query's `AbortSignal` into `getStaffSubstitutions` and the shared API transport.
- Uncovered-history query functions pass the same signal into `getStaffSubstitutionUncoveredPeriods` and the shared API transport.
- When date filters change, the query key changes and the inactive old query's in-flight fetch is cancelled because the query function consumes the signal.
- The new filter starts at page 1; rows and pagination must describe only that filter.

## Browser regression coverage

Two Playwright tests now hold page-2 responses pending, change the date filter, and assert:

1. The new page-1 result is rendered with the new date filter.
2. The old page-2 request emits a request-failed/aborted event.
3. The old page-2 record is absent from the new result.
4. Pagination shows the new result's total and disables Previous/Next when only one row remains.

Covered endpoints:

- `/school/staff-substitutions`
- `/school/staff-substitutions/uncovered`

## Validation

Run the two targeted staff-management Playwright tests and confirm frontend CI on the latest branch head. This supplement records acceptance requirements, not a claim that the current CI has passed.
