# Complete Migration SQL Privilege Inventory — Supplement 27

**Date:** 2026-12-09  
**Scope:** Static scan of all 102 up and 102 down migration files on `feature/academic-assignment-lifecycle`, plus targeted inspection of migration-owned security functions and audit-event ownership comments. This is a source inventory, not a database privilege proof.

## Full migration-chain scan

Scanned all 204 files:

- 102 `*.up.sql` files.
- 102 `*.down.sql` files.

The scan found no migration statements that create/drop PostgreSQL login roles or users, create extensions or procedural languages, alter database-level settings, create/alter schemas as an external prerequisite, transfer object ownership, execute `SET ROLE`, or configure tablespaces. The down-migration scan found no role creation, extension/database/language setup, ownership transfer, or SET ROLE requirements.

The up migrations do create extensive application tables, sequences, functions and triggers. They include SECURITY DEFINER functions and explicit PUBLIC EXECUTE revocations. These must be created under the intended non-login object owner, with their function owner, fixed `search_path`, ACL and trigger bindings preserved.

## Explicit SQL privilege statements

The targeted scan found no direct SQL `GRANT` statements in the migration chain. Explicit function privilege revocations found in up migrations include:

- V13: `provision_school_system_roles()`
- V58: `grant_staff_attendance_permissions()`
- V59 and V78: `grant_staff_leave_holiday_permissions()`
- V60: `grant_staff_substitution_permissions()`
- V74: `grant_staff_credential_verification_permission()`
- V75: `seed_staff_leave_types_for_school_user()`
- V78: `map_staff_leave_types_to_global_catalogue()`

These are SECURITY DEFINER trigger functions with explicit search-path settings in the inspected definitions. The migration owner must own the functions when applying `REVOKE ... FROM PUBLIC`; the trigger relationships must continue to work after migration. Do not grant runtime EXECUTE merely because a function is attached to a trigger: PostgreSQL checks trigger-function EXECUTE when the trigger is created. Reconcile actual ACLs and SECURITY DEFINER owners separately.

Down migrations were scanned as well. The limited privilege-related matches restore/drop these function definitions; no down migration creates PostgreSQL roles or performs ownership transfer.

## Audit-event ownership is an explicit external deployment requirement

V4 creates append-only audit-event UPDATE/DELETE and TRUNCATE guards and contains an explicit deployment note:

- Runtime application identity receives only INSERT and SELECT on `audit_events`.
- Runtime must not receive UPDATE, DELETE or TRUNCATE.
- Runtime must not own the audit table.
- Ownership remains with a separate migration/administrative identity because table owners can alter or disable triggers.

The repository does not contain the deployment grant implementation. Therefore the migration SQL scan does not provide a complete runtime grant matrix. The exact production grants and current object owners still require deployment-owner evidence.

## Critical existing-database ownership blocker

A clean disposable database and an already-populated database are different migration cases.

The isolated role prototype proved that a NOLOGIN `school_owner` can own newly created objects after `school_migrator` uses `SET ROLE`. It does **not** prove that this owner can alter objects currently owned by another role. The local privilege audit observed the existing application objects owned by `postgres`. A non-superuser `school_owner` cannot simply ALTER/DROP those objects because it has schema CREATE privileges.

Before switching an existing environment to the restricted migrator, a DBA-controlled ownership reconciliation plan is required. It must inventory and transfer only approved application objects (tables, partitions, sequences, views, routines and relevant schemas), preserve SECURITY DEFINER function owners/ACLs and audit_events ownership, account for extensions/system objects, and verify that the runtime identity remains non-owner. Do not run blanket `REASSIGN OWNED` or `ALTER ... OWNER` commands without a reviewed object-level plan and tested rollback/backup.

## Validation status and next gates

- Backend CI at commit `7c48371` passed Go tests, PostgreSQL integration tests and `go vet`. This run used the existing CI superuser identity and skipped the gated migration-role test.
- The frontend CI run was still in progress at the time of this inventory.
- The actual golang-migrate startup-role regression test is gated by `RUN_MIGRATION_ROLE_INTEGRATION_TESTS=1` and has not yet been run in the developer's disposable cluster.
- Next, run that focused test against the isolated PostgreSQL lab, then apply the complete migration chain there using `school_migrator` with `DB_MIGRATION_ROLE=school_owner`.
- After that, build a least-privilege runtime grant matrix from repository SQL and run integration tests as `school_runtime`, including positive application operations and denied DDL/ownership/audit mutation.
- Production hosting, existing object owners, grants, connection proxy/pool behavior, backup/restore and operational DBA access remain unconfirmed. Keep the existing superuser CI and production migration paths until those gates pass.

No production database, shared local database, runtime grant, CI credential or deployment role was changed by this source scan.
