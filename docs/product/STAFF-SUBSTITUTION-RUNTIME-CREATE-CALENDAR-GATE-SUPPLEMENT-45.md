# Restricted Runtime Create Calendar Gate Test (Supplement 45)

> **Runtime privilege evidence reconciliation (12 Dec 2026):** This supplement's dated CI status, pending-work list and grant statements are a historical checkpoint, not the current release decision. The current backend evidence is run [48932310680](https://github.com/TheSumitNain/school-management-system/actions/runs/48932310680), PASS on application source head `528df2243cd37527968cf2b6a549af0f35ecda76`, including the full Go/PostgreSQL integration suite and `go vet`. For the consolidated operation-by-operation disposable-fixture privilege boundary, use [Supplement 99](STAFF-SUBSTITUTION-OPERATION-GRANT-MATRIX-SUPPLEMENT-99.md), together with the operation-specific Cancel/Replace proofs in [102](STAFF-SUBSTITUTION-CANCEL-ONLY-PRIVILEGE-SUPPLEMENT-102.md) and [104](STAFF-SUBSTITUTION-REPLACE-PRIVILEGE-SUPPLEMENT-104.md). Do not use this historical note as a production grant instruction or independent proof that every scenario in this supplement has been separately re-certified. Production provisioning, browser acceptance, School Admin live acceptance and Windows validation remain governed by the [current-status ledger](STAFF-SUBSTITUTION-CURRENT-STATUS.md).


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
