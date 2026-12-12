# Staff Substitution Restricted Runtime Role Boundary — Supplement 31

> **Historical implementation snapshot.** This early supplement records the initial negative-boundary-only runtime test and explicitly does not establish successful feature DML. Later runtime operation coverage is documented in [Supplement 99](STAFF-SUBSTITUTION-OPERATION-GRANT-MATRIX-SUPPLEMENT-99.md); current CI status and production approval remain governed by the [current-status ledger](STAFF-SUBSTITUTION-CURRENT-STATUS.md). Do not use this early pending checklist as the current implementation state.

**Date:** 2026-12-11  
**Branch:** `feature/academic-assignment-lifecycle`  
**Batch:** 48  
**Scope:** First executable restricted API-runtime identity proof in disposable PostgreSQL CI. This batch establishes negative security boundaries only; it does not claim successful Staff Substitution operations under least privilege.

## Implementation

Added `backend/internal/repository/staff_substitution_runtime_role_integration_test.go` with opt-in test:

`TestStaffSubstitutionRuntimeRoleBoundaryPostgresIntegration`

The test uses a separate connection configured by:
- `STAFF_SUBSTITUTION_RUNTIME_DB_USER`
- `STAFF_SUBSTITUTION_RUNTIME_DB_PASSWORD`

It is additionally gated by `RUN_POSTGRES_INTEGRATION_TESTS=1` and hard-rejects any database name other than `school_management_test`.

The existing integration helper remains the privileged fixture/setup path. The restricted connection is created independently and is not substituted into the broad integration suite.

## Disposable CI runtime login

Backend CI now provisions `school_runtime` as a dedicated LOGIN role:
- `NOSUPERUSER`
- `NOCREATEDB`
- `NOCREATEROLE`
- `NOREPLICATION`
- database CONNECT
- public schema USAGE
- no membership in `school_owner`
- no application table, sequence, function, ownership, or schema CREATE grants

The full Go/PostgreSQL test command receives the restricted login credentials through the dedicated test-only environment variables. The ordinary test fixture continues using the privileged CI bootstrap identity; only this test connects as `school_runtime`.

## Assertions executed by the restricted connection

1. `session_user = school_runtime` and `current_user = school_runtime`.
2. Runtime role is LOGIN and is not superuser, CREATEDB or CREATEROLE.
3. No database CREATE or schema CREATE; public schema USAGE is available for object name resolution.
4. No MEMBER or SET reachability to `school_owner`.
5. No public application relation or routine is owned by the runtime login.
6. PostgreSQL rejects:
   - UPDATE on `audit_events`
   - DELETE on `audit_events`
   - TRUNCATE on `audit_events`
   - CREATE in the public schema
   - SET ROLE to `school_owner`

Negative SQL statements run in independent transactions and are rolled back. An unexpected success fails the test.

## Deliberate limitation

This batch does **not** grant Staff Substitution DML/read privileges to `school_runtime`. Therefore it does not yet prove the runtime login can:
- authorize a real School Admin;
- read timetable/staff/leave dependencies;
- execute V60/V105/V106/V107 trigger paths;
- insert a substitution and audit event;
- create/list/resolve uncovered-period decisions;
- cancel or replace a substitution.

The complete table/column/sequence/function grant matrix is still pending. The next implementation batch must derive it from repository SQL plus trigger dependencies, then add positive runtime workflow tests using a committed, isolated fixture visible to both pools. Do not add blanket schema/table grants to make a test pass.

## Safety and verification boundary

- Only disposable CI PostgreSQL is provisioned. No local, shared, staging, or production database was changed.
- No migration, production credential, application DB configuration, or permanent role definition was added.
- The existing `school_owner` migration owner remains separate.
- This test is opt-in outside CI and skips unless the dedicated runtime credentials are supplied.
- The new backend CI run for commit `c663d1370239bff35c6e5c8bdd9b7ab1a4663527` is the required execution gate. Do not mark this test passed until the run completes successfully.

## Finding register

| Finding | Status |
|---|---|
| API process uses its own DB_USER credentials | Confirmed in Supplement 30 |
| Dedicated runtime connection test | Implemented |
| Runtime identity and role attributes | Test assertion added; CI pending |
| Audit mutation and DDL denied | Test assertion added; CI pending |
| Runtime cannot SET ROLE to owner | Test assertion added; CI pending |
| Successful Staff Substitution workflow under runtime | Pending |
| Complete minimum grant matrix | Pending |
| Tenant isolation under runtime identity | Pending |
