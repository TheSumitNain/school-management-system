# Restricted Runtime Historical Substitution Lifecycle Guard (Supplement 51)

**Date:** 2026-12-11  
**Batch:** 67  
**Status:** Integration assertions committed; backend CI validation pending.

## Scope

Extend the existing two-pool `school_runtime` Create/Cancel/Replace integration fixture with a historical-date guard proof. The test derives a previous Monday from the authenticated school's calendar date, then creates one trigger-validated historical substitution using the privileged setup connection.

The fixture uses the existing 2026–27 academic year and Monday timetable entry. It fails explicitly if the computed previous Monday falls outside that disposable academic year; it does not silently substitute a different date.

## Runtime assertions

The repository methods execute through the restricted `school_runtime` pool:

- `CancelStaffSubstitution` must return `ErrStaffSubstitutionNotCancellable`.
- `ReplaceStaffSubstitution` must return `ErrStaffSubstitutionNotCancellable`.

The privileged assertion pool verifies that both rejected requests leave the historical row `active` and write zero lifecycle audit events.

## Boundaries

- Fixture creation and assertions use the privileged test setup pool.
- Cancel and Replace calls use the restricted runtime pool and authenticated school calendar.
- The fixture remains in `school_management_test`; no production grants, migrations, or data changes.
- This test covers historical lifecycle rejection, not arbitrary date-range or academic-year eligibility.

## Validation

- Implementation commit: `17d21fa9b8a094d7b8c8c7733bedfa173d507b3a`.
- Backend CI must execute the runtime PostgreSQL test and `go vet` before this supplement can be marked validated.
