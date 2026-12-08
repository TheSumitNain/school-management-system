# School Timezone Consumer Inventory — Supplement 2

**Status:** Additional source-backed findings; implementation still blocked pending complete inventory and design decisions.  
**Branch:** feature/academic-assignment-lifecycle  
**Baseline:** 6952edb46827124176600e13a5e61066c1f9219f  
**Date:** 2026-12-08

## Additional Go consumers found

### Timetable version resolution and teacher assignment lifecycle
File: `backend/internal/repository/academic_assignment_repository.go`

- Teacher subject assignment revocation rejects records whose `effective_to` is before the current IST date.
- Class in-charge assignment revocation uses the same IST boundary.
- Ending an assignment with linked timetable entries loads `NOW() AT TIME ZONE 'Asia/Kolkata'` and currently requires the effective-to date to equal today's IST date.
- Replacement teacher eligibility compares `effective_from` with the current IST date.
- Timetable dependency preview counts active substitutions whose `cover_date` is on/after current IST date.
- These operations are transactional and some lock assignment/timetable rows. Preserve existing transaction and lock ordering; only inject the school-local current DATE.

### Timetable period mutation
File: `backend/internal/repository/timetable_repository.go`

- Period timing edits check for active substitutions with `cover_date >= current IST date`.
- Period reorder performs the same check for the two affected period IDs.
- These guards protect future substitution snapshots from reinterpretation. Timezone migration must not relax them or alter their lock protocol.

### Enrollment visibility and class-in-charge scope
Files:
- `backend/internal/repository/academic_enrollment_repository.go`
- `backend/internal/repository/academic_enrollment_directory_repository.go`

- Enrollment history and directory visibility test whether the actor's class-in-charge assignment is effective today using hard-coded Asia/Kolkata.
- Enrollment directory also checks current teacher-subject assignment effective dates with Asia/Kolkata.
- These are authorization/visibility boundaries, not cosmetic filters. A wrong date can expose or hide student records for a teacher. Treat them as security-sensitive tenant-local date consumers.

### Student date-of-birth validation
File: `backend/internal/repository/student_basic_details_repository.go`

- DOB is checked against `schooltime.Today()` and a 130-year lower bound before the write transaction is opened.
- The school ID is available as a repository argument, but timezone must be supplied from trusted school context or loaded once through an authorized path. Avoid a separate lookup per field or hidden N+1 behavior.
- The database also enforces a future-DOB constraint (see V49 below), so application and database validation must use the same school-local date.

### Student archive
File: `backend/internal/repository/student_profile_repository.go`

- Archiving an active enrollment sets `ended_at = GREATEST(CURRENT_DATE, enrolled_at)`.
- Bare `CURRENT_DATE` follows the database session timezone, unlike the explicit IST logic elsewhere. This is an independent inconsistency.
- Determine whether archive should close the enrollment on the school's current local date. If yes, pass an explicit school-local DATE to the update; do not rely on session timezone. Preserve the constraint that ended_at cannot precede enrolled_at.

### Staff attendance request defaults
File: `backend/internal/handlers/staff_attendance_handler.go`

- Missing daily `date` defaults to `schooltime.TodayDate()`.
- Missing monthly `month` defaults to `schooltime.Today()`.
- These defaults happen at the handler boundary before repository validation. They must use the same resolved school timezone as repository and trigger checks.

## Additional SQL details

### V49 student constraints
File: `backend/migrations/000049_use_ist_school_calendar_for_attendance.up.sql`

- `validate_v20_attendance_record()` compares `attendance_date` against the explicit IST current date, after checking school/enrollment/academic-year bounds.
- `student_basic_details_birth_date` CHECK compares DOB against IST current date.
- `student_physical_details_measured_on_not_future` CHECK compares measurement date against IST current date.
- These CHECK constraints cannot perform a cross-table lookup for the tenant timezone. Before implementation, inspect both table definitions and ownership FKs; then design equivalent trigger/write-path enforcement or another safe schema mechanism. Do not put a subquery to schools into a CHECK function.

### V58 staff attendance
File: `backend/migrations/000058_create_staff_attendance.up.sql`

- `validate_staff_attendance_date()` sets `v_school_today := (NOW() AT TIME ZONE 'Asia/Kolkata')::date` and rejects future staff attendance dates.
- This is an independent database trigger in addition to multiple Go `schooltime.TodayDate()` checks. Both must agree after migration.

## New classification

| Consumer | Current-date purpose | Security / integrity impact |
|---|---|---|
| Student attendance | Reject future attendance | Data integrity |
| Student DOB / physical measurements | Reject future dates | Data integrity |
| Student DOB Go validation | Reject future DOB / age lower bound | Data integrity |
| Student archive | Choose enrollment ended_at | Lifecycle integrity |
| Staff attendance | Reject future date, classify past/same day | Data integrity + permission enforcement |
| Staff leave | Reject backdated leave | Workflow integrity |
| Teacher assignment | Revoke/end/replace eligibility | Assignment lifecycle |
| Timetable resolution | Current effective assignment | Timetable correctness |
| Enrollment directory | Determine current teacher/class-incharge visibility | Authorization / privacy |
| Substitution | Protect active future substitutions | Timetable + concurrency integrity |

## Revised implementation gates

1. The school timezone must be resolved once per request/transaction and passed to every Go date helper and SQL operation that needs a current school-local DATE. No hidden helper DB calls and no per-row lookup.
2. SQL triggers must derive timezone using the row's `school_id` under the same transaction. For procedures operating on a school argument, use that school ID. Do not rely on PostgreSQL session timezone.
3. Replace bare `CURRENT_DATE` in school-scoped lifecycle code where local-date semantics are intended; classify all occurrences first because platform/global records may legitimately use UTC or session semantics.
4. Keep current-day DATE comparisons separate from stored DATE comparisons. Do not convert enrollment, assignment, leave, attendance, academic-year, or substitution DATE columns to timestamps.
5. Audit all authorization/visibility predicates before rollout; these can affect who can view student records.
6. Preserve existing assignment, timetable, leave and substitution row locks, advisory keys, lock order, and snapshot behavior.
7. Student DOB/physical-date CHECK constraints require special design because CHECK cannot safely query a tenant timezone. Do not ship a partial Go-only change.

**Current status:** Additional consumers found; complete repository-wide and migration-order inventory remains open. No production code or migration changed.
