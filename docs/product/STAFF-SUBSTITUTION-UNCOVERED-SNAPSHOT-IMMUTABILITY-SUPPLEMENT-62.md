# Staff Substitution — V105 Timetable Snapshot Immutability Supplement 62

## Purpose

Prove that the timetable context captured when an uncovered-period decision is recorded cannot be rewritten during or after its lifecycle transition.

## Guard contract

The V105 UPDATE guard permits only the one-time `open` to `resolved` transition. It compares the original and new values of the timetable snapshot fields, including:

- class, section, subject, and original teacher names;
- period number and name;
- period start and end times;
- room snapshot.

Any attempted snapshot mutation is rejected with SQLSTATE `23514`.

## Integration proof

After the runtime assignment has resolved the uncovered decision, the privileged fixture connection attempts one UPDATE that changes every snapshot field together. The test expects SQLSTATE `23514`, then reads back all stored snapshot values and verifies they still match the original timetable fixture:

- fixture class and section;
- fixture subject and original teacher;
- period 1 and its name;
- 09:00–09:40 time range;
- Runtime Room.

The existing reason, lifecycle-transition, delete, and audit immutability assertions remain in place.

## Security and scope

- The negative UPDATE and verification read use the privileged disposable integration setup pool to reach the V105 trigger guard.
- No runtime UPDATE privilege is added.
- Normal assignment creation and uncovered-period resolution continue to be exercised through the separate `school_runtime` pool.
- No production grants, migration, or persistent database state are changed.

## Validation status

- Test and documentation committed on `feature/academic-assignment-lifecycle`.
- Backend PostgreSQL integration and `go vet` validation are pending CI.
