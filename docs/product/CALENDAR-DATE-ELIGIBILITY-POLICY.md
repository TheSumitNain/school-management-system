# Calendar and Date Eligibility Policy

**Status:** Approved product rule, 2026-11-30  
**Scope:** Mandatory design and implementation reference for every calendar-, date-picker-, date-range-, attendance-, or date-filter-related change across the School Management System.

> **Mandatory read:** Before designing, changing, reviewing, or testing any calendar/date-related behavior, read this document first. Do not implement a module-specific interpretation that conflicts with it. If a requirement is not covered here, document and approve the domain rule before coding.

## 1. Core principles

1. A calendar is not the same thing as a person's eligibility. The calendar defines selectable dates; the relevant domain rules define which records/actions are valid on those dates.
2. Student and Staff Attendance use different eligibility rules.
3. The school calendar is the shared source for school working days, Sundays, holidays and exceptional days. Academic-year boundaries provide the student attendance date range.
4. A date being selectable does not mean attendance already exists. Never infer or silently create an attendance status.
5. Frontend restrictions improve usability; backend validation is authoritative for every read/write workflow.
6. Preserve historical records. Date or lifecycle changes must not silently delete, rewrite or fabricate attendance.

## 2. Student Attendance — approved rule

### Calendar range
- The selected Academic Year is the controlling calendar context.
- For the selected Academic Year, any date from the academic year's start date through the school's current local date is selectable, including past dates.
- Dates after the school's current local date are not selectable for normal attendance marking.
- The selected date must belong to the selected Academic Year. A date from another academic year must not be marked under the current academic-year context.
- The calendar must use the actual configured start and end dates of that Academic Year; do not hardcode 1 April or 31 March.

### Admission date and roster behavior
- Admission Date must **not** be used as a calendar start-date restriction for Student Attendance.
- Admissions commonly happen throughout April and may be entered after the academic year begins. Do not introduce a special admission-date-based calendar restriction.
- Student Attendance must show the students belonging to the selected Academic Year's applicable student roster. Do not hide a student from a past date solely because their Admission Date is later than that date.
- Do not automatically mark a student Present or Absent based on Admission Date, roster presence, or date selection.

### Unmarked dates and display
- Show the saved attendance status only when an attendance record exists for that student and date.
- If no attendance record exists, display **`—`** (no attendance record).
- `—` is not Absent, not Present, and not a leave status. Do not count it as any attendance status.
- Summary totals, percentages and reports must distinguish missing/unmarked records from explicit attendance statuses. Never convert missing records into Absent implicitly.

### Editing and exceptional dates
- Past dates within the selected Academic Year may be marked or corrected by users who have the required permissions.
- Future dates are not available for normal attendance marking.
- Sundays, school holidays and other exceptional days follow the existing school-calendar exceptional-attendance confirmation workflow. Confirmation only authorizes proceeding to the selected date; it does not itself save attendance.
- Preserve existing audit, correction and permission requirements for historical attendance changes.

## 3. Staff Attendance — approved rule

- Staff attendance dates belong to the school's configured calendar and the selected reporting/academic-year context where the workspace uses one.
- A staff member is eligible only within their employment period:
  - Start: Joining/Employment Start Date, inclusive.
  - End: Relieving/Termination/Employment End Date, inclusive, when present.
- When an employee has a recorded employment end date, that date remains eligible even if the profile's Employment Status is set to Inactive as part of the relieving/termination workflow. The following date is ineligible.
- An Inactive employee without a recorded employment end date remains ineligible; do not infer an end date from the status alone.
- Do not show staff as eligible for attendance before their employment start date or after their employment end date.
- Apply this eligibility consistently to the Daily Register roster, individual marking/editing, bulk actions, eligible counts, monthly summaries and attendance reports.
- The Daily Register excludes ineligible staff before pagination, so page-level bulk actions only target the eligible staff shown on that page. The backend rechecks employment eligibility at write time and rejects a stale batch if a staff member is no longer eligible; already-marked records are safely skipped and never overwritten.
- A staff member's employment period does not reset at an Academic Year boundary. A continuously employed staff member can be eligible across multiple academic years.
- Sunday/holiday/exceptional-day behavior follows the shared school-calendar policy and existing confirmation workflow.
- Do not delete historical attendance when employment dates or status change. Any correction to historical data must use an authorized, audited workflow.

## 4. Shared school-calendar rules

