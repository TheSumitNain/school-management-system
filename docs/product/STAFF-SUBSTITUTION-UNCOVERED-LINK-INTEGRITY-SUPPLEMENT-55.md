# Staff Substitution — V105 Uncovered Decision Link Integrity Supplement 55

> **Historical evidence note.** This supplement records a focused trigger/workflow test and the CI state available when it was written. The present backend CI result and overall release-gate state are maintained in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Historical pending, cancelled or passed workflow references below must not be treated as the current dashboard.

## Purpose

Prove that the V105 uncovered-period guard rejects a resolution that points to an otherwise active substitution for the wrong cover date. The check is intentionally exercised through the privileged integration setup connection so PostgreSQL reaches the trigger guard; it does not expand the API runtime role's privileges.

## Guard contract

When an uncovered-period decision transitions from `open` to `resolved`, V105 requires the referenced substitution to match all of the following:

- substitution ID equals `resolved_substitution_id`;
- school ID equals the uncovered decision's school;
- timetable entry equals the uncovered decision's timetable entry;
- cover date equals the uncovered decision's cover date;
- substitution status is `active`.

If no exact row matches, the trigger raises SQLSTATE `23514` and the attempted update is rejected.

## Integration proof

The restricted-runtime integration fixture first creates a real substitution for the timetable entry on **2027-01-04** and verifies that its corresponding uncovered decision is resolved automatically by the V105 AFTER INSERT resolver.

The test then creates a second uncovered decision for the same school and timetable entry on **2027-01-11**. It attempts to resolve that decision using the active substitution from **2027-01-04**.

Expected assertions:

1. The wrong-date link is rejected with SQLSTATE `23514`.
2. The second decision remains `open`.
3. `resolved_by_principal_id`, `resolved_at`, and `resolved_substitution_id` remain NULL.
4. Exactly one uncovered-decision lifecycle audit event remains: its original `staff.substitution.uncovered.marked` event. No `resolved` event is written.

Both dates are Mondays within the disposable 2026–27 Academic Year fixture, so the test isolates the substitution-link date mismatch rather than weekday or Academic Year validation.

## Security and scope

- Fixture INSERT, rejected trigger UPDATE, and postcondition reads use the privileged integration setup pool.
- The application workflow continues to run through the separate `school_runtime` pool.
- No production grants, runtime grants, migrations, or persistent database state are changed.
- The existing V105 trigger is tested as-is; no schema behavior is modified by this supplement.

## Validation status

- Test and documentation are committed on `feature/academic-assignment-lifecycle`.
- At this supplement's checkpoint, backend PostgreSQL integration and `go vet` validation were pending. Consult the current-status ledger for later full-suite evidence.
