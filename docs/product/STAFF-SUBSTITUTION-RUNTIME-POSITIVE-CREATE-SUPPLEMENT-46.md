# Restricted Runtime Positive Create Test (Supplement 46)

> **Runtime privilege evidence reconciliation (12 Dec 2026):** This supplement's dated CI status, pending-work list and grant statements are a historical checkpoint, not the current release decision. The current backend evidence is run [48932310680](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310680), PASS on application source head `528df2243cd37527968cf2b6a549af0f35ecda76`, including the full Go/PostgreSQL integration suite and `go vet`. For the consolidated operation-by-operation disposable-fixture privilege boundary, use [Supplement 99](STAFF-SUBSTITUTION-OPERATION-GRANT-MATRIX-SUPPLEMENT-99.md); current CI and release gates remain in the [current-status ledger](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Do not use this historical note as a production grant instruction or independent proof that every scenario in this supplement has been separately re-certified.


**Date:** 2026-12-11  
**Batch:** 61  
**Status:** Restricted-runtime Create passed as part of backend CI run `48724952351`.

## Scope

Added `TestStaffSubstitutionRuntimeRoleCanCreatePostgresIntegration` in
`backend/internal/repository/staff_substitution_runtime_role_integration_test.go`.

The test reuses the established disposable PostgreSQL fixture shape to create
two teaching staff, their profiles and Teacher roles, an academic year, class,
section, subject, period, teacher-subject assignments, and a recurring
timetable entry. Fixture creation and grant provisioning use only the
privileged setup pool.

The test then opens a separate connection authenticated as
`school_runtime`, verifies `session_user=current_user=school_runtime`, loads
the school's persisted timezone through the privileged setup connection,
constructs a validated `schooltime.Calendar`, and attaches it to the
repository operation context. It invokes the real
`CreateStaffSubstitution` repository method for 2027-01-04.

## Disposable runtime grants under test

The fixture grants only the read relations currently required by authorization,
the direct timetable lookup, and create readback:

- RBAC/authentication relations and `staff_profiles`
- `staff_substitutions`
- `timetable_entries`
- `teacher_subject_assignments` (V88 effective-date guard)
- `staff_leave_requests` (V71 approved-leave guard)

It additionally grants INSERT only on `staff_substitutions` and
`audit_events`. It does not grant runtime UPDATE/DELETE on protected
relations, audit UPDATE/DELETE/TRUNCATE, schema/database CREATE, object
ownership, or migration-owner membership.

The test asserts the created substitution's identity, timetable entry,
original/substitute teachers and active status. It independently verifies
exactly one `staff.substitution.assigned` audit event using the privileged
setup pool.

## What this proves — and does not prove

A successful execution with the disposable runtime credentials would prove that the direct repository create path works with these grants and that its audit INSERT commits. The initial attempt in run `48724088870` reached the Create test and failed with SQLSTATE 42501 in `lock_v61_staff_substitution_slot()` at `SELECT ... FOR UPDATE` on `timetable_entries`. V108 moves the required trigger execution behind the trusted `school_owner` SECURITY DEFINER boundary; the repository continues to receive no UPDATE on protected timetable/staff/teacher/leave relations.

**CI execution evidence:** `.github/workflows/backend-ci.yml` sets `STAFF_SUBSTITUTION_RUNTIME_DB_USER=school_runtime` and `STAFF_SUBSTITUTION_RUNTIME_DB_PASSWORD=ci-runtime-only` specifically on the `Run backend tests including PostgreSQL integration` step. The run also sets `RUN_POSTGRES_INTEGRATION_TESTS=1` globally. Therefore the runtime opt-in guards are satisfied in run `48724952351`; its successful full `go test -count=1 -p 1 ./...` means the restricted-runtime Create test and runtime-boundary assertions executed and passed. The same run passed migration application, runtime privilege audit, object ownership assertions, and `go vet ./...`.

This test does not yet prove cancellation, replacement, approved-leave
handling, uncovered-period resolution, rollback behavior, or the complete
runtime privilege matrix.

## Validation

Code commit `af6a0cdc` introduced the positive test; follow-up commit
`d0c858a` restored the neighboring test declaration boundary after insertion.
The initial CI run `48724088870` passed compilation, migrations and role
assertions but failed the positive Create test with the row-lock privilege
error described above. V108 and runtime security-boundary assertions were
added in migration commit `4ddb6836` and test commit `66b9d69f`. Backend CI run
`48724952351` passed with the disposable runtime credentials explicitly
provided to the backend integration-test step; the restricted-runtime Create
proof is therefore validated.

No migration, persistent grant, or production database change was made.
