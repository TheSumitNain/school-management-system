# School Timezone Consumer Inventory — Supplement 6

**Branch:** `feature/academic-assignment-lifecycle`

## Scope

This supplement records the first frontend source audit after the trusted staff timezone context was transported to the authenticated workspace. It is an implementation inventory, not a claim that all frontend date consumers have been migrated. Existing UI behavior remains unchanged in this batch.

## Frontend date-only / calendar-date consumers

The shared legacy helper `frontend/src/shared/date/schoolDate.ts` still hardcodes `Asia/Kolkata` for:
- `schoolDateValue`
- `schoolDateValueYearsAgo`
- `schoolDateValueYearsAhead`

The shared `frontend/src/shared/components/DatePicker.tsx` derives “today” from `schoolDateValue()`, and formats visible labels with browser-default locale/timezone behavior. This component is shared widely, so it must be migrated only after its caller context and unresolved-school behavior are defined.

Date-only helper call sites observed in this audit:
- `features/school-admin/pages/StaffManagementPage.tsx` — joining-date bounds; staff directory CSV date stamp; joining/employment-end display explicitly uses Asia/Kolkata.
- `features/school-admin/pages/StudentManagementPage.tsx` — current date helper and date-only display parsing.
- `features/school-admin/pages/AttendanceManagementPage.tsx` — current attendance date.
- `features/school-admin/components/StaffAttendanceWorkspace.tsx` — today, attendance month defaults and weekday/date arithmetic.
- `features/school-admin/components/StaffLeaveWorkspace.tsx` — today and submitted/decision/cancellation timestamp display.
- `features/school-admin/components/StudentBasicDetailsSection.tsx` — today and DOB minimum/maximum bounds.
- `features/school-admin/components/StudentPromotionDialog.tsx` — current date.
- `features/school-admin/components/StudentHealthSection.tsx` — current date and date-only display parsing.
- `features/school-admin/components/StaffIDCardsWorkspace.tsx` — validity-date minimum and date display.
- `features/school-admin/components/StaffOperationalReportsWorkspace.tsx` — current month and today.
- `features/school-admin/components/StaffAcademicAssignmentsPanel.tsx` — today and explicit Asia/Kolkata display.
- `features/school-admin/components/StaffSubstitutionWorkspace.tsx` — month range derived from explicit Asia/Kolkata today.
- `features/school-admin/pages/TeacherAssignmentsPage.tsx` — explicit Asia/Kolkata date derivation for assignment history.
- `features/school-admin/components/StaffHistoryActivityPanel.tsx` — audit/history timestamps explicitly formatted in Asia/Kolkata.
- `features/school-admin/components/StudentProfileDetail.tsx` — date-only values parsed and displayed separately from timestamps.
- `features/school-admin/components/StudentFamilySection.tsx` — revoked timestamp currently uses browser-default date formatting.

## Timestamp display consumers

- Staff leave application submitted/decision/cancelled timestamps use browser-default `toLocaleString`.
- Platform Admin audit event timestamps and administrator creation dates use browser-default formatting. These are Platform Admin UI values and require a separately documented platform display timezone policy; do not blindly apply a school timezone.
- Staff qualification/certification review timestamps use browser-default formatting in the staff management profile.
- Staff history and activity timestamps explicitly use Asia/Kolkata.
- Student-family revocation timestamps use browser-default formatting.

## Migration rules for these consumers

1. Keep calendar DATE values as `YYYY-MM-DD` strings end-to-end. Do not parse them as UTC instants and then render them in a tenant timezone.
2. For calendar calculations (today, age bounds, weekday, month range), require the authenticated school timezone explicitly. Do not read the browser timezone or machine timezone.
3. For actual timestamps (audit, submitted/decided/revoked/verified), keep the stored instant and format it in the authenticated school's timezone for school-scoped views. Platform Admin screens must use the separately defined platform display policy.
4. Do not silently substitute `Asia/Kolkata` when `school_timezone_configured=false`. Resolve existing school metadata first or keep date-dependent actions gated behind an explicit unresolved-timezone state.
5. Avoid adding timezone lookups per date-picker, component, or page. Consume the already-loaded authenticated `SchoolTimezoneProvider` context.
6. Do not change the shared DatePicker default or any API payload until the complete caller inventory and unresolved-school rollout gate are satisfied.

## Current state

The backend authenticated principal query, middleware context, `/auth/me` response and frontend provider now transport the exact configured staff-school timezone. The provider is not yet consumed by date helpers or UI date components. Existing IST helpers, SQL consumers, date-picker behavior and timestamp display remain unchanged. This is intentional: tenant-local behavior must not be partially activated.

## Existing-school timezone update concurrency guard

The Platform Admin timezone update now carries the exact `expected_previous_timezone` value shown during review (including `null` for an unresolved school). The repository compares this snapshot with the row-locked current value before treating the request as a no-op, requiring confirmation, or writing an update.

- If the stored value differs from the reviewed value, the repository returns a dedicated stale-state error and does not update the school or write an audit event.
- The handler returns HTTP 409 with `state_changed=true`; the frontend closes the stale confirmation, refreshes the school directory, and requires a fresh review.
- The comparison is performed after `SELECT ... FOR UPDATE`, so concurrent administrators cannot confirm against an obsolete timezone snapshot.
- Integration coverage simulates a concurrent timezone change and verifies that the stale approval is rejected.
- This guard protects configuration metadata only. It does not enable tenant-local date behavior or rewrite stored DATE values / UTC timestamps.
