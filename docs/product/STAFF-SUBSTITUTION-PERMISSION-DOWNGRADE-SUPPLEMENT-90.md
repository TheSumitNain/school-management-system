# Staff Substitution Permission-Downgrade Request Lifecycle — Supplement 90

> **Historical evidence note.** This supplement records a focused authorization/tenant-security scenario and the evidence checkpoint available when it was written. Current backend CI and release-gate decisions are maintained in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Dated pending-validation wording below must not be treated as the live dashboard.

## Context

The Substitutions workspace remains mounted while another staff tab is active so that its filters and form state survive tab navigation. The workspace can therefore remain mounted while its permission props change. React Query's `enabled: false` prevents new automatic fetches, but is not used as a substitute for explicitly cancelling an already-running request.

## Cancellation contract

When the workspace is active and its permissions change:

- Removing `staff.substitutions.read` cancels substitution history and uncovered-history reads.
- Removing `staff.substitutions.manage` cancels timetable-year, lesson-options, eligible-candidate and selected-teacher leave reads.
- Removing `timetable.read` cancels timetable-year, lesson-options and eligible-candidate reads.
- Removing `staff.leave.read` cancels the selected-teacher leave lookup.

When the workspace becomes inactive, the existing broader tab-exit cancellation remains in force and the direct CSV export's AbortController is aborted.

These cancellations do not replace server-side authorization. Every mutation remains subject to the API's current permission checks. The UI also clears management-only selections when the relevant permissions are withdrawn.

## Cache and data handling

The query keys are scoped to the substitution feature or the leave-request list family. Cancelling a query does not delete its cached result. The current permission-gated UI must not render data from a scope for which the permission is absent; a later authorized visit may reuse cached data according to the normal stale-time policy and must revalidate stale entries.

## Verification notes

- Existing query hooks consume AbortSignal for timetable-year, lesson-options, candidate, history, uncovered and leave reads.
- Existing Playwright coverage exercises read-only substitution history and tab-exit cancellation.
- The permission-downgrade cancellation effect is implemented in the retained workspace. The current browser harness supplies a fixed permission set for a signed-in page; it does not simulate an in-session server permission revocation. That transition remains an explicit follow-up acceptance case rather than being reported as browser-tested here.
- Latest frontend CI must complete on the resulting branch head before this change is considered validated.
