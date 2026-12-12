# Non-empty Restricted Runtime List Proof (Supplement 39)

> **Runtime privilege evidence reconciliation (12 Dec 2026):** This supplement's dated CI status, pending-work list and grant statements are a historical checkpoint, not the current release decision. The current backend evidence is run [48932310680](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310680), PASS on application source head `528df2243cd37527968cf2b6a549af0f35ecda76`, including the full Go/PostgreSQL integration suite and `go vet`. For the consolidated operation-by-operation disposable-fixture privilege boundary, use [Supplement 99](STAFF-SUBSTITUTION-OPERATION-GRANT-MATRIX-SUPPLEMENT-99.md); current CI and release gates remain in the [current-status ledger](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Do not use this historical note as a production grant instruction or independent proof that every scenario in this supplement has been separately re-certified.


**Date:** 2026-12-11  
**Batch:** 56

## Change

Added `TestStaffSubstitutionRuntimeRoleListsNonEmptyPostgresIntegration`.

The test uses two separate database identities/pools:

- Privileged setup pool: creates the fixture school staff, active teacher roles, academic year, class/section/subject, period, teacher-subject assignments, recurring timetable entry, and a dated substitution.
- Restricted application pool: connects as the disposable `school_runtime` login and calls only `ListStaffSubstitutions`.

The substitution is inserted through the actual V60 database trigger, not as an unvalidated row. The assertion checks that the runtime repository returns exactly that record with the expected original/substitute principal IDs and active status.

The read grant remains limited to the tables required by the authorization and list path. No INSERT, UPDATE, DELETE, sequence, schema CREATE, database CREATE, ownership, or migration-owner privileges are granted to `school_runtime`.

## Fixed fixture date

The fixture uses 2027-01-04, a Monday inside academic year 2026–27. This keeps the timetable weekday and academic-year constraints deterministic for the current integration window.

## Validation status

Code commit: `98cf7e2`. Backend CI run `48720937003` completed successfully, including migration-owner setup/separation, all migrations, restricted-runtime privilege audit, protected-object ownership assertions, the full Go/PostgreSQL integration suite, and `go vet ./...`. The non-empty row visibility assertion therefore passed through the separate `school_runtime` identity. This does not prove successful runtime writes or audit INSERT.

No persistent database grants or production changes were made.
