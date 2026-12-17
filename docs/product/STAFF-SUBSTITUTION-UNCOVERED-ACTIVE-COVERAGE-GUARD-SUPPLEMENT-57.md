# Staff Substitution — V105 Active-Coverage Guard Supplement 57

> **Historical evidence note.** This supplement records a focused trigger/workflow test and the CI state available when it was written. The present backend CI result and overall release-gate state are maintained in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Historical pending, cancelled or passed workflow references below must not be treated as the current dashboard.

## Purpose

Prove that the uncovered-period workflow cannot record a lesson as uncovered when an active substitution already covers the exact same school, timetable entry, and date.

## Guard contract

On INSERT, the V105 trigger checks for an active `staff_substitutions` row matching:

- `school_id`;
- `timetable_entry_id`;
- `cover_date`;
- `status = 'active'`.

If such coverage exists, the trigger rejects the uncovered declaration with SQLSTATE `23505` and the active-substitution uniqueness constraint identifier. This protects the operational record from contradicting an already assigned substitute.

## Integration proof

The restricted-runtime integration fixture first creates a successful active substitution for its lesson on **2027-01-04** through the separate `school_runtime` pool. It then uses the privileged setup pool to attempt an uncovered-period INSERT for that exact lesson/date.

Expected assertions:

1. The INSERT is rejected by the V105 trigger with SQLSTATE `23505`.
2. No uncovered-period row is persisted for the attempted reason.
3. No `staff.substitution.uncovered.marked` audit event is emitted for the rejected declaration.

The test deliberately uses the privileged setup connection for this negative trigger probe. It verifies the database invariant directly rather than confusing the trigger behavior with missing runtime INSERT privileges.

## Security and scope

- Normal assignment creation continues through `school_runtime`.
- The negative INSERT and its postcondition reads use the privileged disposable integration fixture connection.
- No production or runtime grants are broadened.
- No migration or persistent database is changed.

## Validation status

- Test committed on `feature/academic-assignment-lifecycle`.
- At this supplement's checkpoint, backend PostgreSQL integration and `go vet` validation were pending. Consult the current-status ledger for later full-suite evidence.
