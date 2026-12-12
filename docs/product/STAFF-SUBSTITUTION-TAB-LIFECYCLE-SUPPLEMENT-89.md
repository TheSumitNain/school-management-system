# Staff Substitution Tab Lifecycle — Supplement 89

> **Historical evidence note.** This supplement records a focused UI/query lifecycle contract and the validation checkpoint available when it was written. The present browser CI result and release-gate state are maintained in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Pending, queued, cancelled or in-progress wording below is not the live dashboard.

## State retention

The Staff Management page keeps the Substitutions workspace mounted after its first render. Navigating to another staff tab hides the workspace instead of unmounting it, preserving:

- Substitution history date range and staff filter.
- Substitution and uncovered-history page positions.
- In-progress form state and selected replacement/cancellation context.
- Debounced staff and lesson search inputs.

## Inactive query behavior

The workspace receives an explicit `active` state. While inactive, all substitution reads are disabled: timetable year, lesson options, eligible candidates, approved leave lookup, substitution history and uncovered history.

On tab exit, the workspace cancels in-flight requests for:

- The staff substitution query-key family.
- Debounced timetable lesson-option queries.
- Staff leave request queries scoped to the substitution form.
- The direct, paginated CSV export uses its own `AbortController`; leaving the tab aborts the active page request and suppresses an expected abort error toast. No partial CSV is downloaded.

Returning to the tab reuses fresh cached data within the configured query stale windows. Stale data is revalidated by the normal query lifecycle; no background polling or hidden-tab refresh is introduced.

## Browser acceptance

The Playwright tab-retention scenario selects a staff filter and date boundary, navigates to page 2, switches to Overview, and returns to Substitutions. It asserts that both filters and the selected history page remain active, the page-2 record remains visible, and no extra substitution-history request is issued during tab exit or immediate return. A second browser scenario holds the export's page-2 request, leaves the tab, and verifies that the request is aborted, no download occurs, and export controls recover when the tab is reopened.

## Validation

Frontend CI must pass on the latest branch head, including the new tab lifecycle regression. This supplement records the expected behavior and does not independently assert CI success.
