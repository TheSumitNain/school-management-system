# Staff Substitution — Joining-Date Database Guard Supplement 70

> **Historical evidence note.** This supplement records a focused employment/leave guard scenario and the validation state available when it was written. The current backend CI result and release-gate state are maintained in [STAFF-SUBSTITUTION-CURRENT-STATUS.md](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Do not interpret dated pending-CI wording below as the current dashboard.

## Gap identified

Candidate discovery filters teachers by joining date, but the Create repository path does not independently re-run that candidate query. V60 validates active employment and teacher eligibility; V106 validates the inclusive employment end date. Neither protects the lower bound of the employment period at the database boundary.

A stale candidate response or direct API call must not create cover before either teacher has joined.

## V110 database contract

Migration `000110_guard_staff_substitution_joining_date` adds a `BEFORE INSERT OR UPDATE` guard on `staff_substitutions`:
- Locks both relevant `staff_profiles` rows in principal-ID order using `FOR SHARE`, matching the employment-date serialization protocol.
- Rejects a cover date earlier than the original teacher's joining date.
- Rejects a cover date earlier than the substitute teacher's joining date.
- Raises SQLSTATE `23514` with constraint `staff_substitution_joining_date_check`.
- Uses a fixed `search_path=pg_catalog,public`, SECURITY DEFINER ownership by `school_owner`, and revoked PUBLIC execution. The runtime login has no direct EXECUTE privilege.

The existing V106 final-working-date upper bound remains inclusive. Together the database guards enforce the full employment interval at substitution creation.


## Concurrency boundary with employment-period edits

The write ordering is protected by the existing V60 trigger, not by relying on application timing:

- A substitution INSERT reaches V60, which takes compatible `FOR SHARE` locks on the original and substitute `staff_profiles` rows before accepting their active employment state.
- A staff-profile UPDATE obtains its row lock before the V109 BEFORE UPDATE trigger checks active substitutions.
- If Create owns the profile lock first, the profile edit waits; after Create commits, V109 sees the active substitution and rejects an incompatible date change.
- If the profile edit owns the row lock first, Create waits in V60; after the edit commits, V106/V110 evaluate the committed employment dates and reject an out-of-range cover.
- V106 and V110 also take their own ordered `FOR SHARE` locks as local guard invariants. PostgreSQL row-lock compatibility means they do not weaken the stronger V60 serialization.

This is the intended serialization protocol: neither interleaving can commit a substitution outside the teacher's employment interval.

## Integration proof

The restricted-runtime PostgreSQL fixture changes the original teacher's joining date to the day after the requested cover date and attempts Create through `school_runtime`. It repeats the probe for the substitute teacher. Both requests must map to `ErrInvalidStaffSubstitution`, and each rejection must leave zero substitution rows and zero assignment audit events. The fixture restores the original joining dates before proceeding to the existing V106/V109 lifecycle probes.
The positive restricted-runtime Create then sets both teachers' joining dates to the exact cover date and succeeds, proving the lower bound is inclusive. Together with V106's exact final-working-date acceptance, the cover date is valid at both ends of the employment interval.

The runtime trigger inventory checks V110 ownership, SECURITY DEFINER and fixed search path, and confirms `school_runtime` cannot directly execute the trigger function. The migration-owner audit independently checks V110 ownership and SECURITY DEFINER.

## Files

- `backend/migrations/000110_guard_staff_substitution_joining_date.up.sql`
- `backend/migrations/000110_guard_staff_substitution_joining_date.down.sql`
- `backend/internal/repository/staff_substitution_runtime_role_integration_test.go`
- `backend/scripts/assert_migration_object_ownership.sql`
- `docs/product/STAFF-SUBSTITUTION-PAGE-COMPLETION-SPEC.md`

## Validation

Implementation and documentation are committed on `feature/academic-assignment-lifecycle`. At this supplement's checkpoint, full backend PostgreSQL integration and `go vet` were pending the latest cumulative CI run. Consult the current-status ledger for later full-suite evidence.
