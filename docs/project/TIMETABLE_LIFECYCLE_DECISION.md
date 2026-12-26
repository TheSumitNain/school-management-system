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

# Timetable lifecycle — approved product contract

Date: 2026-12-24
Branch: `feature/academic-assignment-lifecycle`

This document records the approved end-user behaviour for SchoolDesk timetable management. It supersedes the earlier product assumption that Published timetable versions are immutable and must be copied before editing.

## User-facing statuses

Only these statuses are presented in the timetable management UI:

- **Draft** — editable; not operationally applied.
- **Ready to Publish** — editable; configuration passes readiness checks but is not operationally applied.
- **Published** — currently operationally applied for its effective date window.

Do not expose technical lifecycle terms such as INACTIVE, archived source, revision copy, original, copy, or Already Published.

## Actions

Every timetable is manageable from the Versions workspace.

- Edit settings, date range, weekdays, timing sets, periods, breaks and class allocations for Draft, Ready to Publish and Published versions.
- A Published timetable can be moved to Draft in place. This withdraws its operational effect immediately, preserves its configured data and allows the same timetable record to be edited and later published again.
- Draft and Published timetables can be deleted. Deleting a Published timetable must first withdraw its operational effect in the same atomic operation.
- Existing substitution history and publication/audit evidence must be retained. Do not silently erase historical evidence.
- A pending Auto-publish schedule must be safely cancelled as part of a Draft transition or deletion; a worker already processing publication must be serialized/rejected with a clear retryable conflict.

## Date and resolution rules

- Draft date ranges may overlap any other Draft or Published date range because Drafts are not operational.
- At most one Published timetable may be effective for a given school/date/scope. Publication must reject conflicts with a clear timetable name and conflicting date range.
- Drafting or deleting a Published timetable removes its effective coverage immediately. Do not silently fall back to a previous Published timetable outside that previous timetable's own configured date range.
- Historical dates may be configured in Drafts even if a later date range is currently Published. Manual publication remains bounded by the candidate timetable's configured inclusive Start/End dates.
- Auto-publish overlap validation remains enforced at scheduling and execution time, not only in the UI.

## Atomicity and history

The status transition, publication-chain/operational resolver changes, schedule cancellation, audit event and relevant version state changes must be transactional under the existing school-wide timetable write lock. No intermediate state may allow two effective Published timetables or leave a withdrawn timetable active in the resolver/cache.

Publication ledger/signature history is append-only. A withdrawal must be represented by a supported, auditable lifecycle event/ledger transition; do not rewrite or delete old signed publication rows to simulate a Draft transition. Re-publication must produce a new valid publication event/chain link.

Deleting a timetable may remove its editable configuration after withdrawal, but must preserve audit evidence and any records required by staff substitution history, publication signatures, foreign keys or legal traceability. If dependent history prevents physical deletion, use an audited tombstone/soft-delete that removes it from the normal Versions list.

## UI requirements

- Versions remains the place for create/edit/delete/publish/draft actions.
- Weekly Timetable remains a read-only operational view of the currently effective Published timetable.
- Published versions expose Edit, Move to Draft and Delete; no Publish button while Published.
- Draft/Ready versions expose Edit, Delete and Publish when readiness allows.
- Confirm destructive actions with timetable name and date range.
- Do not require the user to create a replacement timetable merely to make a small change or to have no timetable applied.

## Implementation and validation gate

This is a cross-layer lifecycle change, not a UI-only unlock. Implement database functions/migrations, publication resolver/ledger, Auto-publish worker, backend authorization and transaction handling, frontend actions/statuses, tests and STATUS documentation as one coordinated batch.

Required regression cases include: Published → Draft withdraws immediately; Published → Draft → edit → re-publish same version; Published → Delete withdraws immediately; a date with no Published timetable remains empty; previous date windows remain editable despite later Published windows; overlapping Drafts are allowed; overlapping Published windows are rejected; schedule cancellation/worker races are safe; substitution history survives; repeated requests are idempotent; unauthorized users cannot mutate lifecycle; page refresh and backend restart preserve the state.

No database migration or local timetable data change is authorized by this document. Migrations must be backed up and explicitly approved before applying to the local `school_management` database.


