# Staff Substitution History Date-Filter Pagination Supplement 79

> **Historical evidence note.** This supplement records a focused UI/query/export contract and the validation checkpoint available when it was written. The present browser CI result and release-gate state are maintained in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Pending, queued, cancelled or in-progress wording below is not the live dashboard.

## Purpose

Record the regression contract for changing the date range while viewing a later page of dated substitution history.

## Existing product behavior

- Dated substitution history is server-paginated at 50 records per page.
- The From date and To date controls update the server query and reset both substitution history and uncovered-decision history to page 1.
- The two history lists keep independent page state and independent server totals.
- If a server-side total shrinks after refresh or another data change, the workspace clamps an out-of-range page to the last valid page.

## Regression added

Added a Playwright scenario to `frontend/e2e/staff-management.spec.ts`:

`substitution history resets to the first page when its date range narrows`

The scenario:
1. Builds 51 dated substitution records within the current month.
2. Confirms the default date window shows 50 of 51 records.
3. Moves to page 2 and confirms record 51 is visible.
4. Narrows the From date to the third day of the same month, leaving only record 51 in scope.
5. Confirms the visible pagination returns to 1 of 1, the filtered record remains visible, the first 50 records are absent, and both pagination controls are disabled.
6. Verifies the API request carries the narrowed `from_date`, page 1 and page size 50.

The fixture derives its year and month from the school-local date helper rather than hard-coding a calendar month. It does not require database migrations or production behavior changes.

## Validation status

- Regression test added in commit `8d83ebc3`.
- Backend CI had passed on the preceding code head; this UI-only test addition still requires the latest frontend Playwright run.
- TypeScript/Vite build and Playwright results for the new head must be checked before treating the regression as verified.

## Scope boundary

This supplement adds acceptance coverage only. It does not change date-filter semantics, page size, server query shape, export behavior, or the separate uncovered-history pagination contract.
