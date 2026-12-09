# School Timezone Consumer Inventory — Supplement 12

**Date:** 2026-12-09  
**Reviewed PR head:** `f7de6a92bbc8445d28fee56f6a94d27bfb1066dd`  
**Scope:** Staff credential/account mutation caller audit and manual Leave/Attendance lock-order verification. No additional runtime change is required for these reviewed paths.

## Staff credential and account mutation audit

The following repository methods were reviewed against V67/V70 trigger events and lock order:

| Method | Writes | Lifecycle date trigger? | Result |
|---|---|---|---|
| `ChangeStaffPassword` | `users.password_hash`, `auth_principals.token_version` | No status column update | No tenant calendar dependency |
| `ResetStaffPassword` | `users.password_hash`, `auth_principals.token_version` | No status column update | No tenant calendar dependency |
| `UpdateStaffAccount` | `users.username`, `auth_principals.token_version` | No status column update | No tenant calendar dependency |
| `EnableStaffAccount` | `auth_principals.status='active'`, credential fields | Status trigger can fire, but V70 guard is specifically `OLD.status='active' AND NEW.status='disabled'` | No current/future disable guard on re-enable |
| `DisableStaffAccount` | `auth_principals.status='disabled'` | Yes, V67/V70 disable guards | Calendar bridge + school timezone lock added in previous batch |
| `UpdateStaffProfile` | `staff_profiles.employment_status` and profile fields | Yes, V70 inactivation guard | Already resolves and locks school timezone before refresh/profile locks |

Do not add timezone dependencies to password or username changes solely because they update `auth_principals`: the relevant SQL triggers are column-scoped to status updates, and those methods do not update status. Token/session expiry remains absolute-time behavior.

Re-enable changes status to active, not disabled. The V70 principal lifecycle guard's current/future substitution predicate is not evaluated for that transition. It therefore does not need a local-today snapshot. This distinction should be preserved rather than broadly locking all auth-principal writes.

## Manual Staff Attendance / Leave lock-order audit

Reviewed `StaffAttendanceRepository.MarkLeave` and `UpdateLeave`:

1. Begin transaction and authorize attendance permissions.
2. Resolve the authenticated Calendar's school-local today.
3. Lock and verify the school's configured timezone.
4. Acquire the existing per-school/staff leave-timeline advisory lock.
5. For new Leave, lock active staff profile eligibility before inserting the canonical approved leave request and linked attendance row.
6. For correction, read identity, acquire timeline lock, then lock/recheck attendance row and linked leave request before update/insert.
7. V94's leave trigger retains its existing refresh-principal and deterministic timetable-slot advisory lock sequence.

The Calendar snapshot is computed before the school row lock, but `lockStaffAttendanceSchoolTimezone` verifies the same expected timezone while acquiring the row lock. If Platform Admin changes the timezone in between, the operation fails with the timezone-changed conflict; if the operation obtains its shared lock first, the timezone update waits until it commits. Do not remove this verification or move it after domain locks.

## Remaining SQL lifecycle trigger work

The six active fixed-IST trigger functions remain:
- V60 teacher-subject assignment revoke guard.
- V63 timetable substitution-history guard.
- V67 canonical login disable guard.
- V70 canonical principal disable guard.
- V70 staff profile inactivation guard.
- V94 approved leave versus active substitute coverage guard.

No replacement migration was created in this batch. Direct SQL writers and all trigger lock orders still need a proven serialization contract. The global gate remains a candidate only, not an approved implementation.

## Validation and next acceptance work

- Existing staff account lifecycle integration tests attach a real school Calendar context; the new disable timezone lock uses the same context contract.
- Handler test covers unresolved timezone rejection before the disable service is called.
- The latest GitHub Actions attempts were cancelled; rerun current-head CI after this audit commit and report actual outcomes.
- Next concurrency work must test direct SQL versus Platform Admin timezone update, application leave approval versus substitution creation, staff profile inactivation versus substitution creation, timetable edits versus substitution history, and multi-tenant isolation without changing existing advisory key formats.


## CI regression discovered and lock-order correction

The first backend CI run after adding the account-disable timezone lock exposed two issues:
- The lock was acquired before repository-level authorization, causing unauthorized/cross-school calls to return a timezone error instead of the established `ErrUserNotFound` response.
- Two successful disable concurrency tests did not attach the authenticated school Calendar.

The repository flow is corrected to:
1. Perform a non-locking target + actor permission preflight (no domain row locks).
2. Resolve and lock/verify the school timezone.
3. Acquire the existing `refresh-principal:<id>` advisory lock.
4. Re-run the same authorization predicate with `FOR UPDATE OF target, target_principal`, then perform the canonical disable.

This preserves the security response for unauthorized/cross-school targets and ensures the timezone lock still precedes every domain/advisory lock. The two race integration tests now attach the fixture school's Calendar. The original failing run identified four test failures in these areas; a new run is required to verify the correction.

Commits: `03feb12`, `54ceae7`, `8f074b6`, `c02e0a5`, `a9be585`.


## Follow-up CI compile correction

The backend CI run for `a1d752f` caught an unintended edit-side effect: while moving the `targetUserID` declaration into the staff-disable function, the declaration in `ResetStaffPassword` had also been removed. The declaration has been restored in `ResetStaffPassword` without changing its credential/refresh lock behavior. The corrected code is in `1fa3e9a`; a new backend/frontend CI run was created for that head and is pending/in progress.