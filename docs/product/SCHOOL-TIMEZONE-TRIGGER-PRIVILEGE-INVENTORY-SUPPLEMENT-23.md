# School Timezone Trigger Execution-Privilege Inventory — Supplement 23

**Date:** 2026-12-09  
**Scope:** Exact trigger/helper execution context observed in the timezone and substitution lifecycle migrations.

## Confirmed function execution modes

| Function | Migration | Execution mode | Security implications |
|---|---|---|---|
| `public.grant_staff_substitution_permissions()` | V60 | `SECURITY DEFINER`, fixed `search_path=pg_catalog,public` | Explicitly revokes all EXECUTE from PUBLIC; attached to AFTER INSERT on schools. Its owner and trigger-owner relationship must be preserved/verified during role migration. |
| `public.school_local_date(bigint,timestamptz)` | V96 | Default invoker | Reads `public.schools`; caller needs the required SELECT access. |
| `validate_student_birth_date_school_timezone()` | V99 | Default invoker | Locks affected school row `FOR SHARE`, then calls `school_local_date`. |
| `validate_student_physical_date_school_timezone()` | V99 | Default invoker | Same school-row lock and local-date helper dependency. |
| `guard_v88_timetable_assignment_effective_range()` | V101 | Default invoker | Locks school row `FOR SHARE`, calls helper, reads assignment tables. |
| `guard_v93_teacher_assignment_future_substitutions()` | V101 | Default invoker | Locks school row `FOR SHARE`, calls helper, reads substitution/timetable/assignment tables. |
| V97/V98 attendance trigger functions | V97/V98 | Default invoker in inspected definitions | Lock school row and evaluate local-date helper; caller grants must cover those operations. |
| V102 assignment default/guard functions | V102 | Default invoker in inspected definitions | Lock school row and read assignment/academic relations. |

The older V60 substitution lifecycle trigger functions and their V63/V67/V70/V94 replacements are also ordinary invoker-context trigger functions in the inspected definitions; their SQL accesses must be included in the runtime privilege matrix.

## Important PostgreSQL implications

- Trigger functions are not automatically privileged merely because they are triggers. Unless declared `SECURITY DEFINER`, their SQL executes with the invoking role's privileges.
- A caller invoking `school_local_date` must be allowed to execute it (PostgreSQL normally grants function EXECUTE to PUBLIC by default unless revoked) and the function's invoker must have SELECT on `schools`.
- The trigger's `SELECT ... FOR SHARE` on `schools` requires suitable SELECT privileges and compatible row-security policy. It does not require the API role to own the table.
- The timezone trigger functions also read or lock domain tables; grant derivation must include the complete SQL body, not only the direct API repository query.
- V60 `grant_staff_substitution_permissions()` is a special case: its PUBLIC EXECUTE revocation is explicit and it is SECURITY DEFINER. Do not make the runtime role an owner or grant it EXECUTE merely to make school creation work; trigger invocation and function execution privilege checks need to be tested with the intended owner/creator role.
- V4 explicitly documents that the application role should have only INSERT/SELECT on `audit_events`, with UPDATE/DELETE/TRUNCATE denied and ownership kept separate. This is an existing least-privilege requirement that the current CI superuser does not verify.

## Required role-migration tests

1. Create object-owner, migrator, runtime and test-provisioning roles in an ephemeral PostgreSQL database.
2. Apply the full migration chain using the intended migrator/owner arrangement.
3. Inspect `pg_proc.prosecdef`, `proconfig`, `proowner`, `pg_trigger.tgfoid`, object owners and ACLs for every trigger function.
4. Confirm `school_runtime` can execute all required API paths including onboarding, school-local date guards, student/staff attendance, staff profile inactivation, account disable, substitution, timetable and leave approval.
5. Confirm runtime cannot mutate/delete/truncate audit events, alter schema objects, disable triggers, assume owner/migrator, or bypass row security.
6. Exercise timezone-update concurrency and direct SQL writes under the exact runtime identity.
7. Assert `school_local_date` fails closed for missing/unconfigured/invalid timezone even under runtime grants.
8. Assert V60's SECURITY DEFINER function has the intended fixed search path, non-runtime owner, revoked PUBLIC EXECUTE and no unsafe dynamic SQL.

## Decision

No grants, owners, function security modes, trigger definitions or CI credentials changed. The inventory is intentionally scoped and not a complete database-wide privilege manifest. A full table/sequence/view/function grant matrix is still required before implementing role separation.
