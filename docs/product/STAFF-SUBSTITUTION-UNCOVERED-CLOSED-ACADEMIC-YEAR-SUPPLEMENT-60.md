# Staff Substitution — V105 Closed Academic Year Guard Supplement 60

> **Historical evidence note.** This supplement records a focused trigger/workflow test and the CI state available when it was written. The present backend CI result and overall release-gate state are maintained in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Historical pending, cancelled or passed workflow references below must not be treated as the current dashboard.

## Purpose

Prove that an uncovered-period declaration is rejected when its cover date falls inside a closed Academic Year, even if the date matches the recurring lesson weekday and the year date range.

## Guard contract

V105 INSERT validation requires a matching `academic_years` row for the timetable entry's Academic Year and school, with:

- `status <> 'closed'`;
- `cover_date BETWEEN starts_on AND ends_on`.

A closed Academic Year fails the guard with SQLSTATE `23514`.

## Integration proof

The fixture uses a Monday timetable entry and **2027-01-04**, a Monday inside its 2026–27 Academic Year. The test temporarily changes only the disposable fixture Academic Year's status to `closed`, attempts the uncovered declaration, and then restores the status to `active`.

Expected assertions:

1. The V105 INSERT is rejected with SQLSTATE `23514`.
2. No uncovered-period row is persisted for the attempted reason.
3. No `staff.substitution.uncovered.marked` audit event is emitted.
4. The disposable Academic Year is restored to `active` before the remainder of the integration fixture runs.

This isolates the closed-year rule: the cover date is valid for the lesson weekday and lies within the Academic Year's date boundaries.

## Security and scope

- Only the disposable integration Academic Year is temporarily updated by the privileged setup connection.
- The rejected INSERT and verification queries use that same fixture connection to exercise V105 directly.
- The application workflow remains separately exercised through `school_runtime`.
- No production data, runtime grants, or migration definitions are changed.

## Validation status

- Test and documentation committed on `feature/academic-assignment-lifecycle`.
- At this supplement's checkpoint, backend PostgreSQL integration and `go vet` validation were pending. Consult the current-status ledger for later full-suite evidence.
