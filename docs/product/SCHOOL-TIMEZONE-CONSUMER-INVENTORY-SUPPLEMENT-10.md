# School Timezone Consumer Inventory — Supplement 10

**Date:** 2026-12-09  
**Reviewed PR head:** `c9a8f4666e5f37a5dc2e94ca77480ec38fe77f16`  
**Scope:** Map application transactions that mutate the six residual trigger tables and evaluate a coordinated global serialization gate. No runtime changes.

## Platform Admin timezone update lock order confirmed

`SchoolOnboardingRepository.UpdateSchoolTimezone` in `backend/internal/repository/school_onboarding_repository.go`:
1. Begins transaction.
2. Authorizes the Platform Admin.
3. Locks the target school row `FOR UPDATE`.
4. Verifies the reviewed previous timezone and explicit confirmation.
5. Updates `schools.timezone`.
6. Inserts audit event in the same transaction.
7. Commits.

It does not currently take an advisory lock. This order can be extended to acquire a dedicated lifecycle gate **after** the school row `FOR UPDATE`, provided all application writers acquire the same gate only after any school `FOR SHARE` lock, and before any guarded domain row/advisory locks.

## Candidate coordinated gate

A single namespaced transaction advisory lock acquired:
- by Platform Admin timezone update: after `schools FOR UPDATE`;
- by tenant application writes: after `schools FOR SHARE`, before dependent domain locks;
- by direct SQL: in a BEFORE STATEMENT trigger, before executor row locks.

The row-level lifecycle guards would then use the already-held transaction gate and call `school_local_date(NEW.school_id, statement_timestamp())` without taking a school-row lock.

This is materially different from a trigger-only global lock. Every application caller must explicitly take the gate before pre-locking domain rows. If even one caller reaches the row trigger while already holding a guarded row, a direct SQL statement that holds the gate and waits for that row can deadlock with the application transaction waiting for the gate.

The gate would serialize guarded writes across all schools. It is a correctness-first candidate, not a scalability-approved design.

## Confirmed application write paths requiring coordinated acquisition

| Guarded table / lifecycle | Application path | Existing order observed | Gate must be acquired |
|---|---|---|---|
| `teacher_subject_assignments` | `AcademicRepository.RevokeTeacherSubjectAssignment` | School `FOR SHARE`, then UPDATE | After school lock, before UPDATE |
| `teacher_subject_assignments` + `timetable_entries` | `AcademicRepository.EndTeacherSubjectAssignment` | School `FOR SHARE`, then assignment and timetable rows `FOR UPDATE`, then updates | Before assignment/timetable row locks |
| `timetable_entries` | `AcademicRepository.SaveTimetablePeriod`, `ReorderTimetablePeriod` | School `FOR SHARE`, period-set advisory lock, timetable rows `FOR UPDATE`, then UPDATE | Before period-set and row locks |
| `timetable_entries` | `AcademicRepository.DeleteTimetableEntry` | No timezone lock; DELETE directly | No tenant-local today dependency: V63's DELETE branch only preserves referenced substitution history and does not compare against current/future date. Do not add timezone resolution solely for this path. |
| `auth_principals` / synchronized `users` | `UserRepository.DisableStaffAccount` | Nonlocking authorization preflight → school timezone `FOR SHARE` → principal refresh advisory lock → revalidation and user/principal `FOR UPDATE` → principal UPDATE | Gate, if adopted, after school lock and before refresh-principal advisory lock. The earlier note that this path lacked a timezone lock is superseded; see Supplement 14. |
| `staff_profiles` | `UserRepository.UpdateStaffProfile` | School `FOR SHARE`, refresh-principal advisory lock, staff timeline advisory lock, user/principal row locks, profile upsert | After school lock, before both advisory locks |
| `staff_leave_requests` | `StaffLeaveRepository.Decide` | School `FOR SHARE`, staff timeline advisory lock, leave request `FOR UPDATE`, status UPDATE | After school lock, before staff timeline and request row locks |
| `staff_leave_requests` | `StaffLeaveRepository.Cancel` | School `FOR SHARE`, request state read/row lock, status UPDATE | After school lock, before request row lock |
| `staff_leave_requests` | Manual staff attendance leave correction | Requires separate call-site verification; may insert an approved leave request while correcting attendance | Before attendance/timeline/profile/request locks |

The table is a confirmed minimum, not an exhaustive certification of all SQL callers. Repository-wide search and PostgreSQL integration coverage are still required.

## Important existing contracts to preserve

- V92 substitution validation's timetable-entry → staff/user `FOR SHARE` → assignment row → V61 slot lock order.
- V72/V94 leave slot lock key and deterministic weekday/period order.
- V69 profile-inactivation `pg_try_advisory_xact_lock` behavior.
- V70 refresh-principal lock ordering for principal lifecycle.
- Existing school timezone snapshot verification and stale-context errors.
- V97 staff-attendance school-row `FOR SHARE` guard remains separate.

## Required implementation and test gates

Before implementing:
1. Search every SQL mutation and repository method touching the six tables, including indirect writes from triggers and status synchronization.
2. Confirm every app transaction obtains the lifecycle gate before its first relevant domain row lock; for operations without timezone semantics, decide whether to add school timezone resolution or acquire only the gate.
3. Add a BEFORE STATEMENT trigger to each guarded table (with carefully scoped event coverage) so direct SQL obtains the gate before row processing.
4. Add the gate to the Platform Admin timezone update after `schools FOR UPDATE`.
5. Prove no transaction acquires the gate after holding a guarded row or any lock needed by a transaction holding the gate.
6. Add two-connection PostgreSQL tests for all application/direct SQL pairs, reverse order, multi-row/multi-school updates, mixed-table transactions, and timezone updates.
7. Measure contention under a representative 25–30-school workload before accepting a globally serialized write path.

A multi-school direct statement is safe from school-key ordering only if the global gate is acquired before any affected row lock. A row-level per-school advisory key cannot provide that guarantee.

## Decision

A coordinated global gate is the first candidate that can serialize arbitrary multi-school direct SQL statements without guessing the row visitation order. It is **not safe as a trigger-only change**, and it may be too contentious. The next implementation step remains a complete caller audit plus a measured concurrency design; do not create the six-trigger timezone migration yet.

**Status:** Design only. No runtime code, migration, trigger, or lock behavior changed.


### Clarification — timetable-entry deletion is not a date-sensitive lifecycle write

A follow-up read of the installed V63 function and `AcademicRepository.DeleteTimetableEntry` confirms that DELETE only rejects removal when substitution history references the timetable entry. The current/future `cover_date` comparison runs only for UPDATE. Therefore, this DELETE path does not need a school-local date or timezone lock merely to preserve that history rule. Any future shared serialization gate should be scoped to the actual guarded event set, not added indiscriminately to every mutation of the table.



### Caller-order correction

The `DisableStaffAccount` caller was subsequently updated to acquire and verify the school timezone after its nonlocking authorization preflight and before the principal advisory lock. The row above reflects that current feature-branch implementation; Supplement 14 records the full call-site review and the remaining direct-SQL limitation.
