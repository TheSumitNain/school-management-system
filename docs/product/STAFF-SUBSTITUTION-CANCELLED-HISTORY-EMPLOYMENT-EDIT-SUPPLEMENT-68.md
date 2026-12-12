# Staff Substitution — Cancelled-History Employment Edit Boundary Supplement 68

> **Historical evidence note.** This supplement records a focused employment/leave guard scenario and the validation state available when it was written. The current backend CI result and release-gate state are maintained in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Do not interpret dated pending-CI wording below as the current dashboard.

## Purpose

V109 must protect active coverage without permanently freezing staff employment dates because of completed substitution history.

## Contract

- If an active substitution would fall outside a proposed joining/final-working-date period, reject the profile update with SQLSTATE `23514`.
- Once the substitution has been cancelled or replaced, it is no longer an active coverage obligation. Employment dates may then be updated, subject to the ordinary staff-profile validations and other independent constraints.

## Integration proof

The restricted-runtime lifecycle fixture first creates, replaces, and cancels valid substitutions through `school_runtime`. After the replacement row is confirmed as `cancelled`, the privileged fixture connection shortens the original teacher's and substitute teacher's employment end dates from **2027-01-04** to **2027-01-03**. Both updates must succeed. The test restores the dates to **2027-01-04** before continuing with the remaining historical and tenant-isolation probes.

The test also adds `guard_v109_staff_substitution_employment_period_update` to the runtime trigger-function inventory, so the common ownership, SECURITY DEFINER, and fixed-search-path assertions cover V109 alongside V60/V105/V106/V107.
The migration-owner CI audit in `backend/scripts/assert_migration_object_ownership.sql` now independently checks that V109 is owned by `school_owner` and remains SECURITY DEFINER.

## Security and scope

- The negative active-cover probes and positive cancelled-history probes use disposable fixture profiles and the privileged setup connection.
- Application Create/Replace/Cancel operations continue to use the separate restricted `school_runtime` connection.
- Runtime receives no direct EXECUTE privilege on the V109 function and no new broad UPDATE grant.
- No production data is changed.

## Validation

Implementation and documentation are committed on `feature/academic-assignment-lifecycle`. Full backend PostgreSQL integration and `go vet` validation are pending the latest cumulative CI run.
