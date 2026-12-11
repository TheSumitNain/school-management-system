# Staff Substitution — V105 Lesson Weekday Guard Supplement 59

## Purpose

Prove that an uncovered-period decision cannot be created for a date that does not match the recurring timetable lesson's configured weekday.

## Guard contract

On INSERT, V105 derives the lesson context from the referenced timetable entry and compares the ISO weekday of `cover_date` with `timetable_entries.day_of_week`. A mismatch is rejected with SQLSTATE `23514`. The date must also belong to a non-closed Academic Year for the same school.

## Integration proof

The fixture timetable entry is configured for Monday. The integration test attempts to create an uncovered declaration for **2027-01-05 (Tuesday)**, which is within the fixture Academic Year but does not match the lesson weekday.

Expected assertions:

1. The INSERT is rejected with SQLSTATE `23514`.
2. No uncovered-period row is persisted for that lesson/date.
3. No `staff.substitution.uncovered.marked` audit event is emitted.

Keeping the date within the Academic Year isolates the weekday mismatch rather than testing an out-of-year condition.

## Security and scope

- The negative INSERT and verification queries use the privileged disposable integration setup pool to reach the V105 trigger.
- Normal application assignment creation remains tested through the separate `school_runtime` pool.
- No production/runtime grants, migration, or persistent database state are changed.

## Validation status

- Test and documentation committed on `feature/academic-assignment-lifecycle`.
- Backend PostgreSQL integration and `go vet` validation are pending CI.
