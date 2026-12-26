# School Timezone Consumer Inventory — Supplement 14

**Date:** 2026-12-09  
**Reviewed PR head:** `97e439df2a0a7dc8f2e6afd65f5c3047cbdd438d`  
**Scope:** Follow-up caller and trigger-timing audit for the six active substitution lifecycle date guards. Read-only design audit; no runtime changes.

## Additional application call-site verification

The following paths were read from the feature branch, not inferred from default-branch code search:

| Path | Confirmed acquisition order | Relevance |
|---|---|---|
| `AcademicRepository.CreateStaffSubstitution` | authorize → school timezone `FOR SHARE` via `lockAndVerifySchoolTimezone` → read timetable entry → INSERT substitution; V60/V62 row triggers then lock timetable, profile/user, assignment and slot rows | Tenant timezone lock is already acquired before the trigger's dependent row locks. A shared lifecycle gate, if adopted, must be acquired immediately after timezone lock and before the timetable read / INSERT. |
| `AcademicRepository.CancelStaffSubstitution` | authorize → school timezone `FOR SHARE` → substitution row `FOR UPDATE` → status UPDATE | Does not itself update one of the six guarded tables. Cancellation is nevertheless a dependency of lifecycle conflict resolution; don't add a date-trigger gate without proving it is part of the same atomic protocol. |
| `AcademicRepository.EndTeacherSubjectAssignmentWithResolutions` | authorize → school timezone `FOR SHARE` → assignment `FOR UPDATE` → linked timetable rows `FOR UPDATE` in ID order → replacement assignment `FOR UPDATE` → timetable UPDATE/DELETE → assignment UPDATE | Must acquire any shared gate after timezone lock but before the first assignment row lock. The timetable UPDATE trigger is date-sensitive; DELETE's V63 branch is history-only. |
| `AcademicRepository.RevokeTeacherSubjectAssignment` | authorize → school timezone `FOR SHARE` → assignment UPDATE (implicit target-row lock) | Gate must precede UPDATE. V60 assignment lifecycle trigger compares current/future active cover. |
| `UserRepository.DisableStaffAccount` | nonlocking authorization preflight → school timezone lock → `refresh-principal` advisory lock → revalidate and lock target user/principal → canonical principal UPDATE | The earlier Supplement 10 row saying this path currently lacks timezone lock is stale; this path already acquires it. Any shared gate must be after school lock and before principal advisory lock. |
| `StaffAttendanceRepository.MarkLeave` | authorization → school timezone lock → staff leave-timeline advisory lock → staff profile locks → INSERT approved leave request → INSERT attendance | Gate must precede timeline/profile locks if this write participates in the V94 leave-approval trigger protocol. |
| `StaffAttendanceRepository.UpdateLeave` | authorization → school timezone lock → observe attendance row → staff timeline advisory lock → attendance row `FOR UPDATE` → linked leave request `FOR UPDATE` or INSERT approved leave request | Gate must precede the timeline advisory lock and all subsequent row locks if V94 is covered. |
| `AcademicRepository.SaveTimetablePeriod` / `ReorderTimetablePeriod` | school timezone lock → period-set advisory lock → timetable rows `FOR UPDATE` → UPDATE | Gate must precede the period-set advisory lock. |

### Correction to Supplement 10

The `DisableStaffAccount` row in Supplement 10 said the path currently does not call a school timezone lock. That statement was accurate for an earlier code state but is no longer true at this reviewed head. The implementation was subsequently changed to acquire and verify the school timezone before the principal advisory lock and account row locks. Supplement 10 should be read with this correction.

## Trigger timing and the global-gate limitation

The proposed BEFORE STATEMENT gate avoids the specific row-trigger inversion only when it is the first relevant lock in the transaction. It is not a universal guarantee for arbitrary direct-SQL transactions:

1. A transaction may first update an unrelated table and acquire row locks.
2. It may then issue a statement against one of the guarded tables, acquiring the gate in that statement's BEFORE STATEMENT trigger.
3. Another transaction may already hold the gate and later need a row locked by the first transaction.
4. The first transaction waits for the gate while the second waits for the first transaction's row: a deadlock remains possible.

Mixed-table transactions and multiple guarded statements make statement-level gate acquisition order-dependent. A BEFORE STATEMENT trigger cannot retroactively acquire the gate before locks taken by earlier statements in the same transaction.

Consequently, the global gate proposal is **not yet proven safe for arbitrary direct SQL**. It is safe only under an enforceable transaction contract that ensures the gate is the first conflicting lock for every writer, or where direct write privileges are constrained to approved procedures/roles that enforce that contract. The repository has not yet established such a database privilege boundary. Do not implement the proposed gate on the assumption that a BEFORE STATEMENT trigger alone solves all direct-SQL lock inversions.

## Updated decision

- The confirmed application callers mostly follow school-lock-first ordering, and `DisableStaffAccount` has already been corrected to do so.
- V92's substitution validator still has its carefully ordered timetable-row → profile/user `FOR SHARE` → assignment-row → V61 slot-advisory sequence. Do not change it while solving current-day date lookup.
- V94's leave approval guard keeps deterministic `(weekday, period_id)` slot lock ordering; preserve its lock-key format.
- The six fixed-IST trigger comparisons remain active and must be migrated before timezone rollout is complete.
- A single global advisory gate is a candidate only if direct SQL writers can be constrained to an enforceable pre-lock protocol. Otherwise design a different mechanism (for example, narrowly scoped stored procedures/privileges or a per-school transaction protocol with deterministic multi-school acquisition) and prove it with two-connection PostgreSQL tests.
- No trigger, migration, or application runtime code was changed in this supplement.

**Status:** Further caller/timing audit completed; global-gate approach remains unapproved and not certified safe.
