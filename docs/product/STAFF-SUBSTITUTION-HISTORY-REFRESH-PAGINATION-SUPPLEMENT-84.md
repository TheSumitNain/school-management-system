# Staff Substitution History Refresh Pagination — Supplement 84

## Contract

Manual refresh must reconcile the current page with the server's latest total. If the current page no longer exists, the workspace must move to the last valid page and fetch that page before presenting the refreshed result.

For a history total that shrinks from 51 to 50 while the user is on page 2, the workspace must recover to page 1, display records 1–50, and disable both pagination controls.

## Browser acceptance

The regression test `substitution history refresh recovers to the last valid page when the total shrinks`:

1. Loads 51 records and navigates to page 2.
2. Changes the mocked server total to 50 before triggering manual refresh.
3. Verifies the page-2 refresh response leads to a page-1 request.
4. Verifies the refreshed 50-record range, first-page data, absence of the removed 51st record, and disabled pagination controls.

## Implementation boundary

The existing query and pagination recovery effect remain responsible for the page correction. No new endpoint, polling, or background request is introduced.

## Verification

- Playwright regression added to `frontend/e2e/staff-management.spec.ts`.
- Main staff-substitution completion spec updated.
- Confirm frontend CI on the final branch head before treating this regression as passing.
