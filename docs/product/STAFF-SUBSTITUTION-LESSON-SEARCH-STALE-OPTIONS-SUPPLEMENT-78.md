# Staff Substitution Lesson Search — Stale Option Guard (Supplement 78)

> **Historical evidence note.** This supplement records a focused candidate/lesson lookup contract and the validation checkpoint available when it was written. The present backend/browser CI result and release-gate state are maintained in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Pending or unverified wording below is not the live dashboard.

## Finding

The lesson search already used the shared 300 ms `useDebouncedValue` hook and queried the server with a bounded page size of 50. However, between a raw input change and the debounced query update, the previous query's lesson options remained enabled. A user could select an option from the prior search during that debounce window.

## Change

The workspace now derives `lessonSearchPending` from the raw and debounced search values.

While either the debounce or the resulting request is pending:

- The lesson selector is disabled, so options from the previous query cannot be selected.
- The lesson pagination controls are disabled.
- The helper text displays `Searching lessons…`.
- The stale no-results message is suppressed until the current query settles.

The search still uses the existing 300 ms debounce, server-side filtering, 50-row pagination and query-key isolation. No per-keystroke API calls were added.

## Regression coverage

The existing assignment Playwright flow now asserts that after entering a search term:

1. The lesson selector is disabled and the searching state is shown.
2. Exactly one debounced request is sent for the stable search value with `page_size=50`.
3. The selector becomes enabled after the latest query settles.

## Scope boundary

This is a UI stale-option guard, not a change to server-side lesson eligibility or candidate validation. Candidate request cancellation and candidate stale-result protection are covered separately in Supplement 77 and the dedicated abort Playwright test.

## Validation

Frontend TypeScript/build and the full Playwright suite must pass on the latest branch head before this supplement is marked validated.
