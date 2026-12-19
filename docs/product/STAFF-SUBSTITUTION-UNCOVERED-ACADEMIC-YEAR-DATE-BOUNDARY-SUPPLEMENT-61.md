# Staff Substitution — V105 Academic Year Date-Boundary Supplement 61

> **Historical evidence note.** This supplement records a focused trigger/workflow test and the CI state available when it was written. The present backend CI result and overall release-gate state are maintained in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Historical pending, cancelled or passed workflow references below must not be treated as the current dashboard.

## Purpose

Prove that an uncovered-period decision is rejected when the cover date matches the recurring lesson weekday but falls outside the Academic Year's inclusive date range.

## Guard contract

V105 INSERT validation requires the cover date to satisfy:

`academic_years.starts_on <= cover_date <= academic_years.ends_on`

The matching Academic Year must belong to the same school and must not be closed. A date outside the inclusive range is rejected with SQLSTATE `23514`.

## Integration proof

The fixture Academic Year is **2026-04-01 through 2027-03-31** and its recurring timetable entry is Monday. The test attempts an uncovered declaration for **2027-04-05**, which is also Monday but falls after the Academic Year end date.

Expected assertions:

1. The INSERT is rejected with SQLSTATE `23514`.
2. No uncovered-period row is persisted for the attempted declaration.
3. No `staff.substitution.uncovered.marked` audit event is emitted.

Using a Monday on both sides of the date boundary isolates Academic Year range validation from weekday validation.

## Security and scope

- The negative INSERT and verification queries use the privileged disposable integration setup pool to exercise V105.
- The fixture's Academic Year remains active; no persistent Academic Year data is changed.
- Normal application assignment creation remains tested through the separate `school_runtime` pool.
- No production/runtime grants or migration definitions are changed.

## Validation status

- Test and documentation committed on `feature/academic-assignment-lifecycle`.
- At this supplement's checkpoint, backend PostgreSQL integration and `go vet` validation were pending. Consult the current-status ledger for later full-suite evidence.
