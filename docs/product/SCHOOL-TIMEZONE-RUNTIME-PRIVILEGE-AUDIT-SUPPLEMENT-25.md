# Local Runtime Privilege Audit Results — Supplement 25

**Date:** 2026-12-09  
**Scope:** Record the first execution of the read-only runtime privilege audit from a developer workstation. This is environment evidence only; it does not establish production database configuration or least-privilege readiness.

## Target and execution

- Database: `school_management_test` on the developer's local PostgreSQL instance.
- Connected role inspected: `postgres`.
- Audit script: `backend/scripts/audit_runtime_db_privileges.sql`.
- Invocation supplied `-v runtime_role=postgres` and `ON_ERROR_STOP=1`; pager was disabled for the complete rerun.
- The audit script is read-only. No roles, grants, ownership, schema objects or application data were changed by this audit.

## Observed results

| Area | Result |
|---|---|
| Requested role | `postgres` exists |
| Superuser | `true` |
| Create role / database | `true` / `true` |
| Replication / bypass RLS | `true` / `true` |
| Direct role memberships | 0 |
| Application tables/views/partitions | 58 rows; effective privilege flags all `true` |
| Sequences | 49 rows; USAGE, SELECT and UPDATE all `true` |
| Trigger definitions | 113 rows |
| Row-level security policies | 0 |
| Default privileges | 0 |

The local cluster does not contain a role named `school_runtime`; an audit attempt for that name returned no role row, and the subsequent schema-privilege query stopped with PostgreSQL's expected `role "school_runtime" does not exist` error.

## Interpretation

1. The successful `postgres` audit validates that the script executes through its catalog inventory on this local database.
2. It does **not** validate a restricted runtime role. `postgres` is a superuser and has broad effective privileges; its all-true privilege columns cannot be used as a grant specification.
3. Zero RLS policies means the inspected database does not currently provide PostgreSQL row-level policy enforcement. Tenant isolation must not be inferred from application authorization alone without a separate security review.
4. Zero default-privilege rows means this query found no default ACL entries applying to the inspected role or PUBLIC; it does not prove future objects will have safe ownership or grants.
5. The absent `school_runtime` role is consistent with the role-separation design still being unimplemented. Do not create it in the developer's shared PostgreSQL cluster as an experiment.

## Next safe gate

- Confirm whether Docker Desktop or another isolated PostgreSQL cluster is available locally, or use an ephemeral PostgreSQL service in CI.
- Provision test-only roles inside that isolated cluster, never in `school_management` or the shared local cluster.
- Apply migrations using a dedicated migrator/object-owner design, then run integration tests using the restricted runtime identity.
- Add positive and negative privilege assertions, including audit-event immutability and denied DDL.
- Keep the current CI superuser path until the restricted-role path passes the full migration and integration suite; do not switch the only backend CI job prematurely.

## Change boundary

No application code, migration, runtime configuration, role, grant, CI workflow or production setting changed as a result of this audit. The PR remains Draft and unmerged.
