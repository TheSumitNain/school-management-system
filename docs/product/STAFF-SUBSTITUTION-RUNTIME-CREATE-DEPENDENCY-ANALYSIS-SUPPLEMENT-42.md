# Staff Substitution Runtime Create Dependency Analysis — Supplement 42

> **Historical analysis boundary (12 Dec 2026):** The proposed “next batch” steps and pending items below record the state when this source/trigger analysis was written. They must not be treated as today's implementation queue: subsequent restricted-runtime operation tests and the consolidated disposable-fixture matrix are documented in [Supplement 99](STAFF-SUBSTITUTION-OPERATION-GRANT-MATRIX-SUPPLEMENT-99.md), with current CI/release status in the [ledger](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Backend CI run [48932310680](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310680) passed on source head `528df2243cd37527968cf2b6a549af0f35ecda76`. This does not approve production provisioning or certify each historical recommendation independently.


Date: 2026-12-11

## Scope

This is a statement- and trigger-derived dependency inventory for `CreateStaffSubstitution`. It is not a grant script and does not authorize applying privileges to any persistent database.

Reviewed:
- `backend/internal/repository/staff_substitution_repository.go` — `CreateStaffSubstitution`, `staffSubstitutionAuthorize`, `staffSubstitutionCalendarSnapshot`.
- `backend/internal/repository/school_timezone_lock.go` — `lockAndVerifySchoolTimezone`.
- `backend/migrations/000103_secure_school_timezone_row_lock.up.sql`.
- `backend/migrations/000105_add_staff_substitution_uncovered_periods.up.sql`.
- `backend/migrations/000106_guard_staff_substitution_employment_end_date.up.sql`.
- `backend/migrations/000107_guard_staff_substitution_effective_leave_end.up.sql`.

## Direct repository statements

| Operation | Relation/function | Runtime requirement candidate |
|---|---|---|
| Live authorization | RBAC relations listed in Supplement 33 | Existing SELECT-only authorization surface |
| Timezone row lock | `schools` via `public.lock_school_timezone_row(bigint)` | EXECUTE on the narrowly scoped SECURITY DEFINER helper; no direct UPDATE on schools |
| Verify timetable entry | `timetable_entries` | SELECT |
| Create cover | `staff_substitutions` | INSERT; RETURNING/readback also requires SELECT |
| Record assignment audit | `audit_events` | INSERT only |
| Read created snapshot | `staff_substitutions` | SELECT; the snapshot columns are stored on the substitution row |

The V103 migration explicitly revokes PUBLIC EXECUTE on the timezone helper and grants EXECUTE to `school_runtime` only when that role exists during migration. CI provisions the role before applying migrations, so the helper grant is expected to exist in the disposable CI database; the test must assert it rather than assume it.

## Trigger-side dependencies established by reviewed migrations

- V105's BEFORE INSERT guard locks the matching `timetable_entries` row `FOR UPDATE`, then reads `sections`, `classes`, `subjects`, `staff_profiles`, `timetable_periods`, `academic_years`, and `staff_substitutions`. It validates weekday, Academic Year, and absence of active coverage.
- V105's AFTER INSERT resolver performs an UPDATE on `staff_substitution_uncovered_periods`, setting only `status`, `resolved_by_principal_id`, `resolved_at`, and `resolved_substitution_id` for an open matching declaration. Its audit trigger inserts into `audit_events`.
- V106 takes `FOR SHARE` locks on both teachers' `staff_profiles` rows and checks inclusive `employment_end_date`.
- V107 takes a `FOR SHARE` lock on the linked approved full-day `staff_leave_requests` row and checks `effective_end_date`.

These are invoker-rights trigger functions in the reviewed migrations. Trigger execution does not bypass the invoking role's table privileges. Row-locking SELECT statements may additionally require narrowly scoped UPDATE privilege under PostgreSQL's row-lock privilege rules; the exact minimum column grants must be verified by an actual restricted-role execution, not inferred from ordinary SELECT.

## Open dependency evidence

The original V60 trigger/function body and any other trigger definitions attached to `staff_substitutions` must be inventoried before a complete create grant set can be approved. In particular, the test must capture the first missing relation/column privilege and add only that exact dependency. No broad `ALL ON ALL TABLES` grants.

## Acceptance sequence

1. Assert the V103 timezone helper is executable by `school_runtime`, while direct UPDATE on `schools` remains denied.
2. Add only the direct INSERT/read and audit INSERT privileges in the disposable `school_management_test` database.
3. Exercise the real `CreateStaffSubstitution` repository method using the runtime pool and normal live RBAC authorization.
4. Resolve trigger privilege failures one at a time, including V105/V106/V107 dependencies.
5. Assert created row and audit event exist; then prove audit UPDATE/DELETE/TRUNCATE remain denied.
6. Verify transaction rollback leaves neither substitution nor audit row when any trigger/audit stage fails.
7. Keep cancellation, replacement, uncovered-period resolution, and permission-revocation tests as separate acceptance paths.

## Safety

No grants were added by this analysis. No migration, production role, persistent database, or production data was changed. Batch 57 remains analysis-only until the corrected Batch 56 non-empty runtime list test passes.
