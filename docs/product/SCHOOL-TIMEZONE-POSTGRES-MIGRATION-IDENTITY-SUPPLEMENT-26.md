# PostgreSQL Migration Identity Lab — Supplement 26

**Date:** 2026-12-09  
**Scope:** Record the isolated PostgreSQL 18.6 role-prototype results and verify the exact Go migration-driver path before changing project configuration. This is a disposable-lab and source-inspection result, not production readiness.

## Isolated lab

A separate PostgreSQL 18.6 cluster was initialized under the developer's Local AppData directory and listens only on `127.0.0.1:55432`. The existing `school_management` and `school_management_test` databases and shared PostgreSQL cluster were not used for role experiments.

Test-only identities:

| Role | Login | Superuser / create DB / create role | Purpose |
|---|---:|---:|---|
| `school_owner` | no | all false | Owns migrated schema objects |
| `school_migrator` | yes | all false | Authenticates migration connections |
| `school_runtime` | yes | all false | Runtime negative-permission probe |

The migrator was granted membership in `school_owner` with `INHERIT FALSE` and `SET TRUE`. The owner has `USAGE, CREATE` on the lab's `public` schema.

Observed checks:

- A direct connection as `school_migrator` has no `CREATE` privilege on `public`.
- `school_runtime` has no `CREATE` privilege and cannot SELECT or INSERT into an owner-created probe table.
- `SET ROLE school_owner` succeeds for the migrator; `current_user=school_owner` while `session_user=school_migrator`.
- A table created after the role switch is owned by `school_owner`.
- PostgreSQL startup option `options=-c role=school_owner` also succeeds for the migrator. The session reports `current_user=school_owner`, `session_user=school_migrator`, and schema CREATE permission true.

No project application code, CI workflow, migrations, shared-cluster roles, or application database grants were changed by these experiments.

## Exact golang-migrate / lib/pq compatibility inspection

The project pins `github.com/golang-migrate/migrate/v4 v4.20.1` and imports the PostgreSQL driver. The inspected v4.20.1 PostgreSQL driver:

1. Parses the database URL.
2. Calls `migrate.FilterCustomQuery(purl)` and passes the remaining URL to `database/sql` using the `postgres` driver.
3. Does not itself issue `SET ROLE` or provide a dedicated role-switch option.
4. Uses the project's pinned `github.com/lib/pq v1.10.9` driver.

The inspected lib/pq startup-packet implementation treats connection parameters other than its own driver-only settings as PostgreSQL startup runtime parameters. `options` is not in lib/pq's driver-only exclusion list, so the PostgreSQL server receives the startup option. The successful isolated `psql` test confirms PostgreSQL accepts the same `options=-c role=school_owner` startup setting for the configured role membership.

This establishes a plausible path for a migration DSN to authenticate as `school_migrator` and set `school_owner` as the startup role without changing the application runtime DSN. It is **not yet an end-to-end golang-migrate migration test**. Before relying on it, add a regression test that exercises the actual v4.20.1 + lib/pq path and verifies both session identity and resulting object ownership. Keep the dependency pinned or re-verify this behavior on upgrade.

## Migration SQL observations

The inspected V13 and V60 migrations create SECURITY DEFINER trigger functions and explicitly revoke PUBLIC EXECUTE on selected functions. These function owners, ACLs, fixed search paths and trigger bindings must survive role separation. V96+ timezone helper/guard functions inspected in this batch are invoker-context functions; their SQL reads and row locks must be included in the runtime privilege analysis.

The inspected migration files do not create PostgreSQL login roles. This is a scoped sample, **not a completed scan of all 102 up migrations**. Before enabling a restricted migrator, scan every up/down migration for extension/database/role/ownership/grant/tablespace/language requirements and run the full migration chain in the isolated lab.

## Remaining gates

1. Add an explicit migration-only configuration value for the owner startup role; do not pass it to API/runtime database connections.
2. Add an integration regression test for startup role identity using the exact golang-migrate driver version and verify schema-migration table plus application objects are owned by `school_owner`.
3. Complete the all-migrations SQL privilege/ownership inventory, including down migrations.
4. Derive runtime grants from repository query and trigger call paths, including sequences, invoker triggers, SECURITY DEFINER exceptions, and audit-event immutability.
5. Apply the entire migration chain in the disposable lab as migrator/owner, then run integration tests as a non-superuser runtime role with positive and negative privilege assertions.
6. Confirm production hosting, connection proxy/pool behavior, backup/restore, operational access and migration execution ownership before any production role rollout.

Do not change the existing superuser CI path or production configuration until the end-to-end restricted-role path passes. Do not create these roles in the shared local PostgreSQL cluster.
