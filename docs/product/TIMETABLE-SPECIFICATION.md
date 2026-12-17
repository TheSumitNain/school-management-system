# Timetable Management — Product Specification

**Status:** Product decisions locked; implementation specification  
**Updated:** 2026-12-08  
**Scope:** School timetable setup, versioning, weekly patterns, allocation, conflict prevention and timetable publication

## 1. Product goals

Provide a reliable timetable system for Indian schools that can represent ordinary weekly schedules, seasonal bell schedules, section-specific exceptions and teacher/room allocation without overwriting historical records.

The timetable must work for LKG/UKG through higher classes, support schools with Monday–Saturday or other working-day patterns, and remain usable on desktop, tablet and mobile.

This document defines the intended product behavior. Existing timetable code is a foundation and should not be assumed to implement every requirement in this specification.

## 2. Locked architecture decisions

| Decision | Final choice |
|---|---|
| Timetable version scope | **Both: school-wide default + class/section override** |
| Seasonal activation | **Automatic, based on effective date range** |

### 2.1 Version scope: school default plus section override

A school can create school-wide timetable versions that act as the default for all sections. A section can also have its own timetable version for cases where its schedule differs from the school default.

Resolution for a section on a given date:

1. Find an active, date-applicable timetable override explicitly assigned to that section.
2. If one exists, use that section override in full.
3. If no applicable section override exists, use the active school-wide default.
4. If neither exists, show a clear “Timetable not configured for this date” state. Never silently show another academic year's or another section's timetable.

A section override is a complete timetable for that section, including its applicable timing set, working days, periods/breaks and allocations. It is not a partial patch merged cell-by-cell with the school default. This avoids ambiguous merge behavior and hidden teacher/room conflicts.

The school default remains unchanged when a section override is created or edited. Removing or ending an override makes the school default apply again for dates after the override's effective end; it must not rewrite past timetable history.

### 2.2 Automatic seasonal activation

Every timetable version has an explicit effective start date and end date. The system determines which version applies from the requested timetable date; admins do not need to manually activate Summer/Winter/Regular versions on the day.

Examples:
- Regular timetable: 1 April–30 April
- Summer timetable: 1 May–30 June
- Monsoon/regular timetable: 1 July–30 September
- Winter timetable: 1 October–31 March

These are examples only. Schools define their own dates and names.

A version may be prepared and published in advance. It becomes effective automatically on its start date and ceases to be effective after its end date. A manual “activate now” action must not bypass date-range validation or create overlapping effective versions. Admins may correct dates or publish a replacement version with an audited change.

## 3. Timetable version model

A timetable version should contain:

- School and academic-year ownership.
- A clear name, such as Regular, Summer, Winter, Exam, Saturday or Special Event.
- Scope: school default or section override.
- Target section when scope is section override.
- Effective start and end dates (inclusive).
- Status/lifecycle: draft, published, archived; effective status is calculated from dates and publication state.
- Weekly pattern and working days.
- One or more class timing sets.
- Period and break definitions.
- Section-wise subject/teacher/room allocations.
- Created/updated/published by and timestamps.
- Version/change history and reason for material revisions.

A version belongs to one academic year and its effective dates must fall within that academic year's start/end dates. A timetable should not accidentally carry over into a different academic year.

### 3.1 Date-range integrity

- Start date must be on or before end date.
- Both dates must be within the owning academic year.
- Two published school-default versions must not overlap in effective dates.
- Two published overrides for the same section must not overlap in effective dates.
- A school-default version and a section override may overlap; the section override takes precedence for that section.
- Overrides for different sections may overlap.
- Draft versions may overlap while being prepared, but the system must prevent publishing an invalid overlapping version.
- Gaps are allowed during setup, but the affected dates must display an unconfigured state and a publish/readiness warning.
- Date calculations use the school's configured local timezone; date-only ranges must not shift because of UTC conversion.

## 4. Weekly patterns and working days

The system must support both common scheduling patterns:

1. **Same pattern on selected working days:** e.g. Monday to Saturday all follow the same period sequence.
2. **Different pattern by weekday:** e.g. Monday–Friday have the normal schedule, Saturday has fewer periods, and Wednesday has an activity period.

Working days are configurable per timetable version. Monday–Sunday must not be hardcoded as all active teaching days.

For each working day, the school may:
- Reuse the same timing set and weekly pattern.
- Assign a different timing set (e.g. Saturday half-day).
- Configure a distinct day pattern and allocations.

