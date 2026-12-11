# Restricted Runtime Positive Create Test (Supplement 46)

**Date:** 2026-12-11  
**Batch:** 61  
**Status:** Initial restricted-runtime test exposed a trigger privilege gap; V108 boundary added; corrected backend CI pending.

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

A passing run will prove that the direct repository create path works with
these disposable grants and that its audit INSERT commits. Trigger execution
may expose additional privilege requirements (notably row-lock and nested
V105 uncovered-period resolution behavior). The first positive Create attempt failed with SQLSTATE 42501 in
`lock_v61_staff_substitution_slot()` at its `SELECT ... FOR UPDATE` on
`timetable_entries`. This proves that a plain SELECT grant is insufficient
for the row-locking trigger and that granting UPDATE to the runtime role would
expand its direct write surface. V108 therefore moves only the required
trigger functions behind the trusted `school_owner` SECURITY DEFINER boundary;
the repository continues to receive no UPDATE on protected tables.

This test does not yet prove cancellation, replacement, approved-leave
handling, uncovered-period resolution, rollback behavior, or the complete
runtime privilege matrix.

## Validation

Code commit `af6a0cdc` introduced the positive test; follow-up commit
`d0c858a` restored the neighboring test declaration boundary after insertion.
The initial CI run `48724088870` passed compilation, migrations and role
assertions but failed the positive Create test with the row-lock privilege
error described above. V108 and runtime security-boundary assertions were
added in migration commit `4ddb6836` and test commit `66b9d69f`. The corrected
backend CI must pass before this batch is marked validated.

No migration, persistent grant, or production database change was made.
