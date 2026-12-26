## Product contract supersession — Published editing remains Published (2026-12-25)

This section is the latest approved correction and supersedes any earlier statement in this document or historical plan that opening Edit must transition a Published timetable to Draft or withdraw its active publication.

- Opening Edit on a Published timetable must leave the same user-facing timetable **Published** and operationally unchanged.
- Do not call the current Published-to-Draft withdrawal route merely to open the editor.
- Published content remains protected from direct mutation. Edits must be isolated in a staged workspace and must not appear in operational readers before a successful atomic apply.
- Successful apply must validate the staged configuration and exact user-visible effective date, reject overlapping active windows, append a new immutable publication episode and content snapshot, and retain the user-facing Published status.
- Failed apply, cancel, stale lifecycle head, or validation failure must leave the current active publication and its snapshot unchanged. Publication/lifecycle history is append-only.
- The exact date displayed/confirmed to the user must be the date passed to publication/apply; no hidden effective-date substitution.
- Detailed implementation boundary and open design decisions are in `TIMETABLE_PUBLISHED_EDIT_STAGING_DESIGN.md`.

The previous Published-to-Draft flow remains in source as legacy behavior until the staged workspace and atomic apply workflow replace it. Do not remove database immutability guards or merely remove the frontend withdrawal call.

---


### V178 advisory lock queue audit correction — 2026-12-24

