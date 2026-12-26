## SUPERSEDING PRODUCT DECISION — same-record Published editing (2026-12-25)

This section supersedes the historical staged-workspace design and all earlier statements below that require a separate Published Edit Workspace, child timetable, Preview/Apply workflow, or Published-to-Draft transition.

### IMPLEMENTATION STATUS — 2026-12-26

- V201–V206 implement same-record Published editing, School Start/End settings and snapshot projection, legacy workspace route/function disablement, safe Auto-publish cancellation during deletion, and recipient-scoped publication notifications.
- The active frontend page no longer imports or renders a Published Edit Workspace. Draft and Published share the same settings/grid controls; the Weekly Timetable details card and Versions year selector/Refresh are implemented.
- School Admin retains the oversight feed. Affected teachers and linked parents of actively enrolled students receive alerts only for timetable entries/sections that affect them. Acknowledgement is per recipient.
- Upcoming Auto-publish reminders remain visible throughout the full seven-day lead-up, cannot be dismissed, and stop when the schedule is cancelled or due. Applied notices persist until each recipient acknowledges them.
- Teacher timetable-read users see the Timetable updates panel. Parent list/acknowledgement API routes are supported; parent portal UI remains deferred with the broader parent app.
- Backend CI passed in run 51889592867. Frontend production build passed; the E2E region-label assertion has been updated to “Timetable updates”. One unrelated Staff Management last-working-date calendar assertion remains.
- Local DB remains V200, dirty=false; V201–V206 are not yet applied locally. No production/deployment changes.
- Remaining: local migration preflight and focused manual smoke tests.

### Required user-facing behavior
- Draft and Published timetables use the exact same editor and the same original timetable card.
- Published editing must not create a clone, child version, revision, opaque workspace, or separate editor surface.
- Editing and saving must preserve the same timetable version ID and its Published status.
- The basic Edit settings modal remains the same for Draft and Published. Periods, weekdays, timing sets and allocations remain in the same expanded-card editor.
- No manual republish, Preview/Apply, or Move to Draft step is exposed for routine Published edits.
- A save that changes an already-effective timetable must safely update operational resolution; a future-effective timetable must keep its configured effective date. The displayed date must be the exact date used by the backend.
- Every prior publication snapshot and lifecycle event remains immutable. A save must append new publication evidence rather than mutate old snapshots.
- Existing overlap prevention, date-window bounds, school isolation, substitution-history constraints, and concurrency protection remain mandatory.

### Backend requirements before enabling the UI
- Replace the V117 published-content immutability boundary with a narrowly authorized, atomic same-version content-save boundary. Do not remove the guard or grant direct table writes to school_runtime.
- Each successful save must preserve the original version identity and Published status while atomically recording a new immutable publication snapshot/lifecycle state that operational readers will resolve at the correct effective date.
- A failed save must leave both operational content and publication history unchanged. Concurrent saves must serialize and stale writes must fail clearly.
- Verify how same-version publication successors interact with lifecycle-chain uniqueness, overlap checks, snapshot capture, resolver selection, configured windows, publisher-role assertions, and the V181 superseded-version trigger before writing the migration.
- Existing workspace tables/functions/routes/components are legacy implementation artifacts. They must not remain in the active user flow; remove them only after all generic same-record APIs and tests are migrated. Preserve historical audit/publication data; do not drop workspace tables or historical records as part of this change.

### Notifications
- The existing publication alert implementation is administrator-oriented; frontend/src/shared/notifications.ts only emits transient toast events and is not a persisted notification centre.
- Implement persistent timetable notices for affected teachers and class/section-linked users. Audience selection must be based on the timetable's actual allocations and relevant class/section relationships, not broadcast to every school user.
- Show a persistent 7-day lead-up reminder, retain it through the effective date unless the schedule is cancelled, and show an applied notice after transition. Do not silently substitute a different effective date.

### Validation gate
- Add backend integration coverage for same-version saves, Published status preservation, immutable prior snapshots, resolver cutover, exact effective date, overlapping windows, concurrent editors, role boundaries, substitution-history protection, and rollback on failed save.
- Add frontend coverage proving Draft and Published use the same card/editor and no workspace/Preview/Apply/Move-to-Draft UI remains.
- Add notification audience, persistence, seven-day retention, cancellation and effective-date delivery tests.
- Run focused backend tests, frontend typecheck/build, relevant browser tests, migration preflight and local database rehearsal before declaring completion.
- Until these gates pass, do not remove the existing published-content guard and do not ship a UI-only workaround.

### Historical material below
The remaining sections are retained as historical source-audit notes describing the superseded workspace implementation. They are not the current product specification and must not be used to reintroduce the workspace workflow.

---

## V199 local application and V200 next gate — 2026-12-25

- Local database migration command applied exactly one step from 199 to 200; it reported `dirty=false` and exit code 0. V199 is therefore applied; V200 is still pending.
- The pre-V199 custom-format backup was verified with `pg_restore --list` (1,188,003 bytes). Post-V199 checks confirmed the child predicate and normal list function exist, zero applied workspaces, runtime EXECUTE on the list function, and no direct runtime SELECT on the workspace registry.
- V200's reviewed contract is to append the workspace source's signed withdrawal under the actor/workspace/revision/source-head checks without changing the source version status. The successor publication append performs the source Published→Draft transition only after the successor event succeeds; both operations must remain in the same publisher transaction. Its down migration blocks rollback after any applied workspace.
- The repository boundary test `TestWorkspaceApplyWithdrawalDefersSourceDraftTransition` asserts publisher-only EXECUTE, no publisher direct workspace-table read, workspace/revision/source-head binding, lifecycle event append, and absence of a source-version UPDATE in the withdrawal function.
- No V200 migration, V200 integration test, frontend build/typecheck, browser test, or CI run is recorded here. V200 is the next gated operation; no later migration is authorized by this checkpoint.

## FOLLOW-UP — weekly workspace grid and retry safety (2026-12-25)

- Replaced the day-card allocation layout with a period-row / working-weekday-column grid. Period edit/delete controls and allocation add/edit/delete actions are available directly in the grid; section-override workspaces restrict the section selector to the source section.
- Apply keeps its preview on request failure so the same exact revision/date can be retried and retrieve the durable result after a lost response. Workspace mutations clear stale previews; a reload action recovers the latest snapshot/revision after an uncertain mutation response.
- Empty preview arrays are handled safely. The editor can be closed without discarding the server-side workspace and reopened to resume it.
- COMMITS: weekly grid ed24e033c21aa9971852cef88beec0bdd61b1adf; weekly grid styles 358069610ef54cd6002bfadb68c1dc46be276d68; idempotent Apply retry/reload recovery 2cc0653397b82d61ecf2cb8f3185c20490fc77a2; safe empty preview handling 8b33af36edb9034daecc583802af22766aa855d3.
- VALIDATION: source inspection only; no frontend typecheck/build or browser tests were run.

## FOLLOW-UP — Published workspace frontend contract review (2026-12-25)

- Compared the workspace editor request/response types with the actual Gin handler and SQL snapshot projection. Confirmed the open response UUID, snapshot shape, weekday timing-set field name, period/allocation payload keys, preview blockers, and discard/apply response wrappers.
- Corrected preview conflict typing/rendering to match the backend conflict payload (`first_entry_id`, `second_entry_id`, `starts_at`, `ends_at`, `resource_types`) rather than assuming a conflict `kind`.
- Mutations now invalidate any prior preview before attempting a write. Failed workspace opening can be closed without falsely reporting that staged edits were discarded.
- Added close/resume behavior and guarded against deleting the source or opening another source editor while this workspace is mounted.
- COMMITS: conflict contract alignment 3002eee8aa0de1cc72e6eb73f3731bb55d4bcb48 and cb146b44d7c4a31760d95372f0258a2bcfe4bb43; unavailable-workspace close fix c128a9182a7543cd6349633402719958c66ada21; preview invalidation beff8b0c475da1e653d306bae244637e0da88a7c; close/resume prop wiring 8d2196288bf7c2d84bd8fb5ee2a29ef82b2c7384; single-workspace action guard fdc13af955b357dd39135e4b07535e9127045475.
- VALIDATION remains source inspection only. No frontend typecheck/build, browser tests, backend tests, migrations, local DB or CI were run.

