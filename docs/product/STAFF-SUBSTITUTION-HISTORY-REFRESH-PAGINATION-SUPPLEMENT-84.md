# Staff Substitution History Refresh Pagination — Supplement 84

> **Historical evidence note.** This supplement records a focused UI/query/export contract and the validation checkpoint available when it was written. The present browser CI result and release-gate state are maintained in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Pending, queued, cancelled or in-progress wording below is not the live dashboard.

## Contract

Manual refresh must reconcile the current page with the server's latest total. If the current page no longer exists, the workspace must move to the last valid page and fetch that page before presenting the refreshed result. While page recovery is pending, suppress the out-of-range rows, empty-state message and pagination range; show a neutral updating status instead. Apply the same guard to substitution history and uncovered-decision history.

For a history total that shrinks from 51 to 50 while the user is on page 2, the workspace must recover to page 1, display records 1–50, and disable both pagination controls.

## Browser acceptance

The regression test `substitution history refresh recovers to the last valid page when the total shrinks`:

1. Loads 51 records and navigates to page 2.
2. Changes the mocked server total to 50 before triggering manual refresh.
3. Verifies the page-2 refresh response leads to a page-1 request.
4. Verifies the refreshed 50-record range, first-page data, absence of the removed 51st record, and disabled pagination controls.

## Implementation boundary

The existing query and pagination recovery effect remain responsible for the page correction. Invalidate only the exact corrected page query key; do not invalidate unrelated lesson-option, candidate, timetable-year, or other history queries. No new endpoint, polling, or background request is introduced.

## Verification

- Playwright regression added to `frontend/e2e/staff-management.spec.ts`.
- The workspace derives out-of-range state from the latest pagination total and suppresses stale rows/empty states/pagination while its page correction runs, for both history lists.
- Recovery invalidates only the exact target page query key, preserving unrelated cached substitution data.
- Main staff-substitution completion spec updated.
- Confirm frontend CI on the final branch head before treating this regression as passing.
