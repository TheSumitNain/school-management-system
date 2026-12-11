# Staff Substitution CSV Pagination Integrity — Supplement 82

## Contract

CSV export is all-or-nothing. It must not download when the paginated history response is inconsistent or incomplete.

The exporter validates:

- Every page reports the requested page number and page size.
- The total record count remains identical across all pages.
- Each page contains exactly the expected number of records, including the final partial page.
- Every record has a positive safe-integer ID and IDs are unique across the complete export.
- The collected record count equals the reported total before the download is created.

## Browser acceptance

The regression test `staff substitution CSV export rejects changing totals, duplicate records and incomplete pages` exercises three malformed second-page responses:

1. The reported total changes between page 1 and page 2.
2. The second page repeats a record ID from page 1.
3. The second page returns fewer records than the expected final-page count.

For every scenario, the test verifies a specific integrity error, the no-partial-CSV notification, absence of a download, and restoration of the Export button.

## Implementation boundary

These checks remain in the existing client export loop using the current paginated API. This supplement does not introduce a new endpoint, alter page size, or add extra background queries.

## Verification

- Browser regression added to `frontend/e2e/staff-management.spec.ts`.
- Main staff-substitution completion spec updated.
- Final Playwright and backend CI results must be checked against the latest branch head.
