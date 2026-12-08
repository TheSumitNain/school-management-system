# School Timezone Consumer Inventory — Supplement 5

**Status:** Authentication-context propagation and attendance consistency review  
**Branch:** feature/academic-assignment-lifecycle  
**Date:** 2026-12-08

## Critical attendance inconsistency confirmed

File: `backend/internal/repository/attendance_repository.go`

The attendance write path currently has two different "today" sources:

- `validateAttendanceAcademicYearDate` rejects future attendance using Go `schooltime.TodayDate()` (currently fixed Asia/Kolkata).
- `MarkAttendance` and `UpdateAttendance` classify past-vs-current permission using SQL `$1::date < CURRENT_DATE`, which follows the PostgreSQL session timezone.

This is a concrete correctness issue even before multi-timezone rollout: the same attendance date can pass one boundary check and be classified differently by the permission check if app and DB session timezone differ.

The read path's `attendanceSectionAllowed` and `ListAttendance` class-in-charge visibility predicates use explicit `CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata'`. These also need to converge on one school-local date.

**Required invariant:** For a given request/transaction and school, future-date validation, past-vs-current permission classification, assignment effective-date authorization, and SQL trigger checks must use the same resolved school-local DATE.

## Authentication context can avoid an extra query

Current path:

1. `backend/internal/middleware/auth.go` calls `PrincipalLoader.LoadPrincipalForAuthentication` for every protected request.
2. `backend/internal/repository/principal_authorization_repository.go` implements that query and already joins `schools s ON s.id = u.school_id`.
3. `models.AuthPrincipal` carries staff `SchoolID` and username but no timezone.
4. Middleware stores the authenticated staff `SchoolID` in Gin context; handlers pass actor and school IDs through service/repository calls.

This provides a low-query-cost propagation path for staff requests:

- Add a non-serialized internal timezone field to the authentication principal model.
- Select `s.timezone` in the existing principal-load query and scan it with the school status.
- Validate it using the shared timezone identifier policy; do not silently fall back to Asia/Kolkata for a configured multi-tenant school.
- Put the validated timezone/calendar value into request context alongside authenticated school ID.
- Handlers that need default "today" (e.g. staff attendance daily/monthly) read the already-resolved calendar instead of global `schooltime.TodayDate()`.
- Services/repositories receive the same immutable calendar explicitly or through a typed request context. Prefer explicit dependency/argument where the repository API already accepts a school ID; avoid hidden DB calls inside date helpers.

This should not create an additional DB query per request because the existing authentication query already joins the owning school row.

## Scope limitations: parents and platform admins

- Platform Admin principals have no single school timezone. Platform-level directory/audit actions must not inherit an arbitrary school timezone.
- Parent principals may be linked to guardians/students across multiple schools. A parent principal cannot have one global school timezone. A school-specific parent operation must resolve timezone from the explicitly selected/authorized school context for that operation.
- Never take timezone from a client-supplied string or JWT claim. The authoritative value comes from the database school row after authentication/authorization.
- If a route has no single school context, it must not call school-local date helpers without first establishing which school owns the operation.

## SQL transaction contract

Application request context alone does not change SQL trigger behavior. Database triggers must independently resolve the owning school timezone using the row's `school_id` (or a procedure's trusted school ID) inside the write transaction.

For consistency and race safety:
- Use a validated IANA timezone value from the school row.
- Do not use database session timezone or a global constant.
- Define the behavior for unresolved/null timezone explicitly; safest rollout behavior is to block enabling tenant-local date-sensitive writes until the school is configured, rather than silently treating it as India.
- If timezone can be changed while requests are in flight, define a serialization/consistency rule. A possible design is to lock/read the school row within each date-sensitive write transaction and pass the same value to all statements/triggers; ensure lock acquisition order is reviewed against existing attendance, assignment, leave and substitution locks before implementation.
- Do not add a school-row lock blindly: it could introduce a new lock-order edge. Analyze and test it with the existing concurrency graph first.

## Shared Go/SQL date contract proposal

A single conceptual contract should provide:

1. **Validated timezone identity:** immutable IANA identifier and loaded Go `*time.Location`; aliases/canonicalization governed by one documented policy.
2. **Clock input:** injected instant/clock for deterministic boundary tests; never mix repeated `time.Now()` calls in one logical operation.
3. **Date-only output:** derive `YYYY-MM-DD` from the same instant in that school's location. Keep business DATE values as DATE.
4. **Go API:** context-free helpers such as `DateAt(location, instant)` and a calendar value's `TodayDate(instant)`; avoid global mutable/default school location.
5. **SQL API:** a row-aware helper/function that receives the owning school ID or timezone and converts `statement_timestamp()` (or a transaction-consistent instant selected once) into a DATE in that timezone. Decide transaction vs statement instant semantics and use consistently.
6. **Unresolved policy:** explicit error/blocked state, not a hidden Asia/Kolkata fallback.
7. **Compatibility period:** temporary legacy IST wrappers only while all callers are migrated; they must be visibly deprecated and removed before enabling multiple timezones.

## Additional inventory item: handler defaults

File: `backend/internal/handlers/staff_attendance_handler.go`

- Missing `date` defaults to global `schooltime.TodayDate()`.
- Missing `month` defaults to global `schooltime.Today()`.
- These must use the same authenticated staff school's resolved calendar as repository validation and trigger checks.

## Implementation ordering recommendation

1. Finalize timezone identifier/alias policy and unresolved-tenant rollout policy.
2. Add nullable `schools.timezone` (if not already present) and onboarding capture; do not assign existing schools automatically.
3. Extend existing authentication principal load query to return timezone for staff, avoiding another request-time query; define parent selected-school context separately.
4. Add typed calendar value/context and deterministic clock tests; migrate handler defaults.
5. Migrate Go repository date consumers, including the attendance permission check currently using SQL `CURRENT_DATE`.
6. Add additive SQL migration for active triggers/functions/constraints, preserving lock order and DATE columns.
7. Run two-school boundary tests at the same UTC instant, plus existing concurrency suites.
8. Shadow-compare legacy IST and tenant-local dates before enabling the new behavior per school.
9. Remove global IST wrappers and old SQL expressions only after all consumers are migrated.

**No production code or migration changed in this supplement.**
