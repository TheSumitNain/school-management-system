# Staff Substitution Staff Filter Pagination — Supplement 83

> **Historical evidence note.** This supplement records a focused UI/query/export contract and the validation checkpoint available when it was written. The present browser CI result and release-gate state are maintained in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Pending, queued, cancelled or in-progress wording below is not the live dashboard.

## Contract

Changing the selected staff member changes the dated history query scope and resets its page to 1. The from-date and to-date remain unchanged.

The resulting pagination controls and displayed range must use the filtered response total; records from the previous unfiltered page must not remain visible.

## Browser acceptance

The regression test `substitution history resets pagination when the staff filter narrows`:

1. Loads 51 history records and navigates to page 2.
2. Selects a staff member whose filtered history contains one record.
3. Verifies the next request uses page 1, the selected `staff_principal_id`, and the same date window.
4. Verifies the filtered record is shown, an unrelated record from the previous page is absent, and pagination reports one record with both navigation controls disabled.

## Implementation boundary

This is a client-side pagination reset and existing query-key behavior. It introduces no new endpoint, background request, or larger page size.

## Verification

- Playwright regression added to `frontend/e2e/staff-management.spec.ts`.
- Main staff-substitution completion spec updated.
- Confirm frontend CI on the final branch head before treating the regression as passing.
