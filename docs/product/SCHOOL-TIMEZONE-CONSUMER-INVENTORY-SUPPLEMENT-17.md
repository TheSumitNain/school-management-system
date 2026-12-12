# School Timezone Consumer Inventory — Supplement 17

**Date:** 2026-12-09  
**Reviewed branch:** `feature/academic-assignment-lifecycle`  
**Scope:** Focused frontend re-audit of student attendance, staff attendance, and staff date-sensitive operational reports.

## Verified consumers

### Student attendance — `AttendanceManagementPage.tsx`

- Reads `timeZone` and `configured` from `useSchoolTimezone()`.
- Computes the current school date only with `schoolDateValueForTimezone(timeZone)`.
- Uses the school-local date to bound eligible academic years and attendance date selection.
- Displays an explicit unresolved-timezone warning; does not silently fall back to IST or browser-local current date.

### Staff attendance — `StaffAttendanceWorkspace.tsx`

- Reads authenticated school timezone context and derives `today` with `schoolDateValueForTimezone(timeZone)`.
- Initializes daily date and monthly view only after the school timezone is configured.
- Disables the date picker and displays a clear warning while timezone is unresolved.
- Date-only month labels explicitly use UTC for neutral calendar-label formatting; this does not convert a DATE into a tenant-local instant.
- Month/day iteration and weekday checks use UTC calendar fields for DATE-only arithmetic.

### Staff operational reports — `StaffOperationalReportsWorkspace.tsx`

- Uses the school timezone helper for date-sensitive assignment status and current-month selection.
- Blocks date-based report loading while timezone is unresolved.
- No browser-local fallback was found in the reviewed current-date paths.

### Staff workload report — `StaffWorkloadReportWorkspace.tsx`

- No direct current-time, timezone, or timestamp formatting consumer was found in this component during the focused scan. Revisit if date/time fields are added.

### Timetable management — `TimetableManagementPage.tsx`

- The focused scan found no direct timezone or current-date formatting logic in this page. Its date-sensitive business guards remain backend-owned; do not infer that backend validation is unnecessary.

## Findings

No new frontend code defect was established in these reviewed files, so this batch intentionally makes no behavioral code change. The focused attendance/report paths already use the school timezone context and fail visibly when it is unresolved. UTC usage found here is limited to DATE-only calendar arithmetic or calendar-label formatting.

## Remaining work

- Continue the full repository scan for residual fixed-IST/current-date and browser-local timestamp consumers.
- Complete the six SQL lifecycle trigger lock-order and writer-boundary design before changing those guards.
- Implement and test distinct migration/runtime database identities with production-equivalent grants.
- Complete timezone support in future domain areas (exams, fees/payments, persistent notifications and scheduled jobs) when those modules are introduced.
- Run final timezone boundary, DST, concurrency, and rollout/reconciliation suites.

**Status:** Focused frontend attendance/report audit complete; no code change warranted in this batch.
