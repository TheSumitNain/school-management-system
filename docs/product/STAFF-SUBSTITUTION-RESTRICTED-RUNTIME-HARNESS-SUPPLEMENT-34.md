# Staff Substitution Restricted Runtime Test Harness Design — Supplement 34

> **Historical harness-design snapshot.** This document describes the earlier boundary-only two-pool harness proposal. Later operation-level runtime evidence is consolidated in [Supplement 99](STAFF-SUBSTITUTION-OPERATION-GRANT-MATRIX-SUPPLEMENT-99.md). The current release decision, CI status and production provisioning gate are maintained in the [current-status ledger](STAFF-SUBSTITUTION-CURRENT-STATUS.md); this design note is not evidence that those gates remain pending or have passed.

**Date:** 2026-12-11  
**Batch:** 51  
**Scope:** Lock the test harness boundary before adding successful runtime DML tests.

## Verified current implementation

The current `staff_substitution_runtime_role_integration_test.go` is intentionally a boundary-only test. It:
- connects using `STAFF_SUBSTITUTION_RUNTIME_DB_USER` / `STAFF_SUBSTITUTION_RUNTIME_DB_PASSWORD`;
- refuses to run unless `DB_NAME=school_management_test`;
- asserts `session_user=current_user=school_runtime`;
- asserts LOGIN / NOSUPERUSER / NOCREATEDB / NOCREATEROLE;
- asserts no database CREATE, schema CREATE, or membership/SET reachability to `school_owner`;
- asserts runtime owns no public table or routine;
- asserts UPDATE/DELETE/TRUNCATE on audit_events and CREATE in public fail with SQLSTATE 42501;
- asserts `SET ROLE school_owner` fails.

This test does **not** create fixtures, instantiate `AcademicRepository` with a runtime pool, or exercise successful Staff Substitution operations.

The existing `newPostgresIntegrationRepository` helper is unsuitable as-is for runtime DML acceptance because it owns the privileged fixture/test pool and returns a repository wired to that same pool. Keep it for setup/cleanup only.

## Required two-pool harness

| Pool | Identity | Allowed responsibilities |
|---|---|---|
| Setup/assertion pool | CI bootstrap / fixture administrator | Create deterministic tenant fixtures, seed academic/timetable/teacher/leave data, provision disposable runtime role grants, inspect results, clean fixtures |
| Runtime pool | `school_runtime` | Only construct `NewAcademicRepository(runtimePool)` and execute the application repository methods under test |

Never pass setup pool or a setup-backed repository into the application operation under test. Never perform fixture creation or cleanup with runtime pool.

## Fixture and operation sequence

1. Setup pool creates two isolated schools, active School Admin principals, active users, teaching staff profiles, roles/permissions, current academic years, classes/sections/subjects, teacher-subject assignments, timetable periods and entries.
2. Setup pool configures `school_runtime` with the candidate object grants inside the disposable CI database only.
3. Runtime pool connects using the dedicated runtime login and verifies identity.
4. Runtime repository performs:
   - list by school/date range;
   - create a valid substitution;
   - create with a valid approved leave request;
   - cancel a future/today substitution;
   - replace an eligible substitution;
   - trigger the uncovered-period path when its prerequisite decision fixture exists.
5. Setup pool asserts feature rows and audit events, then tests audit mutation denials under runtime pool.
6. Runtime pool attempts cross-school reads/writes and permission-revoked operations; setup pool verifies no cross-tenant mutation.
7. Setup pool cleans fixtures and any disposable role grants after runtime pool is closed.

## Authorization prerequisite

`staffSubstitutionAuthorize` calls `timetableAuthorize`, which calls `authorizeAcademic`. That path loads:
- `auth_principals`, `users`, `schools`;
- `principal_roles`, `roles`, `role_permissions`, `permissions`;
- `role_permission_delegations`;
- `user_permission_overrides`;
- `staff_profiles` for active teaching-role validation where applicable.

Do not shortcut this by injecting a fake authorization result or using a database superuser. The same live RBAC query path must run under `school_runtime`.

## Grant design guardrails

- Grants are limited to the disposable CI database and disposable runtime role.
- Do not grant schema CREATE, DB CREATE, table ownership, migration-owner membership, or blanket ALL privileges.
- Do not assume a SELECT-only grant is sufficient for `FOR UPDATE` / `FOR SHARE` trigger queries.
- Identity columns do not automatically imply that a sequence grant is required; prove actual INSERT behavior.
- Audit immutability must be tested after legitimate `audit_events INSERT` is granted, not only with the current zero-write baseline.
- Any row-lock privilege that requires UPDATE must be narrowly justified and tested against unintended column mutation; if PostgreSQL cannot express the intended least privilege, record the unavoidable capability and compensate with database guards / restricted update columns where feasible.

## Test order

A. Establish read-only RBAC and list privileges under runtime identity.  
B. Establish successful create + audit INSERT.  
C. Establish cancellation + replacement and audit events.  
D. Establish V105 uncovered-period trigger write.  
E. Establish V106/V107 boundary behavior.  
F. Prove audit mutation, DELETE of feature records, schema DDL, owner role reachability, and cross-tenant access remain denied.

Do not enable a broad integration test gate until each stage is deterministic and independently diagnosable.

## Evidence boundary

Batch 49 backend CI run 48718150003 passed the restricted identity inventory, migration-owner assertions, full Go/PostgreSQL suite, and `go vet`. It did not exercise successful Staff Substitution DML as `school_runtime`. This supplement records the executable harness contract; the two-pool test and candidate grants remain to be implemented.

## Safety

No production or persistent DB changes, no migration, and no runtime grant changes were made in this batch.
