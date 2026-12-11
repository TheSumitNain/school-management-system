# Non-empty Restricted Runtime List Proof (Supplement 39)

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
