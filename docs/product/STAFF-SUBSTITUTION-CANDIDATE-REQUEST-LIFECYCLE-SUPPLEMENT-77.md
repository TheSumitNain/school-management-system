# Staff Substitution Candidate Request Lifecycle — Supplement 77

> **Historical evidence note.** This supplement records a focused candidate/lesson lookup contract and the validation checkpoint available when it was written. The present backend/browser CI result and release-gate state are maintained in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Pending or unverified wording below is not the live dashboard.

## Scope

This audit follows eligible-candidate reads from the React Query key to the browser fetch. It focuses on avoiding obsolete requests and preventing a response for an earlier lesson/date/replacement target from becoming the current selection source.

## Verified implementation

- The candidate query key contains the timetable entry ID, cover date and excluded substitution ID.
- The query is enabled only for a positive timetable entry ID and non-empty cover date; the workspace adds permission, selected-lesson and weekday eligibility gates.
- Candidate queries use `staleTime: 0` and `retry: false`, so an availability refresh is not hidden behind a freshness window or automatic retry.
- The query function receives React Query's `signal` and forwards it to `getStaffSubstitutionCandidates`.
- The API function accepts an optional `AbortSignal` and passes it to the shared `api` request.
- The shared API helper passes `RequestInit.signal` through to browser `fetch`; an aborted fetch rejects rather than returning a successful candidate payload.
- Lesson/date/exclusion changes produce a distinct query key. The replacement flow retains the source substitution exclusion ID when refreshing after a 409 conflict.

## Mutation safety

Candidate reads are advisory. Both create and replace handlers refresh eligibility before confirmation, and the backend/database still revalidate availability during the write transaction. The 409 recovery path clears a candidate that is absent from the refreshed eligible list. No client-side request-cancellation behavior replaces server-side validation.

## Regression coverage already present

- Debounced server-side lesson search and bounded 50-row pagination.
- Candidate lookup for the selected lesson/date.
- Create-flow stale-candidate conflict and reselect behavior.
- Replacement-flow stale-candidate conflict, preserved source cover, and exclusion-aware refresh (Supplement 76).
- Backend invalid query parameter validation and replacement exclusion forwarding (Supplement 75).

## Dedicated abort regression added

A Playwright test now holds the first eligible-candidate response open, changes the selected cover date from 2027-01-04 to 2027-01-11 for the same Monday lesson, and verifies:

- A second candidate request is issued with the new date.
- The first browser request fails with `net::ERR_ABORTED`, proving the query cancellation reaches the underlying fetch.
- The current date's candidate is displayed and selectable.
- The stale candidate from the obsolete response is not displayed.

The test is in `frontend/e2e/staff-management.spec.ts` as `staff substitution aborts obsolete candidate requests when the cover date changes`. CI validation is pending; this document does not claim the test has passed until the latest Playwright run completes.
