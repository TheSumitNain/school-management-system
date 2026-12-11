# Staff Substitution Runtime Audit Identity Correction — Supplement 32

**Date:** 2026-12-11  
**Branch:** `feature/academic-assignment-lifecycle`  
**Batch:** 49  
**Scope:** Execute the read-only PostgreSQL privilege inventory as the restricted runtime login, not the CI bootstrap superuser.

## Finding from Batch 48 review

The initial restricted-role integration test intentionally provisions `school_runtime` with only:
- database CONNECT;
- public schema USAGE;
- no table, sequence, routine, or owner grants.

Its audit_events UPDATE/DELETE/TRUNCATE denials therefore establish the **deny-all baseline** only. They do not independently prove append-only audit enforcement once normal API write privileges are later granted. Keep these as separate acceptance assertions.

## CI correction

Changed the backend workflow's read-only `audit_runtime_db_privileges.sql` step to authenticate as:
- `DB_USER=school_runtime`
- `DB_PASSWORD=ci-runtime-only`

The script still receives `runtime_role=school_runtime`. This makes the inventory report effective privileges from the actual restricted login and catches catalog visibility / audit-script assumptions that worked only under bootstrap superuser.

The full Go integration suite continues to use the privileged fixture identity for setup and cleanup; only the focused runtime test connects using the separate runtime credentials. No broad suite credential swap was made.

## What this proves / does not prove

| Assertion | Status after this batch |
|---|---|
| Runtime privilege inventory executes as restricted login | CI gate added; awaiting fresh run |
| Runtime identity and negative DDL / owner boundary | Test implemented in Batch 48; fresh CI gate required |
| Audit mutation denied with zero application grants | Deny-all baseline only |
| Audit mutation denied while legitimate API INSERT/SELECT grants exist | Pending |
| Successful V60/V105/V106/V107 trigger workflows as runtime | Pending |
| Minimum table/column/sequence/function grant matrix | Pending |
| Tenant record-ID isolation under runtime identity | Pending; existing privileged integration test remains separate |

## Safety

- No production, staging, local, or persistent database was modified.
- No permanent roles, grants, migrations, or API connection settings were added.
- No blanket table/schema grants were introduced.
- `school_owner` and `school_migrator` separation remains unchanged.

## Next batch

Derive the minimum successful-operation grant set from actual Staff Substitution repository SQL and trigger dependencies. Add legitimate read/write grants only in disposable CI, then prove both positive workflow execution and audit immutability under that same runtime identity. The grant matrix must explicitly account for row-lock targets, audit INSERT sequence use, uncovered-period trigger updates, and function ownership/security mode.
