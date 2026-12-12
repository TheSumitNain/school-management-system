# School Timezone Consumer Inventory — Supplement 13

**Date:** 2026-12-09  
**Scope:** PostgreSQL concurrency acceptance for Platform Admin timezone updates versus an in-flight date-sensitive school operation.

## Added integration coverage

Added `TestPlatformTimezoneUpdateWaitsForDateSensitiveSchoolOperationPostgresIntegration` to `school_onboarding_repository_integration_test.go`.

The test uses the real `SchoolOnboardingRepository.UpdateSchoolTimezone` method and a real PostgreSQL transaction:

1. Resolve an authorized Platform Admin with `platform.schools.update`.
2. Configure the fixture school to `Asia/Kolkata`.
3. Start a tenant operation transaction and call `lockAndVerifySchoolTimezone`, acquiring the same school-row `FOR SHARE` lock used by timezone-aware repository operations, including `DisableStaffAccount`.
4. Start the real Platform Admin timezone update to `Asia/Dubai`.
5. Assert that the update does not return while the shared lock remains held.
6. Commit the tenant operation, releasing the shared lock.
7. Assert that the Platform Admin update resumes successfully and persists `Asia/Dubai`.
8. Restore the fixture school's original timezone.

This verifies the application repository's real `SELECT ... FOR UPDATE` update path against the shared-lock contract, rather than only testing a standalone NOWAIT lock conflict.

## Boundaries

- This is a focused lock-serialization test. It does not claim to exhaustively test every staff disable trigger branch or every direct-SQL lifecycle writer.
- The six residual fixed-IST lifecycle trigger functions remain unchanged pending a proven compatible direct-writer lock protocol.
- Do not enable a trigger-only global gate or add row-trigger school locks mechanically; existing application and advisory lock ordering must remain intact.
- Existing school-local date operations must continue to acquire and verify the tenant timezone before domain/advisory locks.

## Validation

- The initial timing-only wait was strengthened: the test now polls `pg_stat_activity` until the repository's actual `SELECT timezone FROM schools ... FOR UPDATE` session is observed waiting on a PostgreSQL lock, or fails on a bounded timeout. This prevents a scheduler delay from masquerading as lock serialization.
- Initial test commit: `52b8d01ec4b14ee0660cf272fdf3e190f68f8c9b`.
- Deterministic lock-wait assertion commit: `af7965afc2a17f246ee72ac2ccac3cc8400286d5`.
- GitHub Actions must rerun against the resulting PR head. No local Windows execution is claimed.
