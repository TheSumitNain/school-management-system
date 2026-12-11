# Restricted Runtime Create Calendar Gate Test (Supplement 45)

**Date:** 2026-12-11  
**Batch:** 60  
**Status:** Validated by backend CI (run 48723219281).

## Change

Added `TestStaffSubstitutionRuntimeCreateRequiresAuthenticatedCalendarPostgresIntegration` in `backend/internal/repository/staff_substitution_runtime_role_integration_test.go`.

The test:

- Runs only with `RUN_POSTGRES_INTEGRATION_TESTS=1` and the disposable `school_runtime` credentials.
- Uses the privileged integration repository only to load the existing actor/school fixture, assign its School Admin role through the fixture-only replication-role bypass, and grant the minimum RBAC SELECT relations needed for authorization.
- Opens a separate connection as `school_runtime` and asserts `session_user=current_user=school_runtime`.
- Calls the real `CreateStaffSubstitution` repository method without attaching an authenticated school calendar.
- Requires `ErrSchoolTimezoneNotConfigured`, proving the operation fails closed before timezone-lock, timetable lookup, substitution INSERT, or audit INSERT.

The test does not grant `INSERT`, `UPDATE`, `DELETE`, sequence, schema CREATE, database CREATE, ownership, or migration-owner membership. It deliberately does not fake a successful write.

## Security meaning

The repository maps a missing calendar from `schooltime.CalendarFromContext` to `ErrSchoolTimezoneNotConfigured`. The calendar is an authenticated handler-boundary value; the repository must not infer it from request data, DB session timezone, or a fallback default.

## Validation

Commit `d9a8c2d` adds the test. The retry backend CI run `48723219281` completed successfully. PostgreSQL integration tests and `go vet ./...` both passed. The calendar-gate test is therefore validated. The positive create path, trigger privilege changes, and audit INSERT remain pending.

No migration, persistent grant, or production database change was made.
