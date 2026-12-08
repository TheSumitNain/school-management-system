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