## Migration review findings — V164–V168 (2026-12-24)

- **V164 DELETE IS NOT REUSABLE:** Its SECURITY DEFINER deletion function temporarily disables the append-only publication/lineage guards and the staff-substitution history guards, then deletes substitution and uncovered-period rows alongside timetable entries. V169 must replace this behavior; do not call this function for the approved lifecycle and do not preserve its trigger-disable strategy.
- **V165 ARCHIVE MODEL IS NOT THE PRODUCT MODEL:** It introduced `timetable_version_archives` and an archive-backed list filter, plus the published-content trigger exception for clearing `source_version_id`. This is an implementation detail of the superseded clone workflow, not a user-facing state. Any retained tombstone must be audited, must preserve history and must not appear as a fourth status.
- **V167/V168 CLONE FLOW IS SUPERSEDED:** These migrations implement copying inactive Published versions into new Draft records. V168 keeps the source date window on the clone, but still creates a second record. The approved behavior is to transition and edit the same record; do not apply V168 independently or keep clone-on-open as the user workflow.
- **V169 COMPATIBILITY REQUIREMENT:** Review and replace the V164 delete function and V165/V167/V168 helper functions/triggers deliberately. Do not simply drop old guards or remove old archive rows: preserve signed publication records and substitution history, and provide an explicit forward migration with a safe rollback boundary.
- **SCOPE:** Source review only. No migration, application code, local database or timetable data was changed.


## V178 source implementation note — 2026-12-24

V178 replaces the unsafe V164/V165 physical-delete behavior with a tombstone in the existing archive-backed management exclusion registry. The timetable version, timing sets, weekdays, periods, allocations, publication evidence, substitutions and uncovered-period history remain stored. Tombstoned content writes are blocked by dedicated guards; the operational publication resolver remains independent of the management list filter.

The Go DeleteTimetableVersion path now performs signed Published withdrawal and tombstone insertion in the same publisher transaction under the school schedule mutex. Draft deletion skips withdrawal. The Versions UI no longer disables Delete for the currently Published record. V178 is source-only and unapplied; SQL review and runtime validation remain pending. Its down migration is intentionally forward-only to prevent restoring the destructive legacy delete routine.


## V168 compatibility correction — 2026-12-24

The V167/V168 clone-on-inactive workflow is superseded by the approved same-record lifecycle above. V168 now drops `public.create_timetable_revision_from_inactive(BIGINT,BIGINT,BIGINT)` instead of creating or replacing it. This removes the legacy SECURITY DEFINER clone entry point and its `school_runtime` grant before V169–V178 establish the same-record lifecycle, signed withdrawal, republishing and tombstone behavior.

V168 down is intentionally non-restorative: rolling back the migration must not recreate the superseded clone capability. The archive table remains a management-exclusion/tombstone registry, not a user-facing status or clone workflow. This is a forward-only compatibility boundary; do not manually restore the V167 function.

The local `school_management` backup taken on 2026-12-24 was archive-verified and contains `schema_migrations.version=167, dirty=false`. The user explicitly approved applying the pending migrations to this local dummy-data database after the verified backup. No migration has yet been applied. Apply only after the source change is pulled and the migration preflight confirms the expected branch/files/role.

## V169 failed local attempt and SQL source repair — 2026-12-24

- Clarification to the V168 note above: the user separately and explicitly approved applying pending migrations to the local dummy-data database `school_management` after verifying the V167 backup. This does not authorize production or deployment.
- The first local `-steps 1` run attempted V169 and failed during PL/pgSQL parsing. Read-only inspection confirmed migration version 169 dirty=true and no V169 tables, index, functions or triggers persisted.
- V169 SQL was repaired in commit `ccabf009355128d33e495eabebd77c8a4fceb58d`: rejoined the interrupted withdrawal assertion function, restored its key-id regex terminator, and moved the append-only trigger/security assertion block after the wrapper definitions. Structural source checks passed; database execution has not yet been retried.
- Do not manually clear the dirty marker or rerun V169 until the repaired branch is pulled, the up/down pair is reviewed, and a controlled migration recovery to version 168 is prepared.
- The verified V167 backup remains the recovery point. Current local DB state is `schema_migrations=(169,true)` with no partial V169 schema objects.