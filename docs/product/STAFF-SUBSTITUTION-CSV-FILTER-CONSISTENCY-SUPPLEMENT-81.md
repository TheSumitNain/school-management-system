# Staff Substitution CSV Filter Consistency — Supplement 81

> **Historical evidence note.** This supplement records a focused UI/query/export contract and the validation checkpoint available when it was written. The present browser CI result and release-gate state are maintained in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Pending, queued, cancelled or in-progress wording below is not the live dashboard.

## Contract

The full-history CSV export must use the same selected history scope as the visible list:

- From date (`from_date`).
- To date (`to_date`).
- Selected staff principal (`staff_principal_id`).
- Existing stable page size of 50 and sequential page numbers.

Every page request in one export must carry the same filter values. A multi-page export must not silently broaden to the default date window or omit the selected staff member.

## Browser acceptance

The regression test `staff substitution CSV export preserves the selected date and staff filters across every page`:

1. Selects a single-day date range.
2. Selects a staff member from the staff filter.
3. Exports 51 matching records.
4. Verifies exactly two export requests (pages 1 and 2).
5. Verifies both requests retain the same `from_date`, `to_date`, `staff_principal_id` and `page_size=50`.
6. Confirms the CSV download completes.

This complements the existing all-record export, failed-later-page/no-partial-download, filter-lock and failure-restoration regressions.

## Implementation boundary

The export continues to call the existing paginated history API. No new endpoint, larger page size, database query, or client-side filter expansion is introduced.

## Verification

- Playwright regression added to `frontend/e2e/staff-management.spec.ts`.
- Main completion spec updated to make filter consistency explicit.
- CI status must be checked on the final branch head before claiming the browser suite passes.