## Frontend workspace integration checkpoint — 2026-12-25

The Published Edit button now routes to a dedicated `PublishedEditWorkspaceEditor` rather than the generic version editor. The component opens/resumes the actor-bound workspace and reads its snapshot using the opaque workspace UUID. It does not receive or derive the hidden child timetable version ID.

The component uses workspace-specific APIs for metadata/date range, weekday/timing-set configuration, timing-set CRUD, period CRUD, and allocation CRUD. Each successful mutation uses the current `content_revision` and reloads the snapshot so subsequent writes are fenced against stale state. It provides an exact-date replacement preview, displays blockers/conflicts/warnings, and sends the same visible effective date unchanged to Apply. It also supports explicit discard and closing/resuming an editing workspace.

The parent page no longer calls `moveTimetableVersionToDraft` when Edit is selected on a Published version, and it no longer locally changes the Published source status. The source stays Published while the workspace is edited. Draft versions continue using the existing Draft editor. The same source cannot be deleted from the page while its workspace editor is open.

This is a source-only frontend implementation checkpoint. No frontend typecheck/build, browser tests, backend Go tests, migration execution, local DB operation or CI has been run. V185–V200 remain unapplied. Before use, perform a focused API contract/static review, then request explicit approval for the coordinated local migrations and focused validation. No production/deployment operation is authorized.



## V200: defer source status transition until successor publication append

The generic withdrawal function transitions a Published version to Draft as part of the withdrawal event. Workspace Apply must use a distinct publisher-only withdrawal path: V200 verifies the actor-owned workspace, source version/publication, content revision, captured source lifecycle head and selected effective date; it appends the signed withdrawal event but deliberately leaves the source version status Published.

The existing V181 successor publication path then appends the successor publication event and only after that event succeeds transitions the predecessor source version to Draft. Apply performs both operations and workspace completion in one transaction, so any later failure rolls back the withdrawal event and leaves the source Published and the workspace editable.

V200 has NOT been executed. No migration or tests were run.
# Published timetable editing — staged workspace architecture audit

Date: 2026-12-25
Branch: `feature/academic-assignment-lifecycle`

## Approved behavior

The latest product instruction supersedes the earlier Published-to-Draft-on-edit behavior:

- Opening Edit on a Published timetable must not withdraw its active publication.
- The timetable must continue to display **Published** while the user edits it.
- The currently active published content must remain unchanged and operational until the edited content is explicitly committed through a safe publication operation.
- Publication history and every prior immutable content snapshot remain append-only.
- The effective date shown to the user must be the date actually used by publication/apply behavior. No hidden date substitution is permitted.
- Overlapping active publication windows must remain rejected. A withdrawn/expired date gap must not fall back to an older publication.

## Confirmed source constraints

1. Historical finding at the time of the original audit: `openVersionSettingsEditor` called `moveTimetableVersionToDraft(version.id)`. The RUNNING frontend integration checkpoint at the top of this document records the correction: Published Edit now opens an isolated workspace and does not withdraw or locally downgrade the source.
2. `backend/migrations/000175_signed_timetable_withdrawal_draft_transition.up.sql` narrows the Published-version exception to a signed Published-to-Draft transition. It does not permit editing content while Published.
3. The V175 `guard_v117_published_timetable_content()` trigger rejects edits to Published version metadata and child content. It protects `timetable_versions`, `timetable_timing_sets`, `timetable_version_weekdays`, `timetable_periods`, and `timetable_entries`.
4. The existing version-content APIs are directly bound to those version-owned tables:
   - version metadata: PATCH `/school/timetable/versions/:versionID`
   - timing sets: POST/PATCH `/school/timetable/versions/:versionID/timing-sets...`
   - weekdays: PATCH/PUT `/school/timetable/versions/:versionID/weekdays...`
   - periods: POST/PATCH/DELETE/reorder under `/school/timetable/versions/:versionID/timing-sets/:timingSetID/periods...`
   - allocations: POST/PATCH/DELETE `/school/timetable/versions/:versionID/entries...`
   - corresponding version-weekday, version-period and version-entry GET routes currently read version-owned rows.
5. V172 captures an immutable JSONB content snapshot synchronously when a publication row is inserted. V173 exposes a protected reader. Operational Weekly Timetable and other audited operational consumers use publication snapshots; they must continue to do so.
6. A snapshot is per publication episode, not merely per version. Republish must append a new publication and a new snapshot; it must never update an old snapshot.

## Required implementation boundary

A UI-only change, status-label override, removal of the frontend withdrawal call, or removal of the database immutability guard is unsafe.

Published editing needs an isolated staged-content workspace associated with the same user-facing timetable version. The live Published version and the active publication snapshot must remain untouched while edits are in progress.

The eventual workspace design must cover all editable content as one consistent unit:
- version metadata and configured Start/End dates;
- all seven weekdays and their working/non-working state;
- timing sets and ordering;
- periods, breaks and clock times;
- timetable allocations and their teacher/subject/section/assignment/room references.

The API must bind each workspace to its school, academic year, original timetable version, authorized editor, and the publication/lifecycle head observed when editing began. Reads and writes must never leak staged rows into operational timetable readers.

## Required commit/apply behavior

The final apply operation must be one serialized, atomic backend transaction:

1. Revalidate editor authorization, workspace ownership, current Published status, and the expected lifecycle/publication head. Reject stale concurrent edits without overwriting newer work.
2. Validate all staged weekdays, timing sets, periods, allocations, readiness and date boundaries.
3. Validate the user-visible effective date against the exact configured inclusive Start Date–End Date. The date used by the signed publication append must equal the date shown/confirmed in the UI.
4. Reject any active publication-window overlap with a clear conflict identifying the timetable and dates.
5. Append a new immutable publication episode and capture its new immutable content snapshot from the staged content.
6. Switch the user-facing timetable to the newly committed content while retaining the Published status, and ensure operational readers resolve the new episode only according to its effective date.
7. Preserve every previous publication, lifecycle event and content snapshot. Do not withdraw the current publication merely to open the editor.
8. Consume/close the staged workspace only after the commit succeeds. On failure, preserve the workspace for correction/retry and leave the live Published schedule unchanged.

The implementation must also define explicit cancel/discard behavior, stale workspace expiry, retry/idempotency, and cleanup that cannot touch publication evidence.

## Not yet decided / must be resolved by source design

- Whether the workspace is normalized into dedicated staging tables or stored as a validated versioned payload. Do not choose until every existing repository write/read method and the period/entry identity requirements are audited.
- How staged period and allocation IDs are exposed to the existing frontend editor without confusing them with immutable source IDs.
- How assignment revocation, substitution history, and foreign-key dependencies are revalidated at commit.
- Whether an explicit Save/Apply action or a clear staged-edit session lifecycle is the best UI. Do not silently publish on each individual field mutation.
- How an in-progress workspace is recovered after browser refresh or editor session expiry.

## Validation required before release

- Opening and cancelling a Published edit leaves its status, active publication, resolver output and immutable snapshot unchanged.
- Editing each content category changes only staged data until commit.
- A failed validation or stale lifecycle head leaves the active timetable untouched and keeps the staged edits recoverable.
- Successful apply creates exactly one new publication episode/snapshot, retains Published status, and resolves the new content only on its configured effective date.
- Concurrent editors cannot overwrite each other.
- Previous publication snapshots remain byte-for-byte unchanged.
- Date-window overlaps, hidden/effective-date mismatches, expired windows, withdrawal gaps and no-fallback behavior are covered.
- Auto-publish worker races, substitution-history retention, role boundaries and school isolation are covered.
- Frontend and backend tests, migration tests, and a local DB rehearsal must pass before enabling the workflow.

## Current state

This is a source audit and implementation contract only. No migration, DB operation, API change, frontend behavior change, or test was performed as part of this document. Existing Published-to-Draft edit flow remains in source and is still a known mismatch; do not use it as the final behavior.

## Follow-up source audit — existing inactive clone is not reusable (2026-12-25)

### Confirmed schema and API topology

