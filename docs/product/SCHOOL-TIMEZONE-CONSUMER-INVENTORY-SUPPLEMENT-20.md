# School Timezone Consumer Inventory — Supplement 20

**Date:** 2026-12-09  
**Scope:** Exact trigger-side lock acquisition audit for V63, V67, V70, V92 and V94.

## Confirmed trigger lock behavior

### V63 — timetable substitution history

The replacement function `guard_v60_timetable_substitution_history` runs on timetable-entry UPDATE. It checks historical/future substitution references and, when the teacher/day/period assignment changes, acquires the substitution slot advisory key using the new teacher, weekday and period. This occurs inside a row-level UPDATE trigger, after PostgreSQL has entered the target timetable-row update path.

Application timetable period save/reorder paths acquire the school timezone row lock and period-set advisory lock before locking timetable rows. The trigger's slot advisory acquisition therefore cannot be assumed to match the application's pre-row lock order. No trigger-only school-row lock should be introduced here.

### V67 — login lifecycle

The replacement `guard_v60_substitution_login_lifecycle` runs when a user's status changes to disabled and checks active/future substitution coverage using fixed IST. It executes as part of the users-row UPDATE path. The checked function does not acquire the school timezone row lock or the substitution slot advisory key.

### V70 — principal and staff lifecycle

The replacement `guard_v60_substitution_principal_lifecycle` checks future coverage when a staff auth principal transitions active → disabled. It looks up the staff school through `staff_profiles` and checks substitutions for either original or substitute teacher.

The replacement `guard_v60_substitution_staff_lifecycle` checks future coverage when employment status transitions to inactive. Both are row-level lifecycle guards and currently use fixed IST. Neither function establishes a common pre-row school-timezone lock protocol for arbitrary direct SQL updates.

### V92 — substitution eligibility

V92 intentionally changes substitution validation to use `FOR SHARE` for original/substitute staff profile and user eligibility rows. It retains `FOR UPDATE` for timetable entry and teacher assignment, plus the existing slot advisory lock. This was a deliberate deadlock mitigation and must be preserved.

### V94 — leave approval

V94 narrows slot locking to academic years overlapping the leave range and retains deterministic weekday/period ordering. It still checks current/future coverage using fixed IST. Its trigger executes in the leave-request UPDATE path, after the target request row has entered the UPDATE lock path.

## Safety conclusion

The remaining lifecycle guards do not all share one pre-row lock point. Their target tables and application lock sequences differ. A common row-level school lock added inside these functions would be too late to guarantee a global order and could invert application locks. A trigger-only global advisory gate is also unsafe until every application writer is coordinated to acquire the same gate before its domain locks.

Do not alter these triggers in this batch. The safe next prerequisite is a complete caller/role inventory:
1. Identify every application statement that changes the guarded columns.
2. Prove each path acquires the agreed gate before target-row/domain/advisory locks.
3. Establish whether production runtime DB credentials can execute direct DML and whether CI exercises those grants.
4. Test concurrent app/app and app/direct-SQL transactions for V63 timetable edits, V67 login disable, V70 principal/staff disable, and V94 leave approval.
5. Only then choose between a coordinated gate, restricted write functions, or a deployment-approved direct-SQL contract.

The currently inspected repository still uses the same configured DB credentials for API and migration commands, and checked-in deployment provisioning does not establish production role separation. Do not infer that production is running as superuser; the checked-in repository simply cannot certify least privilege.

## Outcome

No runtime or migration behavior changed. This supplement records exact trigger lock points and preserves the six fixed-IST lifecycle-trigger items as explicit rollout blockers.
