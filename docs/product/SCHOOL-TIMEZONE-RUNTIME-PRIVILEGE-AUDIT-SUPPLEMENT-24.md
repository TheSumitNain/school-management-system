# Runtime PostgreSQL Privilege Audit — Supplement 24

**Date:** 2026-12-09  
**Scope:** Repeatable, read-only inspection of a proposed runtime database role.

## Added executable audit

`backend/scripts/audit_runtime_db_privileges.sql` is a read-only psql script. It reports:

- Role flags: superuser, role/database creation, login, replication and RLS bypass.
- Direct role memberships and membership options.
- Schema USAGE/CREATE privileges.
- Effective table/view/partition/foreign-table SELECT, INSERT, UPDATE, DELETE, TRUNCATE, REFERENCES and TRIGGER privileges.
- Effective sequence USAGE, SELECT and UPDATE privileges.
- Function/procedure owners, SECURITY DEFINER status, function settings and EXECUTE ACL.
- Trigger definitions and their attached function owner/security/search_path.
- Row-level security policies.
- Default privileges applying to the role or PUBLIC.
- Tables/sequences/views and routines owned by the runtime role.

Run it only against an approved disposable or controlled target database:

```sh
psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -v runtime_role=school_runtime -f backend/scripts/audit_runtime_db_privileges.sql
```

It does not create roles, grant/revoke privileges, or mutate application data. It does not connect to a database itself.

## Important interpretation notes

- The output is an effective-privilege inventory, not a prescriptive grant list. Every required privilege must be reconciled against application queries, migrations, triggers, views, sequences and operational commands.
- A runtime role that owns tables/routines or has superuser/BYPASSRLS/DDL capability is not least privilege even if individual ACL rows look narrow.
- Trigger functions execute in invoker context unless declared SECURITY DEFINER. The caller's table privileges apply to SQL inside invoker-context triggers.
- PostgreSQL checks EXECUTE permission when a trigger is created; an existing trigger firing does not mean the application role must independently invoke its trigger function. The trigger report's `role_has_execute_acl` field is informational and must not be mistaken for a required runtime grant.
- RLS policies must be reviewed separately; effective table privileges do not prove tenant isolation.
- Default privileges are scoped to the object-creating role and schema; inspect all rows and compare them to actual object ownership.

## Validation status and next gate

- The script was added and its SQL has been reviewed statically against PostgreSQL catalog column/function names; it has **not yet been executed** against a disposable PostgreSQL instance in this workflow.
- Run it first against an ephemeral database with a deliberately restricted test role, then add assertions for expected/forbidden privileges to CI.
- Do not execute it against production or alter persistent roles/grants without deployment-owner approval.
- No role, grant, migration, application behavior or CI configuration changed.
