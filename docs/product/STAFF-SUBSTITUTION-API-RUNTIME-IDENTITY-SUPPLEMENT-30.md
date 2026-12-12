> **Source and CI pointer correction (12 Dec 2026):** Latest source-changing commit: `d9e6a6792e25b70882ca8816922669c34db53cd4`. Backend PASS [48937608053](https://github.com/TheSumitNain/school-management-system/actions/runs/48937608053) ran on documentation checkpoint `be6e670f` containing that source tree and passed migration-owner/runtime setup, migration application, restricted-runtime privilege audit, object ownership checks, PostgreSQL integration and `go vet`. `528df224` is a subsequent documentation-only backend-contract commit, not the source-changing commit. This remains disposable-CI evidence; it does not prove production deployment configuration, secret adoption or production grant approval. Use the current-status ledger for live gates.

> **Runtime identity evidence correction (12 Dec 2026):** The dated “Current CI limitation” and pending table below describe the earlier pre-runtime-operation-test state. Later restricted-runtime integration coverage is documented in [operation grant matrix 99](STAFF-SUBSTITUTION-OPERATION-GRANT-MATRIX-SUPPLEMENT-99.md), with focused Cancel and Replace assertions in [102](STAFF-SUBSTITUTION-CANCEL-ONLY-PRIVILEGE-SUPPLEMENT-102.md) and [104](STAFF-SUBSTITUTION-REPLACE-PRIVILEGE-SUPPLEMENT-104.md). Backend run [48936494113](https://github.com/TheSumitNain/school-management-system/actions/runs/48936494113) completed PASS on documentation checkpoint `0507a535`, including the Go/PostgreSQL integration suite and `go vet`; application source remained `528df224`. These tests use a privileged setup/assertion connection and a distinct `school_runtime` connection for the feature operations. This does not approve production grants or prove deployment secret/config adoption. See the current-status ledger for live gates.

# Staff Substitution API Runtime Identity Boundary — Supplement 30

> **Runtime identity evidence update (12 Dec 2026):** The source-level process split below remains the deployment model: API uses process-specific `DB_USER`/`DB_PASSWORD`; migration CLI may use `DB_MIGRATION_ROLE`. The old statement that the full integration suite ran only as bootstrap identity is a historical CI limitation and was superseded by later disposable `school_runtime` operation tests and migration-owner/runtime fixture checks. Backend run [48932310680](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310680) passed on source head `528df2243cd37527968cf2b6a549af0f35ecda76`. This still does not prove production secret/config adoption: see deployment review Supplement 98 and the [current-status ledger](STAFF-SUBSTITUTION-CURRENT-STATUS.md).


**Date:** 2026-12-11  
**Branch:** `feature/academic-assignment-lifecycle`  
**Scope:** Trace the API database identity separately from the migration-process identity and define a safe restricted-runtime integration-test boundary. Source review only; no runtime grants, migration SQL, application configuration, or database roles were changed.

## Confirmed process identity model

The API and migration command share the same configuration field names but are separate processes:

| Process | Connection path | Identity source | Optional role switch |
|---|---|---|---|
| API | `backend/cmd/api/main.go` → `database.Connect` → `pgxpool.New` | `DB_USER` / `DB_PASSWORD` | None |
| Migration CLI | `backend/cmd/migrate/main.go` → `migrationDatabaseURL` → golang-migrate | `DB_USER` / `DB_PASSWORD` | `DB_MIGRATION_ROLE` via PostgreSQL startup option |

The API does not read or apply `DB_MIGRATION_ROLE`. The migration CLI uses `DB_USER` as its authenticating login and optionally assumes the NOLOGIN migration owner role. Consequently, deployment separation can be achieved by supplying process-specific environment/secret sets: API `DB_USER` is the restricted runtime login; migration CLI `DB_USER` is the migrator login and `DB_MIGRATION_ROLE` is the owner role. A new `DB_RUNTIME_USER` setting is not justified by the current architecture and would duplicate the API's existing `DB_USER` contract.

## Current CI limitation

Backend CI currently:
- provisions `school_migrator` and `school_owner` for the migration step;
- runs migrations as `school_migrator` with effective role `school_owner`;
- runs the subsequent full Go/PostgreSQL integration suite with the job-level PostgreSQL `DB_USER` (bootstrap identity), not a restricted API runtime identity.

The read-only runtime privilege audit currently receives the bootstrap identity in CI. It validates SQL/catalog compatibility and is not evidence that Staff Substitution operations work under a least-privilege API login.

## Integration fixture boundary

The shared helper `newPostgresIntegrationRepository` in `backend/internal/repository/refresh_session_repository_integration_test.go` currently:
1. reads `DB_USER` / `DB_PASSWORD` through `config.Load()`;
2. requires `DB_NAME=school_management_test`;
3. creates the school/user/principal fixture and performs repository operations through the same pool;
4. intentionally retains the minimal school/user/principal fixture because system-role provisioning and append-only audit references make generic cleanup unsafe.

Therefore, simply changing the whole integration suite's `DB_USER` to a restricted runtime role is invalid: fixture creation, role provisioning, test setup, and cleanup have different privileges from the application operations being tested.

## Required two-identity test contract

A focused restricted-runtime test must use distinct connections and must not leak the privileged pool into the application operation path:

1. **Setup/assertion pool:** authenticated as the disposable CI bootstrap identity. It creates a rollback-scoped, complete tenant fixture and applies only the disposable test grants required for the test. It may inspect state and perform cleanup/assertions.
2. **Runtime pool:** authenticated as disposable `school_runtime`, with no superuser, database/schema/table ownership, migration-owner membership, or SET ROLE path to the owner. It is the only pool passed to the repository/service operations under test.
3. Assert `session_user` and `current_user` from the runtime pool before exercising the workflow.
4. Exercise the Staff Substitution workflow paths that trigger V60, V105, V106 and V107, including uncovered-period insert/list, substitution create with automatic uncovered resolution, candidate reads, cancellation/replacement where applicable, and audit insert.
5. Verify expected writes and trigger effects using the setup/assertion pool, not the runtime pool.
6. Verify forbidden operations fail under runtime identity: audit UPDATE/DELETE/TRUNCATE, protected-table ownership/DDL, schema CREATE, and SET ROLE to migration owner.
7. Keep fixture data isolated and rollback-scoped where possible. If trigger/sequence behavior requires committed visibility across pools, use uniquely keyed disposable fixtures and guaranteed privileged cleanup; do not weaken the tenant graph or rely on guessed foreign keys.
8. Keep tenant record-ID isolation as a separate application authorization test. Database ACL restrictions alone do not replace the existing foreign-school record-ID checks.

## Grant matrix is still not approved

Supplements 23, 27 and 28 remain the source inventory for invoker-context trigger behavior and direct repository SQL. Before writing grants, derive and assert the complete runtime matrix across:
- database CONNECT/TEMP/CREATE;
- schema USAGE/CREATE;
- table and column SELECT/INSERT/UPDATE/DELETE/TRUNCATE/REFERENCES/TRIGGER;
- sequence USAGE/SELECT/UPDATE;
- function EXECUTE and SECURITY DEFINER ownership/search_path;
- trigger side effects and row-lock targets;
- ownership, inherited memberships, transitive SET ROLE paths, and default ACLs.

Do not translate a partial table list into blanket schema-wide grants. Preserve V4 append-only audit protection and migration-owner separation.

## Findings and next batch

| Finding | Result |
|---|---|
| API runtime identity source | Confirmed: API `DB_USER` / `DB_PASSWORD` |
| Migration login and owner identity | Confirmed: migration CLI `DB_USER` plus optional `DB_MIGRATION_ROLE` |
| Need for separate `DB_RUNTIME_USER` config | Not supported by current code; do not add |
| Existing shared fixture helper safe for restricted runtime | No; setup and runtime are coupled |
| Safe focused test architecture | Defined: privileged setup/assertion pool + isolated restricted runtime pool |
| Actual runtime least-privilege proof | Pending |
| Approved complete grant matrix | Pending |

No application code, migration, role, grant, production setting, or persistent database was changed in this review.