Non-working days should be visibly marked as such and should not require dummy empty period entries.

## 5. Class timing sets, periods and breaks

A class timing set is a reusable definition of the school-day clock, separate from subject/teacher allocation.

A timing set contains ordered periods and breaks with:
- Period number/order.
- Display name (Period 1, Assembly, Lunch, Zero Period, etc.).
- Start and end time.
- Type: teaching period or break/non-teaching block.
- Optional descriptive note.

Requirements:
- Support multiple timing sets in the same academic year and version, such as Regular, Summer, Winter and Saturday Half-Day.
- A weekday can use a different timing set where configured.
- Periods must have valid start/end times and must not overlap within a timing set.
- Breaks are first-class schedule blocks but do not require subject/teacher assignment.
- Support zero periods, assembly, lunch, activity periods and double periods.
- A double period must be represented clearly as a linked/consecutive allocation, not as two unrelated classes.
- Editing a timing set used by a published timetable must create a new draft/revision or require a controlled replacement; it must not silently mutate historical published schedules.

## 6. Timetable allocations

An allocation associates a section with a subject, teacher, period/day and optional room. It must reference a valid active teacher-subject assignment for the target section and academic year.

Support:
- Section/class weekly timetable.
- Teacher weekly timetable across all assigned sections.
- Room/lab allocation.
- Optional room where the school does not track rooms.
- Double periods and configured combined/group teaching where the academic assignment model explicitly supports it.
- Special weekday patterns and half-days.
- Clear distinction between a break and a teaching allocation.

Teacher-subject assignment lifecycle is authoritative. Revoked, ended, out-of-date or otherwise ineligible assignments must not be newly scheduled. Ending/replacing an academic assignment must preview affected future timetable allocations and require explicit resolution. Cancelling that preview must not mutate published timetable data.

## 7. Conflict and validation rules

The system must validate conflicts both in the UI preview and again on the server at save/publish time.

At minimum:
- A teacher cannot be allocated to two sections at the same date/day and overlapping time.
- A section cannot have two teaching allocations at the same time.
- A room/lab cannot be allocated to two classes at the same time.
- An allocation must fit completely inside its selected teaching period.
- A break cannot receive a normal subject/teacher allocation.
- The subject and teacher must be valid for the section through an eligible academic assignment.
- No allocation may target a non-working day unless an explicitly supported special-day schedule is being created.
- Period/time changes must revalidate all affected allocations.
- Publishing must re-run all relevant checks against the complete version, not only the last edited cell.

Conflict messages should identify the conflicting teacher/section/room, day, period and time where possible. Do not silently discard or automatically move an existing allocation.

## 8. Teacher workload and subject frequency

Provide a teacher workload view using the timetable's actual published allocations, with daily and weekly totals and drill-down to the affected periods.

The product should support configurable validation/warnings for:
- Teacher daily and weekly teaching-period limits.
- Maximum consecutive teaching periods.
- Subject periods per section per week.
- Minimum/maximum subject frequency where configured.
- Practical/lab block requirements where the school defines them.

These limits must be configurable and transparent. A warning must explain the rule and impact. Hard constraints must block publishing; soft constraints may allow an authorized admin to proceed with a recorded reason. Do not invent a universal workload threshold for every school.

## 9. Draft, preview and publish workflow

Recommended lifecycle:

1. Create a draft version or copy an existing version.
2. Set scope, target section (if applicable), academic year and effective dates.
3. Configure working days and timing sets.
4. Add or copy allocations.
5. Review section, teacher and room timetables.
6. Run conflict, workload and subject-frequency validation.
7. Preview the complete result and unresolved warnings.
8. Publish after all blocking issues are resolved.

Published versions should be immutable snapshots from a historical perspective. Corrections should create a new revision/replacement with an audit trail, effective date and reason. A future-dated replacement may supersede a future schedule, but must not rewrite completed dates.

## 10. Copying and special schedules

Allow authorized users to copy:
- A day pattern to another weekday.
- A section timetable to another section (only after validating its assignments).
- A school default into a section override as a starting point.
- A prior version into a new draft (e.g. Regular to Summer).

Copying creates draft data; it must not publish or overwrite the source. The copied schedule must be revalidated for target teachers, rooms, subjects, section assignments and date range.

Exam timetables, event-day timetables and one-off special schedules should be modeled as explicitly scoped, date-bounded versions or a separately approved special-day mechanism. They must not silently alter the normal weekly version.

