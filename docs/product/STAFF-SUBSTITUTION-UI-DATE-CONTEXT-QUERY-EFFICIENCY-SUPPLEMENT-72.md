# Staff Substitution — UI Date-Context and Query Efficiency Supplement 72

> **Historical evidence note.** This supplement records a focused UI/query lifecycle contract and the validation checkpoint available when it was written. The present browser CI result and release-gate state are maintained in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Pending, queued, cancelled or in-progress wording below is not the live dashboard.

## Findings

A review of `StaffSubstitutionWorkspace` found two UI/API consistency gaps:

1. When school timezone was unresolved, history status derivation returned `Active` for every non-cancelled row. The page warning already said date-derived status was unavailable, so the status label contradicted the warning.
2. The approved-leave lookup was enabled whenever a cover date was present, even if the selected recurring lesson did not occur on that weekday. Candidate lookup and form validation already rejected that date, so the leave request was an unnecessary API call.

## Corrections

- Non-cancelled history rows now display neutral `Unavailable` when no school-local today value exists. Explicitly cancelled rows remain `Cancelled` because that state comes from the persisted lifecycle, not date inference.
- Approved-leave requests are fetched only when a lesson is selected, the original teacher is known, a cover date exists, leave-read permission is present, and the selected date matches the recurring lesson weekday.
- Existing candidate lookup, assignment validation and date bounds remain unchanged.

## Regression coverage

- Playwright test covers timezone-unresolved history: it expects `Unavailable`, rejects a misleading `Active` label and confirms date-dependent Cancel actions are absent.
- Existing assignment workflow test records candidate and leave API requests: mismatched Tuesday for a Monday lesson must issue neither lookup; selecting a valid Monday must issue the lesson/date-scoped candidate lookup and exactly the narrow first-page leave lookup for the original teacher and exact date, capped at 50 rows.
- E2E helper supports an explicit timezone-configured fixture flag while preserving the existing default.

## Files

- `frontend/src/features/school-admin/components/StaffSubstitutionWorkspace.tsx`
- `frontend/e2e/staff-management.spec.ts`
- `docs/product/STAFF-SUBSTITUTION-PAGE-COMPLETION-SPEC.md`

## Validation

Implementation and regression tests are committed. Frontend TypeScript/build and Playwright, plus the cumulative backend PostgreSQL integration and `go vet`, remain subject to the latest CI run.
