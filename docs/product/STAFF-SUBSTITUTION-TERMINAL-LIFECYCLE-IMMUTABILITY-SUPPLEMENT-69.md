> **Current evidence boundary (12 Dec 2026):** The pending-CI sentence below is a historical checkpoint. The full backend Go/PostgreSQL integration suite and `go vet` passed in run [48936494113](https://github.com/TheSumitNain/school-management-system/actions/runs/48936494113) on docs checkpoint `0507a535`, with application source unchanged at `528df224`. This includes the cumulative integration suite; consult the current-status ledger for live release gates. The test's privileged SQL probes exercise trigger immutability, while application lifecycle operations use `school_runtime`; neither is production provisioning approval.

# Staff Substitution — Terminal Lifecycle Immutability Supplement 69

## Purpose

The application Cancel/Replace paths already reject repeated operations on cancelled rows. This supplement verifies that the underlying V60 database history guard independently prevents privileged SQL from resurrecting or deleting terminal history.

## Database contract

A substitution row is append-only:
- Initial state is `active`.
- The only permitted lifecycle transition is `active -> cancelled`.
- A cancelled row cannot transition back to active, even if cancellation metadata is cleared in the same UPDATE.
- A substitution history row cannot be deleted.

The V60 trigger must reject both prohibited mutations with SQLSTATE `23514`. This is distinct from the restricted runtime role's privilege-denial tests: these probes run through the privileged fixture connection and therefore reach the database trigger itself.

## Integration proof

After the real `school_runtime` workflow successfully creates, replaces and cancels a substitution, the integration test attempts:

1. UPDATE the cancelled replacement back to `active` while clearing `cancelled_by_principal_id` and `cancelled_at`.
2. DELETE the cancelled replacement row.

Both statements must be rejected by the V60 append-only trigger. The test then reads the row and verifies it remains `cancelled`. Existing lifecycle assertions continue to verify that repeated application Cancel/Replace attempts do not create additional audit events.

## Security and scope

- The probes use a disposable fixture row and privileged setup connection to test trigger enforcement rather than runtime ACLs.
- Normal Create/Replace/Cancel operations continue through the separate restricted `school_runtime` connection.
- No production grants or migration changes are made.

## Validation

The test and this supplement are committed on `feature/academic-assignment-lifecycle`. Backend PostgreSQL integration and `go vet` validation are pending the latest cumulative CI run.
