# Staff Substitution — Employment-Period Update Guard Supplement 67

> **Historical implementation / validation note.** The status statements in this supplement describe the evidence available when this batch was recorded; they are not the live CI or release-gate dashboard. The current source SHA, latest backend result and remaining release gates are maintained in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Do not interpret an old “pending CI” statement below as the present result.

## Gap closed

V106 validated the original teacher's and substitute teacher's employment end dates when a substitution was inserted. That alone did not prevent a later edit to `staff_profiles.joining_date` or `employment_end_date` from making an already-active substitution invalid.

V109 adds the inverse database guard on staff-profile date updates.

## V109 contract

Before updating either employment boundary, the trigger checks active substitution history for that staff principal in the same school. It rejects the update when any active cover date would become:

- earlier than the new joining date; or
- later than the new inclusive employment end date.

The trigger raises SQLSTATE `23514` with the exact stable constraint name `staff_principal_active_substitutions_check`, preserving the repository's `ErrStaffProfileHasActiveSubstitutions` error mapping. The integration helper asserts both SQLSTATE and constraint name, so a different profile CHECK failure cannot accidentally satisfy this test.

The trigger function is owned by `school_owner`, runs as SECURITY DEFINER with fixed `search_path=pg_catalog,public`, and has PUBLIC execution revoked. The staff-profile UPDATE itself obtains the row lock before the trigger runs. V106 takes `FOR SHARE` on both teacher profiles during substitution creation, so the competing operations serialize: whichever obtains the profile row lock first commits before the other evaluates the final employment period.

## Integration proof

The restricted-runtime fixture creates a valid active substitution on **2027-01-04**, with both teachers' inclusive employment end dates set to that date.

For each teacher independently, the privileged fixture connection then attempts:

1. Shorten the employment end date to **2027-01-03**.
2. Move the joining date to **2027-01-05**.

Both updates must be rejected with SQLSTATE `23514`. The test verifies the original final working date remains **2027-01-04** after both attempts. It also calls the real `UserRepository.UpdateStaffProfile` path for the substitute teacher and verifies the database constraint is mapped to `ErrStaffProfileHasActiveSubstitutions` rather than leaking a raw PostgreSQL error. The test snapshots `staff.profile.updated` audit count before and after the rejected repository update and proves the failed transaction writes no profile audit. Existing V106 Create tests prove that dates after either teacher's end date are rejected and equality is accepted.

## Migration and rollback

- Up: `000109_guard_active_substitution_employment_period_updates.up.sql`
- Down: `000109_guard_active_substitution_employment_period_updates.down.sql`

V109 asserts the migration owner, trigger installation, SECURITY DEFINER status, owner identity, and fixed search path. The down migration removes only the V109 trigger and function.

## Scope and validation

- The normal substitution Create path still runs through `school_runtime`.
- Only disposable fixture profiles are changed in negative trigger probes. Test setup keeps `employment_end_date` and `employment_end_reason` paired to satisfy V81's existing profile consistency CHECK.
- No broad runtime UPDATE privilege is added.
- The restricted-runtime integration also verifies `school_runtime` has no direct EXECUTE privilege on the V109 trigger-only SECURITY DEFINER function; trigger invocation remains database-controlled.
- `backend/scripts/assert_migration_object_ownership.sql` now includes the V109 function in the protected-function owner/SECURITY DEFINER audit; the runtime integration additionally checks its fixed search path.
- The staff handler maps the repository conflict to HTTP 409 (`staff_has_active_substitutions`) with actionable wording covering both employment-date changes and inactivation; a handler test exercises the employment-date response.
- At this supplement's checkpoint, backend PostgreSQL integration, migration chain, runtime privilege audit, protected-object ownership checks, and `go vet` validation were pending CI for this batch. Consult the current-status ledger for later full-suite evidence.


## Create/update serialization

The profile-update guard is safe against a concurrent substitution INSERT because V60's INSERT trigger takes compatible `FOR SHARE` locks on the original and substitute `staff_profiles` rows (V92). A profile UPDATE holds a conflicting row lock before its V109 BEFORE UPDATE trigger checks active substitution rows. Therefore:
- Create-first: the profile edit waits, then V109 observes the committed active cover and rejects an incompatible employment-period change.
- Profile-edit-first: Create waits at V60, then V106/V110 validate the committed employment dates and reject an out-of-range cover.

V109's existence check is therefore performed while the profile row is already protected by the UPDATE row lock; it does not depend on a best-effort application-level precheck.


## Repository probe fixture correction

The first full PostgreSQL run reached the repository profile upsert but the fixture's requested end date (2027-01-03) was earlier than its joining date (2027-01-04). PostgreSQL correctly rejected the row at `staff_profiles_employment_date_range_check` before the test could assert V109's domain error mapping. The repository probe now explicitly uses a valid earlier joining date (2026-04-01), leaving only the active-substitution boundary violated. The test continues to require `ErrStaffProfileHasActiveSubstitutions` and unchanged audit count; no assertion was weakened.
