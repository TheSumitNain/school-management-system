# School Timezone Consumer Inventory — Supplement 9

**Date:** 2026-12-09  
**Reviewed PR head:** `7532f66c4ab32aff853354879bf2d757e4b652f9`  
**Scope:** Validate statement-level/global advisory-lock alternatives against real application lock acquisition order. Design analysis only.

## V97 staff-attendance trigger: separate finding

V97's `validate_staff_attendance_date()` obtains `schools FOR SHARE` from a row-level trigger, then calls `school_local_date()`.

The attendance trigger's target attendance row is already in the UPDATE/INSERT row-processing path when the BEFORE ROW trigger runs. However, the timezone update only changes the parent `schools` row and does not subsequently acquire attendance-record locks. Application attendance writes acquire the school `FOR SHARE` lock before profile/attendance locks. Because the two shared locks are compatible, the reviewed path does not show the same cycle as a parent-row lock requested by an operation that later needs the attendance row.

This does not prove every direct multi-row attendance statement is deadlock-free, but V97's school-row lock should not be mechanically removed or folded into the six-trigger migration. Keep it as a separate tested contract.

## Statement-level global advisory lock: rejected as a drop-in fix

A global transaction advisory lock acquired by a BEFORE STATEMENT trigger would precede row locks for an ordinary direct SQL statement and could avoid arbitrary per-school lock acquisition order. But it is not safe to add only at the trigger layer because several application workflows explicitly pre-lock domain rows before issuing the statement that fires the row trigger.

Verified examples:

### Teacher assignment end / timetable replacement

`academic_assignment_repository.go`:
- Acquires school `FOR SHARE` first.
- Locks the assignment row `FOR UPDATE`.
- Locks linked timetable entries `FOR UPDATE` in ID order.
- Locks the replacement assignment `FOR UPDATE`.
- Then issues `UPDATE timetable_entries` and `UPDATE teacher_subject_assignments`.

If a direct SQL writer acquires a global statement lock first and then waits for one of these pre-locked timetable/assignment rows, while the application transaction already holds that row and then waits for the global lock in its statement trigger, the two transactions can deadlock.

### Timetable period edit/reorder

`timetable_repository.go`:
- Acquires school `FOR SHARE`.
- Acquires the timetable-period-set advisory lock.
- Explicitly locks affected timetable entries `FOR UPDATE`.
- Locks period rows.
- Then issues updates that fire timetable triggers.

A statement-level global lock added only in SQL would be acquired after those explicit row locks in the application path, so it has the same inversion risk against direct SQL.

### Leave approval

`staff_leave_repository.go`:
- Acquires school `FOR SHARE`.
- Acquires per-staff timeline advisory lock.
- Locks the leave request row `FOR UPDATE`.
- Updates status; V72/V94 then acquires deterministic per-slot advisory keys in the trigger.

A new global lock must preserve this ordering and cannot be assumed safe merely because the trigger is BEFORE STATEMENT.

### Employment profile update

`user_repository.go`:
- Acquires the principal refresh advisory lock.
- Acquires target user/principal rows `FOR UPDATE`.
- Checks leave constraints.
- Upserts the staff profile and may change employment status, firing the lifecycle trigger.

Again, the trigger-level lock is reached after other locks.

## What a global protocol would actually require

A global statement lock is only viable if every application transaction touching any guarded table acquires that same global lock before any relevant domain row or slot lock, while the Platform Admin timezone-update path follows a compatible order. This would require a broad audit and coordinated changes across assignment, timetable, leave, employment, principal/login, and direct SQL entry points. It would also serialize unrelated schools' lifecycle writes globally.

That is too invasive to introduce as a local trigger patch and is not justified without measured throughput evidence and complete lock-graph tests.

## Per-school advisory lock: remaining direct SQL issue

A per-school key is less contended, but a row-level trigger cannot guarantee sorted acquisition across a multi-school statement: the executor can reach affected rows in a non-deterministic order. A direct multi-school statement can therefore acquire school keys in different orders from another statement. Application code being tenant-scoped is not a database-level guarantee for privileged direct SQL.

A per-school row-trigger protocol must not be enabled until the database write contract is explicit and enforced for multi-school statements, or a reliable statement-level mechanism can identify and pre-lock the complete affected school set before row processing.

## Decision and next safe work

- Keep V97 unchanged and test it independently.
- Do not add a global BEFORE STATEMENT lock as a trigger-only patch.
- Do not add per-school row-trigger locks while multi-school direct SQL semantics remain undefined.
- Do not alter V61/V72/V92/V94 advisory keys or principal/profile lock contracts.
- Next, inspect and document the exact Platform Admin timezone update transaction and all remaining direct SQL write entry points. Then decide whether privileged lifecycle SQL is contractually restricted to one school per transaction, or whether a broader serialization protocol is required.
- Only after the lock protocol is enforceable should a forward-only migration replace the six fixed-IST date expressions.

**Status:** No runtime code, migration, trigger, or lock behavior changed.
