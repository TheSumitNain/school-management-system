# Staff Substitution Trigger Security Boundary (Supplement 47)

> **Runtime privilege evidence reconciliation (12 Dec 2026):** This supplement's dated CI status, pending-work list and grant statements are a historical checkpoint, not the current release decision. The current backend evidence is run [48932310680](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310680), PASS on application source head `528df2243cd37527968cf2b6a549af0f35ecda76`, including the full Go/PostgreSQL integration suite and `go vet`. For the consolidated operation-by-operation disposable-fixture privilege boundary, use [Supplement 99](STAFF-SUBSTITUTION-OPERATION-GRANT-MATRIX-SUPPLEMENT-99.md); current CI and release gates remain in the [current-status ledger](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Do not use this historical note as a production grant instruction or independent proof that every scenario in this supplement has been separately re-certified.


**Date:** 2026-12-11  
**Batch:** 62  
**Status:** Validated — V108 boundary, ownership audit, and positive Create passed in backend CI run `48724952351`.

## Evidence driving the change

Backend CI run `48724088870` applied migrations and passed the restricted
runtime audit and ownership checks. The new positive Create test then failed
with:

```
ERROR: permission denied for table timetable_entries
SQLSTATE 42501
PL/pgSQL function lock_v61_staff_substitution_slot()
SELECT ... FOR UPDATE
```

This is a PostgreSQL row-lock privilege requirement. Granting UPDATE on
`timetable_entries` to `school_runtime` would also permit direct timetable
modification and is not an acceptable workaround.

## V108 boundary

Migration `000108_secure_staff_substitution_trigger_runtime_boundary`
moves only trigger entry points that need protected row locks or nested
writes to SECURITY DEFINER, owned by `school_owner`, with the fixed
`pg_catalog, public` search path:

- V61 slot lock: `lock_v61_staff_substitution_slot`
- V60/V92 eligibility and locking: `validate_v60_staff_substitution`
- V62 canonical principal lock: `validate_v62_substitute_principal`
- V105 uncovered-period guard, audit and resolver
- V106 employment-end-date guard
- V107 effective-leave-end guard

Their SQL remains schema-qualified and contains no dynamic SQL. The
authoritative validation predicates, row/advisory lock order, constraints,
and trigger bindings are unchanged. The V105 resolver can now perform its
nested uncovered-period UPDATE and audit INSERT as the trusted owner inside
the same transaction as substitution creation.

The migration asserts that it runs as `school_owner` and verifies each
function's SECURITY DEFINER flag, owner, and fixed search path.

## Runtime test assertions

The positive Create integration test now verifies, through a connection
authenticated as `school_runtime`, that:

- Each listed trigger function is SECURITY DEFINER, owned by
  `school_owner`, and retains the fixed search path.
- Runtime has no UPDATE privilege on timetable entries, staff profiles,
  users, teacher-subject assignments, auth principals, leave requests,
  uncovered-period declarations, or audit events.
- Runtime identity remains `session_user=current_user=school_runtime`.
- The real repository Create operation writes the assignment audit event.

The invoker-rights V88 effective-assignment guard and V71 approved-leave
guard still need read-only access to their own source relations. The fixture
therefore grants SELECT (not UPDATE) on `teacher_subject_assignments` and
`staff_leave_requests` in addition to the repository/authentication read set.
Existing INSERT grants remain scoped to `staff_substitutions` and `audit_events`. No broad UPDATE, DELETE, TRUNCATE, schema CREATE,
database CREATE, ownership, or migration-role membership is granted.

## Scope and limitations

This boundary addresses trigger execution for substitution creation and the
nested V105 resolution path. It does not yet prove positive runtime Cancel or
Replace, nor the complete uncovered-period lifecycle. Direct-DML denial,
audit immutability, tenant isolation, permission revocation, and rollback
remain explicit regression requirements.

The first V108 CI attempt applied the migration and passed the restricted-runtime
privilege audit. The ownership assertion then correctly flagged that its legacy
expectation still required V105/V106/V107 trigger functions to remain invoker-rights.
The read-only assertion matrix was updated in commit `474aa215` to require the
new, reviewed SECURITY DEFINER set and keep the audit mutation guard invoker-rights.
The ownership assertion passed after the expectation update. The first
positive-create attempt with V108 is being followed by exact dependency
validation; the fixture's read-only SELECT surface was extended for V88 and
V71 trigger reads. Backend CI run `48724952351` passed migration application, restricted-runtime privilege audit, updated ownership assertions, the full Go/PostgreSQL integration suite, and `go vet ./...`. The positive Create test succeeded as `school_runtime` without UPDATE privileges on protected relations. The runtime read-only dependencies for V71/V88 were included. This proves the tested Create path; it does not yet prove runtime Cancel/Replace or all uncovered-period and rollback cases.

No persistent production grants or production database changes were made.
