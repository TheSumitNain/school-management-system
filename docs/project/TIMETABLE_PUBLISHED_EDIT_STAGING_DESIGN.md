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

1. `frontend/src/features/school-admin/pages/TimetableManagementPage.tsx`, `openVersionSettingsEditor`, calls `moveTimetableVersionToDraft(version.id)` before opening a Published version. It then locally changes status to Draft. This directly contradicts the latest product instruction.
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
