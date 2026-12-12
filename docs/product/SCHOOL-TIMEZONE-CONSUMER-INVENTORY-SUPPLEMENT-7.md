# School Timezone Consumer Inventory — Supplement 7

**Date:** 2026-12-09  
**Reviewed PR head:** `8ded7b52f956176d590b5c8a4188651d70d7afa5`  
**Scope:** Active SQL trigger/function date boundaries in staff substitution, timetable and leave-overlap lifecycle. Read-only audit; no runtime changes.

## Finding

The earlier V60/V63/V67/V70/V71/V72/V94 trigger definitions are not all superseded by V101/V102. V101 replaces only the V88 timetable-assignment effective-range guard and V93 teacher-assignment future-substitution guard. V102 replaces the V87/V89 assignment effective-date defaults. Several independent triggers still compare cover DATE values against fixed IST or the database session date.

These are active residual tenant-timezone consumers. The timezone initiative must not be called complete while they remain.

## Active residual date boundaries

| Installed function (latest defining migration) | Trigger/table | Current comparison | Required school-local boundary |
|---|---|---|---|
| `guard_v60_substitution_assignment_lifecycle` (V60) | `teacher_subject_assignments` revoke | `CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata'` | School-local today for `OLD.school_id` |
| `guard_v60_timetable_substitution_history` (V63) | `timetable_entries` update | `v_today_ist` from fixed IST | School-local today for affected timetable school |
| `guard_v60_substitution_login_lifecycle` (V67) | `users` status disable | `CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata'` | School-local today for `NEW.school_id` |
| `guard_v60_substitution_principal_lifecycle` (V70) | `auth_principals` status disable | Fixed IST after resolving staff school | School-local today for resolved staff school |
| `guard_v60_substitution_staff_lifecycle` (V70) | `staff_profiles` employment inactive | Fixed IST | School-local today for `NEW.school_id` |
| `guard_v71_leave_approval_against_substitution` (V94) | `staff_leave_requests` approval | Fixed IST when checking current/future active cover | School-local today for `NEW.school_id` |

### Superseded / not a current-day boundary

- V60's original `guard_v60_substitution_login_lifecycle` used `CURRENT_DATE`; V67 replaced it with fixed IST. The installed V67 definition still needs tenant migration.
- V60's original `guard_v60_substitution_staff_lifecycle` and principal lifecycle definitions were replaced by V70, but the installed V70 definitions still use fixed IST.
- V60's original timetable history guard was replaced by V63; V63 still uses fixed IST.
- V71's leave approval guard was replaced by V72 and narrowed by V94. The latest V94 function still uses fixed IST.
- V92 changes `validate_v60_staff_substitution` lock modes/order, not a current-day comparison. Preserve its FOR SHARE behavior and ordering.
- `guard_v71_substitution_against_approved_leave` checks DATE-range overlap without a current-day boundary; do not add an unnecessary timezone dependency to it.
- V101/V102 cover assignment effective-range/default logic, not the independent substitution/profile/login/leave triggers listed above.

## Critical lock-order warning

Do not mechanically insert `SELECT ... FROM schools FOR SHARE` at the top of every row-level trigger in this inventory.

PostgreSQL invokes a row-level UPDATE trigger after the target row has entered the UPDATE row-lock path. Several affected triggers run on `teacher_subject_assignments`, `timetable_entries`, `users`, `auth_principals`, `staff_profiles` and `staff_leave_requests`. The application-side timezone-aware operations already acquire the school timezone lock before dependent domain locks in some paths. Adding a school-row lock from a row-level trigger after the domain row lock can invert that order and introduce a deadlock cycle (application: school → domain row; direct SQL: domain row → school).

Before writing a forward migration, map each trigger's complete caller and lock graph, including:
- substitution create/cancel and timetable edit/reorder;
- teacher assignment revoke/end and replacement;
- staff employment inactivation and account/login disable;
- leave approval and its V72/V94 deterministic slot advisory locks;
- Platform Admin timezone update;
- direct SQL writers and the existing V61/V62/V69/V92 lock protocols.

A safe design must preserve existing advisory key formats, deterministic ordering, FK lock compatibility and transaction boundaries. It must also define how direct SQL writes serialize with timezone changes without acquiring a parent-school lock after a conflicting domain row lock. If that cannot be proven, keep the affected tenant-local enforcement gated rather than shipping a partial trigger patch.

## Recommended next implementation batch

1. Trace the application transaction and trigger lock order for each affected mutation using exact repository call sites and existing concurrency integration tests.
2. Decide one compatible serialization protocol for both application and direct SQL paths; document its lock acquisition order before coding.
3. Add a forward-only migration replacing the six active function bodies with tenant-local date resolution. Keep all existing validation, error SQLSTATE/constraint names, leave projection behavior, slot lock keys and history rules unchanged.
4. Add migration preflight requiring every school to have an explicitly reconciled, Go/PostgreSQL-valid IANA timezone, consistent with V97/V98/V99/V101/V102.
5. Add real PostgreSQL concurrency tests for timezone update versus each affected writer, plus Kolkata/Dubai/London/Los Angeles boundary tests and rollback checks.
6. Only then update the rollout design status. Do not rewrite historical migration files.

**Status:** Audit finding confirmed from the migration chain at the reviewed PR head. No migration or runtime code was changed in this supplement.
