# Staff Substitution — V105 Open-First Lifecycle Supplement 58

> **Historical implementation / validation note.** The status statements in this supplement describe the evidence available when this batch was recorded; they are not the live CI or release-gate dashboard. The current source SHA, latest backend result and remaining release gates are maintained in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Do not interpret an old “pending CI” statement below as the present result.

## Purpose

Prove that an uncovered-period decision cannot be inserted directly in the `resolved` state. Every declaration must enter the lifecycle as `open` and can become `resolved` only through the guarded one-time transition.

## Guard contract

The V105 INSERT trigger populates the timetable and snapshot context, validates the lesson date and Academic Year, and then requires:

- `status = 'open'`;
- `resolved_by_principal_id IS NULL`;
- `resolved_at IS NULL`;
- `resolved_substitution_id IS NULL`.

An attempted pre-resolved INSERT is rejected with SQLSTATE `23514`. This is separate from the table-level consistency CHECK: the trigger explicitly enforces the lifecycle entry point.

## Integration proof

After creating a valid active substitution for the fixture lesson, the restricted-runtime integration test attempts a privileged fixture INSERT with `status='resolved'`, a resolver, a resolution timestamp, and the existing active substitution ID.

Expected assertions:

1. V105 rejects the INSERT with SQLSTATE `23514`.
2. No pre-resolved uncovered-period row is persisted.
3. No `staff.substitution.uncovered.marked` audit event is emitted.

The fixture uses valid school, timetable, date, recorder, and substitution references so the assertion reaches the open-first lifecycle guard.

## Security and scope

- The negative INSERT and verification queries use the privileged disposable integration setup pool to exercise the trigger directly.
- Successful application assignment creation remains exercised through the separate `school_runtime` connection.
- No production grants, runtime grants, migration, or persistent database state are changed.

## Validation status

- Test and documentation committed on `feature/academic-assignment-lifecycle`.
- At this supplement's checkpoint, backend PostgreSQL integration and `go vet` validation were pending CI. Consult the current-status ledger for later full-suite evidence.