- V116 defines `timetable_versions`, `timetable_timing_sets`, `timetable_version_weekdays`, and append-only `timetable_publications`.
- Version-owned periods are stored in the existing `timetable_periods` table and linked to a timing set through nullable `timing_set_id`.
- Version-owned allocations are stored in the existing `timetable_entries` table and linked through nullable `timetable_version_id`.
- V117 installs five published-content immutability triggers across version, timing-set, weekday, period and allocation tables, plus the shared schedule-write mutex.
- V172 snapshot payload already contains all version metadata, configured window, seven weekdays, timing sets, periods and enriched allocation references. Snapshot capture requires seven weekdays and verifies every allocation was captured.
- Existing editor APIs are version-ID based and return database IDs for timing sets, periods and entries. A staging implementation must preserve unambiguous IDs and enforce that every ID belongs to the editor's workspace, school and academic year.
- The existing operational snapshot is immutable and tied to one publication episode; it is not a mutable editing buffer.

### Existing inactive-clone workflow explicitly rejected for active editing

V167's `create_timetable_revision_from_inactive` is not a safe shortcut for editing an active Published timetable. It:
- requires the source version to be Published but inactive/superseded;
- rejects a source if it has no successor publication;
- computes a new Start Date after the latest school-wide published/scheduled window and automatically shifts the End Date;
- archives the source version after cloning and removes associated publication alerts.

Those behaviors are appropriate only for the existing inactive-revision workflow. They must not be reused or weakened to support active Published editing.

### Architectural implication

The source audit confirms that a JSON-only staging buffer would require a second implementation of all current CRUD operations and a robust temporary-ID mapping layer for timing sets, periods and allocations. That would be a large and avoidable compatibility risk.

A hidden draft workspace revision is the stronger candidate for the next design iteration because it can reuse the existing version-owned relational tables, IDs, validation functions and editor APIs while leaving the Published source immutable. However, the existing V167 clone function is not that implementation. A new narrowly scoped workspace lifecycle would be required, with these guarantees:

1. Create a hidden draft workspace from the active Published source under the school schedule mutex; copy all seven weekdays, timing sets, periods and allocations with explicit source-to-workspace ID mapping and count/integrity checks.
2. Do not archive, withdraw, mutate, or change the status of the source Published version. Do not delete its alerts or publication history.
3. Do not automatically shift Start Date or End Date. Workspace date values must exactly match the dates shown to the user unless the user explicitly edits them.
4. Keep the workspace out of normal version lists, publication alerts and operational timetable readers. Bind it to source version ID, source publication/lifecycle head, school, academic year, creator/editor, and an expiry/cancel state.
5. Route the existing editor's version-ID CRUD calls to the workspace ID while continuing to display the source timetable's Published status. Every API must verify the workspace/source binding.
6. On Apply, atomically revalidate the source publication head, staged readiness, all foreign references, the exact user-confirmed effective date, date-window constraints, and overlap rules. Append a new publication episode against the workspace's immutable content snapshot; never mutate the old source snapshot.
7. Preserve one stable user-facing timetable identity by grouping the internal workspace revision under its source timetable in version-list and lifecycle views. The internal revision must not appear as an extra timetable to the administrator.
8. On success, close the workspace and update the logical timetable's current revision/publication pointer without changing the user-facing Published status. On cancel/expiry, discard only workspace-owned data; never delete source or publication evidence.
9. Concurrency: only one open edit workspace per logical timetable, or explicit optimistic conflict resolution. Apply must fail closed if the source publication/lifecycle head changed after workspace creation.

### Remaining blockers before implementation

- Audit V167's archive table, V166/V167 revision uniqueness and the `list_timetable_versions_with_state` function to design hidden-workspace filtering and stable logical identity.
- Audit every version-scoped GET and write path, including readiness, impact preview, auto-publish scheduling, alerts, period deletion/substitution-history constraints, and the operational snapshot readers.
- Define how publication lineage and configured-window overlap logic treat a new internal revision as a successor episode of the same logical timetable rather than an unrelated overlapping timetable.
- Define cleanup/expiry under least-privilege roles, idempotent Apply, and retry after an ambiguous network response.

No implementation or database change was made in this follow-up audit.

## Additional revision-path audit — V168 retirement and V181 supersession (2026-12-25)

- V168 explicitly drops `public.create_timetable_revision_from_inactive(bigint,bigint,bigint)`. Its migration comment says the clone capability was retired in favor of the then-approved same-record lifecycle. The repository method `CreateTimetableRevisionFromInactive` still calls this dropped function, so it is not a usable staging primitive on the current schema.
- V119's `list_timetable_versions` returns every version row in the academic year. There is no built-in hidden-workspace filtering in that function. A hidden workspace would require a dedicated relationship/state and a safe replacement list function (or a strictly scoped projection); simply creating a normal draft will expose it in the timetable list.
- V122 configuration functions explicitly require `timetable_versions.status='draft'` for timing-set creation and weekday updates. V117 protects the corresponding published content. This supports a hidden draft workspace revision as a way to reuse existing draft CRUD only if every read/list/preview/schedule/alert endpoint is also workspace-aware.
- V181 installs `draft_superseded_timetable_version()`: when a genuinely new Published successor event is appended, the immediate predecessor version may transition to Draft. This transition occurs as part of successor publication, not when opening Edit. Keep this distinction: opening Published edit leaves status Published; after a successful successor publication, predecessor lifecycle behavior follows the explicit supersession rules.
- The current version listing in Go calls `list_timetable_versions_with_state`, which is not defined in V119. Its actual definition must be located in the complete migration set/current schema before changing list behavior; do not assume V119 is the only implementation.

### Updated implementation direction

A hidden draft workspace revision remains a candidate, not an approved final schema. It requires a new forward migration that creates and scopes the workspace relationship, a new safe clone function for an active Published source that does not archive/withdraw it or alter its dates, explicit filtering from all user-facing lists and scheduled publication/alert workers, and an atomic Apply path that publishes a successor episode. The workspace relation must preserve stable logical identity and prevent direct use of the internal revision ID outside its owning editor session.



## Additional list, scheduler and alert isolation audit (2026-12-25)

### Confirmed live version-list behavior

- The live Go repository method calls `public.list_timetable_versions_with_state(school_id, academic_year_id)`, not V119's raw list function directly.
- V165 defines `list_timetable_versions_with_state` as a projection over `list_timetable_versions`; V165's list function excludes only rows present in `timetable_version_archives`. It has no workspace/revision-session exclusion or logical-parent grouping.
- Therefore, inserting a normal unarchived Draft workspace would immediately expose it in the admin Versions list, including its own status and ID. Hiding it in React alone is insufficient because the backend list remains authoritative and other callers may use the same function.
- V165's `is_currently_published` calculation is version/publication-lineage based. A staged child revision must not be mistaken for a second user-facing timetable or alter the source's Published/current presentation.

### Confirmed Auto-publish worker and schedule boundary

- V140's `schedule_timetable_version_publication` accepts only an unarchived, non-legacy Draft version with no publication row. It binds the schedule by the internal timetable version ID and Start Date.
- V149's version metadata trigger automatically creates/cancels/reschedules a durable schedule when `auto_publish`, Start Date or End Date changes. A workspace must not inherit `auto_publish=true` or accidentally invoke this trigger while being cloned; staged edits must not create an independently publishable job.
- V141's `claim_due_timetable_publication_schedules` claims every due scheduled row (or expired processing lease) from the schedule table. It does not join/filter timetable versions for archive/workspace state. The Go worker then calls the normal publication path using the schedule's version ID and effective date.
- Consequently, list filtering alone is not a safety boundary. Workspace IDs must be excluded/rejected at schedule creation, claim/worker execution, and the final publication append. Existing source schedules must remain attached to the source identity until a successful Apply deliberately replaces the schedule lifecycle.

### Confirmed alert boundary

- V156's alert refresher joins every scheduled/failed schedule to its timetable version and creates upcoming/failed alerts without an archive/workspace filter. It also uses the global publication lineage to create expiry reminders.
- V156's alert-list function returns all unacknowledged school alerts (up to 100); it does not revalidate whether the referenced timetable version is hidden or archived.
- V158 intentionally keeps upcoming Auto-publish reminders non-dismissible throughout their qualifying seven-day window. Workspace isolation must preserve that approved reminder behavior for real schedules while ensuring no workspace-owned schedule/alert is ever created.
- A hidden workspace must not delete, acknowledge, rewrite or replace the source timetable's existing alert history.