- School timezone and school-local current date must be used for date comparisons; do not use the browser's timezone or UTC date in a way that shifts the school date.
- Academic Year start/end dates are the authoritative boundaries for Student Attendance calendar selection.
- Working days, Sundays, holidays and configured exceptional days come from the school's calendar configuration.
- A holiday or Sunday is not silently treated as an ordinary working day. Follow the approved exceptional-attendance workflow where attendance is permitted.
- Calendar date pickers, month navigation, keyboard entry, URL/query parameters and API requests must enforce the same date boundaries.
- Month navigation must not leak stale records from a previously selected month.

## 5. Enforcement requirements

The backend is the source of truth. Enforce the applicable policy on every relevant operation, including:
- list/roster queries and eligible-staff/student counts;
- create, update and correction endpoints;
- bulk attendance actions;
- imports, batch submissions and any future integration path;
- summary/report queries and date-range exports.

Validation must use authenticated school scope and the selected academic-year/calendar context. Never trust a client-supplied school ID, staff/student eligibility flag, or date boundary without server-side resolution.

For performance and correctness:
- filter eligibility and date ranges in database queries where appropriate, rather than fetching an unbounded roster and filtering only in the browser;
- avoid N+1 queries and duplicate calendar/context requests;
- select only required columns and records, paginate large result sets at the database layer, and preserve deterministic ordering;
- keep summary totals consistent with the same eligibility and missing-record semantics as detail views.

## 6. Required regression scenarios

### Student Attendance
- Academic-year first date, last date, a past date, current date and a future date.
- Admission on 1 April and admission later in April; Admission Date must not change calendar date availability or hide the student solely on earlier dates.
- Existing attendance status is shown accurately.
- No saved attendance record displays `—` and contributes to no status total.
- Past attendance can be marked/corrected with permission; future date is rejected by both UI and API.
- A date outside the selected Academic Year is rejected.
- Sunday/holiday selection follows the confirmation workflow and confirmation alone does not save attendance.
- Tenant isolation, permission denial, month changes, loading, empty and API-error states.

### Staff Attendance
- Date before joining is ineligible; joining date is eligible.
- Relieving/termination date is eligible; dates after it are ineligible, including when the employee profile is also Inactive.
- An Inactive employee with no end date remains ineligible; no end date must not be inferred from status.
- Employment spanning multiple academic years remains continuous.
- Daily roster, individual actions, bulk actions, eligible counts and monthly reports agree.
- Ineligible staff are skipped by bulk actions; already-marked staff are never overwritten.
- Historical records remain preserved after employment-date changes.
- Updating joining/relieving dates is blocked while pending or approved leave would fall outside the new employment period; resolve or cancel those requests explicitly first. Leave approval and employment-date updates are serialized per school/staff so a concurrent approval cannot bypass this check. Leave approval now reads the staff ID without locking the request row, takes the timeline lock, and only then locks/rechecks the pending request. Linked leave-attendance correction follows the same order: it reads attendance identity, takes the timeline lock, then locks/rechecks the attendance row. This avoids request/attendance-row and timeline lock inversions. Manual leave attendance creation and linked leave-attendance correction acquire the same timeline lock before taking the staff-profile row lock, keeping the lock order consistent and avoiding deadlocks.
- Tenant isolation, permission denial, exceptional days, pagination and large rosters.

## 7. Rules for other modules

This document is mandatory to read for every calendar/date-related change, but Student Attendance rules must not be copied blindly into unrelated modules.

Before implementing a new date-driven module (for example timetable, examinations, results, leave, fees, events or reports), explicitly define:
- its controlling calendar/context (Academic Year, term, school calendar, employment period, enrollment/assignment period, or a combination);
- inclusive/exclusive date boundaries;
- whether past, current and future dates are allowed for each action;
- the effect of holidays, Sundays and exceptional days;
- how missing records are displayed and counted;
- backend enforcement, permissions, audit and historical-data behavior.

Where a module depends on student academic participation, use the applicable Academic Year enrollment/class/section/subject context. Where it depends on staff employment, use the employment period. Do not assume Admission Date is the Student Attendance calendar boundary. Any exception or change to the approved rules requires an explicit product decision and an update to this document before implementation.

## 8. Implementation status

This document records the approved product rules. It does **not** claim that all existing modules, database queries, APIs or UI calendars already comply. Implementation and verification must be tracked separately in Project Status with tests and evidence.
