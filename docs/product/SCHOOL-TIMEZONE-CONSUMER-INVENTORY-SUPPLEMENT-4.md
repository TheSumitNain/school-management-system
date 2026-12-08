# School Timezone Consumer Inventory — Supplement 4

**Status:** Enrollment write-path audit and archive-date confirmation  
**Branch:** feature/academic-assignment-lifecycle  
**Date:** 2026-12-08

## Enrollment insert-path audit

File: `backend/internal/repository/academic_enrollment_repository.go`

The three production enrollment creation paths all explicitly provide DATE values; the schema's `DEFAULT CURRENT_DATE` is not used by these normal application writes:

1. **Combined first admission** (`CreateStudentAdmission`): inserts `admission_date` and sets `enrolled_at` to the same explicitly parsed admission date (`$8,$8`). This is a user-selected historical/business date, not a "today" default. Preserve it exactly; do not replace it with the school's current date.
2. **Additional enrollment** (`CreateStudentEnrollment`): inserts explicit `admission_date` and `enrolled_at` arguments. The handler requires both values and parses them as date-only values.
3. **Promotion** (`PromoteStudentEnrollment`): closes the source enrollment with the supplied destination `enrolledAt` and inserts the destination enrollment with explicit admission/enrollment dates. Preserve the supplied dates and existing checks against source enrollment and recorded attendance.

The integration fixture `academic_foundation_v17_integration_test.go` contains direct SQL inserts that omit `enrolled_at`, so it exercises the schema default. Those test fixtures should use an explicit fixture date where deterministic behavior matters, or explicitly document that they are testing the database default. Do not infer a production path from that fixture.

**Conclusion:** No normal production enrollment write path found in this pass relies on the `enrolled_at DEFAULT CURRENT_DATE`. The default remains a schema-level fallback for direct SQL/other future writers. It should be removed only after a complete writer audit and a deliberate compatibility decision; do not silently change admission/enrollment dates.

## Student archive current-date defect candidate

File: `backend/internal/repository/student_profile_repository.go`

- Archiving a student closes active enrollments using `ended_at = GREATEST(CURRENT_DATE, enrolled_at)`.
- This expression uses the PostgreSQL session timezone, not the owning school's timezone.
- The operation already has `schoolID` and runs inside a transaction, so it can be changed to use a trusted, once-resolved school-local DATE supplied by the request/transaction context.
- Preserve `GREATEST(local_today, enrolled_at)`; it protects the existing CHECK constraint when a future-dated admission is archived before its first attendance day.
- Keep the archive update and audit event in the same transaction. Do not rewrite historical enrollment dates.

## Enrollment list authorization date consumers

File: `backend/internal/repository/academic_enrollment_repository.go`

- Enrollment history/directory predicates use explicit IST current date to decide whether the actor's Class In-charge assignment is effective.
- These are read authorization/visibility predicates. They must use the same resolved school-local DATE as the rest of the request.
- Existing assignment effective_from/effective_to values remain DATE-only inclusive comparisons.

## Exact migration semantics clarification

V17's `enrolled_at DEFAULT CURRENT_DATE` is an original schema default. Production admission/enrollment/promotion paths inspected here explicitly write their DATE values. V49's active replacements apply to the student attendance trigger, DOB CHECK, and physical measurement CHECK; they do not alter the enrollment column default.

## Implementation guardrails updated

1. Keep explicit user-supplied admission/enrollment/promotion DATEs unchanged.
2. For archive, supply the school's local current DATE and retain `GREATEST(local_today, enrolled_at)`.
3. Decide separately whether to retain or remove the `enrolled_at DEFAULT CURRENT_DATE` after all direct SQL writers and integrations are audited.
4. Do not treat the V17 default as evidence that the current production API silently defaults enrollment dates.
5. The school-local date provider must be resolved once per transaction/request; no per-field timezone DB calls.
6. Preserve enrollment row locking, source/destination ordering, attendance checks, and atomic audit behavior.

**No production code or migration changed in this supplement.**


---

## Additional Go timezone/date call-site audit

### Global helper limitation confirmed

`backend/internal/schooltime/date.go` currently defines one global `Asia/Kolkata` location. `DateAt`, `Today`, and `TodayDate` all use that process-wide zone. The fixed UTC+05:30 fallback is India-specific. This cannot support simultaneous tenants in different IANA timezones.

### Staff joining-date validation

`backend/internal/services/staff_account.go` defines `validStaffJoiningDate`, used by both profile creation and profile update. It directly loads `Asia/Kolkata`, falls back to fixed UTC+05:30, converts `time.Now()` into that location, and computes a date-only upper bound one calendar year ahead (including month-end clamping).

This is a school-local business date rule, not an absolute timestamp rule. The service already receives `schoolID`; pass an explicitly resolved school timezone into this validation. Preserve the one-year calendar-date rule and month-end behavior. Add tests for local midnight, leap day, and month-end in at least two different IANA zones.

### Handler date parsing

- `backend/internal/handlers/attendance_handler.go` parses `YYYY-MM-DD` with `time.Parse`. This creates a UTC-midnight Go representation of a date-only value. Do not reinterpret it as an instant or shift it when storing/returning the date.
- `backend/internal/handlers/academic_handler.go` parses academic-year start/end dates and assignment effective dates the same way. These remain date-only values; timezone affects current-day/eligibility comparisons, not the stored date.
- Attendance repository future-date and past-vs-current checks use global `schooltime.TodayDate()`; teacher assignment/class-in-charge SQL predicates still use explicit IST. These must share one school-local date resolved once for the authorized request/transaction.

### Do not blanket-replace time.Now()

The code-search results include `time.Now()` in JWT validation, TOTP verification, OTP and refresh/MFA challenge expiry, and password-breach cache TTL. These are absolute-instant or elapsed-time operations. Keep them based on UTC instants (prefer an injected clock for deterministic tests); do not convert them to school-local wall time.

By contrast, staff joining-date validation uses `time.Now()` only as the source for a school-local date-only business rule and must receive the school's timezone. Test helpers using `time.Now().UnixNano()` solely for unique fixture IDs are not timezone consumers.

### Branch-specific search limitation

GitHub code search returns results from the repository default branch, not necessarily this active feature branch. Its snippets/counts are not exhaustive evidence for the PR branch. For branch-specific verification, inspect files through the exact feature-branch ref or its Git tree/blob contents.

## Updated implementation guardrails

1. Resolve the school timezone once at an authorized boundary and pass it explicitly through service/repository calls and the transaction; helpers must not perform database lookups.
2. Keep date-only values as SQL `DATE` / validated `YYYY-MM-DD`; do not convert them as instants.
3. Keep actual event timestamps as UTC instants / `TIMESTAMPTZ`; format for display in the school's timezone.
4. Do not change authentication/security expiry, TOTP, token claims, or cache TTL to school-local time.
5. Trigger/function calendar decisions must derive timezone from the affected row's `school_id`, never the DB session timezone.
6. Preserve authorization, lock ordering, transaction boundaries, and existing eligibility rules.
7. Do not enable tenant-local date behavior until Go, SQL, frontend, scheduled jobs, and multi-timezone boundary tests are migrated.
8. The 240-file Go / 188-file migration tree count is a scope measurement, not proof every file has been exhaustively audited. Full branch-specific Go/SQL/frontend/job inventory remains open.
