# School Timezone Migration CI Identity Verification — Supplement 29

**Date:** 2026-12-13  
**Verified commit:** `1c953f4888de8a1eb9805cc0bbc4d599fe360278`  
**Scope:** Exact-head disposable PostgreSQL 18 CI evidence for migration identity separation and runtime privilege audit. This is not production deployment approval.

## 1. Exact workflow evidence

Backend PR workflow [49059092067](https://github.com/TheSumitNain/school-management-system/actions/runs/49059092067) completed **PASS** on the verified commit.

Successful steps included:

1. Provision disposable `school_owner` (NOLOGIN), `school_migrator` (LOGIN/NOINHERIT), and `school_runtime` (restricted LOGIN) roles.
2. Verify the migrator login and owner-role separation, including the gated end-to-end golang-migrate startup-role test.
3. Apply the complete migration chain using `DB_USER=school_migrator` and `DB_MIGRATION_ROLE=school_owner`.
4. Execute `backend/scripts/audit_runtime_db_privileges.sql` as the restricted runtime login.
5. Assert protected objects are owned by `school_owner`, not the migrator login.
6. Run backend tests including PostgreSQL integration, then `go vet ./...`.

The backend job and all listed steps completed successfully. The CI run is evidence for this exact disposable PostgreSQL 18 workflow and commit only.

## 2. What this establishes

- The migration runner's startup-role option works through the actual golang-migrate PostgreSQL driver in the gated integration test.
- The authenticated database login remains `school_migrator`; the migration session's `current_user` becomes `school_owner`.
- The complete migration chain can be applied in a clean disposable database under the dedicated NOLOGIN owner role.
- The read-only runtime privilege audit SQL is executable by the restricted runtime login in CI.
- The protected-object ownership assertion passes for the CI migration result.
- Backend PostgreSQL integration tests and Go static analysis pass on this exact commit.

## 3. What this does not establish

- It does not prove that an existing customer database can transfer or reconcile legacy objects already owned by another role. CI provisions a clean database; legacy ownership remediation remains a separate reviewed deployment plan.
- It does not prove the production host's role membership, effective grants, connection pool/session startup parameters, secret management, backup/restore procedure, or operational access model.
- It does not authorize blanket `REASSIGN OWNED`, production grants, production migration, or changing any production credential.
- It does not close authenticated School Admin live acceptance or frontend browser acceptance.
- The runtime audit is read-only inventory/validation, not a grant generator or proof that every production application path has been exercised under that identity.

## 4. Frontend and release gate

Frontend workflow [49059091969](https://github.com/TheSumitNain/school-management-system/actions/runs/49059091969) had a successful TypeScript/Vite production build and Chromium installation at the time of this record; its Playwright acceptance step was still running. Do not report the full browser suite as passed until the workflow reaches a terminal conclusion and its test result is reviewed.

PR #8 remains Draft. Keep production role provisioning **BLOCKED / NOT APPROVED** until the deployment owner supplies the actual provisioning artifact/procedure and deployment-equivalent restricted-runtime proof. Keep authenticated School Admin live acceptance and full browser acceptance open.

## 5. Relationship to prior supplements

This is a time-bounded CI evidence update to Supplements 22, 26 and 27. Their earlier statements that CI still used the superuser path are historical and were true at their recorded commits; they are superseded only for the exact disposable CI workflow and commit stated above. Their warnings about production deployment, legacy object ownership and grant reconciliation remain valid.

The V97–V99 preflight and dirty-version recovery contract remains in [Supplement 28](SCHOOL-TIMEZONE-MIGRATION-PREFLIGHT-RECOVERY-SUPPLEMENT-28.md).
