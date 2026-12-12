# Staff Substitution Candidate Query Validation — Supplement 75

> **Historical evidence note.** This supplement records a focused candidate/lesson lookup contract and the validation checkpoint available when it was written. The present backend/browser CI result and release-gate state are maintained in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Pending or unverified wording below is not the live dashboard.

## Scope

The eligible-substitute lookup is a read-only query scoped to the authenticated actor and school. Its required inputs are a positive timetable entry ID and a non-empty cover date. Replacement lookups may optionally exclude the current substitution from candidate-conflict calculations.

## Handler contract

- Missing or non-numeric timetable entry IDs return HTTP 400.
- Non-positive timetable entry IDs return HTTP 400.
- Missing cover date returns HTTP 400.
- A non-numeric or negative `exclude_substitution_id` returns HTTP 400.
- Valid requests pass the authenticated principal ID, school ID, timetable entry ID, cover date, and optional exclusion ID to the candidate service.
- Empty candidate results are serialized as an empty JSON array, not null.

## Regression coverage

The handler test covers successful candidate results, empty results, replacement exclusion forwarding, missing/invalid/non-positive timetable entry IDs, missing cover date, and invalid/negative exclusion IDs.

This is request-shape validation only. Eligibility, timetable conflicts, leave, employment, tenant isolation, and workload calculations remain service/repository responsibilities; this supplement does not replace those checks.

## Validation status

The new handler cases are committed. The current backend CI run must complete before this supplement can be marked fully validated.
