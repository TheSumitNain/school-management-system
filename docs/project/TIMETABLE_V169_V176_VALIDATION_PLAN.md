# V169–V176 timetable lifecycle validation plan

Date: 2026-12-24
Branch: `feature/academic-assignment-lifecycle`
Status: prepared only; execution requires explicit user approval.

## 1. Source-only checks already completed

- V169 publish/withdraw wrapper argument order was compared with Go callsites.
- V170 configured-window snapshot and lifecycle-aware V135 predicate were inspected.
- V171/V173 reader projections and Go SELECT subsets were checked.
- V172 capture joins, seven-weekday completeness, immutable snapshot guards, and trigger ordering were inspected.
- V174 retained the existing V135 three-argument predicate contract used by V127.
- V175's narrow Published → Draft metadata exception was compared with V169's withdrawal UPDATE.
- V176's relaxed uniqueness indexes, signed-withdrawal eligibility, active-window overlap, global predecessor, and conditional down preflight were inspected.
- Timetable HTTP/service and Weekly Timetable UI callsites were checked. Current Weekly Timetable uses operational-week; legacy list endpoints are explicitly NULL-version readers.
- Staff substitution creation/uncovered recording use the operational entry resolver; substitution history display retains its audit snapshots.

## 2. Focused Go test batch (not run)

Run from `backend/` only after approval:

```powershell
go test ./internal/repository -run 'TestTimetablePublicationWithdrawalAssertion|TestPrepareTimetablePublicationAppend|TestResolveTimetablePublicationForDate|TestEffectiveTimetableEntriesForPublicationEpisodeDate|TestTimetableEntryVersionIsOperational'
```

The focused selection must cover:
- withdrawal assertion domain separation, canonical golden bytes, nonce, lifecycle-head binding, second-precision timestamp rejection, invalid input and UTF-8 byte length;
- same-version republish after signed withdrawal, missing withdrawal rejection, active later-window overlap rejection, same-day successor rules, and withdrawn non-tip version after later windows expire;
- date resolver global chronology, academic-year boundaries, immutable inclusive End Date, withdrawal boundary, invalid/forked/disconnected lifecycle streams, and no-fallback gaps;
- impact preview episode identity so two publication episodes of one version cannot mix;
- snapshot-backed operational membership and legacy NULL-version baseline only before the first publication.

Then run the full repository package suite, followed by the backend suite, only if the focused batch passes. Do not run CI as a substitute for this focused local result.

## 3. SQL migration rehearsal (not run)

Preconditions:
- Obtain a verified, restorable snapshot of the approved local database using the already-approved backup procedure. The previous backup attempt failed PostgreSQL authentication for Windows user `DELL`; resolve credentials without printing secrets.
- Do not create a new database or port, do not use production, and do not mutate the active `school_management` database during rehearsal.
- Rehearsal target and method must be explicitly approved first. If a genuinely isolated target cannot be provided under the user's existing database constraints, stop rather than improvise a new database/port.

Apply in dependency order:
1. V169 lifecycle events and signed publish/withdraw wrappers.
2. V170 immutable configured-window snapshots and lifecycle-aware V135 predicate.
3. V171 lifecycle snapshot reader.
4. V172 immutable publication content snapshots.
5. V173 content snapshot reader.
6. V174 snapshot-backed V135 operational membership.
7. V175 narrow signed Published → Draft trigger guard.
8. V176 same-version immutable publication episode support.

At each step capture migration version/dirty state, SQL output, function owner/security/search_path/grants, trigger definitions, and row-count/digest assertions. Validate trigger order so V170 configured-window capture runs before V172 content capture.

## 4. SQL/integration behavior matrix (not run)

- Historical publication backfill: exactly one valid published lifecycle event per publication; complete immutable configured windows and content snapshots; fail closed for missing/corrupt evidence or unsupported scope.
- Least privilege: runtime/publisher cannot directly mutate lifecycle events, nonce rows, configured windows, or content snapshots; only documented readers/wrappers are executable.
- Publish: signed V130 assertion remains mandatory; lifecycle event and V152 publication append commit atomically.
- Withdrawal: signed, one-time nonce is consumed; Published → Draft changes only the four approved metadata fields; lifecycle withdrawal event, audit row, Auto-publish cancellation, and status transition are atomic.
- Auto-publish race: worker-first then withdrawal results in a subsequently withdrawn publication; withdrawal-first invalidates the lease and prevents stale worker publication.
- Resolver: published snapshot is selected only within its immutable configured window; withdrawal/expiry yields an empty result, never an older timetable or legacy fallback.
- Republish: same version creates a new publication ID and new immutable snapshots only after signed withdrawal; same-day successor requires predecessor withdrawal on/before that date; active overlapping later windows reject; global predecessor chain remains linear.
- Substitution: current/future substitution and uncovered-period history remain present after withdrawal and later republish; operational membership follows the selected episode; no child-history deletion occurs.
- Authorization and concurrency: unauthorized actor, cross-school IDs, replayed nonce, stale expected lifecycle head, duplicate request, and worker lease races fail safely and leave no partial writes.
- Delete workflow: V178 source now supplies a history-preserving tombstone and Go performs Published withdrawal plus tombstone in one publisher transaction. This is source-only and not yet runtime-validated. The existing draft-delete physical deletion path is replaced only after V178 is applied.

## 5. Rollback rehearsal expectations

Reverse order only. V176 down must refuse if multiple episodes/version or duplicate school/date rows exist. V175 down restores the original V117 blanket guard. V174 down restores the V170 resolver before dropping its private helper. V173 down removes only the content reader. V172 down is expected to refuse when immutable snapshots are populated; preserve those rows and stop the rollback there. V169 down must refuse if signed lifecycle evidence or withdrawal nonces exist. Do not disable append-only triggers or manually delete evidence to force a clean rollback.

## 6. Explicitly not authorized by this plan

No Go/SQL tests, CI, migration rehearsal, local migration, database mutation, timetable data change, HTTP/UI withdrawal exposure, deletion workflow exposure, or deployment is authorized by this document. Obtain separate explicit approval before execution.

## 7. V178 tombstone validation (not run)

Focused integration test source:
`TestTimetableVersionDeleteCreatesHistoryPreservingTombstoneV178PostgresIntegration`

Required additional cases before local validation:
- Published → Delete appends signed withdrawal and tombstone in one transaction; failure at either step leaves both unchanged.
- V177 cancels future active substitutions while preserving past covers and all uncovered-period rows.
- V169 cancellation fences queued/claimed Auto-publish work; worker-first and delete-first races cannot leave a stale publication.
- Tombstoned metadata, timing sets, weekdays, periods and allocations reject insert/update/delete; normal Versions list hides the record; historical date resolver still serves pre-withdrawal dates and remains empty after withdrawal.
- Repeated delete does not append duplicate tombstone audit evidence.
- Publisher role can execute only the intended audited tombstone wrapper; direct helper/function boundaries remain least-privilege.
- V178 down is expected to refuse rollback; do not force it or restore the legacy physical-delete function.

V178 has not been applied, and the test has not been executed.

## 8. Versions status and Published edit UI validation (not run)

- Every visible timetable card uses only Draft, Ready to Publish or Published; no Rev N / inactive / copy terminology is rendered.
- Draft readiness is refreshed from the version readiness endpoint and reflected in the card status.
- Published Edit settings first invokes the signed Move to Draft confirmation; after success, the same timetable record opens in the settings editor.
- Separate Move to Draft and Delete actions remain available; Published Delete withdraws and tombstones atomically.
- Refresh/reopen the Versions workspace to confirm status/readiness remains consistent and no hidden duplicate is created.

