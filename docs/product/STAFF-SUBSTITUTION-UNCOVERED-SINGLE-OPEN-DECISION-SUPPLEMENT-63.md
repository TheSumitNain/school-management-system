# Staff Substitution — V105 Single Open Decision Per Lesson/Date Supplement 63

> **Historical evidence note.** This supplement records a focused trigger/workflow test and the CI state available when it was written. The present backend CI result and overall release-gate state are maintained in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Historical pending, cancelled or passed workflow references below must not be treated as the current dashboard.

## Purpose

Prove that the database permits at most one open uncovered-period decision for a given school, timetable entry, and cover date.

## Database contract

V105 creates the partial unique index:

`ux_staff_substitution_uncovered_open_lesson_date`

on `(school_id, timetable_entry_id, cover_date)` for rows whose status is `open`. Resolved history remains retained and does not block a later open decision for a future lifecycle, while concurrent or repeated open declarations for the same lesson/date cannot coexist.

## Integration proof

The fixture creates an open uncovered decision for the timetable entry on **2027-01-11**. A separate wrong-date resolution probe is rejected, leaving that first decision open. The test then attempts a second open INSERT for the same school, timetable entry, and date, with a different reason.

Expected assertions:

1. The duplicate INSERT fails with SQLSTATE `23505`.
2. Exactly one open decision remains for the lesson/date.
3. No `staff.substitution.uncovered.marked` audit event is written for the rejected duplicate.

This tests the partial unique index after the V105 INSERT guard has accepted the valid weekday, Academic Year, and open lifecycle values.

## Security and scope

- Both fixture INSERT attempts and verification reads use the privileged disposable integration setup pool.
- The test does not change the index or runtime privileges.
- The normal assignment creation and resolver path remains exercised through `school_runtime`.
- No production database or migration is modified.

## Validation status

- Test and documentation committed on `feature/academic-assignment-lifecycle`.
- At this supplement's checkpoint, backend PostgreSQL integration and `go vet` validation were pending. Consult the current-status ledger for later full-suite evidence.
