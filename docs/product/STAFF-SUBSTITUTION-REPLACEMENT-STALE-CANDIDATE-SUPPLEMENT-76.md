# Staff Substitution Replacement Stale-Candidate Recovery — Supplement 76

> **Historical evidence note.** This supplement records a focused candidate/lesson lookup contract and the validation checkpoint available when it was written. The present backend/browser CI result and release-gate state are maintained in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Pending or unverified wording below is not the live dashboard.

## Scope

This supplement records the UI regression contract when a substitute becomes unavailable after the administrator has selected a candidate for an existing cover replacement.

## Scenario

1. An active cover is listed with its original lesson, date, original teacher and current substitute.
2. The administrator starts replacement for that exact cover.
3. The candidate lookup includes the source cover's `exclude_substitution_id`, so the current cover does not conflict with its own replacement candidate check.
4. A candidate is returned and selected; the replacement confirmation identifies both the outgoing and proposed substitute.
5. The replacement endpoint returns HTTP 409 because availability changed after the candidate read.
6. The UI refreshes the same exclusion-aware candidate query.
7. When the selected candidate is absent from the refreshed result, the UI clears that selection, closes the confirmation, and explains that an updated eligible substitute must be selected.
8. The original active cover remains visible and unchanged; no replacement row is fabricated in the client.

## Regression coverage

The Playwright test `staff substitution replacement clears a stale candidate after an availability race` verifies:

- the candidate request is scoped to the exact timetable entry, cover date and excluded source substitution;
- the replacement write is attempted only once;
- the conflict triggers a second candidate read with the same exclusion ID;
- the stale candidate selection is cleared and the replacement confirmation closes;
- the original cover remains Scheduled with its original substitute and no replacement record is added.

The existing create-flow stale-candidate test remains separate. The normal successful replacement confirmation and cancellation-history workflow also remains covered.

## Data and transaction boundary

The browser recovery is a usability safeguard, not an eligibility authority. The replacement service and database transaction remain responsible for locking the source cover and revalidating the proposed substitute. A conflict must leave the source cover active; the UI must not optimistically cancel it.

## Validation status

The test and specification update are committed. Frontend TypeScript/build and the complete Playwright browser acceptance suite must pass on the resulting branch head before this supplement is marked validated.
