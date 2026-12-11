# Staff Substitution Candidate Request Lifecycle — Supplement 77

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

## Remaining test gap

The current code path forwards `AbortSignal`, but the existing Playwright suite does not yet explicitly hold an eligible-candidate response open, change the lesson/date/exclusion key, and assert that the obsolete request is aborted and cannot affect the new selection. This is a distinct transport-lifecycle test, not a missing production cancellation implementation.

## Validation

This supplement is an implementation audit and acceptance-contract clarification. It does not claim a new abort-specific browser test has passed. Frontend TypeScript/build and Playwright CI status must be checked against the latest branch head.