## 11. Views and outputs

Provide:
- School timetable overview.
- Class/section weekly timetable.
- Teacher weekly timetable.
- Room/lab timetable.
- Date-specific timetable showing the version effective on that date.
- Workload report.
- Print-friendly and PDF/CSV export.
- Clear version name, effective date range, academic year and last-published details in relevant views.

Student/parent and teacher-facing timetable views should resolve the same published schedule rules and enforce their own data-access permissions. A later native parent app is not a prerequisite for a correct web timetable.

## 12. Historical records and audit

- Do not delete or rewrite past timetable allocations when a season changes.
- Do not mutate historical schedules when a period, timing set, teacher assignment or section override is edited for future dates.
- Preserve the version and allocation state that applied on each historical date.
- Keep who-created, who-updated, who-published, timestamps and change reasons.
- Any change affecting future published dates must show an impact preview before confirmation.
- Timetable changes must not modify attendance records. Attendance remains its own source of truth.
- Retain references needed to explain why a teacher/section was scheduled as it was at a past date, even if the current academic assignment later ends.

## 13. Permissions and tenant isolation

Use school-scoped permissions for timetable read/manage/publish operations. Every read and write must be scoped to the authenticated user's school on the server. A section override must belong to the same school and academic year as its version. Client-side permission hiding is not authorization.

Audit publication, date changes, override creation/removal, conflict overrides and future allocation changes.

## 14. Performance and UX requirements

- Load only the selected academic year/version/section data required for the current view.
- Avoid fetching the entire school's timetable repeatedly when a section or teacher filter changes.
- Debounce server-backed search inputs; do not issue one request per keystroke.
- Use server-side pagination for large lists where applicable.
- Keep data compact but readable; do not hide timetable details to fit a narrow screen.
- Provide responsive day/period navigation on mobile without losing access to any allocation.
- Use consistent shared form, select, modal, validation, status and semantic color standards.
- Prevent duplicate submissions and show clear loading, empty, error and success states.

## 15. Acceptance criteria for the locked decisions

1. An admin can publish a school-wide Regular version and a future-dated Summer version. The system automatically resolves the correct version for a date in each range.
2. A section without an override sees the applicable school default.
3. An admin can publish a section-specific version overlapping the school default dates; only that section sees the override during its range.
4. Other sections continue to see the school default without any data copying or side effects.
5. When a section override ends, the school default applies again for subsequent dates.
6. Publishing overlapping school-default versions is blocked.
7. Publishing overlapping overrides for the same section is blocked; overlapping overrides for different sections are allowed.
8. A gap or missing version is shown explicitly, never filled from an unrelated academic year or section.
9. Seasonal transitions do not delete, rewrite or reassign historical timetable or attendance data.
10. Editing/replacing a published future timetable shows affected sections, teachers, rooms and dates before confirmation.
11. A section override is treated as a complete schedule and is not silently merged with the school default.
12. All effective-version resolution and conflict checks are enforced by the backend, not only the frontend.

## 16. Implementation note

The current timetable foundation includes academic-year periods, weekday entries, teacher/section conflict checks, optional room values and a teacher workload report. It does not by itself establish the complete version/season/override lifecycle specified above. Before implementation, perform a schema/API/UI gap audit and design a migration path that preserves existing timetable records. Do not treat this document as evidence that the listed future capabilities are already implemented.

## 17. Reference-platform benchmark

The product decisions are informed by publicly documented school ERP patterns: reusable class timing sets, different weekday schedules, date-bounded schedules, multiple timetable variants, room/lab allocations, teacher substitutions, timetable copy workflows and teacher/student-facing views. These references are directional product research, not proof of implementation parity.

- Fedena — timetable overview: https://fedena.com/features/timetable
- Fedena — class timing sets: https://support.fedena.com/support/solutions/articles/248201-how-to-create-a-class-timing-set-
- Fedena — timetable setup: https://support.fedena.com/support/solutions/articles/248199-how-to-create-a-timetable-
- Fedena — weekdays and timing sets: https://support.fedena.com/support/solutions/articles/248200-how-to-create-weekdays-
- PTS Bridge India — timetable: https://ptsbridge.com/school-management-software/
- Skoolnix — timetable management: https://skoolnix.com/school-management-software/
- eSchoolApp — timetable management: https://eschoolapp.in/school-management-software/
