# Staff Substitution History Refresh Count — Supplement 86

> **Historical evidence note.** This supplement records a focused UI/query/export contract and the validation checkpoint available when it was written. The present browser CI result and release-gate state are maintained in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Pending, queued, cancelled or in-progress wording below is not the live dashboard.

## Purpose

Verify that mutation invalidation refreshes the active history lists once, without duplicate page requests or unrelated lookup refetches.

## Browser acceptance coverage

The assignment/replacement/cancellation workflow records requests to:

- `/school/staff-substitutions` for substitution history.
- `/school/staff-substitutions/uncovered` for uncovered-decision history.
- `/school/timetable/substitution-lesson-options` for lesson lookup.
- `/school/timetable/current-year` for timetable-year metadata.

After the selected date-filter queries have settled, create, replace and cancel each assert exactly one additional request to each active history list. The same flow asserts lesson-option and timetable-year request counts remain unchanged.

The uncovered-decision workflow separately asserts that marking a period uncovered does not refetch lesson options, timetable-year metadata or eligible candidates.

## Expected behavior

- Query keys remain filter/page-specific; invalidating a history prefix refreshes only active observers in that query group.
- A mutation must not issue duplicate active-page history reads when the page remains valid.
- When a total shrink makes the current page invalid, the existing page-recovery behavior is a separate, expected request for the corrected page.
- Manual refresh is disabled while the corresponding list is already fetching.

## Validation

Run the targeted staff-management Playwright test covering substitution assignment, replacement, cancellation and audit refresh. Confirm the latest branch-head frontend CI before marking this acceptance coverage as passed.