- Corrected the previous lock-order explanation: \`lockSchoolScheduleWriteAndVerifyTimezone\` acquires the school advisory mutex first and the timezone row lock second. Both deletion and publication use this helper.
- The race test intentionally verifies the PostgreSQL advisory-lock queue chain: the first writer waits behind the session barrier, the second writer is queued behind the first waiter, and the blocking chain reaches the barrier before release. This relies on PostgreSQL reporting queued/soft blockers through \`pg_blocking_pids\`; the actual integration run is still required to confirm behavior on the target PostgreSQL version.
- The helper failure diagnostic now refers to an advisory-lock queue waiter. This correction does not change production locking behavior.
- No PostgreSQL test, migration, DB connection or DB mutation was performed.

# SchoolDesk timetable final lifecycle — consolidated implementation plan

## Current checkpoint — supersedes historical gap lists below (2026-12-24)

The original Sections 2, 5 and 6 and the early Batch 1/Batch C/Batch D “Remaining” bullets below are historical planning snapshots, not the current implementation status. They must not be read as current open gaps. The current source checkpoint is:

- Published → Draft route/service/UI, same-record edit flow, and safe Draft/Published tombstone deletion are implemented in source.
- V177 future-substitution cancellation and V178 safe tombstone/worker lease cancellation are implemented in source.
- Three main UI statuses and Published Edit → Move to Draft flow are implemented in source.
- Full inclusive-window conflict detection, named HTTP 409 details, worker terminal handling, persistent failure alert visibility, and no-fallback resolver coverage are implemented in source/test files.
- The active source acceptance matrix is at the end of this document. Every runtime validation status remains pending; no tests/build/CI/SQL/migrations/local DB operations have been run.
- Remaining work before runtime validation: finish non-mutating source/fixture preflight, then obtain explicit approval for the focused validation gate. Local DB remains V139; V168 and V169–V178 remain unapplied.

---

Date: 2026-12-24
Branch: `feature/academic-assignment-lifecycle`
Status: source audit and plan only. No migration, tests, CI, local DB, timetable data, or deployment changed.

## 1. Verified repository checkpoint

- Branch HEAD at the prior V169–V176 audit: `4c44e6669522c54d4cdd89a2e57f13b2285fb41a`. Subsequent source-only progress is tracked in the implementation section below.
- Local database checkpoint previously recorded: migration V139, clean. V167 onward are not applied locally.
- V167/V168 migration files exist and implement the superseded inactive-publication clone workflow.
- V169–V176 migration files already exist in this branch. Their migration/source contracts, function signatures, trigger ordering, grants/search_path, rollback boundaries and snapshot consumer cutover have substantial static audits in:
  - `TIMETABLE_LIFECYCLE_DECISION.md`
  - `TIMETABLE_V169_V176_SOURCE_AUDIT.md`
  - `TIMETABLE_V169_V176_VALIDATION_PLAN.md`
  - `TIMETABLE_PUBLICATION_SNAPSHOT_CONSUMER_AUDIT.md`
- Do not repeat those completed static checks. Do not apply V168 independently. Do not run tests, CI, SQL rehearsal or migration without the separate validation approval already specified in project docs.

## 2. Confirmed current gaps against the final product contract

### Frontend — confirmed gaps

File: `frontend/src/features/school-admin/pages/TimetableManagementPage.tsx`

1. `openVersionManager()` automatically finds superseded Published versions and calls `createTimetableRevisionFromInactive()` for each. This silently creates a second Draft and archives the source. This is the old clone workflow and must be removed.
2. Published versions cannot be edited: settings and content controls are disabled unless `status === 'draft'`.
3. No Published → Draft action is rendered.
4. Delete is disabled for the currently effective Published timetable. The final contract requires deletion after atomic withdrawal.
5. Published content remains immutable at the database guard except for the narrow signed withdrawal transition prepared by V175. The frontend must invoke that transition before enabling editing.
6. UI labels still expose lifecycle concepts that do not match the three-status contract, including Published/inactive/auto-publish scheduled/processing presentation. Derive exactly Draft, Ready to Publish, Published for the main timetable status; schedule details may be secondary explanatory text, not a fourth timetable status.
7. The Weekly Timetable already uses the operational-week endpoint and has a no-published-timetable empty state. Preserve that read-only snapshot-backed path; do not reintroduce mutable version-child reads or legacy fallback.

### Backend/API — confirmed gaps

Files: `backend/cmd/api/main.go`, `backend/internal/handlers/timetable_handler.go`, `backend/internal/services/timetable_service.go`, `backend/internal/repository/timetable_version_repository.go`

1. Routes expose `POST /school/timetable/versions/:versionID/revisions`; handler response explicitly says a new Draft was copied and original archived. Remove this route/service/client path from the product workflow after verifying no other caller depends on it. Keep historical migration objects only where forward compatibility requires them.
2. There is no Published → Draft HTTP route/handler/service operation in the registered timetable routes. V169 signed withdrawal writer and V175 narrow database guard are not yet wired to a user-facing transition endpoint.
3. Delete route/handler/service already exist, but repository calls `delete_school_timetable_version_with_audit`. The lifecycle decision audit explicitly identifies the V164 deletion function as unsafe: it temporarily disables append-only/history guards and deletes substitution/uncovered-period history. It must not be reused.
4. The UI currently blocks deleting the currently Published timetable. The final delete contract needs one atomic withdrawal + schedule cancellation + audited tombstone/removal operation.
5. Schedule cancellation endpoint exists. Draft transition/delete must cancel pending schedules transactionally and serialize against a worker already in `processing`; a stale worker lease must not publish after withdrawal/deletion.
6. Publish handler exists and currently takes `effective_from` and `reason`. Preserve the inclusive configured Start/End range validation and signed publication path. Ensure publish and auto-publish use the same active-window conflict rule and return a clear conflicting timetable/date range.
7. Version content writers currently require Draft status. Keep this invariant: transition Published → Draft first, then allow ordinary Draft writes. Do not weaken child-row immutability triggers.

### Database/lifecycle — confirmed status

- V169–V176 source provides append-only signed lifecycle events/withdrawal nonce, immutable configured windows and content snapshots, lifecycle readers, snapshot-backed operational membership, narrow signed Published → Draft authorization, and same-version new publication episodes after signed withdrawal.
- V175 is a narrowly scoped trigger exception, not by itself a complete HTTP/service workflow.
- V176 permits a new immutable publication episode for the same version after signed withdrawal; it does not create a withdrawal endpoint or safe delete/tombstone workflow.
- V172 intentionally protects populated immutable snapshots from rollback. V169 also protects signed lifecycle evidence. Never bypass these guards to force rollback.
- The current source audit's validation plan correctly says deletion remains blocked from exposure until a safe audited tombstone/removal path is implemented. The existing route/UI must therefore be treated as legacy behavior, not as proof that final deletion is complete.

## 3. Target architecture and invariants

1. One user-facing timetable record remains the same record through Draft → Ready to Publish → Published → Draft → Published. A republish appends a new immutable publication episode; it never edits/reuses prior signed publication rows or snapshots.
2. Published → Draft, delete, and auto-publish cancellation run under the school timetable write mutex and in one transaction. They update the version state, consume signed withdrawal assertion, append lifecycle/audit evidence, cancel pending schedule state, and invalidate any operational cache/resolver state atomically.
3. A worker already holding a processing lease is serialized with withdrawal/delete. Define deterministic winner semantics: if publication commits first, withdrawal then withdraws that new episode; if withdrawal/delete commits first, the stale worker cannot publish.
4. Draft ranges may overlap. Published configured windows may not overlap. Check the full inclusive window, not just effective_from, at manual publish, schedule creation, and worker execution.
5. Resolve a date only from the single Published episode whose immutable configured window contains that school-local date and whose lifecycle has not withdrawn it by that date. No previous-version fallback and no legacy NULL-version fallback after publication history exists.
6. Historical Draft dates remain editable even when a later window is Published. Manual Publish effective date must be inside the candidate's configured inclusive Start/End range.
7. Delete removes the record from normal Versions management through an audited tombstone/soft-delete where physical deletion would break publication, audit, substitution or FK history. Never delete substitution/uncovered-period rows or signed publication evidence.
8. Main timetable statuses only: Draft, Ready to Publish, Published. Readiness is computed; it is not a fourth persisted lifecycle state. Auto-publish schedule state is secondary schedule metadata.

## 4. Consolidated implementation batches

### Batch A — finish source/API contract audit (no mutation)

- Reuse the completed V169–V176 migration and operational snapshot audits; do not repeat them.
- Inventory every frontend API client call and all backend references to clone, archive, delete function, publish, schedule worker and lifecycle writer.
- Trace the current V164 delete function and every trigger/FK it bypasses; design the replacement tombstone so substitution/uncovered history, publication snapshots, lineage, signatures and audit rows remain intact.
- Trace the exact signed withdrawal assertion input generation/authorization path from existing Go writer to HTTP actor identity; confirm replay/idempotency and current lifecycle-head handling.
- Check all status DTOs and list filters so tombstoned records disappear from the management list without changing historical operational resolution.
- Record findings and exact changed files before coding.

### Batch B — backend lifecycle service and safe deletion

- Add one service operation for Published → Draft that calls the signed V169 withdrawal wrapper; verify V175 narrow guard and V176 episode model; append audit event; cancel scheduled/processing publication safely; preserve version content and date range.
- Add atomic delete operation: if Published, perform signed withdrawal first; cancel schedules; then audited tombstone. Draft delete uses same tombstone without withdrawal. Never call the unsafe V164 delete function.
- Implement concurrency/idempotency behavior for duplicate clicks, request retries, stale lifecycle heads, schedule worker races and concurrent edits/publishes.
- Remove clone endpoint from active API and service path once no internal dependency remains.
- Map overlap conflicts to actionable 409 responses with conflicting timetable name and configured dates.
- Keep all child writes Draft-only and authorization school-scoped.

### Batch C — frontend Versions lifecycle

- Remove automatic clone-on-open behavior and clone API usage.
- Show same record and same dates/content throughout lifecycle.
- Expose Edit settings, periods, weekdays, allocations, Delete for all three statuses; for Published, first require Move to Draft.
- Add Move to Draft confirmation; after success refresh list/configuration and show Draft. Preserve schedule and content details except cancelled Auto-publish.
- Allow delete for Published; confirmation includes timetable name/date range and explains publication withdrawal/history retention.
- Derive the three main statuses exactly. Ready to Publish means editable and readiness checks pass; Draft means editable but not ready/not applied; Published means effective within its date window.
- Do not show technical copy/original/revision/inactive/Already Published terms.
- Keep existing compact weekly grid and field validation behavior; no unnecessary extra user steps.

### Batch D — publication and operational read model

- Manual Publish and Auto-publish both validate the entire configured inclusive date window against all active Published windows.
- Schedule creation and worker execution both recheck overlap and version status under the same serialization boundary.
- Ensure withdrawing/deleting March leaves March empty while February remains available only within February's own configured window.
- Ensure Weekly Timetable and date-scoped operational week use the existing immutable snapshot resolver; a no-publication date stays empty.
- Ensure same-version republish appends a new episode and new snapshot; old publication snapshots and substitution audit remain unchanged.

### Batch E — validation, migration and release gate

- First execute the exact focused Go tests already listed in `TIMETABLE_V169_V176_VALIDATION_PLAN.md`; do not invent a new test command or repeat any completed test.
- Add tests only for uncovered gaps: transition endpoint/auth, safe tombstone, schedule cancellation/worker races, all-status edit affordances, no fallback, overlapping Draft allowed, full-window Published conflict, same-version republish and substitution-history preservation.
- Run repository/package/backend tests only after focused tests pass. Run frontend typecheck/build and targeted Playwright flows after UI implementation. CI only if needed by actual failures or release gate.
- Rehearse the complete ordered migration chain from the actual local migration checkpoint with verified backup and explicit approval. Do not apply V168 alone; do not mutate the active local DB during rehearsal. Preserve V172/V169 rollback stops.
- After rehearsal and approval, apply the full required forward chain once, verify migration version/dirty state and DB invariants, then perform the approved local manual test matrix.
- Update STATUS/PENDING/DONE only with verified outcomes. No production/deployment without separate approval.

## 5. Required end-to-end acceptance matrix

- Published March → Move to Draft → March immediately empty → edit same record → republish same record as a new episode.
- Published March → Delete → March empty; record hidden from Versions; signed publication and audit evidence retained.
- February remains manageable and resolves only within its own configured dates after March was published.
- Published date-range edits require Draft transition; republish checks full new window.
- Overlapping Drafts allowed; overlapping Published windows rejected with name and date range.
- Auto-publish scheduled → Draft/Delete cancels schedule; worker-first and withdrawal-first races both leave a single valid outcome.
- No timetable on a date never falls back to another timetable or legacy rows.
- Repeated clicks/retries, page refresh, backend restart and concurrent requests do not create duplicate active episodes or partial states.
- Allocations, substitution history and uncovered-period history remain intact after Draft transition and deletion.
- Unauthorized/cross-school actor, replayed nonce and stale lifecycle head are rejected.

## 6. Explicitly not done

No Go/SQL tests, frontend build/Playwright, CI, SQL rehearsal, migration, local DB mutation, timetable data mutation, new lifecycle API/UI exposure or deployment was performed during this audit. V167–V176 remain unapplied locally. This document is a plan, not a validation pass.


## Implementation progress — Batch 1 (2026-12-24)

Completed in source:
- Signed Published → Draft repository withdrawal was already implemented; wired it through a new service method, authenticated handler and `POST /school/timetable/versions/:versionID/move-to-draft` route.
- Added the frontend API helper and Move to Draft confirmation/action. The confirmation shows the timetable name/date range and explains immediate withdrawal, preserved timetable data/publication history and no automatic fallback.
- Removed automatic clone-on-open from Versions. Removed the revision-copy HTTP route, handler/service wrapper and frontend API helper so the user-facing application no longer creates technical copies.
- Added handler tests for authenticated actor/school/version forwarding and invalid version ID.

Remaining:
- Safe audited deletion/tombstone and schedule cancellation integration for delete.
- Status derivation and edit affordances across Draft/Ready/Published.
- Full-window overlap conflicts, resolver/no-fallback and worker race acceptance.
- Execute existing focused tests, then add/execute only uncovered tests; frontend typecheck/build/Playwright; SQL rehearsal and approved migration later.

Validation: source changes committed; tests/build/CI not run. No local DB or migration changed. Do not treat this batch as runtime-validated.


## Additional deletion audit correction — 2026-12-24

The deletion chain is more specific than the initial summary:
- V164 introduced physical deletion and temporarily disables immutable/history triggers; its Draft path deletes substitution and uncovered-period records.
- V165 replaces the function: Published versions are inserted into `timetable_version_archives` and hidden from `list_timetable_versions`; currently effective Published deletion is rejected. Draft versions still follow the physical-delete path and still remove substitution/uncovered-period records.
- V166 wraps that operation in `delete_school_timetable_version_with_audit` and appends an audit event. The current Go repository calls this V166 wrapper, not V164 directly.
- Therefore the current Draft deletion path is still incompatible with the final requirement to preserve substitution/uncovered history. Published deletion is archive-only, not signed withdrawal + deletion/tombstone.
- V169 withdrawal function already cancels queued and claimed Auto-publish leases in its transaction, appends a signed withdrawal lifecycle event, moves the same version to Draft, and writes audit evidence. The new HTTP route now invokes this existing path. V170 resolver chooses the latest publication episode effective on a date and, when withdrawn, returns no operational timetable rather than restoring an older episode; it deliberately does not use mutable version status to erase historical publication evidence.
- Safe delete must be designed as an audited tombstone that keeps version/entry/substitution/publication rows and lets pre-withdrawal historical dates remain resolvable, while hiding the version from management lists and preventing further writes. For a Published record, signed withdrawal and tombstone must be one serialized transaction. Do not reuse V164/V165 physical deletion.


## Substitution interaction discovered during Batch 1 follow-through

- Staff substitution rows reference timetable entries with `ON DELETE RESTRICT`; their trigger forbids deletion and permits only the audited identity-preserving `active → cancelled` transition.
- The current V169 withdrawal function cancels queued/claimed Auto-publish schedules but does not cancel future active staff substitution covers linked to the withdrawn version. The substitution list returns these rows by date regardless of status, so leaving them active would present stale future covers after the timetable has stopped applying.
- Target behavior for a Published → Draft transition: in the same school-write-serialized transaction, cancel only active substitutions whose `cover_date >= effective_school_date`, set the existing cancellation actor/time fields, and append one `staff.substitution.cancelled` audit event per row. Preserve past substitution rows/status as historical evidence. Preserve all uncovered-period rows unchanged; do not invent a resolved/cancelled status for them.
- The operational resolver already closes the withdrawn publication episode from its withdrawal school date and does not fall back to an older publication. The new cancellation must align staff-facing substitution lists with that operational boundary.
- Add regression coverage for future active covers cancelled, past covers retained, uncovered-period records retained, retry/idempotency, and concurrent substitution-write vs withdrawal.


## Batch 1 follow-through: withdrawal/substitution consistency

- Added `backend/migrations/000177_cancel_future_substitutions_on_timetable_withdrawal.up.sql` and matching down migration. A trigger on the signed append-only withdrawal event cancels only active covers on/after the withdrawal's school-local effective date and writes per-cover audit events.
- Past substitution rows remain untouched; uncovered-period history is never deleted or rewritten.
- The Move to Draft confirmation now explains the future-cover cancellation and history preservation.
- Added stale/replayed withdrawal SQLSTATE 55000 conflict mapping and a unit test.
- V177 has not been applied or runtime-tested. The migration chain remains unapplied locally.


## Implementation progress — safe deletion batch (2026-12-24)

Source added on the current branch:
- V178 adds `removal_action` / `removal_reason` to the existing archive registry and replaces physical deletion with an audited tombstone. The existing list filter hides both archived and deleted records without changing the operational publication resolver.
- Tombstone write guards cover timetable version metadata, timing sets, weekdays, periods and entries. Historical rows remain intact and post-delete writes are rejected.
- V178 serializes schedule cancellation with the school mutex, disables Auto-publish and appends one deletion audit event. The down migration refuses rollback to the legacy destructive routine.
- Go deletion now uses the signed withdrawal helper inside the same publisher transaction for Published records, then tombstones. Draft records tombstone directly. The transaction is shared with the Move to Draft implementation.
- Versions UI now permits Delete for the currently Published timetable and explains withdrawal/history retention with the selected name and configured date range.
- Added a focused integration-test source for Draft tombstone retention, hidden list state, blocked content edits and idempotent repeat deletion.

Still pending:
- Static review of V178 SQL syntax/privileges/trigger order and complete Go-to-SQL role contract.
- Integration coverage for Published delete, future/past substitution handling, uncovered-period retention, schedule cancellation and worker races.
- Complete Batch C: consistent Draft / Ready to Publish / Published labels and edit affordances, preserving the same record.
- Complete Batch D: full inclusive-window overlap checks and operational no-fallback / worker race acceptance.
- Focused Go tests, frontend typecheck/build and Playwright, then ordered migration rehearsal and local validation only after explicit approval.

No tests, CI, SQL rehearsal, migration, local DB mutation or deployment has been performed for this batch.


### V178 publisher-only execution boundary follow-through

- The Go deletion transaction uses the separately configured publisher connection for signed withdrawal and tombstoning. The previous V178 grants incorrectly also exposed the audited wrapper and internal helper to `school_runtime`.
- Hardened V178 so only `school_timetable_publisher` can execute the audited wrapper; the internal helper has no PUBLIC/runtime/publisher EXECUTE grant and is invoked under the wrapper's `school_owner` SECURITY DEFINER context.
- Migration assertions now require runtime denial of both functions and publisher denial of the internal helper, while requiring publisher execution of the wrapper.
- Static source review only. PostgreSQL migration execution and role-login integration validation remain pending.

- The current V178 PostgreSQL integration fixture passes the same pool as both `db` and `publicationDB`; it therefore does not prove the separate publisher login/role contract. The claimed-worker test proves stale-lease fencing after claim-then-delete in sequence, but not both orderings of a live concurrent worker/delete race. Preserve these as open integration-validation cases; do not mark them accepted from source inspection.
- Startup review confirms the publisher connection is opened only from its dedicated environment identity; configuration rejects partial credentials, any identity other than `school_timetable_publisher`, and missing/non-positive pool limits. No fallback to runtime credentials exists. Existing config/database unit tests encode these checks; execution status is separate from source presence.
- Remaining integration follow-through: provide the V178 repository deletion path a distinct publisher-authenticated pool rather than reusing the fixture runtime pool, assert runtime cannot invoke the audited tombstone wrapper while publisher can, and cover both lock orderings for a worker/delete race. Keep gated on an approved migrated test database; no local database action is authorized by this source review.

### V178 follow-through static review (2026-12-24)

- The tombstone guard now blocks writes to any archive-hidden timetable, including pre-existing `archived` rows, not only newly `deleted` rows.
- Draft deletion now writes a deletion-specific Auto-publish cancellation audit event; Published deletion first uses the signed V169 withdrawal path, whose existing audit and V177 substitution cancellation remain in the same transaction.
- The publisher connection is granted EXECUTE on the audited tombstone wrapper only; direct tombstone helper execution remains revoked from the publisher role. Migration assertions check SECURITY DEFINER ownership, fixed search_path, least-privilege grants and all five trigger installations.
- V178 down is explicitly forward-only. This prevents restoring the V164/V165 destructive physical-delete implementation.
- Static source inspection only. SQL parsing/execution, Go tests, frontend build and runtime validation remain pending.


### Batch C — Versions status and Published settings edit flow

- Versions cards now display only Draft, Ready to Publish or Published. Readiness is loaded for Draft versions; technical revision-number labels are removed.
- Draft Edit settings refreshes weekday configuration and preserves the existing weekday-to-timing-set assignment map. Newly enabled weekdays receive the default timing set; existing working weekdays retain their own timing set, preventing accidental schedule consolidation.
- Published cards keep their Published label visible while expanded.
- Selecting Edit settings on a Published record opens the Move to Draft confirmation first. After the signed withdrawal succeeds, the same record is loaded and its settings editor opens. The separate Move to Draft action remains available.
- Delete remains available for Published records and uses the atomic backend withdrawal/tombstone path.
- Source-only; frontend typecheck/build and Playwright have not been run.


### Batch D source acceptance follow-through (2026-12-24)

- The claimed-worker deletion test now invokes the real `processClaimedTimetablePublicationSchedule` after the tombstone transaction, rather than stopping at a direct lease assertion. The expected terminal cancellation and no-publication assertions remain. Source-only; NOT run.
- Added a boundary test for configured publication windows: same-day successor at the predecessor's inclusive End Date is rejected; the next day is accepted.
- Updated stale resolver test call sites to pass the lifecycle event stream required by the current append-planner signature. This is not a compile/test pass.
- Existing withdrawal-aware resolver tests already prove that the withdrawal effective date and later dates return no timetable, with no fallback to the previous publication. Existing configured-End-Date resolver tests prove the same no-fallback behavior after expiry.
- NEXT: add/verify actual published-withdrawal operational resolver integration coverage and review full-window conflict reporting through the publish impact/API path. Then proceed to the separately approved validation gate.
- Validation remains unexecuted: no Go tests, frontend build/typecheck, Playwright, CI, SQL rehearsal, local migration, DB mutation or deployment. Local DB remains V139.


- Published-delete integration-test source now resolves a date before the signed withdrawal and requires the retained publication to remain effective, then resolves a date after withdrawal and requires nil/no fallback through the actual repository resolver. This complements pure lifecycle-resolver tests. NOT run.

### Named date-range conflict response (2026-12-24)

- The append planner returns a typed overlap conflict with blocking publication/version identity, candidate effective date, and inclusive conflicting date window.
- The impact loader resolves the conflicting timetable name from the immutable publication content snapshot.
- HTTP 409 response code `timetable_publication_overlap` includes a clear message and structured conflict object; Manual Publish and Auto-publish scheduling share the same impact path.
- Unit-test source asserts typed details and compatibility with the existing conflict sentinel. Tests NOT run.
- NEXT: API contract test + frontend error-code handling review, then approved validation gate. No tests/build/CI/SQL/migrations/DB mutations performed; local DB remains V139.


- Added HTTP handler test source asserting the 409 overlap code, timetable name, candidate date, and conflicting inclusive Start/End dates. NOT run.
- Frontend review confirms shared API errors preserve the server message; existing Publish and Auto-publish handlers show it inline and in toast, so no extra UI parser is needed.
- Manual Publish and Auto-publish schedule creation share the same impact/planner path. Worker execution rechecks transactionally and uses generic conflict fallback for races after scheduling.
- NEXT: cover worker-side publication conflict mapping and prepare explicit validation approval checklist. No tests/build/CI/SQL/migrations/DB mutations performed; local DB remains V139.


- Auto-publish worker now classifies structured date-window overlap as terminal rather than retryable. If another publication becomes active after schedule creation, the transactional worker recheck fails the schedule with the detailed timetable name and inclusive date window; transient database failures remain retryable.
- Added worker classification test source for this terminal overlap case. NOT run.
- NEXT: verify persisted failure/alert surfacing for this terminal reason, then prepare validation approval checklist. No tests/build/CI/SQL/migrations/DB mutations performed; local DB remains V139.


### Auto-publish overlap failure visibility and validation gate

- Confirmed persistent V156 failure alerts surface the schedule's `last_error`; the terminal overlap error is stored by the worker and appears in the durable school-admin alert with timetable name and conflicting date window.
- Shared API client preserves backend messages; existing publish/schedule UI displays them inline and via toast.
- Validation is gated: after explicit approval, focused Go unit/handler tests first; then targeted repository integration tests on the approved local DB only after backup/preflight; frontend typecheck/build; affected Playwright flows if needed; CI only after local checks and separate approval. No production/deploy.
- No validation or DB operation has been performed. Local DB remains V139.


### Lifecycle surface audit follow-through (2026-12-24)

- Registered routes confirm Published → Draft and audited Delete are exposed; the clone/revision route is absent. Remaining repository-level legacy helper and historical migration artifacts are not exposed by the registered API/frontend workflow.
- Manual Publish and Auto-publish schedule creation both use the shared impact loader, which returns the typed named inclusive-date overlap. Worker rechecks transactionally and terminal overlap reaches the persistent admin alert via stored `last_error`.
- Removed remaining user-visible “revision” wording from Weekly Timetable helper copy; main status labels remain Draft / Ready to Publish / Published, with schedule state secondary.
- Next: consolidated source-level acceptance matrix, then explicit approval for focused validation. No tests/build/CI/SQL/migrations/DB operations have been run; local DB remains V139.


### Source-level acceptance matrix (2026-12-24; validation pending)

| Approved scenario | Current source path / test evidence | Source status |
|---|---|---|
| Published → Draft withdraws immediately and keeps same timetable content/date range/history | Signed withdrawal repository writer, handler route, UI confirmation; lifecycle resolver no-fallback tests | Implemented in source; tests unrun |
| Edit and republish same user-facing timetable | Draft-only content writers; same-version new publication episode after signed withdrawal; republish resolver tests | Implemented in source; tests unrun |
| Draft and Published deletion; Published withdrawal + tombstone atomic | V178 tombstone repository transaction, DB wrapper/guards, Draft + Published deletion integration tests | Implemented in source; tests unrun |
| Delete cancels queued/claimed Auto-publish and fences stale worker | V178 schedule cancellation + claimed-lease integration test invokes worker after deletion | Implemented in source; tests unrun |
| Preserve past substitution, cancel future substitution, retain uncovered-period history | V177 withdrawal trigger; Published-delete integration fixture/assertions | Implemented in source; tests unrun |
| Draft ranges may overlap; Published windows conflict across full inclusive date range | Append planner overlap detection and inclusive boundary unit-test source | Implemented in source; tests unrun |
| Manual Publish effective date stays inside configured inclusive range | Repository validation + handler mapping + configured-range resolver tests | Implemented in source; tests unrun |
| Auto-publish conflict after schedule acceptance fails terminally and alerts admin | Worker transactional recheck, terminal overlap classification, persistent V156 alert using stored last_error | Implemented in source; tests unrun |
| Withdrawal/expiry yields no timetable; no fallback to prior version | Lifecycle resolver tests + Published-delete operational resolver integration assertions | Implemented in source; tests unrun |
| UI exposes only Draft / Ready to Publish / Published; same-record edit/delete flow | Timetable Versions UI, Move to Draft and Delete actions, user-facing terminology scan | Source-reviewed; browser/build unrun |
| Overlap response identifies conflicting timetable and inclusive date range | Typed overlap error, immutable snapshot name enrichment, HTTP 409 mapping, handler test source | Implemented in source; tests unrun |

**Validation gaps:** all source-level tests still need execution; the new integration fixtures need compile/schema verification against the approved local database. Frontend typecheck/build and affected browser flows remain unverified. Do not mark this matrix as runtime acceptance until those gates pass.



### V178 publisher-role and worker-race fixture audit — 2026-12-24

- The V178 integration coverage is present in `timetable_version_repository_integration_test.go`: Draft tombstone/history retention, Published signed-withdrawal + tombstone, past/future substitution handling, uncovered-period retention, repeat-delete idempotency, and claimed-worker stale-lease rejection.
- Important fixture limitation: the V178 deletion tests currently construct `NewAcademicRepositoryWithPublicationSecurity(fixture.pool, fixture.pool, ...)` (or use the same pool through the publication fixture helper). They therefore exercise the delete path with one shared test connection, not a separately authenticated `school_timetable_publisher` pool. The dedicated publisher-login integration test elsewhere verifies the publication wrapper boundary, but does not yet execute the V178 delete wrapper through that login.
- The claimed-worker V178 test claims a schedule, commits deletion, then invokes the stale worker entrypoint. This proves stale-claim rejection after deletion, but not both live lock orderings under simultaneous delete/worker contention.
- Next source-only batch: refactor/add an explicitly gated V178 integration case that uses a runtime fixture pool plus a distinct publisher-authenticated pool (test database only), and add deterministic two-sided lock-order race coverage. Keep these tests skipped unless the dedicated test DB and publisher credentials are explicitly configured. No role creation, grants, migrations, or local DB changes are permitted as part of test setup.
- Acceptance remains pending until these tests run against a separately migrated, approved test database. Existing user-run package tests and frontend typecheck/build do not cover this integration boundary.


### V178 dedicated publisher deletion test added — 2026-12-24

- Added `TestV178DraftTombstoneUsesDedicatedPublisherLoginPostgresIntegration`. It is explicitly gated by `RUN_POSTGRES_INTEGRATION_TESTS=1`, dedicated `TIMETABLE_PUBLISHER_DB_USER/PASSWORD`, and the isolated `school_management_test` database name.
- The test creates a Draft through the fixture/runtime repository, verifies the separate publisher pool's `session_user` is exactly `school_timetable_publisher` and differs from the fixture session identity, then performs V178 deletion and checks the tombstone plus one audit event.
- Existing `newTimetablePublicationIntegrationRepository` already selects the dedicated publisher pool when both publisher credentials are configured; without them it intentionally falls back to the fixture pool for legacy integration coverage. The new gated test prevents that fallback from being mistaken for publisher-role proof.
- This is source-only: no Go test, DB connection, migration, role change, or local database operation was run. The two-sided live worker/delete lock-order race remains an open implementation/validation gap; the existing claimed-lease test only proves stale-worker rejection after deletion wins.


### V178 worker/delete lock-order test design audit — 2026-12-24

- Reviewed the production lock paths: both DeleteTimetableVersion and the worker's real processClaimedTimetablePublicationSchedule → PublishTimetableVersion acquire the same school advisory transaction mutex before timetable row locks.
- Existing PostgreSQL race helpers can observe a specific backend blocked by a known advisory-lock holder (waitForPublicationLockWaitBlockedBy) and count school-mutex waiters. This supports a deterministic test barrier: hold the session-level school mutex, queue exactly one operation, wait until PostgreSQL reports it blocked by the barrier PID, then queue the second operation and wait until both are in the lock queue before releasing.
- The two required assertions are distinct:
  - Delete-first: tombstone + schedule cancellation commit first; the queued worker must observe the invalidated lease and create no publication.
  - Worker-first: the worker may append one publication before deletion; deletion must then withdraw that episode and tombstone the same version atomically. A worker completion attempt racing with deletion may report the expected lost-completion-lease result after deletion cancels the schedule; it must not leave an active publication.
- No production hook, trigger, sleep-based race, role creation, DB mutation or migration is needed for the proposed test. The lock-order tests remain unimplemented and unrun; this audit is not runtime acceptance.


### V178 deterministic worker/delete lock-order integration coverage — 2026-12-24

- Added TestV178DeleteAndClaimedWorkerSerializeBothLockOrdersPostgresIntegration with two isolated subtests: delete-first and worker-first.
- The test uses a session-level advisory mutex barrier and waits for PostgreSQL pg_stat_activity / pg_blocking_pids evidence that the first operation is blocked by the barrier backend before starting the second. It then confirms both writers are queued on the exact school schedule mutex before releasing the barrier. No sleep-based race assumption or production-only test hook was added.
- Delete-first assertion: the claimed worker sees the invalidated lease after deletion, creates no publication/lifecycle event, and leaves one tombstone plus a cancelled schedule.
- Worker-first assertion: the worker's real publication path completes before deletion takes the mutex; deletion then leaves one publication episode with one published and one withdrawn lifecycle event, plus one tombstone. The worker completion may either finish before deletion cancels the schedule or report the expected lost-completion-lease result.
- This is source-only coverage. It has not been compiled or run; it requires the already-migrated, isolated PostgreSQL integration test database. No DB connection, migration, role change, or local database operation was performed.


### V178 lock-order test review correction — 2026-12-24

- Source review caught an invalid assumption in the first test draft: the production lock order takes the timezone row before the school advisory mutex, so the second writer queues behind the first writer on the timezone row; it does not become a second waiter on the advisory mutex.
- Corrected the deterministic barrier to capture the first writer PID blocked by the held advisory mutex, then capture the second writer PID blocked by the first writer, and verify the complete PostgreSQL lock-wait chain back to the barrier before release. The existing two-advisory-waiters assertion was removed.
- Added the missing errors import required by the new waiter-PID polling helper.
- This is source review only. No Go compilation/test, PostgreSQL connection, migration or DB operation was performed.


### V178 lock-order compile checkpoint — 2026-12-24

- User ran the targeted repository test command with `RUN_POSTGRES_INTEGRATION_TESTS=0`; Go returned `ok`, validating compilation and the opt-out path only. The PostgreSQL-backed delete-first / worker-first subtests did not execute.
- The deterministic lock chain now reflects the actual lock order: first writer waits on the session advisory barrier; second writer waits on the first writer; PostgreSQL confirms the transitive blocking chain before the barrier is released.
- Do not count this as race acceptance. Real execution still requires an already-migrated isolated `school_management_test` database and dedicated `school_timetable_publisher` login. Operational `school_management` remains out of scope without separate explicit approval.