### Implementation consequences / required guards

1. Add a dedicated workspace identity/relationship with a unique open workspace per logical timetable, source version/publication/lifecycle-head binding, editor/school/academic-year scope, and explicit open/applied/discarded/expired state.
2. Make the live version-list projection return only logical user-facing timetable records and expose the source's Published status while a workspace is open. Do not rely on archive rows as a workspace marker.
3. Prevent Auto-publish metadata triggers and schedule APIs from creating jobs for workspace revisions; reject workspace IDs in the worker claim/final publish path as defense in depth.
4. Ensure alert refresh/list logic never emits workspace alerts, while preserving source alerts and the persistent seven-day reminder contract.
5. Audit readiness, impact preview, direct version GET, periods/weekdays/entries GET, deletion, substitution-history checks and every other version-ID endpoint for workspace-aware authorization. A workspace ID must not be usable as a normal version ID by another editor or by generic routes.
6. Apply must atomically validate the source head, staged content and exact displayed date, append the successor publication/snapshot, and close the workspace. A failed Apply must leave source publication, source status, source schedules and source alerts unchanged.

No code, migration, test, local DB, schedule, alert, publication or timetable data was changed in this audit. The hidden workspace remains a design candidate; implementation is still blocked on the complete endpoint/lineage audit.


## Direct version API, readiness/preview and substitution-history audit (2026-12-25)

### Direct read APIs are not workspace-aware

- The current version-specific read methods verify only that `(version_id, school_id, academic_year_id)` exists, then return timing sets, weekdays, periods, entries or readiness. They do not distinguish a normal user-facing version from a staged workspace revision, and do not bind access to the workspace creator/editor.
- In particular, `ListTimetableTimingSets`, `ListTimetableVersionWeekdays`, `ListTimetableVersionPeriods`, `ListTimetableVersionEntries` and `GetTimetableVersionReadiness` all have this existence-only pattern. The readiness SQL function also evaluates any matching version ID without checking a workspace state.
- These reads are not themselves a data-integrity bypass, but they leak hidden content and allow any otherwise-authorized timetable reader to inspect a workspace if its ID is known. Workspace ownership and lifecycle must be checked in the common version-scope resolver used by every direct read/write route.
- The direct write routes are safer today because their SQL functions / repository guards require Draft status and exact school/year/version/timing-set ownership. That is not enough for workspace isolation: a workspace is itself Draft, so generic Draft CRUD would currently allow edits by any authorized timetable manager who knows its ID.
- The existing version entry save/delete and timing-set/weekday/period mutation methods are all version-ID based. The workspace API should use a distinct workspace ID or a strict owner/session-bound resolver, not expose the workspace's internal version ID as a normal editable timetable ID.

### Readiness and publication impact

- V124 readiness is a pure content evaluator over any matching version row. It does not distinguish a staged workspace from a user-facing version.
- The publication impact endpoint accepts a normal version ID and calls the shared impact loader. The final Publish/schedule path also uses that normal version ID. A workspace must have its own preview/apply service that validates the workspace owner, source publication ID, source lifecycle-head event, source content version and displayed effective date in one consistent locked snapshot.
- Preview is advisory only. Apply must repeat every readiness, date-window, overlap, predecessor and source-head check under the same school schedule mutex; it must fail stale if the source publication/lifecycle head changed after preview.
- Workspace internal version rows must not be accepted by generic Publish or Auto-publish endpoints, even if a caller forges a valid ID and effective date.

### Substitution history and successor publication

- V127/V135/V170 operational substitution guards permit a substitution target only when that exact recurring entry is selected by the immutable publication ledger for the cover date. Draft workspace entries therefore cannot receive substitutions before Apply; after Apply, the successor snapshot/ledger determines which entries are operational.
- V177 cancels active future substitutions only when a `withdrawn` lifecycle event is appended. V181's successor-publication trigger changes the predecessor version row to Draft and preserves the old publication/snapshot, but it does not append a withdrawal event for that predecessor.
- Therefore, the successor Apply path must explicitly account for future active substitutions tied to predecessor entries that cease to be operational on/after the successor's effective date. Do not silently delete history. The implementation must either append an appropriately audited cancellation transition for those future covers as part of the same Apply transaction, or prove through the existing substitution lifecycle that they are otherwise safely and visibly retired. Past covers and all substitution audit/history rows must remain unchanged.
- Preserve the existing lock order and shared school schedule mutex while coordinating successor publication and substitution rows. Apply must not race a substitution insert against a source-head change.

### Required workspace boundary

- Workspace access must be owner/session scoped across all reads and writes; internal child version IDs must not be a bearer credential.
- Generic version list, direct reads, CRUD, readiness, impact preview, Publish, Auto-publish scheduling/worker, alert refresh/list, delete/archive and substitution targeting must reject or hide workspace rows.
- A successful Apply must atomically create/append the successor publication and immutable content snapshot, bind it to the exact displayed effective date/configured window, transition the predecessor through the existing V181 successor path, retire any affected future substitution covers with audited history, and close the workspace. A failure must leave the source publication, content, schedule, alerts and substitution history untouched.

No source implementation, migration, test, database operation, timetable publication, schedule, alert or substitution row was changed during this audit.


## Publication Apply / same-day replacement contract audit (2026-12-25)

### Current append planner and lifecycle resolver disagree on same-day replacement

- `PrepareTimetablePublicationAppend` explicitly allows a candidate whose `EffectiveFrom` equals the global predecessor publication's effective date only when that predecessor has a withdrawal event effective on or before the candidate date.
- The lifecycle operational resolver `ResolveTimetablePublicationForDateFromLifecycle` currently sorts published episodes by effective date and event ID, then rejects any two published episodes with the same effective date unconditionally. It does not first account for whether the earlier episode was withdrawn on that same date.
- This means the append planner can approve a same-day replacement after a valid same-day withdrawal, while operational date resolution rejects the resulting event stream as “active publication episodes share effective date”. Preview and operational behavior can therefore disagree.
- This matters directly to Published editing: to preserve the user's exact displayed Start Date, an atomic Apply may need to close the existing publication and publish the edited successor on that same displayed date. Do not silently shift the successor to tomorrow or another hidden date.
- Resolve this by defining lifecycle event order for same-day episodes: allow a later published event on the same date only when every earlier same-date episode in that chain has a valid withdrawal effective on or before that date; select the final valid published episode in append-only event order. Continue rejecting duplicate same-day active episodes, forks, missing predecessors and withdrawals that occur after the next publication date. Add focused resolver/planner/impact/DB tests.

### Current preview cannot model the required atomic replacement

- `LoadTimetablePublicationImpact` currently loads the actual lifecycle events, runs `PrepareTimetablePublicationAppend`, and appends only a hypothetical `published` event at the current lifecycle head. It does not simulate a withdrawal of the current source publication before the hypothetical successor publication.
- Consequently, a workspace preview for replacing an overlapping currently Published source will be blocked by the existing publication's configured End Date unless the source was already withdrawn separately. Separately withdrawing the source before Apply would violate the requirement that it remain Published and operational while the user is still editing, and would expose a partially-applied state if the user abandons the editor.
- The workspace preview must model the exact atomic event sequence that Apply will persist: (1) validate source publication and lifecycle-head token, (2) append a signed withdrawal of that source effective on the exact user-visible replacement date, (3) append the successor Published event on that same date, (4) derive operational selection and impact from that hypothetical stream. No source mutation occurs during preview.
- Apply must perform those lifecycle events, immutable publication/window/content snapshot append, predecessor status transition, substitution retirement, and workspace close in one transaction under the existing school schedule mutex. Any failure rolls everything back.

### Date and history invariants

- The successor publication's effective date must equal the date shown in the editor and used by the preview. No hidden +1-day adjustment or alternate server-side effective date is permitted.
- The successor's configured Start Date–End Date must be the exact user-confirmed inclusive window. Its immutable publication configured-window snapshot must capture those same values.
- The source publication remains unchanged and operational during editing; only successful Apply appends the signed withdrawal and successor publication. Its immutable content snapshot and all historical dates remain preserved.
- A source-head mismatch, changed publication, changed workspace content revision, overlap, readiness failure, or stale preview token must reject Apply without partially withdrawing the source or changing its Published status.

