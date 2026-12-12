# Staff Substitution — Migration-Chain CI Failure and Composite Key Fix Supplement 67

## Purpose

Record the migration-chain failure found while continuing the Staff Substitution runtime-security batch, the verified schema cause, the minimal migration correction, and the remaining validation gate.

## Failure evidence

- GitHub Actions Backend CI run: [48731851142](https://github.com/TheSumitNain/school-management-system/actions/runs/48731851142).
- The workflow failed in **Apply all migrations to the ephemeral test database**. Backend integration tests and `go vet` were skipped; this is not a backend test pass.
- PostgreSQL reported: `there is no unique constraint matching given keys for referenced table "staff_profiles"`.
- The failing migration was V60, which declares tenant-scoped foreign keys from `staff_substitutions(original_teacher_principal_id, school_id)` and `staff_substitutions(substitute_teacher_principal_id, school_id)` to `staff_profiles(principal_id, school_id)`.
- V28 defines `staff_profiles.principal_id` as its sole primary key and does not define a unique key on the pair `(principal_id, school_id)`. PostgreSQL therefore cannot accept those composite references on a clean migration chain.

## Change applied

- V60 now creates `ux_staff_profiles_principal_school` on `staff_profiles(principal_id, school_id)` before creating `staff_substitutions`.
- V60 down migration drops that index after dropping `staff_substitutions`, preserving rollback symmetry.
- The existing principal-only primary key remains authoritative; this is an additional exact composite key to support the already-designed tenant-scoped foreign keys.
- No broad grants, runtime permissions, production database changes, or persistent database migrations were made.

## Validation state

- [x] Reproduced and identified the exact PostgreSQL migration error from CI logs.
- [x] Confirmed the mismatch by inspecting V28 and V60 definitions.
- [x] Added the composite unique index to V60 up.
- [x] Added the corresponding V60 down cleanup.
- [ ] Re-run the full backend CI migration chain.
- [ ] Confirm all migrations apply before Go/PostgreSQL integration tests and `go vet` run.
- [ ] Review any newly exposed migration, integration, or privilege-test failures; do not close the Staff Substitution page on migration success alone.

## Scope guard

This is a schema prerequisite correction, not completion of the Staff Substitution runtime-security workstream. Continue from the latest pending runtime-role proof and preserve the separate checks for protected source-row write denial, trigger execution, lifecycle validation, tenant isolation, audit integrity, and frontend acceptance.
