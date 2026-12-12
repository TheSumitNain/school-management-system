# Staff Substitution Candidate Cache — Supplement 88

> **Historical evidence note.** This supplement records a focused candidate/lesson lookup contract and the validation checkpoint available when it was written. The present backend/browser CI result and release-gate state are maintained in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Pending or unverified wording below is not the live dashboard.

## Avoid refetching a form that is immediately cleared

Successful create and replace flows clear the selected lesson, cover date and substitute after the mutation resolves. Immediately refetching the active eligible-candidate query in `onSuccess` starts a request for a form that is about to become inactive.

## Invalidation behavior

- Create: invalidate candidate query variants with `refetchType: none`. This marks cached availability stale without starting an immediate request.
- Replace: same stale-only invalidation; the replacement form is cleared after success.
- Cancel: invalidate with `refetchType: active`. The assignment form may remain open, so an active candidate list must refresh to show newly available teachers.
- Mark uncovered: do not invalidate candidate queries because teacher availability is unchanged.

All candidate queries retain `staleTime: 0`. If a user later selects the same lesson/date after create or replace, the stale cached query refetches when it becomes enabled. Server-side eligibility validation remains authoritative on every write.

## Browser acceptance

The assignment/replacement/cancellation workflow asserts:

- One candidate lookup for the initial lesson/date selection.
- A second lookup when replacement mode uses its distinct exclusion-aware query key.
- No extra candidate lookup after create, replace or cancel success.
- History lists still refresh exactly once per successful mutation.

## Validation

Confirm frontend CI and the targeted substitution workflow on the latest branch head before marking this acceptance check as passed.


## Request-count assertion clarification — 12 Dec 2026

The assignment/replacement/cancellation browser test now captures the lesson-options request count after the initial lesson has been selected. It asserts that successful create, replace and cancel mutations do not increase that settled count. Do not assert that the page's *total* lesson-options requests equal one: the page can legitimately issue initial/unfiltered reads before the debounced search. The separate assertion for the debounced Mathematics search remains exactly one request with `page_size=50`. The failing run [48957256715](https://github.com/TheSumitNain/school-management-system/actions/runs/48957256715) exposed this overly strict aggregate count (expected 1, observed 3); the corrected test requires a fresh successful frontend run before this browser gate can close.