No implementation, migration, test, DB, publication, withdrawal, schedule, alert or substitution mutation was performed during this audit.


## Signed withdrawal date + same-transaction replacement audit (2026-12-25)

### Withdrawal writer currently cannot honor a later user-selected effective date

- withdrawTimetablePublicationInTx currently derives the withdrawal date as GREATEST(school-local today, source publication.effective_from). It accepts no effective-date argument, so the caller cannot pass the date shown in the Published-edit workspace.
- V181 rewrites consume_timetable_publication_withdrawal_assertion to require the signed withdrawal date to equal that same GREATEST(today, source effective_from) expression. Merely changing the Go helper to pass a later date would still be rejected by the database assertion.
- The withdrawal HMAC already covers the exact effective date, source publication/version, reason and expected lifecycle head. A forward migration should preserve this signed-intent boundary but change the date policy to: the signed user-selected date must be on/after school-local today and on/after the source publication's immutable effective date, and must equal the successor publication's exact displayed effective date. Do not weaken actor, nonce, source status, publication identity or lifecycle-head checks.
- The SQL withdrawal writer appends the lifecycle event, cancels queued/claimed auto-publish leases, updates the source version to Draft and writes audit evidence in the same caller-owned transaction. The V177 AFTER INSERT trigger also cancels active substitutions for that source version with cover_date >= withdrawal effective date, preserving past covers and writing audit events.
- Consequently, the new Apply transaction must pass the exact selected date into a date-aware signed withdrawal helper, then append the successor publication at that same date, all before one commit. The source remains Published until this transaction starts; preview/editor opening must not call the withdrawal path.

### Atomic writer composition

- PublishTimetableVersion and WithdrawTimetablePublication each currently open their own transaction. The existing internal withdrawTimetablePublicationInTx is caller-transaction based, but derives its own date and is not enough for replacement.
- Refactor into transaction-owned internal operations with explicit validated effective dates and expected lifecycle-head tokens. The workspace Apply orchestration must authorize once, acquire the existing timezone-row then school schedule mutex once, verify source/workspace binding and readiness, append the signed withdrawal, append the signed successor publication/snapshot, retire source auto-publish schedule leases and future substitutions through the existing database lifecycle triggers, close the workspace, and commit once.
- Do not call the two public transaction-opening methods sequentially. Do not persist a withdrawal during preview or editor open. A failed second append, snapshot, substitution transition or workspace close must roll back the withdrawal and all other changes.
- Preserve V181's rule that the predecessor version becomes Draft only after a real successor Published lifecycle event is appended. This status transition must not happen merely because the editor was opened.

### Required forward migration and regression coverage

- Update the withdrawal assertion verifier and its owner-only SQL wrapper with a new signed-date contract. Keep V169/V181 historical migrations immutable; implement only in a forward migration.
- Add tests proving: an explicitly selected future date is accepted only when it matches the successor date; dates before today or source effective date are rejected; changed lifecycle head and nonce replay are rejected; withdrawal + successor append are atomic; rollback leaves source Published and all schedules/substitutions/workspace rows unchanged.
- Add lifecycle resolver tests for same-date predecessor withdrawal followed by successor publication, including valid and invalid event ordering, late withdrawal, duplicate active same-day publications, forks and no-fallback behavior.
- Add integration tests for preview and Apply using the exact date shown to the user and for concurrency with auto-publish worker/substitution insertion under the shared school mutex.

No code, migration, test, database state or timetable record was changed during this source audit.


## Delete/archive and workspace-parent lifecycle audit (2026-12-25)

- V165 creates a real management-exclusion row in timetable_version_archives. V166 wraps the active V165 delete function and writes an audit action based on the version status it sees before calling it. The V165 Published branch archives only a superseded/inactive Published version, preserving its version, publication and timetable content; it removes that version's pending schedules and related alerts.
- V165 explicitly rejects the latest/current Published version. It also rejects a Draft version that still has publication rows. V181 now transitions superseded predecessors to Draft, and the current Go DeleteTimetableVersion path withdraws a current Published version first (also making it Draft). Both normal cases therefore reach the V165 Draft + publication-history guard and are rejected before any publication deletion. The current delete flow is incompatible with the V165/V181 lifecycle state machine and does not archive normal current or superseded Published versions.
- V164's original physical-delete implementation is replaced by V165's function body on the current migration line. V165's physical-delete branch is intended for never-published Draft versions; it removes their timetable content and dependent test/operational rows while temporarily disabling named guards. Keep this branch restricted to records with no publication/lifecycle/substitution history.
- V169 ON DELETE RESTRICT foreign keys from lifecycle events and withdrawal nonce records protect publication episodes, and lifecycle events are append-only. They are correct immutable-history boundaries; do not weaken or cascade-delete lifecycle evidence to bypass the V165 Draft + publication-history guard.
- The repository DeleteTimetableVersion comment says it hides the same record with an audited tombstone while retaining history, but its implementation calls withdrawTimetablePublicationInTx and then delete_school_timetable_version_with_audit in the same transaction. The SQL wrapper does not implement a tombstone. The current code and product contract are inconsistent and need a forward-only correction.
- A workspace implemented as a child timetable_versions row with source_version_id also interacts with V164's parent guard: a source version cannot be deleted while any child version exists. Workspace cancel/expiry must close and physically clean up only the unpublished workspace child (with no publication or operational history) before a source archive/delete can proceed; the source must not be blocked forever by an abandoned workspace. Parent deletion must never cascade into an active workspace without its own lifecycle checks.
- Required correction: separate archive/tombstone semantics from physical deletion. A Published timetable should be withdrawn through signed lifecycle evidence and then hidden/archived via a non-destructive state/record that retains timetable_versions, publication rows, immutable content snapshots, lifecycle events, schedules/audit evidence and substitution history. If physical deletion remains available for never-published Draft versions, it must explicitly reject any version referenced by workspace, publication, lifecycle, substitution or audit history and must not disable append-only evidence guards.
- Add tests for Published archive preserving all lifecycle/snapshot/substitution rows, Draft deletion constraints, workspace cancel/expiry then source archive, source delete blocked by open workspace, and lifecycle FK protection. Keep V164/V166 historical migrations immutable; implement forward migration only.

No source code, migration, test or database operation was performed during this audit.


### Clarification: V165 archive branch and child detachment (2026-12-25)

- V165 does create a real management-exclusion row in timetable_version_archives and list_timetable_versions_with_state hides rows present there. The archive table references the timetable version with ON DELETE RESTRICT; it is not itself a physical tombstone of the version.
- V165's replacement delete function archives only a version whose mutable status is still 'published' and which is no longer the latest publication. It explicitly rejects the currently active/latest Published version. For a 'draft' version with any publication history, it explicitly rejects deletion. V181 now transitions superseded predecessor versions to Draft, so those historical published versions no longer enter V165's Published archive branch.
- The current Go DeleteTimetableVersion path first withdraws a current Published version, which changes its status to Draft and appends immutable lifecycle history, and then invokes the V166 wrapper/V165 function. The latter now sees Draft + existing publication rows and rejects with 'draft timetable unexpectedly has publication history'. For already-superseded versions made Draft by V181, the same Draft + publication-history rejection applies. This is the concrete incompatibility; do not describe V165 as absent or as always physically deleting Published versions.
- V165's Draft physical-delete branch also runs UPDATE timetable_versions SET source_version_id=NULL for children before deleting the parent. It detaches children rather than rejecting parent deletion. A hidden workspace child could therefore become an ordinary root version if the parent is deleted, unless workspace identity and cleanup are independent of source_version_id and enforced by database/API boundaries.
- V165 Auto-publish sync trigger is attached to timetable_versions INSERT/UPDATE and can create/reschedule a job whenever auto_publish is true. Workspace creation must force auto_publish=false; workspace metadata/date edits must not turn it on; generic schedule endpoints and worker claim must independently reject workspace rows.
- V149 schedule-sync trigger itself does not check a workspace marker; V140 schedule creation accepts any eligible unpublished Draft version; V141 claim path has no workspace filter. V156 alert refresh/list also lacks workspace filtering. A workspace must be excluded at every one of these layers, not only from the UI list.


