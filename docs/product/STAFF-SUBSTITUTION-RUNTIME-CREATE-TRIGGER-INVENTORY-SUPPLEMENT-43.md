# Staff Substitution Runtime Create — Complete V60/V105/V106/V107 Trigger Inventory (Supplement 43)

> **Historical analysis boundary (12 Dec 2026):** The proposed “next batch” steps and pending items below record the state when this source/trigger analysis was written. They must not be treated as today's implementation queue: subsequent restricted-runtime operation tests and the consolidated disposable-fixture matrix are documented in [Supplement 99](STAFF-SUBSTITUTION-OPERATION-GRANT-MATRIX-SUPPLEMENT-99.md), with current CI/release status in the [ledger](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Backend CI run [48932310680](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310680) passed on source head `528df2243cd37527968cf2b6a549af0f35ecda76`. This does not approve production provisioning or certify each historical recommendation independently.


Date: 2026-12-11

## Scope

This supplement closes the migration-body inspection gap recorded in Supplement 42. It inventories the INSERT-time trigger chain for `CreateStaffSubstitution`. It does not grant privileges or change runtime behavior.

Reviewed source:
- `backend/migrations/000060_create_staff_substitutions.up.sql`
- `backend/migrations/000103_secure_school_timezone_row_lock.up.sql`
- `backend/migrations/000105_add_staff_substitution_uncovered_periods.up.sql`
- `backend/migrations/000106_guard_staff_substitution_employment_end_date.up.sql`
- `backend/migrations/000107_guard_staff_substitution_effective_leave_end.up.sql`
- `backend/internal/repository/staff_substitution_repository.go`

## INSERT trigger execution chain

1. Repository authorization reads the existing RBAC relations and validates `staff.substitutions.manage`.
2. `lockAndVerifySchoolTimezone` calls `public.lock_school_timezone_row(bigint)`; V103 defines this as SECURITY DEFINER, revokes PUBLIC EXECUTE, and conditionally grants EXECUTE to `school_runtime`.
3. Repository reads the matching `timetable_entries` row.
4. INSERT into `staff_substitutions` invokes V60, V105, V106, and V107 BEFORE INSERT guards.
5. V105 AFTER INSERT resolver may update an existing open uncovered-period declaration.
6. Repository inserts the assignment audit event into `audit_events`.
7. Repository reads the newly created substitution snapshot and commits.

## Exact trigger-side relation inventory

| Trigger | Relation access | Lock/write behavior |
|---|---|---|
| V60 `validate_v60_staff_substitution` | `timetable_entries`, `academic_years`, `staff_profiles`, `users`, `teacher_subject_assignments`, `staff_leave_requests`, `sections`, `classes`, `subjects`, `timetable_periods` | `FOR UPDATE` on timetable entry, original staff profile, substitute staff profile + user, and matching teacher-subject assignment; remaining reads are SELECT/EXISTS/join |
| V105 `guard_v105_staff_substitution_uncovered_period` | `timetable_entries`, `academic_years`, `sections`, `classes`, `subjects`, `staff_profiles`, `timetable_periods`, `staff_substitutions` | On uncovered-period INSERT, locks timetable entry `FOR UPDATE`; substitution INSERT path uses its UPDATE branch only when a declaration is being resolved by the AFTER trigger |
| V105 `resolve_v105_staff_substitution_uncovered_period` | `staff_substitution_uncovered_periods` | AFTER INSERT performs UPDATE of `status`, `resolved_by_principal_id`, `resolved_at`, `resolved_substitution_id` for a matching open row |
| V105 `audit_v105_staff_substitution_uncovered_period` | `audit_events` | AFTER INSERT/UPDATE writes audit rows; UPDATE branch is reached when the resolver changes an open declaration |
| V106 `guard_v106_staff_substitution_employment_end_date` | `staff_profiles` | `FOR SHARE` locks both teachers' profile rows, then reads `employment_end_date` |
| V107 `guard_v107_staff_substitution_effective_leave_end` | `staff_leave_requests` | If a leave ID is supplied, `FOR SHARE` locks the matching approved full-day leave row and checks `effective_end_date` |

The V60 trigger also takes a transaction-scoped advisory lock for the substitute/date/period tuple. Advisory locks do not require a table grant.

## Runtime privilege implications

- Ordinary SELECT is required for the explicit repository reads and trigger SELECT queries. The current list-test grant set does not yet include the complete trigger read set.
- PostgreSQL row-locking SELECT statements require UPDATE privilege on the locked relation in addition to SELECT. Thus V60/V105/V106/V107 row locks cannot be satisfied by SELECT-only grants.
- The affected row-lock relations are `timetable_entries`, `staff_profiles`, `users`, `teacher_subject_assignments`, and `staff_leave_requests`.
- The V105 resolver's UPDATE needs UPDATE rights for the four target columns listed above and SELECT rights for its predicate columns.
- The V105 audit trigger and repository assignment audit both need `audit_events INSERT`; neither workflow needs audit UPDATE/DELETE/TRUNCATE.
- Foreign-key checks and unique-index enforcement are not a reason to grant broad SELECT/UPDATE on every referenced relation; grants must be based on explicit SQL/trigger statements.
- V60 INSERT validation does not itself require runtime UPDATE on `staff_substitutions`. Cancellation/replacement UPDATE is a separate workflow and is not in this create acceptance set.

## Least-privilege decision — do not grant yet

The current schema has no dedicated harmless lock-only column on the row-lock relations. A column-level UPDATE grant solely to satisfy `FOR UPDATE` still authorizes the runtime role to modify that column directly; it is not equivalent to a lock-only capability.

Before adding those privileges, choose and test one of these controlled approaches:
1. Convert the relevant trusted trigger guards to carefully scoped SECURITY DEFINER functions owned by the migration owner, with fixed safe search_path, PUBLIC EXECUTE revoked, and review that each function only performs the intended validation/locking. For V105 resolver/audit writes, ensure only the intended uncovered-period transition and audit INSERT can occur.
2. Introduce narrowly scoped SECURITY DEFINER helper functions for each lock/update operation, leaving application-visible table privileges unchanged. The helper must enforce school/row identity and immutable transition rules itself.

Do not grant table-wide UPDATE to `school_runtime` just to make row locks pass. Do not add a made-up no-op column or broad `ALL ON ALL TABLES` grant. Any SECURITY DEFINER change requires a migration, ownership assertions, negative direct-DML tests, and integration proof before it can be accepted.

## Next acceptance tests

1. Finish the corrected Batch 56 non-empty list CI run.
2. Add a disposable runtime create test that first asserts V103 helper EXECUTE and direct `schools` UPDATE denial.
3. Add only direct INSERT/SELECT and audit INSERT candidates in the disposable test database.
4. Exercise actual `CreateStaffSubstitution`; capture the first privilege failure without broadening grants speculatively.
5. Implement and review the chosen row-lock/trigger privilege boundary before granting any row-lock UPDATE.
6. Prove created row + assignment audit, optional uncovered declaration resolution + its audit, and rollback on a failed guard.
7. Reassert audit UPDATE/DELETE/TRUNCATE denial and direct runtime DML denial on protected trigger dependencies.

## Safety

No grants, migrations, production roles, or database objects were changed in this batch. The inventory is source-derived. All future grant tests must remain confined to disposable `school_management_test`.
