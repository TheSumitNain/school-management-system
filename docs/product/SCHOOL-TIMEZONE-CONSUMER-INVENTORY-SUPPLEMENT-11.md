# School Timezone Consumer Inventory — Supplement 11

**Date:** 2026-12-09  
**Reviewed PR head:** `de5342419ab6156d3d496a56e40910ea36c8a9ab`  
**Scope:** Close an authenticated calendar-context gap in timetable API writes and record remaining lifecycle callers. Runtime fix is included in the reviewed head.

## Timetable API context gap found and fixed

The repository methods `SaveTimetablePeriod` and `ReorderTimetablePeriod` already call `attendanceCalendarSnapshot` and `lockAndVerifySchoolTimezone`. However, `TimetableHandler` was passing `c.Request.Context()` directly, without bridging the authenticated timezone from Gin middleware via `middleware.SchoolCalendarFromContext(c)` and `schooltime.WithCalendar`.

This meant those HTTP operations could reach the repository without the Calendar required by its fail-closed contract. Repository integration tests had Calendar contexts, so they did not expose the HTTP-boundary gap.

The following changes were made:
- Added `timetableOperationContext(c)`, which passes only the authenticated middleware Calendar into the operation context. It does not infer timezone from browser, request payload, or default.
- Wired Save Period and Reorder Period handlers through that context helper.
- Added timezone-not-configured/changed/invalid conflict mapping to the timetable handler.
- Added unit coverage proving a configured `Asia/Dubai` context is propagated and unresolved timezone remains unresolved.

## Timetable entry write gap found and fixed

`SaveTimetableEntry` fires V63's current/future substitution guard on INSERT and UPDATE, but its repository method did not previously resolve the authenticated Calendar or lock/verify the school's timezone before the write.

The repository now:
1. Resolves the authenticated school Calendar snapshot.
2. Acquires and verifies the school's timezone lock.
3. Only then performs timetable entry validation and INSERT/UPDATE.

The HTTP Save Entry handler now also passes `timetableOperationContext(c)`. Existing repository integration callers already attach a Calendar context. The update preserves the V61 timetable-entry/slot advisory lock order because the school timezone lock is acquired before the entry write begins.

Files changed:
- `backend/internal/handlers/timetable_handler.go`
- `backend/internal/handlers/timetable_handler_timezone_context_test.go`
- `backend/internal/repository/timetable_repository.go`

Commits:
- `c4c7c27` — repository timezone lock before timetable entry writes.
- `c9d5ef9` — authenticated Calendar bridge in timetable handlers.
- `de53424` — handler Calendar context tests.

## Additional lifecycle caller findings

### Manual staff Leave from Daily Attendance

`StaffAttendanceRepository.MarkLeave` inserts an approved `staff_leave_requests` row and a linked `staff_attendance_records` row. It already resolves and locks the school timezone before acquiring the staff leave-timeline advisory lock, active staff profile lock, and then inserting the leave request. This is an important caller for any future shared lifecycle serialization gate.

Staff attendance correction also updates or inserts an approved leave request after taking the school timezone lock and staff timeline lock, then locking attendance and linked leave rows. Preserve this established order.

### Account disable

`UserRepository.DisableStaffAccount` acquires `refresh-principal:<principal>` advisory lock, then locks target `users` and `auth_principals` rows, and updates the canonical `auth_principals.status`. It does not currently acquire the school timezone row lock or Calendar. The V67/V70 triggers run only for an actual transition to disabled and compare current/future substitution dates. Any tenant-local replacement must give this operation the same verified timezone/serialization contract before its principal lock, without reversing V70/V92 principal-lock ordering.

### Password, username and re-enable operations

`ChangeStaffPassword`, `ResetStaffPassword`, `UpdateStaffAccount`, and `EnableStaffAccount` also acquire refresh-principal advisory locks and update `users` and/or `auth_principals`. Most do not change status; a trigger-level BEFORE STATEMENT gate on every UPDATE to these tables would therefore serialize unrelated credential/username changes too. Account re-enable changes status to active and is not the disable guard condition, but a broad statement trigger would still include it.

This is a material contention consideration for a global gate. A transition-only row trigger cannot safely acquire a new global gate after the target row lock; a BEFORE STATEMENT trigger cannot inspect OLD/NEW transition values before row locks. The exact scope/performance trade-off must be addressed explicitly.

## Remaining known gaps and safe boundaries

- `DeleteTimetableEntry` invokes the V63 history-protection path, but its DELETE branch checks only whether any substitution history references the entry; it does not compare current/future dates. It does not need a tenant-local today calculation for that branch. Preserve history protection.
- `SaveTimetableEntry` now has a Calendar lock, closing its application-side timezone race before V63's current/future slot validation.
- V97 staff attendance remains a separate school-row `FOR SHARE` trigger contract.
- The six active fixed-IST trigger functions remain unchanged. No lock-gate migration is approved.
- Global statement-gate feasibility still requires exhaustive mutation caller audit and PostgreSQL concurrency tests. A trigger-only patch remains unsafe.

**Status:** Timetable runtime context/lock gap fixed; remaining lifecycle trigger migration is still design-blocked.


## Account-disable timezone lock gap fixed

A further caller review found `UserRepository.DisableStaffAccount` was reaching the V67/V70 disable lifecycle triggers after acquiring the refresh-principal advisory lock and target account row locks, but without the tenant timezone snapshot/row lock. The repository now calls `lockStaffProfileSchoolTimezone` immediately after beginning the transaction and before the refresh-principal advisory lock. The Staff Handler now bridges the authenticated school Calendar and returns HTTP 409 when it is unresolved; a handler test verifies the repository service is not called without a configured timezone.

Commits:
- `f04a630` — repository timezone lock before account-disable lifecycle locks.
- `f8bc65f` — authenticated Calendar bridge and timezone conflict response.
- `c41ae42` — unresolved-timezone handler test.

This preserves the existing refresh-principal advisory lock and row-lock order. The V67/V70 trigger date expressions remain fixed IST until the separate safe trigger migration is designed.
