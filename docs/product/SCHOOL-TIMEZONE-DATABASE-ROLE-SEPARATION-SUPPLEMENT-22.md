# School Timezone Database Role Separation — Supplement 22

**Date:** 2026-12-09  
**Scope:** Evidence-based deployment and CI design for separating schema ownership/migrations from application runtime.

## Repository facts confirmed at commit 9fae1d9

1. `backend/internal/config.Config` exposes one database identity: `DB_USER` and `DB_PASSWORD`.
2. `database.Connect` uses that identity for API and utility commands.
3. `backend/cmd/migrate` independently builds its PostgreSQL URL from the same `DB_USER` / `DB_PASSWORD` settings.
4. The following commands also load the shared config and connect using that identity:
   - `api`
   - `bootstrap-platform-admin`
   - `dbstatus`
   - `devseed`
   - `guardianaudit`
   - `lgdvalidate`
   - `migrate`
   - `recover-platform-admin-password`
5. Backend CI provisions PostgreSQL with `POSTGRES_USER=postgres` and sets `DB_USER=postgres`; migrations and all Go integration tests therefore run as the PostgreSQL superuser.
6. `backend/.env.example` documents only this single DB identity. No deployment manifests, container orchestration files, or checked-in production DB grants were found in the inspected repository tree.

These are repository/CI facts. They do **not** establish which database role a deployed production instance currently uses.

## Proposed role boundaries (design only; not implemented)

| Identity | Intended use | Required boundary |
|---|---|---|
| `school_object_owner` | Non-login owner of application schema objects | `NOLOGIN`; owns schema/tables/functions/triggers; not used by processes |
| `school_migrator` | Controlled release/migration job | Can assume object-owner role for migrations; credentials available only to deployment migration job |
| `school_runtime` | API service | `LOGIN`, `NOSUPERUSER`, `NOCREATEDB`, `NOCREATEROLE`, `NOREPLICATION`, `NOBYPASSRLS`; no schema ownership or DDL |
| `school_ops_readonly` | Read-only status/diagnostic commands | SELECT only on approved metadata and diagnostic views; no writes or DDL |
| `school_dev` | Explicit local development convenience, if retained | Never used in production; clearly separated from deployment configuration |

Do not create these roles or apply grants until the deployment owner confirms the hosting model, connection pool/proxy behaviour, operational access, backup/restore and migration execution model.

## Why direct DML restriction cannot be assumed

The application uses ordinary SQL statements and row-level triggers. Several trigger functions read/lock `schools` and related tenant rows. A restricted runtime identity must retain the exact SELECT/INSERT/UPDATE/DELETE/sequence/function privileges needed by the API and trigger call paths.

Do not solve this by granting broad schema ownership, superuser, or unrestricted DDL to the runtime identity. Conversely, do not revoke direct table DML or replace it with stored procedures until every repository statement, trigger path, reporting query, utility and integration test has been inventoried and covered.

PostgreSQL triggers execute as the function owner only when explicitly declared `SECURITY DEFINER`; otherwise they execute with invoker privileges. Any future SECURITY DEFINER design requires a fixed safe `search_path`, schema-qualified object references, restricted EXECUTE grants, and security review. Do not mass-convert trigger functions.

## Required staged CI design

1. **Provisioning job:** ephemeral CI bootstrap identity creates the disposable database and roles. This identity is setup-only and never used by the application test process.
2. **Migration job:** connect as the dedicated migrator and apply the complete migration chain. Confirm migrations create objects owned by the intended owner role.
3. **Runtime integration job:** connect using a runtime-equivalent non-superuser identity and execute the full PostgreSQL integration suite, including tenant timezone triggers and concurrent lifecycle tests.
4. **Privilege assertions:** assert runtime is not superuser, cannot create schema/table/function, cannot alter/drop owned objects, cannot assume migration/object-owner roles, and can perform only the expected application operations.
5. **Negative-path tests:** explicitly assert unauthorized DDL and cross-tenant operations fail.
6. **Operations tests:** verify dbstatus/guardianaudit use read-only credentials; bootstrap/recovery commands receive separately scoped, time-limited operational access rather than silently inheriting API credentials.
7. **Concurrency tests:** retain app/app and app/direct-SQL lifecycle races. Role separation must not change the established school-row/advisory/domain lock ordering.

A single CI run that applies migrations and runs tests as `postgres` is not evidence of runtime least privilege.

## Migration path and rollback safety

- Add separate configuration fields only after the deployment model is approved; do not silently reinterpret existing `DB_USER`.
- Keep local development backward compatible through an explicitly development-only setting, not a production fallback.
- Make the release pipeline fail before deployment if migration credentials are missing or runtime credentials have DDL privileges.
- Apply grants/revokes in a separately reviewed migration or infrastructure provisioning step, with a tested rollback path.
- Validate object ownership, default privileges, sequences, trigger functions, views and future objects—not just current table grants.
- Ensure the migration role can perform required DDL but is not the API role; do not store migration secrets in the API runtime environment.
- Use a dedicated read-only role for status/audit diagnostics only if the exact command queries and access path are verified.

## Decision

No code, migration, role, grant, or CI behavior changed in this supplement. The next safe implementation gate is deployment-owner confirmation of the database hosting and operations model, followed by an executable privilege inventory against an ephemeral PostgreSQL instance. Production role state remains unknown.