## V184 selected-date withdrawal source implementation (2026-12-25)

- Added forward migration V184 to relax only the signed withdrawal date lower-bound checks: the exact signed date may be later than school-local today/source publication start, but cannot be earlier than either. The published-content guard independently enforces the same lower bound. Actor, publication/version identity, lifecycle-head, HMAC and one-time nonce validation remain intact. V169/V181 historical migrations are unchanged.
- Added withdrawTimetablePublicationInTxAtDate as a caller-owned transaction helper. Existing Move-to-Draft/Delete callers preserve their previous derived-date behavior; the future Published-edit Apply path can supply the exact editor date and sign it into the withdrawal assertion. The DB verifier remains authoritative for date lower bounds.
- This is a prerequisite only: no workspace Apply endpoint currently calls the explicit-date helper, and the atomic withdrawal + successor transaction is not yet implemented. The replacement path must pass the same exact date to both operations under one transaction.
- Migration and Go source have not been run or applied locally. The migration up/down guards were source-reviewed and corrected for exact operator matching, but remain unvalidated against PostgreSQL.


## Caller-owned publication transaction and replacement preview implementation (2026-12-25)

- Refactored the signed publication append into publishTimetableVersionInTx. The existing public PublishTimetableVersion still owns authorization, timezone-row + school mutex acquisition and commit, then delegates the append to the helper. A future workspace Apply can now append a source withdrawal and successor publication in one caller-owned transaction without nesting two public transactions.
- Added LoadTimetablePublicationReplacementImpact as a read-only preview path. It verifies the source version remains Published, the source publication belongs to that version and academic year, the source is the current lifecycle-head Published episode, and the selected date is not before school-local today. It appends a hypothetical source withdrawal to a copied in-memory event stream, then uses the shared append planner and operational resolver to preview the successor. It does not mutate the source or database.
- Replacement preview omits future active-substitution blockers that V177 will cancel through the signed source withdrawal at Apply; open uncovered-period blockers remain visible and blocking. Normal non-replacement publication preview retains its existing blocker behavior.
- This preview helper is repository-level groundwork only. It is not yet connected to a workspace record, handler route or frontend. The Apply orchestration must revalidate source/workspace binding under the mutex, call withdrawTimetablePublicationInTxAtDate with the exact same date, then call publishTimetableVersionInTx with that date, close the workspace and commit once.
- Source edits were not compiled or tested locally. No migration was applied and no DB state changed.


## Implementation boundary consolidation — normalized hidden revision and archive correction (2026-12-25)

### Archive/delete audit correction

The earlier V166 implementation is destructive, but it is not the live deletion implementation after V178. V178 replaces `public.delete_school_timetable_version` with a history-preserving tombstone operation:

- Published versions must first pass through the signed lifecycle withdrawal path; the tombstone function itself refuses a still-Published version.
- The tombstone requires the school schedule mutex, fences queued/processing Auto-publish schedules, disables Auto-publish, and inserts/updates `timetable_version_archives` with `removal_action='deleted'`.
- It preserves timetable rows, publication ledger/lifecycle evidence, substitution and uncovered-period history, and writes an audit event. The V166 audited wrapper calls the current function by name, so it reaches the V178 replacement.
- V165's archive table and V178 tombstone guard intentionally retain archived/deleted content while excluding it from the normal version list. Do not reimplement deletion by restoring or editing the V164 destructive body.

Therefore, the previous concern that current delete/archive still physically deletes publication and substitution history is superseded by V178 and is not an outstanding defect. The active-editor design must continue to preserve the same evidence model.

### Chosen workspace storage and API boundary

Use a normalized hidden child revision, not a JSON-only payload. It reuses the existing version-owned schema for timing sets, weekdays, periods and allocations, preserving stable database identities and the editor's current data model. A dedicated workspace relation is the authority that distinguishes this child from an ordinary Draft.

The workspace relation must bind, at minimum: workspace opaque ID; internal child version ID; source version ID; source publication ID; source Published lifecycle event/head ID; school and academic year; authorized editor principal; state; creation/update/expiry timestamps; optimistic content revision; and an idempotency key for Apply. Composite foreign keys must bind source/child versions and publication to the same school/year. A unique active workspace constraint must prevent parallel sessions for the same source publication/editor policy.

The internal child version must preserve the source's exact configured Start Date/End Date and scope/name semantics at creation. It must not inherit Auto-publish or create a schedule/alert. It must not archive, withdraw, change status, or mutate the source version/publication. The child is not a new user-facing timetable or a user-visible revision number.

All workspace reads/writes must use dedicated workspace-ID routes and repository methods that resolve and lock the workspace row, then verify school, year, actor, state, expiry, source publication/head, and child identity. Do not expose the internal child version ID as the API resource identifier. Generic version list/get/readiness/preview/publish/schedule/delete endpoints must explicitly exclude workspace children, even when an internal child ID is guessed. Workspace endpoints must not call generic endpoints in a way that bypasses this boundary.

The existing version-owned CRUD SQL can be reused only behind workspace-aware repository methods that first prove the workspace binding and then operate on the internal child ID in the same transaction. Child timing-set/period/entry IDs may be returned within the workspace response because they are scoped to that opaque workspace; every mutation must additionally prove the resource belongs to that child version. Do not treat a child ID alone as authorization.

### Isolation checklist for the migration and implementation

- Normal list and direct GET, period/weekday/entry reads, readiness and impact preview exclude workspace children.
- Create/update/reschedule schedule functions, metadata triggers, due-worker claims, publication finalization, and publication alerts exclude workspace children. Workspace creation always forces `auto_publish=false` and creates no schedule.
- Normal publish, manual Apply, withdraw, delete/archive, and substitution-target APIs reject workspace children.
- Workspace cancellation/expiry tombstones or safely removes only uncommitted child content after confirming it has no publication, substitution, schedule, or audit-history dependencies; source evidence is never affected.
- Workspace writes and Apply acquire the existing school schedule mutex before workspace/source row locks, using one documented lock order shared with publication and substitution paths.
- Apply checks source lifecycle head and workspace content revision under lock, validates all child content and date-window/overlap constraints, then performs signed source withdrawal at the exact user-selected effective date followed by successor publication/snapshot and workspace close in one transaction. The source remains Published until this transaction commits.
- The V177 withdrawal trigger remains the single audited path for future substitution cancellation; it cancels only active future covers from the selected effective date and retains all past/history rows. The same transaction must roll back cancellation if successor publication fails.
- Preview must use the same hypothetical event sequence and same validation rules as Apply. A stale preview/head, changed content revision, overlap, or failed validation must leave the source and workspace unchanged.

### Route shape (contract, not yet implemented)

Use a dedicated resource namespace such as `/school/timetable/versions/:versionID/edit-workspace` for create/open and `/school/timetable/edit-workspaces/:workspaceID/...` for metadata, weekdays, timing sets, periods, allocations, readiness, preview, Apply and discard. The source version ID is used only to open the workspace; all subsequent reads/writes use the opaque workspace ID. Do not return the child version ID in normal version-list responses or workspace payloads.

No workspace schema, route, handler, repository method, frontend change, migration application or data mutation is implemented by this design consolidation.


## V185 follow-up audit — remaining direct-ID and worker isolation (2026-12-25)

V185 is a storage/list milestone only; do not treat it as a complete security boundary. The following items are mandatory before migration rollout or exposing workspace routes:

