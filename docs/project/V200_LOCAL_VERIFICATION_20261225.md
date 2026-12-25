# V200 local verification — 2026-12-25

## Database state

The local `school_management` database reports:

- `schema_migrations.version = 200`
- `schema_migrations.dirty = false`

Read-only verification of `public.withdraw_timetable_publication_for_workspace_apply` passed:

- Function exists and is owned by `school_owner`.
- `SECURITY DEFINER` is enabled.
- `school_timetable_publisher` has EXECUTE.
- `school_runtime` does not have EXECUTE.
- The function definition contains no `UPDATE public.timetable_versions`, preserving deferred source Published→Draft ordering until the successor publication append succeeds in the atomic Apply transaction.

## Backup and code check

- Fresh pre-V200 custom-format backup: `D:\\school-management-system-backups\\school_management_before_v200_20261225.dump`
- Size: 1,197,784 bytes.
- `pg_restore --list` verification passed.
- Compile-only repository check passed:
  `go test -count=1 -timeout 120s ./internal/repository -run '^$'`
- The compile-only command executed no tests.

## Migration runner result

A subsequent `go run ./cmd/migrate -steps 1` reported no migration after version 200. The current branch contains migrations through `000200`; no `000201` migration is present. This is the expected end-of-migrations result, not a V200 failure. Do not force or rerun V200.

## Remaining validation

Focused backend integration tests, frontend typecheck/build, browser validation, and CI remain outstanding. No production or deployment operation is authorized.

## Follow-up frontend and focused integration verification — 2026-12-25

The following checks were subsequently completed by the user against the local checkout:

- Focused backend integration test passed:
  `go test -count=1 -timeout 120s ./internal/repository -run '^TestWorkspaceApplyWithdrawalDefersSourceDraftTransition$'`
- Frontend TypeScript typecheck passed: `npm run typecheck`.
- Frontend production build passed: `npm run build` (Vite completed successfully; exit code 0).
- Timetable Version Manager browser E2E passed: `npm run test:e2e -- e2e/timetable-version-manager.spec.ts` (1 test passed, exit code 0). This covers the draft timetable manager workflow, including periods, allocations, auto-publish cancellation state, manual publication and responsive widths.

These are focused checks only. The full backend test suite, remaining browser tests and CI are not verified by this follow-up. The browser test uses mocked API fixtures; it is not a live-database workspace Apply test. No production or deployment operation is authorized.
