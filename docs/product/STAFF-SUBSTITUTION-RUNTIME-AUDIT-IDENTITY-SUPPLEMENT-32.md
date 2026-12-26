> **Source and CI pointer correction (12 Dec 2026):** Latest source-changing commit: `d9e6a6792e25b70882ca8816922669c34db53cd4`. Backend PASS [48937608053](https://github.com/TheSumitNain/school-management-system/actions/runs/48937608053) ran on docs checkpoint `be6e670f` containing that source tree and passed restricted-runtime privilege audit, migration-owner/runtime setup, migrations, PostgreSQL integration and `go vet`. `528df224` is a later documentation-only backend-contract commit. This disposable-CI result does not approve production grants or replace tenant record-ID authorization testing; see the current-status ledger for live gates.

> **Runtime audit evidence correction (12 Dec 2026):** The pending-work table below is a historical Batch 49 checkpoint. Later disposable-CI tests exercise operation-specific positive grants and negative privilege boundaries; see [operation grant matrix 99](STAFF-SUBSTITUTION-OPERATION-GRANT-MATRIX-SUPPLEMENT-99.md), [Cancel proof 102](STAFF-SUBSTITUTION-CANCEL-ONLY-PRIVILEGE-SUPPLEMENT-102.md), and [Replace proof 104](STAFF-SUBSTITUTION-REPLACE-PRIVILEGE-SUPPLEMENT-104.md). Backend run [48936494113](https://github.com/TheSumitNain/school-management-system/actions/runs/48936494113) completed PASS on documentation checkpoint `0507a535`, including PostgreSQL integration and `go vet`. The deny-all baseline remains a distinct historical assertion; later operation-specific grants are separately exercised. This is disposable CI evidence only, not production provisioning approval or a replacement for tenant record-ID authorization tests. Consult the current-status ledger for release gates.

# Staff Substitution Runtime Audit Identity Correction — Supplement 32

> **Runtime audit evidence update (12 Dec 2026):** The deny-all baseline and pending-work table below are historical. Later operation-specific disposable-fixture tests grant the narrowly required writes and verify the Cancel/Replace lifecycle boundary; see [operation grant matrix 99](STAFF-SUBSTITUTION-OPERATION-GRANT-MATRIX-SUPPLEMENT-99.md), [Cancel proof 102](STAFF-SUBSTITUTION-CANCEL-ONLY-PRIVILEGE-SUPPLEMENT-102.md), and [Replace proof 104](STAFF-SUBSTITUTION-REPLACE-PRIVILEGE-SUPPLEMENT-104.md). Current backend CI run [48932310680](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310680) passed on source head `528df2243cd37527968cf2b6a549af0f35ecda76`. Disposable CI proof is not production provisioning approval; use the [ledger](STAFF-SUBSTITUTION-CURRENT-STATUS.md) for remaining gates.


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