1. **Direct version reads:** Existing timing-set, weekday, period, entry and readiness reads accept internal version IDs and validate school/year existence. Hiding child IDs from `list_timetable_versions` does not prevent a caller with a guessed/leaked child ID from reading it. Add a shared `NOT EXISTS workspace child` predicate to every generic read and readiness/preview path, or route all reads through a common guarded version resolver. Add negative tests for each endpoint using a valid hidden child ID.
2. **Generic writes:** Existing CRUD guards commonly check only Draft status. A hidden child is Draft by design, so status alone is not an authorization boundary. Every generic mutation (version metadata, timing sets, weekdays, periods, allocations, reorder/delete) must reject a child registered in an editing workspace. Dedicated workspace methods must resolve opaque UUID + actor + school/year + state/expiry and perform child mutation in the same transaction.
3. **Auto-publish scheduling:** The V185 trigger blocks setting `auto_publish=true` on an already registered editing child, but it does not by itself fence every schedule insertion/claim/finalize/alert path. Workspace creation must insert child with Auto-publish false, and forward migrations must explicitly exclude workspace children in schedule create/reschedule, worker claim/finalize, alert refresh/list, generic publish and generic preview. Test both direct SQL function entry points and HTTP routes.
4. **List function contract:** V185 replaces the existing `list_timetable_versions(BIGINT,BIGINT)` body and preserves its SETOF signature; `list_timetable_versions_with_state` inherits the filter through that function. Preserve owner, search_path, execute grants and archive filtering in every subsequent replacement.
5. **Workspace opening prerequisites:** Before creating a child, resolve the exact current Published publication and its exact `published` lifecycle event/head under the school schedule mutex; verify no later withdrawal or successor event, validate the actor's active school membership, and reject an existing active workspace. The child must copy the source's version metadata, seven weekdays, timing sets, periods and allocations with new child-owned IDs and explicit old→new timing-set mapping. Preserve exact configured Start/End dates; force Auto-publish off. Do not copy publication/snapshot rows, schedules, alerts, substitutions or archive rows.
6. **Close/discard:** Discard/expiry must be actor/state/expiry-bound, serialized by the school mutex, and safe against concurrent Apply. Since child content has no operational history by construction, cleanup may remove only child-owned draft rows in FK-safe order after proving no publication, schedule, substitution, or archive references exist; retain a workspace tombstone/idempotency result. Never mutate the source.

No additional implementation or database operation was performed during this audit. V185 remains unapplied and must be extended with the isolation protections and verified rollback before user migration instructions.


## Generic API isolation implementation checkpoint (2026-12-25)

V185 is followed by V186, which creates `public.is_timetable_published_edit_workspace_child(school_id, academic_year_id, version_id)`. It is a narrow stable SECURITY DEFINER predicate owned by `school_owner`; runtime receives EXECUTE only and never receives SELECT on the workspace table. Go generic repository paths call this predicate.

The following generic paths now reject a registered workspace child while holding the existing school schedule mutex for writes:
- Reads: timing sets, weekdays, periods, allocations, readiness.
- Writes: version metadata, timing-set create/update, weekday calendar updates, period create/update/delete/reorder, allocation create/update/delete, and generic tombstone deletion.
- Publication: ordinary publish and scheduled-worker append are blocked in the shared transaction-owned append helper. The generic impact-preview method is blocked too.
- Expired workspaces stay hidden and blocked while their state remains `editing`; expiry alone does not reopen the child as a normal Draft.

The generic append helper has no workspace bypass. Atomic Apply must add a separate transaction-owned replacement writer that receives validated workspace/source metadata, runs the replacement planner, appends exact-date withdrawal + successor publication, and closes the workspace in the same transaction.

Still outstanding: workspace create/clone, opaque workspace read/write/discard routes, workspace-specific period/allocation mutation methods, exact-date atomic Apply, schedule/alert SQL entry-point audit, explicit substitution guard, expiry closure, and end-to-end tests. No Go build/test or migration execution has yet validated this checkpoint; treat it as source work in progress, not rollout-ready security certification.


## Workspace open/read/discard implementation checkpoint (2026-12-25)

The initial opaque workspace lifecycle endpoints are now present in source:

- `POST /school/timetable/versions/:versionID/edit-workspace` — actor-authorized open/resume, requires `academic_year_id`.
- `GET /school/timetable/edit-workspaces/:workspaceID` — actor-bound snapshot read.
- `DELETE /school/timetable/edit-workspaces/:workspaceID` — actor-bound discard/expiry close.

V187 opening locks the source and global lifecycle head under the school schedule mutex. The source must remain the current Published lifecycle head, with a valid configured date range and no pending schedule. It clones the exact configured date range and all version-owned weekdays, timing sets, periods and allocations into a new Draft child; all child-owned row IDs are new. Auto-publish is forced off. It never withdraws or changes the source Published row. A second open by the same editor resumes the existing unexpired workspace; another editor is blocked. Expired workspaces must be explicitly closed before a new one can open.

V188 snapshot JSON is returned only when the opaque UUID, school, editor principal, `editing` state and expiry match. It returns the version metadata and complete weekdays/timing sets/periods/entries, but deliberately omits the internal child version ID. Child-owned timing-set, period and entry IDs are present only inside this workspace response.

V189 discard takes the school schedule mutex and workspace row lock, is bound to the editor, and refuses to remove child content if publication, schedule, archive, alert or substitution history exists. It deletes only uncommitted child allocations/periods/weekdays/timing sets and retains both the hidden child version row and workspace tombstone. Expired editing workspaces can be closed to state `expired`; repeated close is idempotent. V186's child predicate now hides every registered workspace child regardless of its state.

Important remaining boundary: no workspace-scoped mutation endpoints exist yet, so the snapshot is currently read-only. The next implementation must bind every write to opaque workspace UUID + editor + state + expiry, lock the school schedule mutex before workspace/source rows, prove every child row belongs to that workspace, and increment `content_revision` atomically. Atomic Apply must then compare source publication/lifecycle head and content revision, validate exact selected date and overlap rules, and append signed withdrawal + successor publication/snapshot + workspace close in one transaction. No generic publisher bypass is permitted.

No migration or test has been run for this checkpoint. The endpoints are not rollout-ready until Go compilation, PostgreSQL migration/integration tests, worker/alert/substitution isolation, and frontend integration pass.


Follow-up hardening: V186's predicate now returns true for every workspace-linked child regardless of state, so discarded/expired children remain inaccessible through generic version APIs and normal list. Opening an expired still-editing workspace is rejected until its owner closes it; discard is idempotent for already-discarded/expired records and refuses to discard an applied workspace. The open endpoint returns HTTP 200 for both first open and resume because the operation is idempotent.


## Operational isolation follow-up

V190 adds a database trigger preventing schedule insertion or retargeting for every workspace-linked child. The generic repository's schedule create/list paths also reject workspace children. V191 adds a database trigger preventing staff substitution rows from targeting workspace-child recurring entries. V185's Auto-publish guard was widened to all workspace states, and V192 adds workspace-child checks inside the generic SECURITY DEFINER version metadata/timing-set/weekday writers so direct invocation cannot bypass the repository-level guard.

These guards are additive to the source-preserving workspace model. A workspace child has no schedule, publication, alert or substitution history by construction; the triggers prevent later generic/operational flows from attaching those records. The V186 predicate intentionally does not filter by workspace state, so expired, discarded and applied children remain private.

Still not complete: worker/alert function body audit beyond the schedule trigger, all direct generic read SQL routines, workspace mutation wrappers, content revision enforcement, atomic Apply and end-to-end concurrency tests. Do not treat these source changes as rollout-ready until migrations and tests have actually run.


The source itself is now guarded while an editing workspace is active: V193 exposes a private source-workspace predicate, and generic withdrawal/Move to Draft and generic Delete reject the source until the workspace is discarded or atomically applied. The future Apply path must call the transaction-owned withdrawal helper only after it has validated the opaque workspace UUID, actor, source publication/head, content revision and exact effective date; no generic publisher bypass exists.


The narrow workspace predicates are executable by the normal runtime role and the restricted timetable publisher login, because signed publication/withdrawal transactions use the publisher connection. Neither role receives SELECT on the workspace table. Workspace-related migration down paths refuse rollback while any workspace record exists, preventing removal of the isolation boundary after a workspace has been created.


## Workspace editing API checkpoint — periods

V194 introduces the first dedicated workspace-scoped content mutation. Period create/update/delete is addressed by opaque workspace UUID, not child version ID. The database routine verifies the active editor, school, workspace state/expiry, expected content revision and timing-set ownership under the school schedule mutex; it writes the period, increments the workspace revision and records the audit event in one transaction. A stale editor receives a revision conflict and must reload. Delete refuses periods with allocations; update refuses allocated-period-to-break conversion and active substitution references. Generic timetable period APIs remain isolated from workspace children.

The API endpoint is `POST /school/timetable/edit-workspaces/:workspaceID/periods/mutate`. Request includes `expected_content_revision`, `operation` (`create|update|delete`), and operation-specific period fields. Response returns the updated period (null on delete) and the next `content_revision`.

This is only the first workspace mutation family. Timing-set operations, weekday edits, allocation create/update/delete, readiness/preview and atomic Apply remain outstanding. V194 is source-only and unapplied; do not treat this as a usable editor until migrations, Go tests and frontend integration pass.


## V194 period lock-key audit correction (2026-12-25)

The workspace period mutation must acquire the same transaction advisory lock as the V120 period overlap trigger. The canonical key is `hashtextextended(school_id::text || ':' || academic_year_id::text, 0)`; using a namespaced prefix would create a different lock and fail to serialize with ordinary period writes. V194's unapplied up migration now uses the canonical key. This is a source correction only; no migration was executed.


## V195 workspace timing-set and weekday mutation contract

V195 adds `mutate_timetable_published_edit_workspace_configuration`, taking the opaque workspace UUID and expected content revision. Operations are `timing_set_create`, `timing_set_update`, `timing_set_delete`, and `weekday_set`. The weekday operation accepts only `working` or `non_working` for an in-scope day; working requires a timing set belonging to the workspace child, and non-working clears the timing-set reference. A timing set cannot be deleted while referenced by a period or weekday. Each successful operation increments the content revision and writes an audit event atomically. V195 is source-only; Go/API wiring and frontend integration remain pending.


V195 also preserves the V118 weekday/allocation invariant: a weekday cannot be made non-working or moved to a different timing set while recurring allocations exist for that weekday. The user must first update/remove the affected allocations inside the workspace; changing the weekday assignment in place must not strand entries on a non-working day or mismatched timing set.


## V195 backend wiring audit — 2026-12-25

The V195 configuration mutation is now wired through the Go repository, service, handler and route:

- `POST /school/timetable/edit-workspaces/:workspaceID/configuration/mutate`
- The handler validates the opaque workspace UUID and expected content revision; actor and school come from the authenticated request context.
- Repository calls the SECURITY DEFINER function inside a transaction after taking the shared school schedule mutex. SQLSTATE mapping covers invalid input, access denial, missing workspace, stale revision, dependency conflict and workspace-state blocking.
- The function's column assumptions were checked against V116: timing-set creator/timestamp columns and weekday state/timing-set/updater/timestamp columns exist; `timetable_versions.weekday_mask` is SMALLINT; weekday rows use `day_state` values including `working` and `non_working`. V120's canonical period-overlap lock is the same academic-year advisory key used by V194/V195, in addition to the shared school schedule mutex.
- V195's allocation-preservation guard is present: changing a weekday away from its current working/timing-set assignment is blocked while child allocations remain on that weekday.

This does not make the workspace editor complete. The frontend currently does not call any workspace endpoint and still withdraws a Published timetable to Draft in `openVersionSettingsEditor`; that behavior violates the approved source-preserving edit contract. Do not remove that old flow until the replacement editor is complete enough to avoid editing the Published source through generic APIs. Remaining work: add workspace metadata/date-window mutation, allocation create/update/delete, workspace readiness/impact preview, exact-date atomic Apply, then connect the frontend to open/read/mutate/discard and Apply. Add focused handler/repository tests and run static/build validation before requesting local migration execution. No migration, DB, CI or timetable data operation was performed in this checkpoint.


## V196 workspace metadata mutation checkpoint — 2026-12-25

V196 adds an actor-bound, opaque-UUID and content-revision-fenced metadata mutation for the staged child:

- `PATCH /school/timetable/edit-workspaces/:workspaceID/metadata`
- Updates the workspace child's name and inclusive Start Date–End Date only. End Date cannot precede Start Date.
- The staged child keeps Auto-publish disabled. The source Published timetable and its date window are never updated by this operation.
- The SQL routine serializes with the shared school schedule mutex and V120 academic-year period mutex, locks the workspace and child, validates active editor/state/expiry/revision, increments content_revision, and writes audit metadata atomically.
- Runtime receives EXECUTE only; direct runtime UPDATE on timetable_versions and SELECT on the workspace registry remain denied.
- Repository, service and handler wiring plus a restricted-function integration assertion have been added.

V196 and its down migration are source-only. No migration, Go test, build, CI, local database, or timetable data operation has been run. The endpoint is not yet frontend-connected. Remaining: workspace allocation mutations, readiness/impact preview, exact-date atomic Apply, and then full frontend integration. Do not remove the old Published-to-Draft frontend path until the workspace editor can fully replace it without exposing generic child-version writes.


## V197 workspace allocation mutation checkpoint — 2026-12-25

V197 adds actor-owned, opaque-workspace and content-revision-fenced allocation create/update/delete:

- `POST /school/timetable/edit-workspaces/:workspaceID/allocations/mutate`
- Create/update require class section, subject, active teacher, active matching teacher-subject assignment, period, weekday and optional room.
- The database validates the selected period belongs to the staged child and to the timing set assigned to that working weekday. V118 trigger independently enforces the same version/weekday/timing-set invariant.
- Existing FK and unique slot indexes continue to enforce school/year/class/subject/teacher-assignment scope and prevent duplicate class/teacher slots.
- Delete preserves any allocation with substitution history; update is blocked while an active substitution references the allocation.
- The mutation takes the shared school schedule mutex and V120 academic-year lock, checks workspace owner/state/expiry/revision, increments content_revision, and writes audit metadata atomically.
- Runtime receives EXECUTE only; direct workspace registry reads and timetable_entries insert/update/delete remain denied.
- Repository, service, handler, route, and restricted-function integration assertion are present.

V197 is source-only and has NOT been executed. No Go tests/build, CI, migration, local DB, or timetable data operation was run. Remaining: readiness/impact preview and exact-date atomic Apply, then complete frontend integration for open/read/configuration/periods/allocations/discard/Apply.


## V198 replacement preview and atomic Apply — 2026-12-25

The staged workspace now has backend endpoints for a safe replacement preview and Apply:

- `POST /school/timetable/edit-workspaces/:workspaceID/preview-apply` accepts `expected_content_revision` and the exact user-selected `effective_from`. It reuses the publication impact planner with a hypothetical withdrawal of the source publication; it does not mutate the source or append lifecycle events.
- The preview response is a deliberately restricted projection: it includes readiness, affected dates/sections/teachers/rooms, conflicts, blockers and warnings, but omits the internal child timetable version ID and publication append plan.
- `POST /school/timetable/edit-workspaces/:workspaceID/apply` accepts the same revision/date and an optional reason. The repository opens one transaction on the dedicated timetable-publisher connection, authorizes the actor, takes the school schedule/timezone locks, rechecks the workspace identity/revision and staged child, and recomputes the replacement impact inside that transaction.
- If clear, Apply appends the signed withdrawal for the source at the exact selected date, then appends the signed publication for the staged child at that same date. The existing V181 lifecycle transition moves the source to Draft only after the successor publication event is appended.
- V198 closes the workspace only after verifying the withdrawal and successor publication events are linked directly in the immutable lifecycle stream, have the same selected effective date, and the source/child statuses are Draft/Published respectively. The workspace close and audit record are in the same transaction.
- Any failure before commit rolls back both lifecycle events, status transitions and workspace closure. The source remains Published and the workspace remains editable.
- V198 stores the applied withdrawal event, successor publication and exact effective date. An actor-bound result reader supports safe retry after a successful commit whose response was lost; it returns the existing result and never republishes.
- Child timetable version ID is resolved only inside backend code and is not included in preview or Apply responses.

V198 has NOT been executed. No Go tests/build, CI, migration, local DB, or timetable data operation was run. Before rollout, perform static review, then the explicitly approved local migration and focused integration validation. Frontend controls still need wiring to preview/apply and to the existing workspace revision state.


## V199: release applied successor into normal timetable lifecycle

A static review found that the V185 list filter and V186 child predicate continued hiding/guarding a child after successful Apply. That would have left the new Published timetable invisible to Versions and operational readers after the workspace closed.

V199 narrows both filters to non-applied workspace rows. The staged child remains hidden and guarded while editing, discarded or expired. After V198 commits state='applied', the exact successor version is released into the normal Versions list and ordinary Published timetable/substitution resolution. V199 down refuses rollback once an applied workspace exists so it cannot re-hide a live successor.

V199 has NOT been executed. No migration or tests were run.
